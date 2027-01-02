// Command export writes the final catalogs as language-neutral JSON for the
// Choros packages in other languages. Run it from the repository root:
//
//	go run ./internal/export -version v1.20261228.1 -out dist
//
// See docs/data-export.md for the format.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/tabularium-orbis/choros/internal/namedata"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// schemaVersion changes when an existing consumer could misread the export.
// Adding a field or a file keeps the version, unless ignoring it gives wrong
// answers. Version 2 added makeup_workdays to holidays.json.
const schemaVersion = 2

var versionPattern = regexp.MustCompile(`^v1\.\d{8}\.\d+$`)

type file struct {
	name string
	data []byte
}

type fileInfo struct {
	SHA256 string `json:"sha256"`
	Size   int    `json:"size"`
}

type manifest struct {
	SchemaVersion int                 `json:"schema_version"`
	DataVersion   string              `json:"data_version"`
	Upstream      upstream            `json:"upstream"`
	Files         map[string]fileInfo `json:"files"`
}

// upstream copies the revisions recorded by internal/gen.
type upstream struct {
	Releases          map[string]string `json:"source_releases"`
	ISOCodesRef       string            `json:"iso_codes_ref"`
	CLDRRef           string            `json:"cldr_ref"`
	LibphonenumberRef string            `json:"libphonenumber_ref"`
	TZRef             string            `json:"tz_ref"`
}

func main() {
	log.SetFlags(0)
	version := flag.String("version", "", "release tag recorded as the data version, such as v1.20261228.1")
	out := flag.String("out", "dist", "output directory")
	report := flag.Bool("report", false, "print holiday coverage-expiry and provisional-date report")
	diffBefore := flag.String("diff", "", "compare baseline holidays.json or choros-data-*.tar.gz against current build (or -after)")
	diffAfter := flag.String("after", "", "optional target holidays.json or choros-data-*.tar.gz for -diff")
	asOfStr := flag.String("as-of", "", "reference date (YYYY-MM-DD) for -report expiry checks (default: today UTC)")
	expiryMonths := flag.Int("expiry-months", 12, "flag calendars whose coverage ends within this many months")
	flag.Parse()

	if *report || *diffBefore != "" || *diffAfter != "" {
		if err := runReports(os.Stdout, *report, *diffBefore, *diffAfter, *asOfStr, *expiryMonths); err != nil {
			log.Fatal(err)
		}
		if *version == "" {
			return
		}
	}

	path, err := run(".", *version, *out)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(path)
}

func runReports(w io.Writer, report bool, diffBefore, diffAfter, asOfStr string, expiryMonths int) error {
	if diffAfter != "" && diffBefore == "" {
		return fmt.Errorf("export: -after requires -diff")
	}

	var target []calendar
	loadCurrent := func() []calendar {
		if target == nil {
			target = calendars()
		}
		return target
	}

	if diffBefore != "" {
		before, err := loadCalendars(diffBefore)
		if err != nil {
			return err
		}
		if diffAfter != "" {
			target, err = loadCalendars(diffAfter)
			if err != nil {
				return err
			}
		} else {
			target = loadCurrent()
		}
		if _, err := io.WriteString(w, formatHolidayDiff(diffCalendars(before, target))); err != nil {
			return err
		}
	}

	if report {
		asOf := time.Now().UTC()
		if asOfStr != "" {
			parsed, err := time.Parse(time.DateOnly, asOfStr)
			if err != nil {
				return fmt.Errorf("export: -as-of %q: %w", asOfStr, err)
			}
			asOf = parsed
		}
		if diffBefore != "" {
			if _, err := io.WriteString(w, "\n"); err != nil {
				return err
			}
		}
		rep := analyzeHolidays(loadCurrent(), asOf, expiryMonths)
		if _, err := io.WriteString(w, formatHolidayReport(rep)); err != nil {
			return err
		}
	}
	return nil
}

// run writes the archive and its checksum file, and returns the archive path.
func run(root, version, out string) (string, error) {
	if !versionPattern.MatchString(version) {
		return "", fmt.Errorf("export: -version %q is not a release tag such as v1.20261228.1", version)
	}
	files, err := build(root, version)
	if err != nil {
		return "", err
	}
	name := "choros-data-" + version
	var archive bytes.Buffer
	if err := writeArchive(&archive, name, files); err != nil {
		return "", err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(out, name+".tar.gz")
	if err := os.WriteFile(path, archive.Bytes(), 0o644); err != nil {
		return "", err
	}
	sum := fmt.Sprintf("%s  %s\n", digest(archive.Bytes()), filepath.Base(path))
	return path, os.WriteFile(path+".sha256", []byte(sum), 0o644)
}

// build returns every archive member, with manifest.json first.
func build(root, version string) ([]file, error) {
	locCat, err := locales(root)
	if err != nil {
		return nil, fmt.Errorf("export: locales.json: %w", err)
	}
	phoneCat, err := phoneData(root)
	if err != nil {
		return nil, fmt.Errorf("export: phone.json: %w", err)
	}
	var files []file
	for _, f := range []struct {
		name  string
		value any
	}{
		{"countries.json", countries()},
		{"currencies.json", currencies()},
		{"subdivisions.json", subdivisions()},
		{"holidays.json", calendars()},
		{"timezones.json", timezones()},
		{"groups.json", groups()},
		{"locales.json", locCat},
		{"geo.json", geoData()},
		{"historic.json", historicData()},
		{"preferences.json", preferencesData()},
		{"travel.json", travelData()},
		{"phone.json", phoneCat},
		{"address.json", addressData()},
		{"names.json", map[string]any{
			"locales":          namedata.SupportedLocales,
			"aliases":          namedata.LocaleAliases,
			"parents":          namedata.ParentLocales,
			"countries":        namedata.CountriesByLocale,
			"regions":          namedata.RegionsByLocale,
			"groups":           namedata.GroupsByLocale,
			"currencies":       namedata.CurrenciesByLocale,
			"symbols":          namedata.CurrencySymbolsByLocale,
			"languages":        namedata.LanguagesByLocale,
			"scripts":          namedata.ScriptsByLocale,
			"timezone_cities":  namedata.TimezoneCitiesByLocale,
			"native_countries": namedata.NativeCountries,
			"native_languages": namedata.NativeLanguages,
		}},
		{"conformance.json", conformance()},
	} {
		data, err := encode(f.value)
		if err != nil {
			return nil, fmt.Errorf("export: %s: %w", f.name, err)
		}
		files = append(files, file{f.name, data})
	}
	for _, name := range []string{
		"LICENSE",
		"NOTICE",
		"LICENSES/Apache-2.0.txt",
		"LICENSES/CC-BY-4.0.txt",
		"LICENSES/LGPL-2.1-or-later.txt",
		"LICENSES/Unicode-3.0.txt",
		"docs/data-licenses.md",
	} {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			return nil, err
		}
		files = append(files, file{name, data})
	}

	m := manifest{SchemaVersion: schemaVersion, DataVersion: version, Files: map[string]fileInfo{}}
	source, err := os.ReadFile(filepath.Join(root, "internal", "gen", "data", "MANIFEST.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(source, &m.Upstream); err != nil {
		return nil, fmt.Errorf("export: MANIFEST.json: %w", err)
	}
	for _, f := range files {
		m.Files[f.name] = fileInfo{digest(f.data), len(f.data)}
	}
	data, err := encode(m)
	if err != nil {
		return nil, err
	}
	return append([]file{{"manifest.json", data}}, files...), nil
}

func encode(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	err := enc.Encode(v)
	return b.Bytes(), err
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// writeArchive leaves out timestamps and owners, so one toolchain always
// produces the same bytes for the same files.
func writeArchive(w io.Writer, dir string, files []file) error {
	gz, err := gzip.NewWriterLevel(w, gzip.BestCompression)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	for _, f := range files {
		h := &tar.Header{Name: dir + "/" + f.name, Mode: 0o644, Size: int64(len(f.data)), ModTime: time.Unix(0, 0), Format: tar.FormatUSTAR}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if _, err := tw.Write(f.data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}
