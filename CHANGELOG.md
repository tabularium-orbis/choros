# Changelog

All notable changes to `choros` are documented in this file.
This project uses CalVer tags (`v1.YYYYMMDD.N`).

## [Unreleased]

## [v1.20270102.2] - 2027-01-02

### Added
- Serbia (`RS`): state and Orthodox religious non-working holidays for 2026–2030 under the Law on State and Other Holidays, with Art. 3a Sunday-to-next-working-day transfers for state holidays.
- Monaco (`MC`): 12 legal public holidays for 2026–2030 under Loi n° 798 du 18 février 1966, with Monday observed days for the 6 transferable dates when they fall on a Sunday.
- Liechtenstein (`LI`): 15 statutory public holidays (`National`) plus 5 LLV government/bank closure days (`Government`: Jan 2 *Berchtoldstag*, *Fasnachtsdienstag*, *Karfreitag*, Dec 24 *Heiligabend*, and Dec 31 *Silvester*) for 2026–2030.
- The holiday catalog now covers 63 countries (and 141 subdivisions).

### Fixed
- `internal/export` `-diff` now compares `Weekend` and `Sources`, counts weekday non-optional business-day impacts, rejects `-after` without `-diff`, and reports on `-after` when combined with `-report`.

## [v1.20270102.1] - 2027-01-02

### Added
- Denmark (`DK`): Friday after Ascension Day (`Banklukkedag`), Constitution Day (`Grundlovsdag`, June 5 — noted on Whit Monday in 2028), Christmas Eve (`Juleaftensdag`), and New Year's Eve (`Nytårsaftensdag`) for 2026–2030 as `Bank` closures from Danmarks Nationalbank.
- Sweden (`SE`): Midsummer Eve (`Midsommarafton`), Christmas Eve (`Julafton`), and New Year's Eve (`Nyårsafton`) for 2026–2030 as `Bank` closures under Lag (1930:173) § 2.
- Japan (`JP`): December 31, January 2, and January 3 (`銀行休業日`) for 2021–2027 as `Bank` closures from the Bank of Japan schedule, preserving existing national substitute holidays (such as `2023-01-02`).
- Costa Rica (`CR`), Ecuador (`EC`), and Panama (`PA`) national holiday calendars for 2026–2030, bringing the holiday catalog to 60 countries (and 141 subdivisions).
- `internal/export` `-report` and `-diff` flags for coverage-expiry reporting, provisional-date listing, and schema-v2 holiday export diffs.

### Changed
- `IsHoliday` now returns true on the added `DK`, `SE`, and `JP` `Bank` closure dates, and business-day functions skip them. Filter by `Type` to keep only `National` holidays.

## [v1.20270102.0] - 2027-01-02

### Added
- Greece (`GR`): Clean Monday, Good Friday, Holy Saturday and Whit Monday for 2026–2030, marked `Government` because only public services must close.
- Mexico (`MX`): Maundy Thursday, Good Friday, November 2 and December 12 for 2026–2030, marked `Bank` because only financial institutions must close. Dates for 2026–2027 are `Confirmed` by the yearly CNBV orders and later years are `Calculated`.

### Changed
- `IsHoliday` now returns true on the added `GR` and `MX` dates, and business-day functions skip them. Filter by `Type` to keep only `National` holidays.

## [v1.20270101.1] - 2027-01-01

### Added
- France: 11 regional calendars (`FR-*`) for 2026–2031. Alsace-Moselle adds Good Friday and December 26, and Guadeloupe, Martinique, French Guiana, Réunion, Mayotte, Saint-Barthélemy and Saint-Martin add their abolition of slavery day.
- New Zealand: calendars for all 17 regions (`NZ-*`) for 2026–2030 with provincial anniversary days. Days observed in only part of a region are `Optional`.
- The holiday catalog now covers 141 subdivisions.

### Fixed
- `US`, `GB`, `GB-*` and `NZ` calendars now list a holiday's own date when it falls on a weekend, as well as its substitute day. `IsHoliday` returned false for Christmas Day 2027 and New Year's Day 2028 in these calendars. The added dates are `Calculated` and not `Observed`. Business-day results do not change, but `Holidays`, `Between` and `NextHoliday` now include these dates.

## [v1.20270101.0] - 2027-01-01

### Added
- Saudi Arabia (`SA`) private and non-profit sector holidays for 2026–2027 under Article 24 of the Labor Law implementing regulations. Eid al-Adha 2027 is marked `Calculated` pending official moon sighting.
- Philippines (`PH`) nationwide regular and special non-working holidays for 2026–2027 under Proclamations 1006, 1189, 1264, and 1427. The 2027 Eid dates are `Provisional` estimates. Local holidays are excluded.
- Thailand (`TH`) national and government holidays for 2026–2027, including Bank of Thailand substitute dates and provisional 2027 government-only dates.
- The holiday catalog now covers 57 countries.

## [v1.20261231.4] - 2026-12-31

### Added
- China (`CN`) national holidays for 2026–2027 from State Council General Office notices (`国办发明电〔2025〕7号` and `国办发明电〔2026〕10号`), including 6 make-up workdays in 2026 and 5 in 2027.
- Russia (`RU`) statutory non-working holidays under Labor Code Art. 112 with transferred rest days for 2026 (Decree No. 1466) and 2027 (Decree No. 1187), including the Saturday `2027-02-20` make-up workday.
- Iran (`IR`) public holidays for 2026–2027 from the University of Tehran Institute of Geophysics official calendar (1405/1406 SH), with fixed solar dates and 2026 lunar dates marked `Confirmed` and 2027 lunar dates marked `Calculated` pending official moon sighting.
- The holiday catalog now covers 54 countries.

## [v1.20261231.3] - 2026-12-31

### Added
- Make-up workdays: weekend dates that a decree turns into working days. `Calendar.MakeupWorkdays` and `Calendar.IsMakeupWorkday`, with package-level country shortcuts, list and check them.
- Hungary (`HU`) 2026 schedule from 10/2025. (IV. 30.) NGM rendelet: January 2 and August 21 are rest days, and Saturdays January 10 and August 8 are make-up workdays.

### Changed
- `IsBusinessDay`, `NextBusinessDay`, `AddBusinessDays` and `BusinessDaysBetween` count make-up workdays as working days. Only Hungary's 2026 results change.
- The data export is now `schema_version` 2, with an optional `makeup_workdays` list per calendar year and conformance cases for `holidays.makeup_workdays` and `holidays.is_makeup_workday`. Version 1 readers must be updated.

## [v1.20261231.2] - 2026-12-31

### Added
- Paraguay (`PY`) and Bolivia (`BO`) national holidays for 2026–2030, calculated from statute, with the 2026 transfers and extra holidays set by decree. The catalog now covers 51 countries.

## [v1.20261231.1] - 2026-12-31

### Added
- Hong Kong (`HK`) general holidays for 2025–2027 from the government's 1823 calendar feed, refreshed with the other published calendars.
- Uruguay (`UY`) national holidays for 2026–2030. Paid holidays close business days; other national holidays, including Carnival and Tourism Week, are `Optional`. The catalog now covers 49 countries.

## [v1.20261231.0] - 2026-12-31

### Changed
- Confirmed Brazil's 2027 national holiday calendar from Portaria MGI nº 10.334, de 28 de dezembro de 2026 (DOU `2026-12-29`), replacing the 10-entry calculated fallback with all 20 confirmed Art. 1º entries (`10` `National` holidays + `10` `Optional` pontos facultativos, including `Dia do Servidor Público federal` observed on `2027-11-01` and the two Brasília-scoped Presidential Inauguration optional days on `2027-01-04` and `2027-01-05`).
- Added extended 15-package cross-language benchmarks (`--suite extended`, `0.9.0` full-parity snapshot in `docs/cross-language-performance.md`) and updated `README.md` and `docs/data-licenses.md` for `1.0.0` Rust and Python parity.

## [v1.20261230.1] - 2026-12-30

### Added
- `address.json` (Google Address Data Service / `libaddressinput` formats and subdivision postal/name metadata under CC BY 4.0), `LICENSES/CC-BY-4.0.txt`, and 154 conformance cases across 10 functions (`address.*` and `search.subdivisions`; 4,823 total across 112 functions) in `choros-data-<tag>.tar.gz`. The Go API is unchanged.

## [v1.20261230.0] - 2026-12-30

### Added
- `phone.json` (`libphonenumber` dialing metadata, national-prefix parsing/transform rules, number-type patterns, and formatting rules across 243 territories) and 329 conformance cases across 13 `phone.*` functions (4,669 total across 102 functions) in `choros-data-<tag>.tar.gz`. The Go API is unchanged.

## [v1.20261229.5] - 2026-12-29

### Added
- `geo.json`, `historic.json`, `preferences.json`, `travel.json`, and 603 conformance cases across 27 functions (`geo.*`, `historic.*`, `preferences.*`, and `travel.*`) in `choros-data-<tag>.tar.gz`. The Go API is unchanged.

## [v1.20261229.4] - 2026-12-29

### Added
- `groups.json`, `locales.json`, extended `names.json` (`groups`, `languages`, `scripts`, `native_languages`), and 390 conformance cases across 23 functions (`group.*`, `locale.*`, `names.{group,language,script,native_language}`, and `search.{languages,scripts,groups}`) in `choros-data-<tag>.tar.gz`. The Go API is unchanged.

## [v1.20261229.3] - 2026-12-29

### Added
- 136 conformance cases for ranked search (`search.countries`, `search.currencies`, and `search.timezones`) in `choros-data-<tag>.tar.gz`, using the existing `countries.json`, `currencies.json`, `timezones.json`, and `names.json` catalogs. The Go API is unchanged.

## [v1.20261229.2] - 2026-12-29

### Added
- `names.json` and 89 conformance cases for seven `names.*` lookups in `choros-data-<tag>.tar.gz`. The export includes localized country, region, currency and timezone city names, currency symbols, country endonyms and locale fallback tables.

## [v1.20261229.1] - 2026-12-29

### Added
- `timezones.json` and 10 `timezone.*` conformance test functions in `choros-data-<tag>.tar.gz`, exporting all 312 canonical IANA zones (`zone1970.tab`), 237 legacy aliases (`backward`), and 141 CLDR Windows timezone mappings (`windowsZones.json`). The Go API is unchanged.

## [v1.20261229.0] - 2026-12-29

### Fixed
- Eight multi-zone countries (`AU`, `BR`, `CA`, `FM`, `MH`, `MY`, `RU`, `UZ`) now use their primary time zone city for `Country.Coordinates` (such as São Paulo instead of Fernando de Noronha, Sydney instead of Lord Howe Island, Moscow instead of Kaliningrad, Toronto instead of St. John's, and Kuala Lumpur instead of Kuching), backed by CLDR `primaryZones.json` and documented multi-zone supplements.
- `countries.json` in `choros-data-<tag>.tar.gz` now omits `coordinates` for uninhabited territories with no IANA time zone (`BV`, `HM`) instead of exporting `(0, 0)`. Go's `Country` struct API is unchanged.

## [v1.20261228.3] - 2026-12-28

### Fixed
- 97 countries and territories that share a time zone now have their own `Country.Coordinates`. Before, 96 of them had those of the zone's main city in another country: Norway, Sweden and Denmark had Berlin's, Germany had Zurich's, and Iceland had Abidjan's. Ukraine's point moves from Simferopol to Kyiv, its main zone. This also corrects `geo.DistanceKm`, `geo.DistanceMiles`, `geo.Bearing` and `geo.Nearest` for them. Time zone coordinates are unchanged.

## [v1.20261228.2] - 2026-12-28

### Added
- Each release now has a `choros-data-<tag>.tar.gz` file with the country, currency, subdivision and holiday catalogs as JSON, plus test cases, license texts and a SHA-256 checksum. Libraries in other languages can use it to match this module's data and behavior. See [data export](docs/data-export.md). The Go API is unchanged.

## [v1.20261228.1] - 2026-12-28

### Fixed
- When two holidays share a date, the merged entry keeps the second holiday's note. Argentina's 2026-04-02 entry now says that Jueves Santo is a day off at the employer's discretion.
- South Korea's National Foundation Day on 2028-10-03 is `Confirmed` under the Public Holidays Act. It took the `Calculated` status and source of Chuseok, which falls on the same day.

## [v1.20261228.0] - 2026-12-28

### Added
- National holiday calendars for seven more countries. The catalog now covers 47 countries and 113 subdivisions.
  - 2026–2030: Argentina (`AR`), Australia (`AU`), South Korea (`KR`) and Turkey (`TR`).
  - 2026–2027, the years with published schedules: India (`IN`), Indonesia (`ID`) and Taiwan (`TW`).
- Holiday calendars for all 8 Australian states and territories (`AU-*`) for 2026–2030, including the 2026 and 2027 Anzac Day rules and Western Australia's changed schedule from 2028.
- India follows the central government list for Delhi/New Delhi. Dates can vary in other states, and Islamic dates can change with moon sighting.

### Changed
- The remaining generated lookup maps are static sorted tables, so importing any package no longer allocates memory at startup. Startup allocations drop to 0 bytes for `search.Subdivisions` (from 229 KB), `phone` (from 83 KB) and `timezone` (from 42 KB). Some lookups that take well under a microsecond are slower, such as `timezone` (46 to 110 ns) and `geo` (33 to 83 ns), and allocation counts are unchanged.

## [v1.20261225.0] - 2026-12-25

### Changed
- `locale`, `subdivision`, `holidays` English translations, and `names` locale alias/parent tables now use static sorted slices (`internal/table`), and `internal/textfold` uses a `switch`-based Latin folder instead of a package-level map. Startup allocations drop to 0 bytes for `locale` (from 446 KB) and `subdivision` (from 218 KB), with binaries 4–6% smaller; warm `subdivision.ByCode` lookups trade map hashing (~12 ns) for binary search (~56–61 ns, still 0 allocations).
- `search` index builders read populated CLDR tables directly via `internal/namedata` with slab-backed labels and zero-copy per-country subdivision subslices, cutting `search.Languages` cold-start latency by ~76% (41 ms to ~10 ms) and `search.Subdivisions` cold allocations by ~52%. Linker dead-code elimination for `names` consumers is preserved.
- Government website code generation (`sites_gen.go`) now runs in pure Go inside `internal/gen` via `go generate ./...` instead of a separate Python script.
- Holiday rule builders and upstream fetch sources in `internal/gen` are organized into regional files and declarative registries, and `phone` internal regex/format caches use type-safe `internal/regcache` and `internal/lazy.Map`.

### Fixed
- Guarded `parseDMS` against empty input panics and bounded `parsePossibleLengths` range expansion (including `math.MaxInt` wraparound) in `internal/gen`, backed by new generator parser fuzz targets.
- Fixed broken diff code fences, enabled `-race`, and added `check-latest: true` in the holiday refresh workflow; expanded fuzz failure log globs to include nested `internal/gen` corpora.

## [v1.20261223.2] - 2026-12-23

### Added
- `holidays.Between` and `Calendar.Between` list the holidays in a date range that can cross years. They return `ErrNoCoverage` when a required year is missing.
- `currency.CashIncrement` and `currency.RoundCash` apply CLDR cash rounding, such as 0.05 for CHF and 1 krona for SEK.
- `phone.ParseWithExtension` reads extensions and RFC 3966 `tel:` URIs, and `Number.RFC3966` writes them. `Parse` still rejects extensions.
- Holiday calendars for Cyprus (`CY`), from the Central Bank of Cyprus schedules, and Malta (`MT`), under Cap. 252, for 2026–2030.
- Holiday calendars for Switzerland (`CH`) and its 26 cantons for 2026–2030, from the SECO table of days treated like Sundays. The catalog now covers 40 countries and 105 subdivisions.

### Changed
- Holiday calendars are static sorted tables, so programs that import `holidays` no longer build them at startup. Startup allocations drop from 0.66 MB to 0.02 MB.
- Choros-authored code is now licensed under Apache-2.0 instead of MIT, with a `NOTICE` file. Releases up to `v1.20261223.1` remain available under MIT. Bundled data keeps its [upstream terms](docs/data-licenses.md).

### Fixed
- Documentation for `currency.Currency.MinorUnits` states that it follows CLDR, which can differ from ISO 4217. The values are unchanged.
- The data generator (`internal/gen`) accepts nested snapshot paths on Windows when it publishes a refresh.

## [v1.20261223.1] - 2026-12-23

### Changed
- `-fetch-holidays` retries timeouts and server errors. A failed source no longer blocks other countries: that country keeps its previous calendar and the command still exits with an error.
- `-fetch` and its partial variants retry timeouts and server errors too, so one brief failure no longer cancels the monthly data refresh. CLDR locale files download in parallel, which cuts a full refresh from about 90 to 11 seconds.
- `address.ValidatePostalCode`, `ValidateSubdivisionPostalCode` and `Validate` accept lowercase letters, such as `sw1a 1aa`.
- `-check-holiday-notices` also searches Brazil's official gazette for the next holiday ordinance.

### Fixed
- `group.OPEC` no longer includes the United Arab Emirates, which [left on 1 May 2026](https://www.eia.gov/todayinenergy/detail.php?id=67804).
- `group.SEPA` includes Serbia, [added in May 2025](https://www.europeanpaymentscouncil.eu/news-insights/news/inclusion-serbia-sepa-payment-schemes-geographical-scope).
- Name lookups and search keep vowel signs in Hindi, Tamil and other Indic and Southeast Asian scripts. `search.Countries("टोंगा")` now finds Tonga before Togo.

## [v1.20261223.0] - 2026-12-23

### Added
- `holidays.HolidayOn` and `Calendar.HolidayOn` return the calendar entry for a date's local day, including optional days. `IsHoliday` still reports only non-optional holidays.
- `names.Group`, `GroupByName` and `GroupByAnyName` cover the 21 groups that CLDR does not name. English locales use the catalog name, such as "Group of Seven" for `G7`. The 24 non-English locales use 399 reviewed Wikidata labels, and es-419 falls back to es. Gaps return false or fall back along the BCP 47 chain. CLDR names still take precedence for EU, EZ and UN. `search.Groups` also finds the localized labels.
- `timezone.ByCountry("XK")` returns Europe/Belgrade for Kosovo. zone1970.tab omits XK, so the generator adds it as a documented supplement.

### Changed
- Name catalogs are static sorted tables, so programs no longer rebuild them at startup. Startup allocations for `names.Country` drop from 1.11 MB to 0.05 MB, and for `search.Timezones` from 1.47 MB to 0.07 MB. Single name lookups take about 50 ns longer, and the first `search.Languages` query takes about 42 ms instead of 35 ms.
- `search.Groups` uses labels prepared by the generator, so its first query no longer builds an index. That query allocates 608 bytes instead of 34 KB.

### Fixed
- `names.TimezoneCity` returns a city for catalog zones whose CLDR exemplar city is omitted, such as Vienna, Sydney and Toronto, in every bundled locale. The city comes from the zone ID, and reverse lookups find it. Explicit CLDR names still take precedence.
- `timezone.ID` text, JSON and SQL decoding wrap `timezone.ErrUnknownZone` for unknown zones, without repeating the "timezone:" prefix. The receiver is left unchanged.

## [v1.20261222.0] - 2026-12-22

### Added
- `travel.PlugUsages` reports country-specific plug standards and requirements with their scope, source and review date. Unverified entries return `PlugUnknown`, while `PlugLegacy` identifies older installations covered by a transition rule.
- Added an offline Wikidata plug comparison and expanded plug usage evidence to 299 country/type pairs across 151 destinations.
- Added Peru's Type L plug family from national statistics institute guidance.
- `travel.PlugDetails` describes types A–O with pin counts, grounding and nominal current ratings for common variants.
- `travel.ElectricalSupplies` returns voltage and frequency pairs. `travel.SocketDetails` describes physical fit and `travel.PlugDescription` supports English, Portuguese and Spanish.
- `Country.GovernmentSites` returns a reviewed government website for 236 countries and territories, with its Wikidata identifier. `Website.Languages` lists recorded language variants. See [scope and exclusions](docs/government-sites.md).
- Brazil (`BR` and all 27 `BR-*` states) now covers 2027 with calculated national holidays from Leis 662/1949, 6.802/1980 and 14.759/2023, marked `Calculated` (Good Friday follows the MGI federal listing). Optional days are absent for 2027 until the MGI ordinance is published.

### Fixed
- Holiday sources for Finland and South Africa point to pages that load: the Helsinki University Almanac flag-days page and the gov.za Public Holidays Act page. The former URLs returned 404.
- Updated household plug types for Saint Kitts and Nevis, Oman, Qatar, Rwanda, Vietnam, South Africa and the Maldives (Type M added) in both country and plug lookups. See the [mapping review](docs/travel-plugs.md#country-mapping-review).

## [v1.20261221.2] - 2026-12-21

### Added
- Malay (`ms`) and Tamil (`ta`) display names, reverse lookups and ranked search bring the CLDR catalog to 26 locales.
- Singapore (`SG`) public holidays for 2026–2027, including observed Mondays for a Sunday rest day. The catalog now covers 37 countries and 79 subdivisions.
- Daily holiday checks flag new schedules from Brazil, Germany, Singapore and Spain for review.

### Fixed
- Code lookups and text, JSON and SQL decoders reject non-ASCII lookalikes that Unicode case conversion previously mapped to valid identifiers. Applications relying on inputs such as `uſ` for `US` should send the ASCII code.

### Performance
- CI checks consumer binary size and allocations against the first parent. The report includes first and repeated calls for nearest-country lookup, localized language aliases and business-day addition.

## [v1.20261221.1] - 2026-12-21

### Fixed
- `preferences.AddBusinessDays` and same-zone `BusinessDaysBetween` skip whole dates lost in time zone changes.
- Localized name lookups resolve three-letter language aliases and ignore extensions and private-use subtags when choosing a script or region.
- `locale.ParseBCP47` rejects non-ASCII primary language subtags before Unicode case mapping can turn them into valid codes.

### Performance
- `geo.Nearest` caches reference coordinates and copies only the winning country on subsequent calls.

## [v1.20261221.0] - 2026-12-21

### Changed
- The generator pins upstream Git revisions by default and preserves source provenance across partial refreshes.
- Automated refreshes sign commits and dispatch CI on update branches. The standards workflow skips changes that only update the retrieval timestamp.
- CI checks for at least 85% generator statement coverage and compares consumer performance.

### Fixed
- The generator stages snapshots, the manifest and generated code together. It rolls back failed updates and recovers interrupted updates on the next run.
- A failed CLDR refresh preserves existing endonyms.

## [v1.20261220.8] - 2026-12-20

### Fixed
- `phone.Parse`, `ValidateNational`, and `FormatE164` apply national-prefix parsing rules from the bundled phone metadata, including Argentina mobile and Belarus trunk-prefix formats.

## [v1.20261220.7] - 2026-12-20

### Fixed
- `ByRegion` includes descendants of World (001), Sub-Saharan Africa (202) and Latin America and the Caribbean (419), with each country listed once.
- `ByLanguage` and `locale.MatchAcceptLanguage` recognize ISO 639 aliases, including exclusions. Negotiation preserves the supported tag spelling.
- `phone.Parse` can resolve dial strings for another territory with the same calling code when a number type matches. `FormatInternational` checks the full E.164 digit count.
- Language tags reject repeated variants. Language negotiation skips entries with malformed weights.
- `geo.Nearest` and `timezone.Nearest` return zero values for nonfinite or out-of-range coordinates.

### Added
- Advisory public API comparisons in CI for both supported Go toolchains, plus a runnable consumer audit.

## [v1.20261220.6] - 2026-12-20

### Performance
- Search skips labels that cannot match the query, preserving ranking and typo handling. Warm language and timezone searches took 83% and 89% less time on the measured inputs. Search indexes retain additional memory for character masks.
- The names package reuses fallback chains for the 24 supported locales. Other tags are resolved on demand.
- Go can now omit unused search and reverse lookup indexes. The measured country search executable shrank from 6.11 MB to 2.73 MB.

### Added
- Reproducible consumer measurements and automatic performance comparisons in the Go 1.27 CI summary.

## [v1.20261220.5] - 2026-12-20

### Added
- Added `make coverage`, `make fuzz` and separate CI coverage checks for public packages and the generator.
- Added a shorter README quick start, a package guide and coverage notes. The full example remains available in the expandable tour.

### Fixed
- `phone.Parse` prefers a valid international dialing prefix when a domestic pattern also matches. Parsing, E.164 formatting and international dialing now check the total digit count including the calling code.
- `locale.MatchAcceptLanguage` honors more specific positive language ranges when a broader range has zero quality. Explicit requests and exclusions also work for `und`.
- `timezone.ID` accepts `UTC` and `Etc/UTC` during validation and decoding, including the result of `timezone.FromWindows("UTC")`.

## [v1.20261220.4] - 2026-12-20

### Added
- `timezone.FromWindows(name, territory...)` and `timezone.ToWindows(id)` backed by pinned CLDR `windowsZones.json`.
- Statutory holiday calendars (2026–2030) for Bulgaria (`BG`, Labour Code Art. 154 including Art. 154(2) substitute rule), Estonia (`EE`), Greece (`GR`, Law 4808/2021 Art. 60), Croatia (`HR`, NN 110/2019), Lithuania (`LT`, Labour Code Art. 123), Luxembourg (`LU`, Art. L.232-2), Latvia (`LV`, including May 4 / Nov 18 Monday shift), Slovenia (`SI`, ZPDPD), and Slovakia (`SK`, Act No. 241/1993 Coll. including 2026 consolidation adjustments), bringing coverage to 36 countries and 79 subdivisions.
- `search.Languages`, `search.Scripts`, and `search.Groups` ranked multilingual lookups.
- Runnable `Example*` tests for `phone.Parse`/`FormatE164`, `names.TimezoneCityByName`/`FormatMinor`, `currency.FormatMinorWithSymbol`, `timezone.FromWindows`, and `search.Languages`/`Scripts`/`Groups`, plus `FuzzParse`, cross-package round-trip checks in `internal/consistency`, and codec/iterator coverage tests in root, `group`, `subdivision`, and `travel`.

### Changed
- Normalized `internal/gen/data/cldr_timezone_cities.json` (and `names/data_gen.go`) deterministically via the sorted `extractExemplarCities` pass.

## [v1.20261220.3] - 2026-12-20

### Added
- `phone.Parse(raw, defaultCountry)` for parsing E.164, international-dialing-prefix (IDD), and domestic national numbers (with shared calling-code disambiguation).
- `phone.FormatE164(country, national)` for validating and formatting national numbers to canonical E.164.
- `names.TimezoneCityByName` and `names.TimezoneCityByAnyName` reverse lookups across all 24 CLDR locales.
- `currency.FormatMinorWithSymbol` and `names.FormatMinor` for formatting minor units with a custom or CLDR localized currency symbol.
- Statutory holiday calendars (2026–2030) for Colombia (`CO`, Ley 51 de 1983 and Ley 2578 de 2026), Czech Republic (`CZ`, Act No. 245/2000 Coll.), Hungary (`HU`, Act I of 2012 § 102(1) including Act LXXII of 2026 Dec 24), Romania (`RO`, Labour Code Art. 139 with Orthodox Easter), and South Africa (`ZA`, Public Holidays Act 36 of 1994 with Sunday-to-Monday rule).
- Generator end-to-end and manifest verification tests in `internal/gen`.

### Fixed
- Made `extractExemplarCities` in `internal/gen` sort map keys deterministically so repeated `-fetch` runs do not churn `cldr_timezone_cities.json`.

### Changed
- Pinned upstream commit SHAs in `internal/gen/fetch.go` and `internal/gen/data/MANIFEST.json` (adding `tz_ref` / `-tz-ref`), while keeping `.github/workflows/update-data.yml` tracking `main`/`master`.
- Updated `README.md` holiday coverage table and statutory calendar list (including `CL`, `DK`, `FI`, `IE`, `NO`, `PL`, `SE`, and the five newly added calendars).
- Updated `phone.ErrInvalidNumber` message to `"phone: invalid phone number"` since `Parse` accepts national and IDD inputs in addition to E.164.

## [v1.20261220.2] - 2026-12-20

API consistency audit, E.164 calling code unification, typed enums, case-insensitive timezones, and bug fixes.

### Breaking Changes & Migration Guide
- **`choros.Nearest` removed** — use `geo.Nearest(coords)`.
- **`geo.IsIsland` removed** — replaced with `geo.HasLandBorders(country)` (note polarity: `!geo.HasLandBorders(c)` tests borderlessness without implying island geography).
- **`holidays.BySubdivision` removed** — use `holidays.ForSubdivision(region).Holidays(year)`.
- **`preferences.Preferences.PostalCodePattern` removed** — use `address.ByCountry(country).PostalCodePattern`.
- **`choros.ByPhoneNumber`** — capped prefix matching at 3 digits (ITU-T E.164 calling codes are 1–3 digits).
- **`holidays.Calendar.BusinessDaysBetween`** — now verifies calendar coverage for `start`'s year even when `start` and `end` fall on the same civil date.

### Added
- `names.RegionByName`, `names.RegionByAnyName`, `names.GroupByName`, and `names.GroupByAnyName`.
- `geo.HasLandBorders`, `group.ByCategory`, `address.SubdivisionFormat.Country`, and typed enums across `group`, `preferences`, and `travel`.

### Fixed
- Dialing, formatting, zero-coordinate handling, overflow, and `regcache` bugs across `phone`, `geo`, `preferences`, and `internal/regcache`.
- Case-insensitive timezone lookups and search ranking alignment across `locale`, `names`, `timezone`, `subdivision`, and `search`.

## [v1.20261220.1] - 2026-12-20
- Added `phone.Type` classification and `FormatNational`/`FormatInternational`, `address.BySubdivision`, and Latin subdivision search.

## [v1.20261220.0] - 2026-12-20
- Added `libaddressinput` subdivision postal metadata and `lfmt`, 7 statutory holiday calendars (`CL`, `DK`, `FI`, `IE`, `NO`, `PL`, `SE`), and CLDR timezone exemplar cities and localized currency symbols.

## [v1.20261219.5] - 2026-12-19
- Refined API symmetry, JSON round-tripping, validation, and sentinel errors.

## [v1.20261219.4] - 2026-12-19
- Aligned `holidays.Sources`, `timezone.Convert(id, t)`, `names.CountryByName`/`CountryByAnyName`, removed `Of` aliases, and expanded cross-package consistency tests.

## [v1.20261219.3] - 2026-12-19
- Added `AT`, `BE`, `IT`, `MX`, `NL`, and `NZ` statutory holiday calendars, CLDR script names and native endonyms, `names.Tag`, `locale.Tag.IsRTL`/`LikelyScript`, and expanded benchmarks and fuzz targets.

## [v1.20261219.2] - 2026-12-19
- Added `JP`, `ES` (national + 19 regions), and `CA` (federal + 13 provinces/territories) holiday calendars, CLDR localized currency/language names, and `search.Subdivisions`/`Currencies`/`Timezones`.
- Removed `choros/finance` to keep scope focused on geographic and regional standards.

## [v1.20261219.1] - 2026-12-19
- Added `holidays.Calendar`, all 16 `DE-*` *Länder* and 27 `BR-*` state holiday calendars, address UTF-8 rendering fixes, uniform case-insensitive lookups, and API cleanup.

## [v1.20261219.0] - 2026-12-19
- Added `choros/holidays`, `choros/search`, timezone conversion, business-day arithmetic, `address.Validate`, CLDR currency patterns, and `phone.ParseE164Candidates`.
