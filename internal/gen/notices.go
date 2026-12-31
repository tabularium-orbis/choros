package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// MGI lists an ordinance link followed by a paragraph describing its scope.
// Report new documents for review without treating a mention as a calendar.
func holidayNotices(data []byte) ([]string, error) {
	link := regexp.MustCompile(`(?i)href="(https://www\.in\.gov\.br/[a-zA-Z0-9./_-]*portaria-mgi-[a-zA-Z0-9./_-]+)"`)
	paragraphs := regexp.MustCompile(`(?is)<p\b[^>]*>.*?</p>`)
	var notices []string
	var previous string
	found := false
	for _, p := range paragraphs.FindAll(data, -1) {
		text := strings.ToLower(strings.Join(strings.Fields(plainText(p)), " "))
		if previous != "" && strings.Contains(text, "feriados nacionais") && strings.Contains(text, "ponto facultativo") {
			notices = append(notices, previous)
		}
		previous = ""
		if m := link.FindSubmatch(p); m != nil {
			previous = string(m[1])
			found = true
		}
	}
	if !found {
		return nil, fmt.Errorf("no MGI ordinance links found")
	}
	return notices, nil
}

// Compare against reviewed publications because coverage can extend further.
// Germany also has calculated dates beyond its latest Bundesbank schedule.
type scheduleIndex struct {
	publisher, url, prefix string
	year                   *regexp.Regexp
	sources                map[string]calendarSource
}

var scheduleIndexes = []scheduleIndex{
	{"Bundesbank", "https://www.bundesbank.de/en/tasks/payment-systems/target/common-components-of-target-services", "DE-",
		regexp.MustCompile(`Public holidays in Germany\s+(20[0-9]{2})\b`), reviewedSources},
	{"BOE", "https://www.boe.es/buscar/boe.php?campo%5B1%5D=TITULOS&dato%5B1%5D=relaci%C3%B3n+de+fiestas+laborales&sort_field%5B0%5D=FPU&sort_order%5B0%5D=desc&accion=Buscar", "BOE-",
		regexp.MustCompile(`(?i)relación de fiestas laborales para el año (20[0-9]{2})\b`), calendarSources},
	{"Singapore MOM", "https://data.gov.sg/collections/691/view", "MOM-",
		regexp.MustCompile(`Public Holidays for (20[0-9]{2})\b`), calendarSources},
	{"India DoPT", "https://dopt.gov.in/cms/wp-json/wp/v2/search?search=holidays+to+be+observed&per_page=100", "IN-",
		regexp.MustCompile(`(?i)holidays to be observed in central government offices during the year (20[0-9]{2})\b`), reviewedSources},
	// The announcements list is paginated, so search for the decrees instead.
	{"Indonesia Kemenko PMK", "https://www.kemenkopmk.go.id/search/hasil?keys=SKB+Libur+Nasional+dan+Cuti+Bersama", "ID-",
		regexp.MustCompile(`(?i)libur nasional dan (?:[0-9]+ )?(?:hari )?cuti bersama tahun (20[0-9]{2})\b`), reviewedSources},
	{"Taiwan DGPA", "https://www.dgpa.gov.tw/informationlist?uid=41", "TW-",
		regexp.MustCompile(`中華民國([一二三四五六七八九十百零〇]+|[0-9]{3})年政府行政機關辦公日曆表`), reviewedSources},
}

// scheduleYear reads a Gregorian year, or a Republic of China year such as 116 or
// 一百一十六, which counts from 1912.
func scheduleYear(s string) int {
	y, err := strconv.Atoi(s)
	if err != nil {
		y = 0
		digit := 0
		for _, r := range s {
			switch r {
			case '百', '十':
				unit := 10
				if r == '百' {
					unit = 100
				}
				y += max(digit, 1) * unit
				digit = 0
			case '零', '〇':
			default:
				digit = slices.Index([]rune("〇一二三四五六七八九"), r)
			}
		}
		y += digit
	}
	if y < 1000 {
		y += 1911
	}
	return y
}

func (idx scheduleIndex) check(data []byte, out io.Writer) error {
	var reviewed, latest int
	for id := range idx.sources {
		if suffix, ok := strings.CutPrefix(id, idx.prefix); ok {
			y, _ := strconv.Atoi(suffix)
			reviewed = max(reviewed, y)
		}
	}
	found := make(map[int]bool)
	for _, match := range idx.year.FindAllSubmatch(data, -1) {
		y := scheduleYear(string(match[1]))
		found[y] = true
		latest = max(latest, y)
	}
	if reviewed == 0 {
		return fmt.Errorf("no reviewed schedules for %s", idx.prefix)
	}
	if latest < reviewed {
		return fmt.Errorf("expected schedule for %d or later", reviewed)
	}
	for y := reviewed + 1; y <= latest; y++ {
		if found[y] {
			fmt.Fprintf(out, "- Review %s holiday schedule for %d <%s>\n", idx.publisher, y, idx.url)
		}
	}
	return nil
}

// brazilReviewedYear is the last calendar in holidays_br.csv.
const brazilReviewedYear = 2027

const gazetteSearch = "https://pesquisa.in.gov.br/imprensa/core/consulta.action"

// gazetteRequest searches section 1 of the official gazette (DOU) editions of one
// year for the ordinance that sets a calendar. The ordinances for 2024 to 2026 all
// use this phrase.
func gazetteRequest(calendar, edition int) pageRequest {
	const section1 = "1,1000,1010,1020,515,521,522,531,535,536,523,532"
	return pageRequest{url: gazetteSearch, form: url.Values{
		"edicao.txtPesquisa":   {fmt.Sprintf(`"ponto facultativo no ano de %d"`, calendar)},
		"edicao.jornal":        {section1},
		"edicao.jornal_hidden": {section1},
		"edicao.fonetica":      {"null"},
		"edicao.dtInicio":      {"01/01"},
		"edicao.dtFim":         {"31/12"},
		"edicao.ano":           {strconv.Itoa(edition)},
	}}
}

var gazetteEdition = regexp.MustCompile(`Edição nr \d+ de \d{2}/\d{2}/\d{4} - Pág\. \d+`)

// gazetteEditions returns the edition and page of each search result.
func gazetteEditions(data []byte) ([]string, error) {
	editions := gazetteEdition.FindAllString(plainText(data), -1)
	if len(editions) == 0 && !strings.Contains(string(data), "Nenhum item encontrado") {
		return nil, errors.New("unexpected gazette search layout")
	}
	return editions, nil
}

func ordinanceIndexURL(year int) string {
	return fmt.Sprintf("https://www.gov.br/gestao/pt-br/acesso-a-informacao/institucional/atos-normativos/%d/%d-portarias", year, year)
}

// Brazil has two sources: the MGI ordinance index and the official gazette.
func checkHolidayNotices(client *http.Client, year int, out io.Writer) error {
	type check struct {
		page  pageRequest
		parse func([]byte) error
	}
	var checks []check
	// Check both the year of publication and the prior December.
	for _, y := range []int{year - 1, year} {
		checks = append(checks, check{pageRequest{url: ordinanceIndexURL(y)}, func(data []byte) error {
			notices, err := holidayNotices(data)
			for _, notice := range notices {
				// Reviewed documents for the 2025, 2026, and 2027 calendars.
				if strings.HasSuffix(notice, "-626372590") || strings.HasSuffix(notice, "-678388627") || strings.HasSuffix(notice, "-740421653") || strings.HasSuffix(notice, "-753080987") {
					continue
				}
				fmt.Fprintln(out, "- Review Brazilian holiday ordinance", notice)
			}
			return err
		}})
	}
	for calendar := brazilReviewedYear + 1; calendar <= year+1; calendar++ {
		for edition := calendar - 1; edition <= min(calendar, year); edition++ {
			checks = append(checks, check{gazetteRequest(calendar, edition), func(data []byte) error {
				editions, err := gazetteEditions(data)
				for _, e := range editions {
					fmt.Fprintf(out, "- Review Brazilian holiday ordinance for %d in the official gazette: %s <%s>\n", calendar, e, gazetteSearch)
				}
				return err
			}})
		}
	}
	for _, idx := range scheduleIndexes {
		checks = append(checks, check{pageRequest{url: idx.url}, func(data []byte) error { return idx.check(data, out) }})
	}

	pages := make(map[string]pageRequest, len(checks))
	for i, c := range checks {
		pages[strconv.Itoa(i)] = c.page
	}
	results := fetchPages(client, pages)
	var errs []error
	for i, c := range checks {
		r := results[strconv.Itoa(i)]
		if r.err == nil {
			r.err = c.parse(r.data)
		}
		if r.err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", c.page.url, r.err))
		}
	}
	return errors.Join(errs...)
}
