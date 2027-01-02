<p align="center">
  <a href="https://github.com/tabularium-orbis">
    <picture>
      <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/tabularium-orbis/.github/main/brand/banners/choros-light.png">
      <img src="https://raw.githubusercontent.com/tabularium-orbis/.github/main/brand/banners/choros-dark.png" width="100%" alt="Choros for Go, by Tabularium Orbis">
    </picture>
  </a>
</p>

<h1 align="center">Choros for Go</h1>

[![Go Reference](https://pkg.go.dev/badge/github.com/tabularium-orbis/choros.svg)](https://pkg.go.dev/github.com/tabularium-orbis/choros)
[![CI](https://github.com/tabularium-orbis/choros/actions/workflows/ci.yml/badge.svg)](https://github.com/tabularium-orbis/choros/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8.svg)](https://go.dev/)
[![License: Apache 2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen.svg)](#)

**choros** is a zero-dependency Go library for country and regional data. Look up a country by code, search localized names, format money and phone numbers, or calculate business days. The catalogs ship with the module and work offline.

## Installation

Requires Go 1.24 or later.

```bash
go get github.com/tabularium-orbis/choros
```

## Quick Start

```go
package main

import (
	"fmt"

	"github.com/tabularium-orbis/choros"
)

func main() {
	country, ok := choros.ByAlpha2(choros.BR)
	if ok {
		fmt.Println(country.Name, country.Alpha2.Flag()) // Brazil 🇧🇷
	}
}
```

## Choose a package

| Task | Start with | Data source or standard |
|---|---|---|
| Look up countries, subdivisions or former codes | [choros](example_test.go), [subdivision](subdivision), [historic](historic) | ISO 3166, UN M.49 |
| [Search across catalogs](#ranked-search) or translate names | [search](search), [names](names) | CLDR names in 26 locales |
| Negotiate languages and choose regional defaults | [locale](locale), [preferences](preferences) | BCP 47, ISO 639, ISO 15924, CLDR |
| [Validate and format](#validation-and-formatting) amounts, phone numbers or addresses | [currency](currency), [phone](phone), [address](address) | ISO 4217, CLDR, libphonenumber, libaddressinput |
| [Count working days](#business-days-and-timezones) or convert instants | [holidays](holidays), [timezone](timezone) | Published and calculated calendars, IANA, CLDR |
| Explore borders, distances, group membership and travel information | [geo](geo), [group](group), [travel](travel) | Coordinates, CLDR groups, country data and plug types |

### Coverage and updates

Each release includes a snapshot. The [manifest](internal/gen/data/MANIFEST.json) records upstream revisions and checksums. The [monthly standards workflow](.github/workflows/update-data.yml) and [holiday workflow](.github/workflows/update-holidays.yml) propose updates separately. See the [provenance audit](docs/data-provenance-audit.md) for source and verification details. Upgrade the module to pick up accepted changes.

Choros-authored code is licensed under [Apache-2.0](LICENSE). Releases up to `v1.20261223.1` remain available under MIT. Bundled data has separate upstream terms and attribution requirements; see [data licenses and attribution](docs/data-licenses.md).

Standalone, zero-dependency ports with full 15-package catalog parity are available for Rust ([choros-rs](https://github.com/tabularium-orbis/choros-rs)) and Python ([choros-py](https://github.com/tabularium-orbis/choros-py)); see [cross-language performance](docs/cross-language-performance.md). Releases attach the full catalog set and conformance suite as a deterministic JSON archive for use in other languages; see [data export](docs/data-export.md).

- [Holiday coverage](#holiday-coverage) varies by year across 63 countries and 141 subdivisions. Use `Calendar.HasCoverage(year)` before interpreting a missing holiday.
- For localized names, check `names.SupportedLocales()`. More specific tags can fall back to a parent locale.
- Timezone identifiers come from the bundled catalog. Conversion rules come from Go's `time.LoadLocation`.

<details>
<summary>Runnable tour of all packages</summary>

```go
package main

import (
	"fmt"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/geo"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/historic"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/names"
	"github.com/tabularium-orbis/choros/phone"
	"github.com/tabularium-orbis/choros/preferences"
	"github.com/tabularium-orbis/choros/search"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
	"github.com/tabularium-orbis/choros/travel"
)

func main() {
	// Country lookups return independent copies.
	br, ok := choros.ByAlpha2("BR")
	if ok {
		fmt.Printf("%s %s (%s, numeric=%s, calling=+%s)\n",
			br.Alpha2.Flag(), br.Name, br.Alpha3, br.Numeric, br.CallingCodes[0])
	}

	// Numeric codes preserve leading zeros
	alsoBR, _ := choros.ByNumeric("076")
	fmt.Println(alsoBR.Alpha2) // BR

	// ByPhoneNumber matches a calling code without validating the national number.
	matches, cc, _ := choros.ByPhoneNumber("+55 11 99999-9999")
	fmt.Printf("+%s -> %s\n", cc, matches[0].Alpha2) // +55 -> BR

	// Shared calling codes can have several plausible territories.
	candidates, _ := phone.ParseE164Candidates("+61 412 345 678")
	for _, n := range candidates {
		fmt.Println(n.Country) // AU, CC, CX
	}

	if results := search.Countries("Brazli"); len(results) > 0 {
		fmt.Println(results[0].Alpha2) // BR
	}

	// Subdivisions (diacritic-insensitive search + parent/child hierarchy)
	sp, _ := subdivision.ByName("BR", "Sao Paulo")
	fmt.Printf("Subdivision: %s (%s)\n", sp.Code, sp.Name) // BR-SP (São Paulo)

	// Currencies
	brl, _ := currency.ByCode("BRL")
	fmt.Printf("%s (%s, minor units=%d)\n", brl.Name, brl.Symbol, brl.MinorUnits)

	amount, _ := currency.FormatMinor(123456789, currency.INR, choros.IN)
	fmt.Println(amount) // ₹12,34,567.89

	// Minimize a BCP 47 tag using CLDR likely subtags.
	tag, _ := locale.ParseBCP47("pt-Latn-BR")
	fmt.Printf("tag=%s minimized=%s\n", tag, tag.Minimize()) // pt-Latn-BR, pt

	// Localized names with CLDR parentLocales fallback
	sa, _ := names.Country("SA", "es-CO")
	fmt.Println(sa) // Arabia Saudita
	malay, _ := names.Country("SG", "ms-SG")
	tamil, _ := names.Country("SG", "ta-SG")
	fmt.Println(malay, tamil) // Singapura சிங்கப்பூர்

	// Geopolitical & economic groupings
	fmt.Printf("DE in EU=%v, CH in Schengen=%v, BR in Mercosur=%v\n",
		group.IsMember("DE", "EU"), group.IsMember("CH", "SCHENGEN"), group.IsMember("BR", "MERCOSUR"))

	// Geography & land borders
	fmt.Printf("US neighbors=%v CH landlocked=%v\n", geo.Neighbors("US"), geo.IsLandlocked("CH"))

	// Regional preferences & structured postal address validation
	prefs, _ := preferences.ByCountry(choros.BR)
	fmt.Printf("BR: lang=%s units=%s dec=%q cal=%s zipValid=%v\n",
		prefs.PreferredLanguage, prefs.MeasurementSystem, prefs.DecimalSeparator,
		prefs.Calendar, address.ValidatePostalCode(choros.BR, "01310-100"))

	issues := address.Validate(choros.BR, address.Input{
		StreetLines: []string{"Av. Paulista, 1000"}, City: "São Paulo", State: "SP",
	})
	for _, issue := range issues {
		fmt.Println(issue.Field, issue.Code) // Z missing_required
	}

	// Compare weekend-only and holiday-aware calculations for Christmas.
	start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	weekendOnly := preferences.AddBusinessDays(choros.BR, start, 1)
	fmt.Println(weekendOnly.Format(time.DateOnly)) // 2026-12-25
	next, err := holidays.AddBusinessDays(choros.BR, start, 1)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(next.Format(time.DateOnly)) // 2026-12-28
	}

	// Travel, emergency numbers & electrical standards
	tr, _ := travel.ByCountry("BR")
	fmt.Printf("BR travel: drive=%s %dV/%dHz plugs=%v emergency=%v\n",
		tr.DrivingSide, tr.Voltage, tr.Frequency, tr.PlugTypes, tr.EmergencyNumbers)

	// IANA timezones (with legacy alias resolution)
	tz, _ := timezone.Resolve("Asia/Calcutta")
	fmt.Printf("Resolved timezone: %s\n", tz.ID) // Asia/Kolkata

	friday := time.Date(2024, 3, 8, 15, 0, 0, 0, time.UTC)
	monday := preferences.AddBusinessDays(choros.US, friday, 1)
	fmt.Println(preferences.BusinessDaysBetween(choros.US, friday, monday)) // 1
	local, err := timezone.Convert("US/Eastern", monday)
	if err == nil {
		fmt.Println(local.Format(time.RFC3339)) // 2024-03-11T11:00:00-04:00
	}

	// Historic ISO 3166-3 codes
	su, _ := historic.ByCode("SUHH")
	fmt.Printf("%s (%s) -> %v\n", su.Name, su.Withdrawn, su.Successors)
}
```

</details>

<details>
<summary>Detailed standards and API reference</summary>

## Standards Covered

- **ISO 3166-1**: Country & territory codes (`Alpha2`, `Alpha3`, `Numeric` with preserved leading zeros, typed constants like `choros.BR`/`choros.US`), demonyms (`Demonym`/`ByDemonym`), IANA ccTLDs (`TLD`/`ByTLD`), IOC (`IOCCode`/`ByIOC`), FIFA (`FIFACode`/`ByFIFA`), Vienna Convention vehicle oval codes (`VehicleCode`/`ByVehicleCode`), plus user-assigned codes such as `XK` (Kosovo) flagged with `Country.UserAssigned == true`
- **[Government websites](docs/government-sites.md)**: One reviewed URL for each of 236 countries and territories, with Wikidata IDs and partial language metadata (`Country.GovernmentSites`)
- **ISO 3166-2**: Country subdivisions with parent/child hierarchy (`TopLevel`, `Children`, `ByCategory`) and diacritic-insensitive search (`choros/subdivision`)
- **ISO 3166-3**: Formerly used country codes (`choros/historic`)
- **ISO 4217**: Currencies, numeric codes, symbols, minor units, typed constants (`currency.USD`, `currency.BRL`), CLDR minor-unit formatting (`FormatMinor`), and historical currencies per country (`HistoricalByCountry`) (`choros/currency`)
- **ISO 639-1 / 639-2 / 639-3 & ISO 15924**: Languages (with typed `LanguageScope`/`LanguageType`), per-country speaker shares & official status (`SpokenIn`, `OfficialIn`), scripts with `LTR`/`RTL` text direction & typed constants (`locale.ScriptLatn`), BCP 47 parsing & `Tag.IsValid`, `LikelyScript`/`Tag.IsRTL`, UTS #35 `Maximize`/`Minimize` via CLDR `likelySubtags`, and HTTP `Accept-Language` negotiation (`choros/locale`)
- **UN M.49**: Regional & continental codes (`RegionCode`)
- **ITU-T E.164 & Dialing Rules**: International calling codes (`CallingCode`, `ByCallingCode`, longest-prefix `ByPhoneNumber`), flag emojis (`Alpha2.Flag`), plus lightweight E.164 parsing/validation (`ParseE164`, `ParseE164Candidates`, `ValidateE164`), number-type classification (`Classify`, `Number.Type`: `Mobile`, `FixedLine`, `TollFree`, `VoIP`, etc.), domestic/international formatting (`FormatNational`, `FormatInternational`), and dialing rules (`FormatDialing`) from Google `libphonenumber` (`choros/phone`)
- **ISO 6709 & Geographic Topology**: Country reference coordinates (a main time zone city, not always the capital) with Haversine `DistanceKm`/`DistanceMiles`/`Bearing` and `Nearest`, plus land borders (`Neighbors`, `SharesBorder`, `HasLandBorders`) and `IsLandlocked` (`choros/geo`)
- **IANA Time Zone Database**: Canonical timezones linked to countries and coordinates, case-insensitive lookup & legacy IANA `backward` alias resolution (`Canonical`, `Resolve`, `Aliases`), CLDR Windows ↔ IANA mapping (`FromWindows`, `ToWindows`), instant conversion (`Convert`, `OffsetAt`, `IsDST`), and `Nearest` lookup (`choros/timezone`)
- **Geopolitical & Economic Groupings**: `EU`, `EZ` (Eurozone), `UN` (from CLDR `territoryContainment`), plus `EEA`, `EFTA`, `SCHENGEN`, `SEPA`, `MERCOSUR`, `USMCA`, `ASEAN`, `G7`, `G20`, `OECD`, `NATO`, `BRICS`, `COMMONWEALTH`, and more with typed constants (`group.EU`, `group.SCHENGEN`) and `ByCategory` (`group.CategoryEconomic`, `group.CategoryRegional`) (`choros/group`)
- **Structured Postal Address Metadata**: Country-level address format templates (native & Latin `lfmt`), required/uppercase fields, postal code regexes/examples, subdivision postal metadata & prefix validation (`Subdivisions`, `ValidateSubdivisionPostalCode`), localized field types (`ZIP`/`CEP`/`Postcode`, `State`/`Province`/`Prefecture`), field validation (`Validate`, including `IssuePostalCodeStateMismatch`), and `Render`/`RenderLatin` from Google `libaddressinput` (`choros/address`)
- **Unicode CLDR Localized Names & Endonyms**: Per-locale country, UN M.49 region (`Region`), group names (`Group`, with English catalog names for groups CLDR omits in English locales and 399 reviewed Wikidata labels for those groups in other locales), ISO 4217 currency (`Currency`, `CurrencySymbol`), ISO 639 language (`Language`), ISO 15924 script (`Script`), IANA timezone exemplar city (`TimezoneCity`, which derives the city from the zone ID when CLDR omits it, e.g. `Europe/Vienna` → `Vienna`), and BCP 47 `Tag` display names, native endonyms (`NativeCountry`, `NativeLanguage`), plus case-/diacritic-insensitive reverse lookups across 26 CLDR locales (22 base languages + `en-GB`, `es-419`, `pt-PT`, `zh-Hant`) with BCP 47 fallback (`choros/names`)
- **Unicode CLDR Regional Preferences**: Default preferred language, measurement system, temperature unit, paper size, number separators, typed default calendar (`CalendarGregorian`, `CalendarBuddhist`, `CalendarPersian`), typed default numbering system (`NumberingLatin`, `NumberingArabic`, `NumberingArabicExt`, etc.), date order/format (`DMY`/`MDY`/`YMD`), clock hour cycle (12h/24h), first day of week, weekend days, and business-day helpers (`IsWeekend`, `IsBusinessDay`, `NextBusinessDay`, `AddBusinessDays`, `BusinessDaysBetween`) (`choros/preferences`)
- **Public holidays**: Published and calculated calendars for 63 countries (`AR`, `AT`, `AU`, `BE`, `BG`, `BO`, `BR`, `CA`, `CH`, `CL`, `CN`, `CO`, `CR`, `CY`, `CZ`, `DE`, `DK`, `EC`, `EE`, `ES`, `FI`, `FR`, `GB`, `GR`, `HK`, `HR`, `HU`, `ID`, `IE`, `IN`, `IR`, `IT`, `JP`, `KR`, `LI`, `LT`, `LU`, `LV`, `MC`, `MT`, `MX`, `NL`, `NO`, `NZ`, `PA`, `PH`, `PL`, `PT`, `PY`, `RO`, `RS`, `RU`, `SA`, `SE`, `SG`, `SI`, `SK`, `TH`, `TR`, `TW`, `US`, `UY`, `ZA`) and 141 subdivisions (all 8 `AU-*` states/territories, all 27 `BR-*` UFs, all 13 `CA-*` provinces/territories, all 26 `CH-*` cantons, all 16 `DE-*` *Länder*, all 19 `ES-*` autonomous communities/cities, 11 `FR-*` departments and overseas territories, all 4 `GB-*` divisions, and all 17 `NZ-*` regions), with national and regional `Calendar` business-day arithmetic and source URLs (`choros/holidays`).
- **Ranked search**: Multilingual, typo-tolerant lookup across countries (`Countries`), ISO 3166-2 subdivisions (`Subdivisions`), ISO 4217 currencies (`Currencies`), IANA timezones (`Timezones`), ISO 639 languages (`Languages`), ISO 15924 scripts (`Scripts`), and geopolitical groups (`Groups`) (`choros/search`).
- **Travel, Safety & Infrastructure**: Emergency telephone numbers (from Google `libphonenumber`), road driving side (`left`/`right`), mains voltage/frequency, [household supplies, localized plug descriptions and physical socket fit](docs/travel-plugs.md) (`travel`) and [country-specific plug standards and requirements](docs/travel-plugs.md#country-standards-and-requirements) (`travel.PlugUsages`)

</details>

## Lookup conventions

- `choros.ByRegion` includes all descendant regions in alpha-2 order. For example, `419` includes Brazil through South America, and `001` includes the entire country catalog.
- Country lookups and code decoders accept mixed ASCII case and surrounding whitespace. Non-ASCII letters inside codes such as `uſ` or `Ko` cannot stand in for ASCII letters. Free-text search and localized names retain Unicode matching.
- `choros.ByLanguage` and `locale.MatchAcceptLanguage` recognize three-letter language aliases such as `por` for `pt`. Negotiation returns the original supported tag. The `names` package resolves three-letter aliases in locale tags and ignores extension and private-use sequences during fallback. Exclusions apply across aliases.
- `locale.ParseBCP47` supports language, script, region and unique variants. Extensions and private-use subtags are unsupported. `ParseAcceptLanguage` skips malformed entries, including weights with more than three decimal places.
- Code lookups generally normalize input. Use canonical values for `IsValid`. For example, `ByAlpha2("br")` succeeds while `Alpha2("br").IsValid()` is false. Omit absent codes when serializing or use nullable SQL fields.
- `geo.Nearest` and `timezone.Nearest` return a zero result and zero distance for invalid coordinates. Check the returned ID because a valid location can also be zero kilometers away.

## Ranked search

`choros/search` provides ranked, diacritic-insensitive, typo-tolerant lookup across seven catalogs:

- `search.Countries(query)` — Exact ISO alpha/numeric codes, IOC/FIFA codes, `.ccTLD`s, flags (`🇯🇵`) and `+calling` codes take precedence over multilingual CLDR names, native endonyms (`Ελλάδα`, `Magyarország`), aliases and demonyms.
- `search.Subdivisions(query, countries...)` — Matches ISO 3166-2 codes, optional country-scoped local suffixes (`search.Subdivisions("CA", choros.US)`), and subdivision names (including bracketed alternates such as `Cataluña` and `libaddressinput` Latin/local names such as `Tokyo` → `JP-13`).
- `search.Currencies(query)` — Matches ISO 4217 alpha/numeric codes, base & localized CLDR currency symbols (`R$`, `r$`, `€`, `US$`, `JP¥`, `$` → `USD` first by country adoption count), and English/localized CLDR currency names across all 26 locales, preferring active currencies on ties.
- `search.Timezones(query)` — Matches canonical IANA IDs, legacy IANA aliases (`Asia/Calcutta`, `US/Eastern`), city names & localized CLDR exemplar cities (`São Paulo`, `サンパウロ`, `kiev`), zone comments, and (at secondary priority) localized country names.
- `search.Languages(query)` — Matches ISO 639-1/2/3 codes, English names, native endonyms (`Deutsch`, `日本語`), and CLDR localized names across all 26 locales, preferring shorter canonical codes on ties.
- `search.Scripts(query)` — Matches ISO 15924 4-letter codes, English names, and CLDR localized names across all 26 locales.
- `search.Groups(query)` — Matches group codes (`EU`, `MERCOSUR`), English names, categories (`economic`, `regional`), CLDR localized names, English catalog names for other groups in English locales (`Group of Seven` for `G7`), and the reviewed Wikidata labels in other locales (`União Africana` for `AU`).

Text matches rank exact labels first, followed by prefixes, word prefixes, substrings, and one-edit typos (insertion, deletion, substitution, or adjacent transposition) for queries of four or more characters. Indexes build lazily on first use. See the [performance report](docs/performance.md) for binary sizes, startup costs, and first versus repeated query timings.

## Holiday coverage

| Calendar | Initial years | Publisher and scope |
|---|---|---|
| AR | 2026–2030 | 2026 dates from the [official calendar](https://www.argentina.gob.ar/feriados), with tourism days set by [Resolución 164/2025](https://www.boletinoficial.gob.ar/detalleAviso/primera/336753/20251226); later years calculated under [Ley 27.399](https://www.argentina.gob.ar/normativa/nacional/ley-27399-281835) and [Decreto 614/2025](https://www.argentina.gob.ar/normativa/nacional/416911/texto). Includes optional Jueves Santo and tourism days; 2027–2030 weekend transfers and tourism days are not designated. |
| AT | 2026–2030 | Calculated nationwide statutory holidays under [Arbeitsruhegesetz § 7](https://www.ris.bka.gv.at/GeltendeFassung.wxe?Abfrage=Bundesnormen&Gesetzesnummer=10008541) (13 days). |
| AU | 2026–2030 | National Fair Work Act holidays and standard weekend substitutes (`Calculated`). State and territory additions are in `AU-*`. |
| AU-* (all 8 states/territories) | 2026–2030 | Statewide holidays under each official government schedule and statute (`Calculated`), including NSW/ACT/WA additional Anzac days in 2026 and the applicable state/territory Anzac rules in 2027, plus WA's changed schedule from 2028. Excludes Brisbane Ekka, regional show/cup/regatta holidays, and Christmas/New Year's Eve part-day holidays. Victoria's AFL Grand Final Friday is included only for 2026, the published date. |
| BE | 2026–2030 | Calculated nationwide statutory holidays ([10 wettelijke feestdagen](https://www.belgium.be/nl/over_belgie/land/belgie_in_een_notendop/feestdagen)). |
| BG | 2026–2030 | Calculated statutory public holidays under [Labour Code Art. 154](https://www.government.bg/) using Orthodox Easter (14 days plus Art. 154(2) next-working-day substitute rule for non-Easter weekend holidays, marked `Observed: true`; excludes schools-only Nov 1). |
| BO | 2026–2030 | Calculated national holidays under [Decreto Supremo 2750](https://www.lexivox.org/norms/BO-DS-N2750.html). When one falls on Sunday, the following Monday is also a holiday, except for Carnival, Good Friday and Corpus Christi ([DS 5483](https://www.lexivox.org/norms/BO-DS-N5483.xhtml)). 2026 includes the transfers and extra days of [DS 5510](https://www.pixilegal.com/normativa/decreto-5510-2025-12-29) and [DS 5521](https://intranet.mineria.gob.bo/wp-content/uploads/2026/01/DS-5521.pdf) (`Confirmed`). Later decrees may add or move days. Departmental anniversaries are excluded. |
| BR | 2026–2027 | 2026 is the [MGI federal calendar](https://www.gov.br/gestao/pt-br/assuntos/noticias/2025/dezembro/confira-o-calendario-oficial-de-feriados-nacionais-e-pontos-facultativos-em-2026/) with the [October amendment](https://www.gov.br/gestao/pt-br/assuntos/noticias/2026/outubro/ponto-facultativo-do-dia-do-servidor-publico-sera-transferido-para-30-de-outubro), and 2027 is [Portaria MGI nº 10.334/2026](https://www.in.gov.br/web/dou/-/portaria-mgi-n-10.334-de-28-de-dezembro-de-2026-753080987) (`Confirmed`), including optional days with partial-day and location notes. |
| BR-* (all 27 UFs) | 2026–2027 | Federal national holidays from the MGI calendars above plus statewide statutory holidays under [Law 9.093/1995](https://www.planalto.gov.br/ccivil_03/leis/l9093.htm) and state legislation (`BR-AC` through `BR-TO`, including `BR-DF`, `BR-ES` Easter+8, `BR-RJ` Carnival Tuesday, and `BR-SC` Sunday observances). Excludes municipal holidays and federal/state optional leave. |
| CA | 2026–2030 | Calculated federal general holidays under the [Canada Labour Code](https://laws-lois.justice.gc.ca/eng/acts/L-2/page-22.html) (10 statutory days, including the *Holidays Act* July 2 rule when July 1 falls on a Sunday). |
| CA-* (all 13 provinces/territories) | 2026–2030 | Calculated statutory general holidays under each province or territory's employment/labour standards legislation (`CA-AB` through `CA-YT`, including Quebec French names and employer-choice Easter Monday marked `Optional`). Excludes public-service-only and optional civic days. |
| CH | 2026–2030 | *Bundesfeiertag* (August 1), the only nationwide holiday. Use `ForSubdivision` for cantonal calendars. |
| CH-* (all 26 cantons) | 2026–2030 | August 1 plus the cantonal days treated like Sundays under labour law, from the [SECO table of 12 December 2024](https://www.seco.admin.ch/dam/de/sd-web/x5LtHPJdNis5/Anhang-Feiertage-Schweiz-Auszug-ArG-ArGV1-5-SECO-SB-2024-DE.pdf) (`Calculated`). Days limited to some districts or communes (`CH-AG`, `CH-FR`, `CH-SO`, `CH-NE`) or to an afternoon (May 1 in `CH-SO`) are `Optional` with a `Note`. Names use the canton's main language. Excludes customary days that SECO does not list, such as January 2 in `CH-ZH` and Whit Monday in `CH-GL`, and Geneva's move of August 1 to Monday when it falls on a Sunday. |
| CL | 2026–2030 | Calculated statutory holidays under [BCN / Ley 19.973](https://www.bcn.cl/leychile/navegar?idNorma=1098409) (`Ley 19.668` Monday shifts, `Ley 20.299` Oct 31 Friday shifts, `Ley 20.983` Sep 17 in 2027) and [Ley 21.357](https://www.bcn.cl/leychile/navegar?idNorma=1161547) winter solstice dates (`CL-21357`, CLT UTC-4). |
| CN | 2026–2027 | National holiday schedules from [State Council General Office](https://www.gov.cn/) notices (`国办发明电〔2025〕7号` for 2026 and `国办发明电〔2026〕10号` for 2027, `Confirmed`), including 6 make-up workdays in 2026 and 5 in 2027. |
| CO | 2026–2030 | Calculated statutory holidays under [Ley 51 de 1983](https://www.funcionpublica.gov.co/eva/gestornormativo/norma.php?i=4106) (*Ley Emiliani* Monday shifts) and Ley 2578 de 2026 Art. 6 (adding July 9 Chiquinquirá, effective June 1, 2026; 19 days, or 18 in 2030 when two shifted feasts coincide on July 1). |
| CR | 2026–2030 | Calculated statutory national holidays under [Código de Trabajo Art. 148](https://www.mtss.go.cr/) (12 days, including Aug 31 under Ley 10050 and Dec 1 under Ley 9803; non-mandatory-payment holidays carry `Note: "Pago no obligatorio"`). Ley 9875's temporary Monday transfers expired after 2024. |
| CY | 2026–2030 | Bank holidays published by the [Central Bank of Cyprus](https://www.centralbank.cy/el/the-bank/working-hours-bank-holidays) for 2026–2028 (`Confirmed`), calculated from the same dates for 2029–2030 using Orthodox Easter (15 days; no weekend substitution). Easter Tuesday is marked `Bank`. Excludes Christmas Eve, which some public bodies observe but the bank schedule omits. |
| CZ | 2026–2030 | Calculated statutory non-working days under [Act No. 245/2000 Coll.](https://www.zakonyprolidi.cz/cs/2000-245) (13 days, including Dec 24; no weekend substitution). |
| DE | 2026–2030 | Bundesbank nationwide schedules for [2026](https://www.bundesbank.de/resource/blob/764518/84d26dc9e3e0cc1e6e3042290df060ff/472B63F073F071307366337C94F8C870/feiertage-in-deutschland-1-data.pdf) and [2027](https://www.bundesbank.de/resource/blob/764518/3629a4cd43381209f860d4e5a190fede/472B63F073F071307366337C94F8C870/feiertage-in-deutschland-1-data.pdf) (`Confirmed`), plus statutory nationwide holidays through 2030 (`Calculated`). |
| DE-* (all 16 *Länder*) | 2026–2030 | Nationwide German holidays plus statewide statutory *Feiertagsgesetze* (`DE-BB` through `DE-TH`, including Saxony's *Buß- und Bettag* and Berlin's one-off `2028-06-17` holiday). Excludes municipality-only observances (such as *Mariä Himmelfahrt* in parts of Bavaria or *Fronleichnam* in parts of Saxony and Thuringia). |
| DK | 2026–2030 | Calculated statutory public holidays (10 days, reflecting abolition of *Store bededag* under [Lov nr. 214 af 6. marts 2023](https://www.retsinformation.dk/eli/lta/2023/214)), plus [Danmarks Nationalbank](https://www.nationalbanken.dk/en/what-we-do/stable-prices-monetary-policy-and-the-danish-economy/bank-holidays) bank closure days (`Bank`): Friday after Ascension Day, Constitution Day (June 5; noted on Whit Monday in 2028), Christmas Eve (December 24), and New Year's Eve (December 31). |
| EC | 2026–2030 | Calculated national holidays under the [Ley de Feriados](https://www.turismo.gob.ec/) (LOSEP Disposición General Cuarta and Código del Trabajo Art. 65; 11 days, shifting movable holidays to Monday or Friday and keeping Jan 1, Carnival, Good Friday and Dec 25 fixed). 2026 includes Thursday `2026-04-30` (`Confirmed`, [Decreto Ejecutivo 354](https://www.presidencia.gob.ec/)). Excludes cantonal and provincial holidays. |
| EE | 2026–2030 | Calculated statutory public holidays under [Pühade ja tähtpäevade seadus](https://www.riigiteataja.ee/akt/127011998005) (12 days; no weekend shift). |
| ES and ES-* (all 19 communities/cities) | 2026–2027 | Official BOE resolutions for [2026](https://www.boe.es/diario_boe/xml.php?id=BOE-A-2025-21667) and [2027](https://www.boe.es/diario_boe/xml.php?id=BOE-A-2026-21254) (`Confirmed`). Country lookups return national holidays common to all 19 autonomous communities and cities; use `ForSubdivision` for full regional calendars (excludes municipal and Canary island-specific dates). |
| FI | 2026–2030 | Calculated statutory public holidays per [Helsinki University Almanac Office](https://almanakka.helsinki.fi/en/flag-days-and-holidays/flag-days-in-finland/) (13 days, including Saturday *Juhannuspäivä* and *Pyhäinpäivä*). |
| FR | 2006–2031 | [DINUM](https://www.data.gouv.fr/dataservices/jours-feries) metropolitan baseline. Regional additions are in `FR-*`. A date shared by two celebrations has the feed's single label. |
| FR-* (11 departments and territories) | 2026–2031 | National holidays plus local statutory days (`Calculated`). `FR-57`, `FR-67`, `FR-68` and `FR-6AE` (Alsace-Moselle) add December 26 and [Good Friday](https://www.service-public.gouv.fr/particuliers/vosdroits/F2405), which by law applies in communes with a Protestant or mixed church, as its `Note` says. `FR-971`, `FR-972`, `FR-973`, `FR-974`, `FR-976`, `FR-BL` and `FR-MF` add the abolition of slavery day in [article L3422-2](https://www.legifrance.gouv.fr/codes/article_lc/LEGIARTI000035902463) of the Labour Code. `FR-MF` uses the statutory May 27, although the Collectivity commemorates it on May 28. Local holidays in `FR-NC`, `FR-PF`, `FR-PM` and `FR-WF` are not covered. |
| GB and GB-* | 2021–2029 | [GOV.UK bank holidays](https://www.gov.uk/bank-holidays.json). Country lookups return dates common to all divisions. Use `ForSubdivision` for full `GB-ENG`, `GB-WLS`, `GB-SCT` or `GB-NIR` calendars. GOV.UK lists only the substitute day when a holiday falls on a weekend; the weekend date is added as `Calculated`. |
| GR | 2026–2030 | Calculated mandatory statutory public holidays under [Law 4808/2021 Art. 60](https://www.hli.gov.gr/) using Orthodox Easter Monday (9 days). Clean Monday, Good Friday, Holy Saturday and Whit Monday are marked `Government`: [Law 1157/1981](https://www.apdkritis.gov.gr/el/%CE%B1%CF%81%CE%B3%CE%AF%CE%B5%CF%82) closes public services, but private employers need not close. In 2027, Holy Saturday falls on May 1 and appears in that entry's note. Excludes half days, local holidays and education-only days. |
| HK | 2025–2027 | General holidays gazetted by the Hong Kong SAR Government, from the [1823 calendar feed](https://www.1823.gov.hk/common/ical/en.json) (`Confirmed`, 17 dates each year). Days that replace a holiday falling on a Sunday or on another holiday are marked `Observed: true`. Every Sunday is also a general holiday but is not listed. |
| HR | 2026–2030 | Calculated statutory non-working days under [NN 110/2019](https://narodne-novine.nn.hr/clanci/sluzbeni/2019_11_110_2212.html) (14 days; no weekend shift). |
| HU | 2026–2030 | Calculated statutory public holidays under [Act I of 2012 § 102(1)](https://net.jogtar.hu/jogszabaly?docid=a1200001.tv) (12 days, including Dec 24 *Szenteste* added permanently by Act LXXII of 2026, effective Nov 14, 2026; no automatic weekend shift). For 2026, [10/2025. (IV. 30.) NGM rendelet](https://njt.jog.gov.hu/jogszabaly/2025-10-20-2X) makes Jan 2 and Aug 21 rest days (`Government`, `Confirmed`) in exchange for the make-up workdays Jan 10 and Aug 8. Later years have no swaps until a decree is published. |
| ID | 2026–2027 | National holidays and collective leave under the three-minister decrees for [2026](https://kemenkopmk.go.id/sites/default/files/pengumuman/2025-09/SKB%20Libur%20Nasional%20dan%20Cuti%20Bersama%20Tahun%202026.pdf) and [2027](https://www2.kemenkopmk.go.id/sites/default/files/pengumuman/2026-09/SKB%20Libur%20Nasional%20dan%20Cuti%20Bersama%20Tahun%202027.pdf) (`Confirmed`). Collective leave (*cuti bersama*) is `Optional`: it is mandatory for civil servants, optional for private-sector employees, and deducted from annual leave. |
| IE | 2026–2030 | Calculated statutory public holidays under [Organisation of Working Time Act 1997](https://www.irishstatutebook.ie/eli/1997/act/20/enacted/en/html) and [S.I. No. 50/2022](https://www.irishstatutebook.ie/eli/2022/si/50/made/en/html) (10 days, including Feb 1 Friday rule for St. Brigid's Day in 2030). |
| IN | 2026–2027 | [DoPT](https://dopt.gov.in/static/uploads/2026/08/2ffd159748162a48c025f7e6ca5807d5.pdf) Annexure-I gazetted holidays for central offices, using Delhi/New Delhi selections as a travel baseline (`Confirmed`). Includes three national holidays plus 14 government holidays in 2026; 2027 has 13 distinct government entries because Independence Day and Milad-un-Nabi coincide. Excludes Annexure-II restricted holidays. Islamic dates remain subject to moon-sighting revisions; DoPT [moved 2026 Id-ul-Zuha](https://www.icmr.gov.in/icmrobject/uploads/Circular/1779704410_changeofdateofholidayonaccountofid-u-zuha.pdf) to May 28. State selections can vary outside Delhi. |
| IR | 2026–2027 | Public holidays from the [University of Tehran Institute of Geophysics](https://calendar.ut.ac.ir/) official calendar (1405 and 1406 SH). Fixed Solar Hijri dates and 2026 lunar dates are `Confirmed`; 2027 lunar Islamic dates are `Calculated` pending official moon sighting. |
| IT | 2026–2030 | Calculated nationwide statutory holidays under [Law 260/1949](https://www.normattiva.it/uri-res/N2Ls?urn:nir:stato:legge:1949-05-27;260) and [Law 151/2025](https://www.normattiva.it/uri-res/N2Ls?urn:nir:stato:legge:2025-10-08;151) (13 days, including reinstated October 4 *San Francesco d'Assisi*). Excludes municipal patron-saint days. |
| JP | 2021–2027 | [Cabinet Office of Japan](https://www8.cao.go.jp/chosei/shukujitsu/syukujitsu.csv) official national holidays (`Confirmed`), distinguishing Article 3(2) substitute holidays (`Observed: true`) from Article 3(3) Citizen's Holidays, plus [Bank of Japan](https://www.boj.or.jp/en/about/outline/holi.htm) year-end and New Year bank closures (`Bank`, `Calculated`: December 31, January 2, and January 3, unless already a national substitute holiday such as `2023-01-02`). |
| KR | 2026–2030 | Statutory public holidays under the [Public Holidays Act](https://www.law.go.kr/lsInfoP.do?lsiSeq=283311&viewCls=lsRvsDocInfoR) and the [Labor Day act](https://www.law.go.kr/LSW/lsInfoP.do?lsiSeq=285439), including Constitution Day, Labor Day, and scheduled election days. Lunar dates follow [KASI](https://astro.kasi.re.kr/life/post/calendarData): `Confirmed` for 2026–2027, `Calculated` afterward. Substitute holidays are calculated under the [Presidential Decree](https://www.law.go.kr/lsInfoP.do?lsiSeq=285779&viewCls=lsRvsDocInfoR). |
| LI | 2026–2030 | Calculated statutory public holidays (15 `National` days) plus the 5 [Landesverwaltung](https://www.llv.li/) and bank closure days (`Government`: Jan 2 *Berchtoldstag*, *Fasnachtsdienstag*, *Karfreitag*, Dec 24 *Heiligabend*, and Dec 31 *Silvester*). |
| LT | 2026–2030 | Calculated statutory public holidays under [Labour Code Art. 123](https://www.e-tar.lt/portal/lt/legalAct/TAR.52EE1A9C8D46) (16 days, including Mother's Day, Father's Day, and Nov 2 All Souls' Day). |
| LU | 2026–2030 | Calculated statutory public holidays under [Labour Code Art. L.232-2](https://legilux.public.lu/) (11 days, including May 9 Europe Day). |
| LV | 2026–2030 | Calculated statutory public holidays under [Par svētku, atceres un atzīmējamām dienām](https://likumi.lv/ta/id/72654-par-svetku-atceres-un-atzimejamam-dienam) (15 days plus Monday shift when May 4 or Nov 18 falls on a weekend, marked `Observed: true`). |
| MC | 2026–2030 | Calculated legal public holidays under [Loi n° 798 du 18 février 1966](https://monservicepublic.gouv.mc/) (12 days, with Monday observed days `Observed: true` when Jan 1, May 1, Aug 15, Nov 1, Nov 19, or Dec 25 falls on a Sunday). |
| MT | 2026–2030 | Calculated national and public holidays under the [National Holidays and Other Public Holidays Act (Cap. 252)](https://legislation.mt/eli/cap/252/eng/pdf) (14 days; weekend holidays add leave instead of a substitute date). |
| MX | 2026–2030 | Calculated statutory holidays under [Ley Federal del Trabajo Art. 74](https://www.diputados.gob.mx/LeyesBiblio/ref/lft.htm), including sexennial October 1 presidential inauguration years (2030). Maundy Thursday, Good Friday, November 2 and December 12 are marked `Bank`: financial institutions must close under the CNBV orders for [2026](https://www.abm.org.mx/dias-feriados/DOF20251212.pdf) and [2027](https://sidof.segob.gob.mx/notas/5805364) (`Confirmed`). Later years assume the same days until each yearly order is published (`Calculated`). |
| NL | 2026–2030 | Calculated under [Algemene termijnenwet Art. 3](https://wetten.overheid.nl/BWBR0002448/), including Sunday-to-Saturday *Koningsdag* rule, *Goede Vrijdag* (`Optional`), and 5-year lustrum *Bevrijdingsdag* (`National` in 2030, `Optional` in 2026–2029). |
| NO | 2026–2030 | Calculated statutory holidays under [Lov om helligdager og helligdagsfred](https://lovdata.no/dokument/NL/lov/1995-02-24-12) and [Lov om 1 og 17 mai](https://lovdata.no/dokument/NL/lov/1947-04-26-1) (in 2027, *Grunnlovsdagen* coincides with *Andre pinsedag*). |
| NZ | 2026–2030 | Statutory public holidays under [Holidays Act 2003](https://www.legislation.govt.nz/act/public/2003/0129/latest/whole.html) (weekend dates plus their Mondayised/Tuesdayised dates) and [Matariki Act 2022](https://www.legislation.govt.nz/act/public/2022/0014/latest/whole.html) (`Confirmed` Matariki dates). Regional anniversary days are in `NZ-*`. |
| NZ-* (all 17 regions) | 2026–2030 | National holidays plus the [provincial anniversary day](https://www.employment.govt.nz/leave-and-holidays/public-holidays/public-holidays-and-anniversary-dates) most of the region observes (`Calculated`). Provincial boundaries predate the regions and local custom can move the day, so check locally in `NZ-MWT`, `NZ-OTA` and `NZ-WTC`. Days kept in only part of a region are `Optional` with a `Note`: South Canterbury's in `NZ-CAN` and Buller's in `NZ-WTC`. |
| PA | 2026–2030 | Calculated national holidays and days of national mourning under [Código de Trabajo Art. 46 and Art. 47](https://www.mitradel.gob.pa/) (12 annual days, including Dec 20 under Ley 291 de 2022, plus July 1 in 2029 for presidential inauguration). When a holiday falls on Sunday, the following Monday is also listed (`Observed: true`). |
| PH | 2026–2027 | Nationwide regular and special non-working holidays under [Proclamation 1006](https://pco.gov.ph/wp-content/uploads/2025/09/20250903-PROC-1006-FRM.pdf.pdf), [Proclamation 1189](https://pco.gov.ph/wp-content/uploads/2026/03/20260312-PROC-1189-FRM_.pdf) and [Proclamation 1264](https://pco.gov.ph/wp-content/uploads/2026/05/20260521-PROC-1264-FRM.pdf) for 2026, and [Proclamation 1427](https://omcrs.nia.gov.ph/?q=system%2Ffiles%2Fmc%2F2026_110.pdf) for 2027. The 2027 Eid dates are `Provisional` estimates matching Singapore and Indonesia, and will be replaced once proclaimed. The EDSA anniversary is a working day and is not listed. Local holidays are excluded. |
| PL | 2026–2030 | Calculated statutory holidays under [Act of 18 January 1951](https://isap.sejm.gov.pl/isap.nsf/DocDetails.xsp?id=WDU19510040028) and [Dz.U. 2024 poz. 1965](https://isap.sejm.gov.pl/isap.nsf/DocDetails.xsp?id=WDU20240001965) (14 days, including Dec 24 *Wigilia* from 2025). |
| PT | 2026–2030 | Calculated from [Labour Code article 234](https://diariodarepublica.pt/dr/detalhe/lei/8-2016-74007209) using Gregorian Easter. |
| PY | 2026–2030 | Calculated national holidays under [Ley 7544/2025](https://www.bacn.gov.py/leyes-paraguayas/12908/). 2026 includes the transfers and extra holidays set by decree (`Confirmed`). From 2027, March 1, June 12, June 20 and September 29 stay on their statutory dates; a yearly decree may move them to a Monday, and up to three extra holidays may be added. |
| RO | 2026–2030 | Calculated statutory public holidays under [Labour Code (Law 53/2003) Art. 139](https://legislatie.just.ro/) using Orthodox Easter (17 days, including Jan 6–7; coinciding dates merge into `Note`, e.g. June 1 in 2026). |
| RS | 2026–2030 | Calculated state and Orthodox religious non-working holidays under the [Law on State and Other Holidays](https://www.paragraf.rs/propisi/zakon_o_drzavnim_i_drugim_praznicima_u_republici_srbiji.html) (Art. 3a shifts Sunday state holidays to the next working day, marked `Observed: true`; excludes denomination-specific leave such as *krsna slava*). |
| RU | 2026–2027 | Statutory non-working holidays under [Labor Code Art. 112](https://www.consultant.ru/document/cons_doc_LAW_34683/) with transferred rest days from [Russian Government](http://government.ru/) Decree No. 1466 (2026) and Decree No. 1187 (2027, including the Saturday `2027-02-20` make-up workday) (`Confirmed`). |
| SA | 2026–2027 | Private and non-profit sector holidays under [Article 24 of the Labor Law implementing regulations](https://www.hrsd.gov.sa/knowledge-centre/decisions-and-regulations/regulation-and-procedures/%D8%A7%D9%84%D9%84%D8%A7%D8%A6%D8%AD%D8%A9-%D8%A7%D9%84%D8%AA%D9%86%D9%81%D9%8A%D8%B0%D9%8A%D8%A9-%D9%84%D9%86%D8%B8%D8%A7%D9%85-%D8%A7%D9%84%D8%B9%D9%85%D9%84-%D9%88%D9%85%D9%84%D8%AD%D9%82%D8%A7%D8%AA%D9%87%D8%A7); government offices and banks follow separate schedules. Eid al-Fitr is four days from the day after Ramadan 29 in the Umm al-Qura calendar. Eid al-Adha is four days from Arafat Day; its 2027 dates are `Calculated` until the moon-sighting announcement. Time off in lieu for weekly rest days has no fixed date and is not listed. |
| SE | 2026–2030 | Calculated statutory holidays under [Lag (1989:253) om allmänna helgdagar](https://www.riksdagen.se/sv/dokument-och-lagar/dokument/svensk-forfattningssamling/lag-1989253-om-allmanna-helgdagar_sfs-1989-253/) (13 days, including June 6 and Saturday *Midsommardagen* / *Alla helgons dag*), plus the bank and statutory-deadline closure eves under [Lag (1930:173) § 2](https://www.riksdagen.se/sv/dokument-och-lagar/dokument/svensk-forfattningssamling/lag-1930173-om-berakning-av-lagstadgad-tid_sfs-1930-173/) (`Bank`: *Midsommarafton*, *Julafton*, and *Nyårsafton*). |
| SG | 2026–2027 | Singapore Ministry of Manpower datasets for [2026](https://data.gov.sg/datasets/d_149b61ad0a22f61c09dc80f2df5bbec8/view) and [2027](https://data.gov.sg/datasets/d_0ba69fc6d56717ff0bf8083c6af3bb84/view) (`Confirmed`). Includes the 11 gazetted dates each year and separately listed Mondays (`Observed: true`) for a [Sunday rest day](https://www.mom.gov.sg/employment-practices/public-holidays). |
| SI | 2026–2030 | Calculated statutory work-free holidays under [ZPDPD](https://www.pisrs.si/Pis.web/pregledPredpisa?id=ZAKO572) (15 days, including Jan 2 and May 2; excludes working state holidays). |
| SK | 2026–2030 | Calculated statutory non-working holidays under [Act No. 241/1993 Coll.](https://www.slov-lex.sk/) (11 days in 2026 with May 8 & Sep 15 temporary working days, 13 in 2027–2030; excludes working state holidays Sep 1 and Nov 17). |
| TH | 2026–2027 | Bank holidays from Bank of Thailand notices for [2026](https://www.bot.or.th/content/dam/bot/fipcs/documents/FPG/2568/ThaiPDF/25680162.pdf), [2027](https://www.bot.or.th/content/dam/bot/fipcs/documents/FPG/2569/ThaiPDF/25690175.pdf), and the [special 2026 notice](https://www.bot.or.th/content/dam/bot/fipcs/documents/FPG/2569/ThaiPDF/25690238.pdf), listing both the actual date and its substitute day (`Observed: true`). Government-only days (`Government`) include the [2026 Royal Ploughing Day](https://www.thaigov.go.th/th/news/163361), [2026 Khao Phansa](https://image.mfa.go.th/mfa/0/mkKfL2iULZ/March_2026/March_2026.pdf), and the [Tourism Authority's 2027 schedule](https://www.thailandtravel.or.jp/common/pdf/thailand-schedule2027.pdf). Government days count as non-working in business-day functions although banks and most private businesses stay open; banks do close on 2027-07-19. The 2027 government-only dates and the July 20 substitute are `Provisional` until officially confirmed. Regional days are excluded. |
| TR | 2026–2030 | Fixed national holidays calculated under [Law 2429](https://www.mevzuat.gov.tr/mevzuatmetin/1.5.2429.htm) and [Law 6752](https://www.resmigazete.gov.tr/eskiler/2016/10/20161029-3.htm). *Ramazan Bayramı* and *Kurban Bayramı* use the official [Diyanet dates](https://vakithesaplama.diyanet.gov.tr/dinigunler.php) (`Confirmed`). Half-day eves starting at 13:00 are `Optional`, unless they fall on a national holiday. |
| TW | 2026–2027 | National holidays under the [implementing act](https://law.moj.gov.tw/LawClass/LawAll.aspx?pcode=D0020095), with compensatory days off from the DGPA calendars for [2026](https://www.dgpa.gov.tw/information?pid=12685&uid=41) and [2027](https://www.dgpa.gov.tw/information?pid=13114&uid=41) (`Confirmed`). Ethnicity-specific Indigenous ceremonial leave is excluded. |
| US | 2026–2030 | [OPM](https://www.opm.gov/policy-data-oversight/pay-leave/federal-holidays/) nationwide federal employee observances for a Monday–Friday schedule, plus the legal date under [5 U.S.C. 6103](https://www.law.cornell.edu/uscode/text/5/6103) (`Calculated`) when it falls on a weekend. Excludes local inauguration holidays. |
| UY | 2026–2030 | Calculated paid holidays under [Ley 12.590, art. 18](https://www.impo.com.uy/bases/leyes/12590-1958), plus March 1, 2030 for the presidential inauguration ([Decreto 120/985](https://www.impo.com.uy/bases/decretos/120-1985)). The other national holidays of [Decreto-Ley 14.977](https://www.impo.com.uy/bases/decretos-ley/14977-1979), including Carnival and Tourism Week, are `Optional` because they are working days by default. April 19, May 18 and October 12 move to a Monday under [Ley 16.805](https://www.impo.com.uy/bases/leyes/16805-1996). Local and sector holidays are excluded. |
| ZA | 2026–2030 | Calculated statutory public holidays under [Public Holidays Act 36 of 1994](https://www.gov.za/documents/public-holidays-act) (12 Schedule 1 days plus Sunday-to-Monday rule under s 2(1), marking Monday `Observed: true`). |

Use `holidays.ForCountry(country)` or `holidays.ForSubdivision(region)` to obtain a `holidays.Calendar` handle with `Coverage`, `HasCoverage`, `Sources`, `Holidays`, `IsHoliday`, `HolidayOn`, `NextHoliday`, `IsBusinessDay`, `NextBusinessDay`, `AddBusinessDays`, `BusinessDaysBetween`, `Between`, `MakeupWorkdays` and `IsMakeupWorkday`. Call `holidays.SupportedCountries()` and `holidays.SupportedSubdivisions()` to list covered calendars, `cal.Coverage()` for the exact years in your build, and `cal.Sources()` for provenance. Published schedules can change. `Confirmed` means the publisher listed the date; `Calculated` indicates a date derived from a statutory rule; `Provisional` means an estimated or not yet officially confirmed date that may change. These calendars do not determine whether a particular workplace closes.

`ByCountry` and `Calendar.Holidays` return nil for unsupported requests. Use `Holiday.EnglishName()` for an English label with fallback to the local name. Entries use local-language names and midnight UTC to represent civil dates. Compare date components directly. `IsHoliday` and `NextHoliday` use the input's local date, skip optional days and return false outside coverage. `NextHoliday` is strictly after the input date. `HolidayOn` (also available as `holidays.HolidayOn(country, t)`) uses the same local date but returns the entry itself, including optional days, so check `Holiday.Type` before treating it as a closure. Use `IsHoliday` when only non-optional holidays count.

To persist a calendar, store `cal.String()` and reconstruct it with `ForCountry` or `ForSubdivision`. Marshaling the handle itself produces `{}`. Equal dates in `BusinessDaysBetween` still require coverage for that year.

For working-date arithmetic, call `IsBusinessDay`, `NextBusinessDay`, `AddBusinessDays` or `BusinessDaysBetween` on a `Calendar` (for example `holidays.ForSubdivision("DE-BY")` or `holidays.ForSubdivision("BR-SP")`), or use the package-level country shortcuts `holidays.IsBusinessDay`, `holidays.NextBusinessDay`, `holidays.AddBusinessDays` and `holidays.BusinessDaysBetween`. These skip the parent country's CLDR weekends, except make-up workdays, and non-optional holidays. Check `errors.Is(err, holidays.ErrNoCoverage)` if a required year is unavailable, or preflight a year with `HasCoverage`. Addition requires the start year and all years visited. Counting uses the half-open interval from the earlier date up to the later date, with a negative result for reversed dates.

Some countries work on a weekend date to make up for a day off near a holiday. `MakeupWorkdays(year)` lists the published dates and `IsMakeupWorkday(t)` checks one; both also exist as package-level country shortcuts. The working-date functions above count these dates as working days. Holiday lists do not include them, and the `preferences` functions, which know only weekends, ignore them. Hungary is the first calendar with make-up workdays. An empty list can also mean that the year's schedule is not published yet.

`Between(start, end)` lists the entries in the same half-open range, across years and in ascending order, and returns `ErrNoCoverage` instead of partial results. It includes optional days and weekend holidays, so its length is not the number of working days lost.

### Refreshing holiday snapshots

Run `go run ./internal/gen -fetch-holidays -verify` to fetch the configured documents, validate and normalize them into CSV, update the SHA-256 manifest and regenerate the offline catalog. Requests are retried after timeouts and server errors. If a source still fails, that country keeps its previous calendar, the others are refreshed, and the command exits with an error. The holiday workflow checks daily and prepares a review PR on Mondays or manual dispatch. The workflow also runs `go run ./internal/gen -check-holiday-notices` to review Brazilian ordinances on the current and previous years’ MGI indexes, search the [official gazette](https://pesquisa.in.gov.br/imprensa/core/start.action) for the next calendar, and flag newer schedules from [Singapore MOM](https://data.gov.sg/collections/691/view), [Spain’s BOE](https://www.boe.es/buscar/boe.php), the [Bundesbank](https://www.bundesbank.de/en/tasks/payment-systems/target/common-components-of-target-services), [India’s DoPT](https://dopt.gov.in/), [Indonesia’s Kemenko PMK](https://www.kemenkopmk.go.id/pengumuman) and [Taiwan’s DGPA](https://www.dgpa.gov.tw/informationlist?uid=41). It finds lists for new years, not later changes to a reviewed list, such as an Indian holiday moved after a moon sighting. The check compares calendar years with the schedules already reviewed, even when calculated dates extend further. The workflow opens one GitHub issue per candidate, and the catalog does not change. Incorporating a new schedule requires reviewing its dates and updating the generator. Statutory calendars (`AT`, `BE`, `BG`, `BR-*` state extras, `CA` / `CA-*`, `CH` / `CH-*`, `CL`, `CO`, `CR`, `CY`, `CZ`, `DE` / `DE-*`, `DK`, `EC`, `EE`, `FI`, `GR`, `HR`, `HU`, `IE`, `IT`, `LI`, `LT`, `LU`, `LV`, `MC`, `MT`, `MX`, `NL`, `NO`, `NZ` / `NZ-*`, `PA`, `PL`, `PT`, `RO`, `RS`, `SE`, `SI`, `SK`, and `ZA`) and curated national schedules (`BO`, `CN`, `ID`, `IN`, `IR`, `KR`, `PH`, `PY`, `RU`, `SA`, `TH`, `TR`, `TW`, `UY`, plus `AU` / `AU-*` and `FR-*`) are maintained in `internal/gen/holiday_*.go`. Brazil's 2026 and 2027 federal calendars come from `holidays_br.csv`; later Brazilian years are not calculated. Run `go run ./internal/export -report` to list calendars expiring soon and `Provisional` entries, or `go run ./internal/export -diff <baseline.tar.gz|holidays.json>` to review holiday and business-day changes against an earlier export.

## Business days and timezones

Use `preferences.AddBusinessDays` and `preferences.BusinessDaysBetween` for weekend rules alone. Addition skips dates removed by a time zone change, as does counting when both endpoints share a location. Unknown countries default to a Saturday–Sunday weekend. Use [`holidays.Calendar`](#holiday-coverage) to also skip public holidays. For example, one working day after December 24, 2026 in Brazil is December 25 under weekend rules and December 28 under the federal calendar.

Both packages count from the earlier date inclusive to the later date exclusive. Reversing the dates negates the count. Each date uses its own location. Convert both instants to the same zone first when counting days for one office.

`preferences.AddBusinessDaysFunc` checks a caller-supplied holiday function on working days only. It returns the zero time after 3,660 consecutive rejected working days. Check `IsZero()` when using a custom holiday calendar.

`timezone.Convert` preserves the instant. `OffsetAt` returns a signed `time.Duration` east of UTC, and `IsDST` reports daylight saving status at that instant. All three accept canonical IDs, catalog aliases, `UTC` and `Etc/UTC` case-insensitively. Both UTC identifiers round-trip through JSON and SQL. For geographic aliases use `Resolve` or `Canonical`. For `ID.LoadLocation` use a canonical ID or UTC identifier. Neither UTC identifier has a geographic record in `ByID`. Unrecognized zones (including from `ID.LoadLocation`) return errors wrapping `timezone.ErrUnknownZone`. Rules come from Go's `time.LoadLocation`. Applications without system zone data can import `time/tzdata`.

## Validation and formatting

- `phone.ParseE164` returns the first result from `ParseE164Candidates` (invalid inputs wrap `phone.ErrInvalidNumber`). `phone.Parse(raw, defaultCountry)` also accepts domestic national numbers (with or without a trunk prefix) and `defaultCountry`'s international dialing prefix, while `phone.FormatE164` converts valid national input to canonical E.164. When both interpretations are valid, `Parse` prefers the international prefix. Use `FormatE164` for explicitly domestic input. The 15-digit limit includes the country calling code and also applies to international display formatting. When the origin pattern fails, shared-code dialing requires a known number type in another territory. Domestic input uses bundled national-prefix parsing rules, including Argentina's mobile `0…15…` form and Belarus's `0`, `8` and `80` prefixes. Use canonical E.164 for storage. Leading digits and number-type patterns help distinguish territories sharing a calling code. Some mobile ranges overlap. `FormatDialing` rejects numbers that fail the destination's general pattern or length checks.
- `phone.ParseWithExtension` also accepts written extensions, such as `ext. 123` or `x123`, and RFC 3966 `tel:` URIs with a global number. It returns the extension separately, and `Number.RFC3966(extension)` writes the URI. `Parse` still rejects extensions.
- `currency.RoundCash` rounds an amount to the smallest cash step in CLDR, such as 0.05 for CHF, with ties away from zero. `CashIncrement` returns the step. CLDR lists steps per currency, so practices that vary by country, such as cash rounding in some euro countries, are not covered. Amounts use `Currency.MinorUnits`, which follows CLDR and can differ from ISO 4217 (HUF has 0).
- `currency.FormatMinor` uses the destination country's CLDR standard pattern for grouping, symbol placement and negative amounts. It keeps the catalog symbol, Latin digits and ordinary spaces between the amount and symbol. Use `currency.FormatMinorWithSymbol` or `names.FormatMinor(amountMinor, code, country, locale)` to apply a CLDR localized currency symbol. Output can change across locales, including right-to-left marks and a trailing symbol in Bahrain.
- `address.Validate` returns all missing required fields and checks supplied postal codes, in upper or lower case, where a pattern exists. A nil result means these checks passed. Delivery and street existence are outside its scope.

## Design Notes

- **Immutable static catalog:** All lookup and query functions return defensive copies of slice fields (`Aliases`, `CallingCodes`, `Currencies`, `Languages`, `Countries`, `Successors`), so mutating returned values never corrupts package state.
- **English / ISO-canonical names:** `Country.Name`, `OfficialName`, and `ByName` in the root package use English/ISO-canonical names plus selected common aliases (e.g., `"Brasil"`, `"Türkiye"`, `"USA"`). For per-locale display names and localized `CountryByName` / `CountryByAnyName` (as well as currency, language, and script) lookups across 26 CLDR locales with BCP 47 + CLDR parentLocales fallback (`zh-Hant-TW` → `zh-Hant` → `zh`, `es-CO` → `es-419` → `es`, `es-ES` → `es`, `pt-PT` → `pt`), import `github.com/tabularium-orbis/choros/names`.
- **Explicit user-assigned codes:** Widely used ISO 3166-1 user-assigned entries such as `XK` (Kosovo) are included with `Country.UserAssigned == true` and `Alpha2("XK").IsUserAssigned() == true`. Call `choros.Official()` to get strictly official ISO 3166-1 entries only.
- **Standard library codecs & SQL integration:** All domain code types (`Alpha2`, `Alpha3`, `Numeric`, `RegionCode`, `CallingCode`, `subdivision.Code`, `historic.Code`, `timezone.ID`, `locale.Tag`, and `group.Code` validate catalog membership via `IsValid`; root-level `CurrencyCode`, `LanguageCode`, and `ScriptCode` validate syntax via `IsValidFormat`, with catalog membership in `choros/currency` and `choros/locale`) implement `encoding.TextMarshaler`/`TextUnmarshaler`, `encoding.TextAppender` (`AppendText`), `encoding/json` (`Marshaler`/`Unmarshaler`), Go 1.27 `encoding/json/v2` streaming (`MarshalerTo`/`UnmarshalerFrom`, build-tagged for Go 1.27+ while keeping Go 1.24 compatibility), and `database/sql` (`Scanner` + `driver.Valuer`, compatible with `sql.Null[T]`). Iterators such as `choros.AllSeq` and `choros.OfficialSeq` avoid building a full result slice. Individual records can still allocate when their slice fields are copied.

## Code Generation

Run this command from the repository root to verify snapshot sizes and SHA-256 hashes against the [manifest](internal/gen/data/MANIFEST.json) and rebuild the Go catalogs offline. The generator combines those snapshots with curated data and rules in [`internal/gen`](internal/gen), including land borders and statutory holidays.

```bash
go generate ./...
```

To reproduce the monthly refresh, fetch all four upstream branches and record their resolved commit IDs. This command writes snapshots and regenerates the catalogs. See [Updating standards data](CONTRIBUTING.md#updating-standards-data) for partial refreshes.

```bash
go run ./internal/gen -fetch -iso-codes-ref=main -cldr-ref=main -libphonenumber-ref=master -tz-ref=main
```
