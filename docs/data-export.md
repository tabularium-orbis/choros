# Data export

Releases after `v1.20261228.1` attach two files for libraries in other languages:

- `choros-data-<tag>.tar.gz`: the final catalogs as JSON, test cases and license texts.
- `choros-data-<tag>.tar.gz.sha256`: its checksum, in `sha256sum -c` format.

Pin a release and its checksum. Published files are never replaced.

## Contents

| File | Contents |
|---|---|
| `manifest.json` | `schema_version`, `data_version` (the release tag), upstream revisions, and the SHA-256 and size of every other file |
| `countries.json` | `choros.All()`, including user-assigned codes such as `XK` |
| `currencies.json` | `currency.All()` |
| `subdivisions.json` | `subdivision.All()` |
| `holidays.json` | Every supported national and subdivision calendar |
| `timezones.json` | Canonical IANA zones (`zone1970.tab`), legacy aliases (`backward`), and CLDR Windows mappings (`windowsZones.json`) |
| `groups.json` | Geopolitical, economic, customs, military, and regional country groupings (`group.All()`) |
| `locales.json` | ISO 639 languages, ISO 15924 scripts, ISO 639-2/3 aliases, CLDR `likelySubtags`, CLDR `territoryInfo` speaker data, and valid UN M.49 region codes |
| `geo.json` | Land-border adjacency graph (`borders`) and sorted landlocked country codes (`landlocked`) |
| `historic.json` | ISO 3166-3 formerly used country codes with withdrawal dates and successor alpha-2 codes (`historic.All()`) |
| `preferences.json` | CLDR regional defaults per country: preferred language, measurement, temperature, paper, currency/number formatting, clock, date order/format, calendar, numbering system, week start, and weekend days |
| `travel.json` | Country driving side, electrical supplies, emergency numbers/patterns, plug usage citations, and A–O plug and socket specifications |
| `phone.json` | `libphonenumber` country dialing metadata, national-prefix parsing/transform rules, number-type patterns, and domestic/international formatting rules |
| `address.json` | Google Address Data Service (`libaddressinput`, CC BY 4.0) country address templates, required/uppercase fields, postal regexes/examples, and subdivision postal/name metadata |
| `names.json` | Localized display names and locale fallback tables |
| `conformance.json` | Calls and their expected results |
| `LICENSE`, `NOTICE`, `LICENSES/`, `docs/data-licenses.md` | Terms and required attributions. Keep them with the data. |

Files are UTF-8 with everything under a `choros-data-<tag>/` directory. An absent field has no value: a country without `numeric` has no ISO numeric code, and uninhabited territories with no IANA time zone (`BV`, `HM`) omit `coordinates`.

`schema_version` increases when an existing reader could misread the files. New fields and files can appear without a new version, unless ignoring them gives wrong answers.

| Version | Change |
| ---: | --- |
| 2 | Added `makeup_workdays` to `holidays.json`. A version 1 reader would count these dates as weekends. |
| 1 | First version |

## Reading the catalogs

- Code lookups trim surrounding space and ignore ASCII case. Other letters are never converted: `ß` is not `SS`.
- Name lookups ignore case and Latin diacritics. A country matches its name, official name and aliases.
- A subdivision also matches the name in brackets (`Cataluña` in `Catalunya [Cataluña]`) and the part before a bracket or comma (`Madrid` in `Madrid, Comunidad de`). Full names are tried first.
- `VED` and `VES` share the name “Bolívar Soberano”. When currencies share a name, choose the one with `countries`.
- `minor_units` follows CLDR where available and can differ from ISO 4217.

## Reading the calendars

- Each calendar is complete. A subdivision's calendar already includes the national holidays that apply there, so do not merge the two.
- `years` lists the covered years. **A year that is not listed has no data.** Report an error for it, never “no holiday”.
- `optional` holidays are working days. All other types are days off.
- `weekend` lists the country's CLDR weekend days.
- `makeup_workdays` lists the weekend dates in that year that are working days, with `date`, `status`, `source` and an optional `note`. It is absent when there are none. A date is a working day when it is not a day off, and is either outside the weekend or in this list.
- `date` is a civil date without a time zone.
- `status` separates `confirmed` dates from `calculated` and `provisional` ones.

## Reading the time zones

- `zones` lists canonical IANA time zones in `zone1970.tab` order (primary zones first per country, with `XK` appended to `Europe/Belgrade`).
- `by_country` preserves the order in `zones`.
- Zone ID, alias, and Windows name lookups trim surrounding space and ignore ASCII case.
- `by_id` matches only canonical geographic zones (`UTC` and `Etc/UTC` are not in `zones`). `canonical` and `resolve` also accept legacy aliases from `aliases`. `is_alias` is true only for legacy aliases, never for canonical IDs.
- `from_windows` resolves territory overrides in `windows[].territories` first, falling back to `windows[].default` (`"UTC"` maps to `"Etc/UTC"`). `to_windows` accepts canonical IDs, legacy aliases, `"UTC"`, and `"Etc/UTC"`.
- `nearest` uses the WGS-84 Haversine great-circle distance (mean Earth radius `6371.0088 km`), breaking ties by the first entry in `zones`, and returns no match for non-finite coordinates or values outside `±90°` latitude / `±180°` longitude.

## Reading localized names

`names.json` lists supported BCP 47 tags in `locales`. Each of `countries`, `regions`,
`groups`, `currencies`, `symbols`, `languages`, `scripts`, and `timezone_cities`
contains records with a `Locale` and sorted `Rows` of `Key` and `Value` pairs.
Keys are country, region, group, currency, language, or script codes, or IANA zone
IDs. Country values contain `Name` and `Alt`. When present, `Alt` is an object with
`Short` and `Variant` fields. Other values are strings.

`aliases` (language aliases), `parents` (parent locales), `native_countries`
(country endonyms), and `native_languages` (language endonyms) are flat arrays of
`Key` and `Value` pairs. The localized tables store source rows. Readers apply
locale fallback at lookup time.

Try the exact locale first. Then trim whitespace, treat underscores as hyphens,
and ignore extensions starting at a singleton subtag. Lowercase the language
and resolve it through `aliases`. Title-case the script and uppercase the region.

Try language-script-region, language-script, then language-region, skipping
forms with missing components. After each form, try its explicit parent from
`parents`. For `zh-Hans`, also try `zh` after that parent. For Chinese without
a script in TW, HK or MO, try `zh-Hant` after the regional parent. Finally try
the language's parent and the language itself. Stop at the first matching key.
For short country names, use that row's nonempty `Alt.Short` or fall back to `Name`.

For timezone cities, try the supplied zone ID, then its canonical ID from
`timezones.json`. If neither has a translation, require a valid canonical ID
and at least one supported locale in the fallback chain. Use the last segment
of the canonical ID and replace underscores with spaces.

For `names.language` and `names.native_language`, look up the supplied code first,
then resolve ISO 639-2/3 aliases from `locales.json` (`language_aliases`). For
`names.script`, normalize 4-letter ASCII codes to Title Case (`Latn`). For
`names.group`, trim and ASCII-uppercase group codes.

## Reading groups and locales

- `groups.json` lists 24 groupings sorted by `code`, with `members` sorted by
  `alpha2`. Group code lookups trim and ignore ASCII case; category lookups trim
  and ignore ASCII case (`customs`, `economic`, `military`, `political`, `regional`).
- `locales.json` exports `languages` sorted by `code`, `scripts` sorted by `code`
  (with `direction` `"LTR"` or `"RTL"`), `language_aliases` (ISO 639-2/3 and
  bibliographic codes mapping to canonical language codes), `likely_subtags`
  (CLDR UTS #35 Add/Remove Likely Subtags with `-` separators), `spoken_by_country`
  (CLDR `territoryInfo` entries sorted by descending speaker share), and `regions`
  (valid 3-digit UN M.49 region codes).
- `locale.parse_bcp47` accepts `-` or `_` separators, validates language, script,
  ISO 3166-1 alpha-2 / UN M.49 region, and unique RFC 5646 variants, and rejects
  extensions and private-use subtags with `invalid_tag`.
- `locale.match_accept_language` parses RFC 9110 `Accept-Language` headers (skipping
  malformed entries or invalid `q` weights), respects `q=0` exclusions (overridden
  only by a strictly more specific positive range), resolves language aliases, and
  matches in order: exact canonical tag, maximized core, language+script, language,
  or wildcard `*`.

## Reading geo, historic, preferences, and travel

- **`geo.json`:** `borders` maps ISO 3166-1 alpha-2 codes with at least one land
  border to sorted neighbor lists; `landlocked` lists all landlocked codes sorted
  by alpha-2. Spatial helpers (`distance_km`, `distance_miles`, `bearing`, `nearest`)
  use `countries.json` reference coordinates (omitted `coordinates` return no match;
  `distance_miles = distance_km * 0.621371192237334`; `bearing` is in `[0, 360)`;
  `nearest` scans `countries.json` order and rejects non-finite or out-of-range
  coordinates). Compare floating-point conformance results within `1e-6`.
- **`historic.json`:** lists ISO 3166-3 entries sorted by 4-letter `code`.
  `by_code`, `by_former_alpha2`, and `by_successor` trim surrounding space, ignore
  ASCII case, and return entries in `code` order.
- **`preferences.json`:** lists CLDR regional defaults sorted by `country`, with
  `first_day_of_week`, `weekend_start`, and `weekend_end` encoded as lower-case
  English day names (`monday`..`sunday`). Business-day helpers use the inclusive
  `[weekend_start, weekend_end]` range wrapping around the week, falling back to
  Saturday–Sunday for unknown countries. `business_days_between` counts non-weekend
  dates in `[start, end)` and negates when `end < start`.
- **`travel.json`:** contains `countries` (sorted by `country`, including
  `electrical_supplies` and `plug_usages` in catalog order), `plugs` (A–O
  descriptions in `en`, `pt`, `es`, plus variants), and `sockets` (A–O `accepts`
  and `variant_dependent` fit lists). `plug_description` matches the primary
  language subtag (`en`, `pt`, `es`) before `-` or `_`. `is_emergency_number`
  accepts ASCII digits with `' '`, `'-'`, or `'\t'` separators, rejects empty or
  other characters, and performs a full-string match against `emergency_pattern`.
- **`phone.json`:** lists `libphonenumber` dialing metadata sorted by `country`,
  including `calling_code`, `main_country`, `international_prefix`,
  `national_prefix`, `leading_digits`, `national_pattern`, `national_lengths`,
  `example_number`, optional `national_prefix_rule` (`pattern`/`transform`),
  `specific_pattern` (for shared calling codes), `types`, and `formats`
  (`pattern`, `format`, `intl_format`, `leading_digits`, `np_rule`). Build
  `by_calling_code` with `main_country: true` entries first, then remaining
  entries in `country` order. Shared calling-code territories without their own
  `formats` inherit from the calling code's first territory. Invalid parse calls
  return `error: "invalid_number"`.
- **`address.json`:** contains `formats` (`address.All()`, sorted by `country`)
  and `subdivisions` (per-country `libaddressinput` subdivision keys, ISO 3166-2
  codes, localized/Latin names, and postal prefix patterns; licensed under
  **CC BY 4.0**, text bundled in `LICENSES/CC-BY-4.0.txt`). Postal code
  validation trims whitespace and ASCII-uppercases inputs before matching.
  `render` and `render_latin` apply uppercase field rules, expand `%A` into one
  line per non-empty street line, and omit empty lines. `validate` reports
  missing required fields in `required` order, followed by `invalid_postal_code`
  or `postal_code_state_mismatch` (or `unknown_country` for unrecognized codes).

## Ranked search

Ranked search (`search.countries`, `search.currencies`, `search.timezones`,
`search.languages`, `search.scripts`, and `search.groups`) uses `countries.json`,
`currencies.json`, `timezones.json`, `groups.json`, `locales.json`, and `names.json`.
Empty or unmatched queries return an empty list `[]`.

- **Text normalization (`words`):** Trim whitespace, lowercase, remove
  nonspacing marks (`Mn`) belonging to the Unicode `Inherited`, `Arabic`, or
  `Hebrew` scripts plus Devanagari nukta (`U+093C`) — leaving Indic, Tamil, and
  Southeast Asian vowel signs intact — fold Latin diacritics/ligatures and
  typographic apostrophes, then join maximal runs of letters (`L`), numbers
  (`N`), and spacing/nonspacing marks (`Mn`, `Mc`) with single spaces.
- **Text ranking:** Compare the normalized query `q` (length `n` in Unicode
  scalar values) against each item's deduplicated normalized labels, taking the
  best rank: `0` exact (`label == q`), `1` prefix (`label` starts with `q`),
  `2` word prefix (`n >= 2` and `" " + q` in `label`), `3` substring (`n >= 3`
  and `q` in `label`), and `4` one Damerau-Levenshtein edit on Unicode scalar
  values (`n >= 4`: single substitution, insertion, deletion, or adjacent
  transposition).
- **`search.countries`:** Trim input first. `+calling` codes return matching
  countries sorted by `alpha2` without falling back to text on a miss. Exact
  precedence before text: `.tld` (ASCII lowercase), 2-byte ASCII `alpha2`,
  3-byte ASCII digits `numeric`, 3-byte ASCII `alpha3` followed by deduplicated
  `ioc` and `fifa` extras sorted by `alpha2`, or an 8-byte flag emoji (two
  regional indicators). Text labels come from `name`, `official_name`,
  `demonym`, `aliases`, `names.json` `native_countries`, and all `names.json`
  `countries` rows (`Name`, `Alt.Short`, `Alt.Variant`). Ties sort by `alpha2`.
- **`search.currencies`:** Trim input first. Exact precedence before text:
  3-byte ASCII digits `numeric`, 3-byte ASCII `code`, then currency symbols
  from `currencies.json` `symbol` and `names.json` `symbols` (exact case first,
  then Unicode lowercase, ordered by country adoption count descending then
  `code`). Text labels come from `name` and `names.json` `currencies`. Ties
  prefer currencies with non-empty `countries`, then sort by `code`.
- **`search.timezones`:** Trim input first. Exact canonical IDs and legacy
  aliases (`timezone.resolve`) take precedence over text. Primary labels come
  from canonical IDs and legacy aliases (replacing `_` with spaces: full ID,
  last `/` segment, and last two segments joined by space when there are at
  least three segments), `comment`, and `names.json` `timezone_cities`. Items
  with no primary match fall back to secondary country-label matches across
  `countries` at `rank + 5`. Ties sort by canonical `id`.
- **`search.languages`:** Trim input first. Exact 2- or 3-byte ISO 639 codes and
  `language_aliases` take precedence over text. Text labels come from `locales.json`
  `languages[].name`, `names.json` `native_languages`, and `names.json` `languages`.
  Ties prefer shorter canonical codes, then sort by `code`.
- **`search.scripts`:** Trim input first. Exact 4-byte ISO 15924 codes (Title Case)
  take precedence over text. Text labels come from `locales.json` `scripts[].name`
  and `names.json` `scripts`. Ties sort by `code`.
- **`search.groups`:** Trim input first. Exact group codes take precedence over
  text. Text labels come from `code`, `name`, `category`, and `names.json` `groups`.
  Ties sort by `code`.
- **`search.subdivisions`:** Trim input first, with optional country-code filter
  list. Exact ISO 3166-2 codes take precedence (respecting the country filter);
  when countries are provided and the query has no `-`, exact `<CC>-<UPPER>`
  suffix matches take precedence over text. Text labels come from
  `subdivisions.json` `name` (full, before `[`, inside `[...]`, and before `,`)
  plus `address.json` `subdivisions` `name` and `latin_name` for matching ISO
  3166-2 codes. Ties sort by `code`.

## Test cases

Each entry in `conformance.json` has a `function`, its `args`, and either `want` or `error`:

```json
{"function": "country.by_alpha2", "args": ["br"], "want": "BR"}
{"function": "holidays.is_business_day", "args": ["ZZ", "2026-01-01"], "want": null, "error": "no_coverage"}
```

- `want` holds codes instead of full records. `null` without `error` means that nothing was found.
- `no_coverage` means that the call needs a calendar or year without data. The range for `business_days_between` includes the start and excludes the end.
- `holidays.next_holiday` has `no_coverage` where Go's `NextHoliday` returns `false`: it reached a year without data.

## Building it locally

Run this from the repository root:

```sh
go run ./internal/export -version v1.20261228.1 -out dist
```

The version is only a label for the current checkout. The [release workflow](../.github/workflows/release-data.yml) runs the same command on the release tag and, when `CHOROS_DISPATCH_TOKEN` is configured, notifies downstream consumer repositories (`choros-rs` and `choros-py`) via `repository_dispatch` (`choros-data-released`).
