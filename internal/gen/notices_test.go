package main

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

func TestScheduleIndexes(t *testing.T) {
	fixtures := map[string]string{
		"DE-":  "<div>Public holidays in Germany 2028</div>",
		"BOE-": "<p>Resolución por la que se publica la relación de fiestas laborales para el año 2028.</p>",
		"MOM-": "<p>Public Holidays for 2028</p>",
		"IN-":  `[{"title":"Holidays to be observed in Central Government Offices during the year 2028-Regarding"}]`,
		"ID-":  "<a>SKB 3 Menteri Tentang Hari Libur Nasional dan Cuti Bersama Tahun 2028</a>",
		"TW-":  "<p>中華民國一百一十七年政府行政機關辦公日曆表</p>",
	}
	// Taiwan's titles count years from 1912.
	years := func(page string, from, to int) string {
		roc := map[int]string{2026: "一百一十五", 2027: "一百一十六", 2028: "一百一十七", 2030: "一百一十九"}
		return strings.NewReplacer(strconv.Itoa(from), strconv.Itoa(to), roc[from], roc[to]).Replace(page)
	}
	for _, idx := range scheduleIndexes {
		t.Run(idx.publisher, func(t *testing.T) {
			upcoming := fixtures[idx.prefix]
			current := years(upcoming, 2028, 2027)
			idx.sources = map[string]calendarSource{idx.prefix + "2027": {}, "DE-BMI": {}}
			var out strings.Builder
			if err := idx.check([]byte(current), &out); err != nil || out.Len() != 0 {
				t.Fatalf("reviewed schedule: %q, %v", out.String(), err)
			}
			later := years(upcoming, 2028, 2030)
			if err := idx.check([]byte(later+upcoming+current+upcoming), &out); err != nil {
				t.Fatal(err)
			}
			if strings.Count(out.String(), "2028") != 1 || !strings.Contains(out.String(), "2030") || strings.Contains(out.String(), "2029") || strings.Count(out.String(), idx.url) != 2 {
				t.Fatalf("expected one linked notice per new year, got %q", out.String())
			}
			for _, page := range []string{"Copyright 2029", years(current, 2027, 2026)} {
				if err := idx.check([]byte(page), io.Discard); err == nil {
					t.Errorf("accepted missing or stale index %q", page)
				}
			}
		})
	}
}

func TestScheduleYear(t *testing.T) {
	for in, want := range map[string]int{
		"2028": 2028, "116": 2027, "九十九": 2010, "一百": 2011, "一百零一": 2012, "一百〇九": 2020,
		"一百一十": 2021, "一百一十六": 2027, "一百二十": 2031, "一百二十一": 2032,
	} {
		if got := scheduleYear(in); got != want {
			t.Errorf("scheduleYear(%q) = %d, want %d", in, got, want)
		}
	}
}

// Kemenko PMK also publishes news titles that count the holidays.
func TestIndonesiaNewsTitles(t *testing.T) {
	for _, idx := range scheduleIndexes {
		if idx.prefix != "ID-" {
			continue
		}
		for _, title := range []string{
			"Pemerintah Tetapkan 18 Hari Libur Nasional dan 8 Cuti Bersama Tahun 2027",
			"Pemerintah Tetapkan 17 Hari Libur Nasional dan 8 Hari Cuti Bersama Tahun 2027",
		} {
			if !idx.year.MatchString(title) {
				t.Errorf("no year found in %q", title)
			}
		}
	}
}

func TestHolidayNoticePartialFailure(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "www.gov.br":
			if strings.Contains(r.URL.Path, "/2026/") {
				return response(503, "", r), nil
			}
			return response(200, `<p><a href="https://www.in.gov.br/web/dou/-/portaria-mgi-n-678388627">Reviewed</a></p>
				<p>Feriados nacionais e ponto facultativo</p>
				<p><a href="https://www.in.gov.br/web/dou/-/portaria-mgi-n-10.334-de-28-de-dezembro-de-2026-753080987">Reviewed 2027</a></p>
				<p>Feriados nacionais e ponto facultativo</p>
				<p><a href="https://www.in.gov.br/web/dou/-/portaria-mgi-n-123">New</a></p>
				<p>Feriados nacionais e ponto facultativo</p>`, r), nil
		case "www.bundesbank.de":
			return response(200, "Public holidays in Germany 2099", r), nil
		case "www.boe.es":
			return response(200, "unexpected layout", r), nil
		case "data.gov.sg":
			return response(200, "Public Holidays for 2099", r), nil
		case "dopt.gov.in":
			return response(200, "Holidays to be observed in Central Government Offices during the year 2099", r), nil
		case "www.kemenkopmk.go.id":
			return response(200, "Libur Nasional dan Cuti Bersama Tahun 2099", r), nil
		case "www.dgpa.gov.tw":
			return response(200, "中華民國一百八十八年政府行政機關辦公日曆表", r), nil
		case "pesquisa.in.gov.br":
			return response(200, "Edição nr 248 de 30/12/2027 - Pág. 59", r), nil
		default:
			t.Fatalf("unexpected URL %s", r.URL)
			return nil, nil
		}
	})}
	var out strings.Builder
	err := checkHolidayNotices(client, 2027, &out)
	if err == nil || !strings.Contains(err.Error(), "503") || !strings.Contains(err.Error(), "www.boe.es") {
		t.Fatalf("expected both index errors, got %v", err)
	}
	got := out.String()
	if strings.Contains(got, "678388627") || strings.Contains(got, "753080987") || !strings.Contains(got, "portaria-mgi-n-123") || !strings.Contains(got, "for 2028 in the official gazette: Edição nr 248") || strings.Count(got, "2099") != 5 {
		t.Fatalf("unexpected notices %q", got)
	}
}
