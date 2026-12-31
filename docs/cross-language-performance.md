# Cross-language performance comparison

[internal/crossbench.py](../internal/crossbench.py) compares `choros` (Go), `choros-rs` (Rust), and `choros-py` (Python) against the same pinned `choros-data` release and conformance vectors. It uses only the Python 3 standard library and builds/runs isolated probe programs inside a temporary directory so sibling checkouts (`../choros-rs`, `../choros-py`) are never modified or locked.

## Methodology and fairness rules

1. **Pinned dataset and identical inputs:** All languages run against the same `DATA_VERSION` (`v1.20261229.0` in the baseline below) and assert identical expected outputs on every call. The `conformance.base` workload embeds all 850+ non-holiday rows from `conformance.json` directly into static in-memory tables so JSON parsing is excluded from timed lookups.
2. **Compiler dead-code prevention:** Rust probes wrap both inputs and outputs in `std::hint::black_box` (`-C opt-level=3 -C codegen-units=1 -C strip=symbols`). Go probes pass inputs through a `//go:noinline` gate and store results into an exported package-level sink (`-trimpath -ldflags="-s -w"`, `GOMAXPROCS=1`, `CGO_ENABLED=0`).
3. **Separated lifecycle dimensions:**
   - **Artifact & delta (`artifact_B`, `delta_B`):** Stripped executable size and delta over an empty `baseline` binary for Go and Rust; loaded `.py` source payload bytes for Python (`sys.modules` under `choros.*`).
   - **Package initialization (`init_us`, `init_B`):** Go `GODEBUG=inittrace=1` across `choros` packages; Rust `.rodata` static tables (`0 µs`, `0 B`); Python fresh-process `import` wall time (`time.perf_counter_ns`, uninstrumented) and retained heap (`tracemalloc` in a separate pass).
   - **Cold first call (`cold_ns`):** First call in a fresh process after import/init, capturing lazy one-time index builds (such as Python `@cache` dictionaries in `country.by_name` and `currency.by_name`).
   - **Warm throughput (`warm_ns`) & allocations (`warm_B`, `warm_allocs`):** Per-call average across an in-process loop, taking the median across `--trials` fresh processes (default `7`). Go uses `runtime.ReadMemStats` (`TotalAlloc`/`Mallocs`), Rust wraps `std::alloc::System` in a counting `#[global_allocator]`, and Python uses `tracemalloc` snapshot diffs in a separate non-timed pass (reporting net retained heap growth).

## Staged benchmark roadmap

- **Phase 1 — Base catalogs (`--suite base`, implemented):**
  - `country`: `by_alpha2`, `by_alpha3`, `by_numeric`, `by_name` (ASCII alias & Unicode diacritic/apostrophe folding), `miss`.
  - `currency`: `by_code`, `by_numeric`, `by_name` (with active-country disambiguation).
  - `subdivision`: `by_code`, `by_country`, `by_name` (exact & bracket/comma partial), `top_level`, `children`, `by_category`.
  - `conformance.base`: full non-holiday conformance suite in one batch iteration.
- **Phase 2 — Holidays and business days (`--suite holidays`, implemented):**
  - `holidays.is_holiday`, `holidays.is_business_day`, `holidays.business_days_between`, `holidays.add_business_days`, `holidays.next_holiday`, plus `conformance.holidays` (all 2,187 holiday vectors from `conformance.json`).
  - Active across Go, Rust, and Python (`--suite holidays` or `--suite all`); auto-skips checkouts without a `holidays` module.
- **Phase 3 — Timezone (`--suite timezone`, implemented):**
  - `timezone.by_id`, `timezone.resolve.alias`, `timezone.by_country`, Windows ID conversion, nearest-zone lookup, and `conformance.timezone`.
- **Phase 4 — Localized names (`--suite names`, implemented):**
  - Country display and short names, region names, currency names and symbols, timezone exemplar cities, and native country endonyms. Cases measure the first lookup separately from repeated lookups and run `conformance.names` against exactly the **89 `names.*` rows** in `conformance.json` (22 country, 22 country-short, 21 timezone-city, 7 region, 7 currency, 7 currency-symbol, and 3 native-country rows).
  - Locale fallback follows BCP 47 tags and CLDR parent locales. Cold timing includes lazy lookup setup; warm timing measures repeated calls after the first call. The names consumer footprint includes localized tables and package initialization.
- **Phase 5 — Ranked search (`--suite search`, implemented):**
  - Country exact-code, exact-label, prefix, and one-edit typo lookups; currency symbol and localized text lookups; timezone primary city and secondary country-name lookups; plus `conformance.search` against all **136 `search.*` rows** in `conformance.json` (76 country, 33 currency, 27 timezone).
  - Measures cold index construction (Go's lazy runtime builders vs Rust's static `.rodata` pre-folded bitmasked tables and Python's generated pre-folded tables), warm latency/allocations by match type, and `search` consumer footprint.
- **Phase 6 — Extended catalogs (`--suite extended`, implemented):**
  - 27 cases spanning `group`, `locale` (alias lookup, BCP 47 `Maximize`, `Accept-Language` negotiation), `geo` (borders, distance, nearest), `historic`, `preferences` (including regional business-day math), `travel` (emergency regex matching), `phone` (`ValidateE164`, `ParseE164`, national & international dialing formats), `address` (postal/subdivision regex validation, template rendering, address validation), and extended `search` (`Languages`, `Scripts`, `Groups`, and `Subdivisions` both unfiltered and country-filtered), plus 9 consumer footprints (`group` through `address` and `all_catalogs`).

## Reproduction

With `choros`, `choros-rs`, and `choros-py` checked out side by side:

```sh
python3 -B internal/crossbench.py --trials 7 --require-all
python3 -B internal/crossbench.py --format csv > /tmp/crossbench.csv
python3 -B internal/crossbench.py --langs go --suite all
python3 -B internal/crossbench.py --suite names --trials 7 --require-all
python3 -B internal/crossbench.py --suite search --trials 7 --require-all
python3 -B internal/crossbench.py --suite extended --trials 7 --require-all
python3 -B internal/crossbench.py --suite all --trials 7 --require-all
python3 -B -m unittest internal.test_crossbench
```

## Full 15-package parity snapshot (`v1.20261231.0`, `choros-rs` `1.1.0`, `choros-py` `1.0.1`)

Measured on Linux amd64 (Go 1.27.5, `rustc` 1.100.1, Python 3.15.3) with 7 fresh-process trials (`python3 -B internal/crossbench.py --suite all --trials 7 --require-all`) against `choros` `v1.20261231.0`, `choros-rs` `1.1.0` (default features, without `serde`), and `choros-py` `1.0.1`. Python allocation figures measure net retained heap growth per call between `tracemalloc` snapshots.

### Consumer footprints across all 15 catalogs

| Consumer | Language | Artifact (B) | Delta over baseline (B) | Init (µs) | Init heap (B) |
|---|---|---:|---:|---:|---:|
| `baseline` | go | 1,216,672 | 0 | 0 | 0 |
| `baseline` | rust | 333,440 | 0 | 0 | 0 |
| `baseline` | python | 0 | 0 | 0 | 0 |
| `country` | go | 2,125,984 | 909,312 | 0 | 0 |
| `country` | rust | 685,696 | 352,256 | 0 | 0 |
| `country` | python | 166,785 | 166,785 | 50,412 | 3,217,735 |
| `currency` | go | 2,027,680 | 811,008 | 0 | 0 |
| `currency` | rust | 489,088 | 155,648 | 0 | 0 |
| `currency` | python | 166,785 | 166,785 | 50,032 | 3,217,885 |
| `subdivision` | go | 2,478,240 | 1,261,568 | 0 | 0 |
| `subdivision` | rust | 1,439,360 | 1,105,920 | 0 | 0 |
| `subdivision` | python | 682,156 | 682,156 | 127,459 | 4,359,064 |
| `holidays` | go | 2,850,976 | 1,634,304 | 0 | 0 |
| `holidays` | rust | 2,283,136 | 1,949,696 | 0 | 0 |
| `holidays` | python | 2,592,101 | 2,592,101 | 323,876 | 4,684,685 |
| `timezone` | go | 2,064,544 | 847,872 | 0 | 0 |
| `timezone` | rust | 562,816 | 229,376 | 0 | 0 |
| `timezone` | python | 246,215 | 246,215 | 60,128 | 3,501,763 |
| `names` | go | 2,367,648 | 1,150,976 | 0 | 0 |
| `names` | rust | 1,414,784 | 1,081,344 | 0 | 0 |
| `names` | python | 1,413,087 | 1,413,087 | 239,610 | 7,564,641 |
| `search` | go | 2,621,600 | 1,404,928 | 0 | 0 |
| `search` | rust | 1,091,200 | 757,760 | 0 | 0 |
| `search` | python | 757,629 | 757,629 | 134,315 | 5,563,438 |
| `group` | go | 2,011,296 | 794,624 | 0 | 0 |
| `group` | rust | 423,552 | 90,112 | 0 | 0 |
| `group` | python | 175,281 | 175,281 | 52,404 | 3,283,432 |
| `locale` | go | 3,063,968 | 1,847,296 | 0 | 0 |
| `locale` | rust | 1,853,056 | 1,519,616 | 0 | 0 |
| `locale` | python | 1,347,883 | 1,347,883 | 288,990 | 6,421,390 |
| `geo` | go | 2,019,488 | 802,816 | 0 | 0 |
| `geo` | rust | 382,592 | 49,152 | 0 | 0 |
| `geo` | python | 176,759 | 176,759 | 53,742 | 3,276,590 |
| `historic` | go | 2,003,104 | 786,432 | 0 | 0 |
| `historic` | rust | 374,400 | 40,960 | 0 | 0 |
| `historic` | python | 173,506 | 173,506 | 52,953 | 3,264,261 |
| `preferences` | go | 2,060,448 | 843,776 | 0 | 0 |
| `preferences` | rust | 456,320 | 122,880 | 0 | 0 |
| `preferences` | python | 269,952 | 269,952 | 60,430 | 3,310,945 |
| `travel` | go | 2,052,256 | 835,584 | 0 | 0 |
| `travel` | rust | 501,376 | 167,936 | 0 | 0 |
| `travel` | python | 363,146 | 363,146 | 71,031 | 3,470,637 |
| `phone` | go | 2,470,048 | 1,253,376 | 0 | 0 |
| `phone` | rust | 710,272 | 376,832 | 0 | 0 |
| `phone` | python | 422,599 | 422,599 | 74,177 | 3,708,517 |
| `address` | go | 2,338,976 | 1,122,304 | 0 | 0 |
| `address` | rust | 542,336 | 208,896 | 0 | 0 |
| `address` | python | 1,044,186 | 1,044,186 | 168,120 | 4,886,961 |
| `base_all` | go | 2,642,080 | 1,425,408 | 0 | 0 |
| `base_all` | rust | 1,730,176 | 1,396,736 | 0 | 0 |
| `base_all` | python | 682,156 | 682,156 | 137,436 | 4,359,671 |
| `all_catalogs` | go | 6,783,136 | 5,566,464 | 0 | 0 |
| `all_catalogs` | rust | 8,484,480 | 8,151,040 | 0 | 0 |
| `all_catalogs` | python | 8,146,307 | 8,146,307 | 1,164,614 | 22,753,107 |

### Lookup latency and heap allocations across all suites

| Case | go cold | go warm | go warm B (allocs) | rust cold | rust warm | rust warm B (allocs) | python cold | python warm | python warm B (allocs) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `country.by_alpha2` | 3.57 µs | 246 ns | 72 (5) | 602 ns | 24 ns | 0 (0) | 2.03 µs | 185 ns | 0 (0) |
| `country.by_alpha3` | 2.77 µs | 223 ns | 56 (4) | 7.91 µs | 24 ns | 0 (0) | 3.42 µs | 187 ns | 0 (0) |
| `country.by_numeric` | 2.58 µs | 179 ns | 64 (4) | 12.3 µs | 54 ns | 0 (0) | 2.94 µs | 108 ns | 0 (0) |
| `country.by_name.ascii` | 7.32 µs | 271 ns | 80 (5) | 16.5 µs | 193 ns | 14 (1) | 874.4 µs | 1.56 µs | 0 (0) |
| `country.by_name.folded` | 10.4 µs | 571 ns | 104 (6) | 18.6 µs | 203 ns | 16 (1) | 860.7 µs | 1.95 µs | 0 (0) |
| `country.miss` | 1.06 µs | 74 ns | 0 (0) | 561 ns | 24 ns | 0 (0) | 1.53 µs | 158 ns | 0 (0) |
| `currency.by_code` | 2.37 µs | 129 ns | 24 (2) | 1.28 µs | 25 ns | 0 (0) | 3.66 µs | 190 ns | 0 (0) |
| `currency.by_numeric` | 1.90 µs | 92 ns | 16 (1) | 12.4 µs | 56 ns | 0 (0) | 3.20 µs | 108 ns | 0 (0) |
| `currency.by_name` | 3.83 µs | 199 ns | 40 (2) | 12.8 µs | 206 ns | 17 (1) | 339.6 µs | 2.12 µs | 0 (0) |
| `subdivision.by_code` | 3.12 µs | 99 ns | 8 (1) | 10.8 µs | 52 ns | 0 (0) | 3.65 µs | 196 ns | 0 (0) |
| `subdivision.by_country` | 4.03 µs | 1.41 µs | 2,304 (1) | 5.30 µs | 51 ns | 0 (0) | 3.30 µs | 181 ns | 0 (0) |
| `subdivision.by_name.exact` | 8.40 µs | 3.07 µs | 536 (38) | 26.7 µs | 2.62 µs | 265 (27) | 80.1 µs | 33.1 µs | 0 (0) |
| `subdivision.by_name.partial` | 16.2 µs | 8.20 µs | 1,472 (99) | 32.2 µs | 8.52 µs | 853 (77) | 162.2 µs | 104.6 µs | 0 (0) |
| `subdivision.top_level` | 16.3 µs | 3.53 µs | 5,744 (6) | 5.68 µs | 59 ns | 0 (0) | 10.6 µs | 1.78 µs | 0 (0) |
| `subdivision.children` | 5.75 µs | 313 ns | 320 (1) | 11.0 µs | 256 ns | 0 (0) | 3.39 µs | 179 ns | 0 (0) |
| `subdivision.by_category` | 24.4 µs | 8.51 µs | 12,392 (64) | 10.1 µs | 1.00 µs | 341 (58) | 14.1 µs | 4.31 µs | 0 (0) |
| `conformance.base` | 397.1 µs | 362.5 µs | 146,272 (3079) | 301.2 µs | 190.7 µs | 13,925 (1169) | 2.84 ms | 1.60 ms | 3 (0) |
| `holidays.is_holiday` | 2.31 µs | 140 ns | 0 (0) | 8.79 µs | 45 ns | 0 (0) | 14.0 µs | 664 ns | 0 (0) |
| `holidays.is_business_day` | 3.39 µs | 249 ns | 0 (0) | 8.77 µs | 49 ns | 0 (0) | 23.2 µs | 1.36 µs | 0 (0) |
| `holidays.business_days_between` | 5.18 µs | 1.02 µs | 0 (0) | 7.80 µs | 117 ns | 0 (0) | 35.3 µs | 3.51 µs | 0 (0) |
| `holidays.add_business_days` | 11.1 µs | 6.94 µs | 0 (0) | 11.1 µs | 1.56 µs | 0 (0) | 61.6 µs | 31.1 µs | 0 (0) |
| `holidays.next_holiday` | 3.69 µs | 296 ns | 0 (0) | 11.5 µs | 55 ns | 0 (0) | 16.5 µs | 1.07 µs | 0 (0) |
| `conformance.holidays` | 1.93 ms | 1.94 ms | 73,891 (2735) | 345.2 µs | 283.0 µs | 0 (0) | 7.34 ms | 6.96 ms | 1 (0) |
| `timezone.by_id` | 98.6 µs | 157 ns | 16 (1) | 7.96 µs | 68 ns | 0 (0) | 4.61 µs | 209 ns | 0 (0) |
| `timezone.resolve.alias` | 2.35 µs | 130 ns | 16 (1) | 9.16 µs | 82 ns | 0 (0) | 5.74 µs | 232 ns | 0 (0) |
| `timezone.by_country` | 7.64 µs | 1.82 µs | 1,536 (17) | 6.48 µs | 32 ns | 0 (0) | 3.89 µs | 194 ns | 0 (0) |
| `timezone.from_windows` | 1.89 µs | 92 ns | 0 (0) | 6.65 µs | 78 ns | 0 (0) | 5.27 µs | 337 ns | 0 (0) |
| `timezone.to_windows` | 1.55 µs | 106 ns | 0 (0) | 5.72 µs | 89 ns | 0 (0) | 6.70 µs | 377 ns | 0 (0) |
| `timezone.nearest` | 22.6 µs | 18.7 µs | 16 (1) | 32.2 µs | 9.59 µs | 0 (0) | 234.7 µs | 168.3 µs | 0 (0) |
| `conformance.timezone` | 244.2 µs | 116.5 µs | 7,752 (126) | 118.1 µs | 54.0 µs | 0 (0) | 996.0 µs | 888.7 µs | 0 (0) |
| `names.country.fallback` | 16.4 µs | 394 ns | 117 (4) | 18.5 µs | 486 ns | 130 (10) | 26.3 µs | 2.94 µs | 0 (0) |
| `names.currency` | 18.4 µs | 322 ns | 53 (3) | 17.1 µs | 459 ns | 125 (9) | 19.8 µs | 2.13 µs | 0 (0) |
| `names.currency_symbol` | 1.02 µs | 35 ns | 0 (0) | 6.09 µs | 83 ns | 3 (1) | 5.16 µs | 241 ns | 0 (0) |
| `names.native_country` | 962 ns | 34 ns | 0 (0) | 8.36 µs | 69 ns | 2 (1) | 4.38 µs | 197 ns | 0 (0) |
| `conformance.names` | 149.9 µs | 38.9 µs | 7,264 (340) | 131.4 µs | 46.4 µs | 11,084 (810) | 357.1 µs | 246.3 µs | 0 (0) |
| `search.countries.code` | 8.04 µs | 439 ns | 448 (5) | 1.11 µs | 40 ns | 8 (1) | 5.89 µs | 428 ns | 0 (0) |
| `search.countries.exact` | 3.38 ms | 14.2 µs | 472 (7) | 51.4 µs | 25.1 µs | 83 (4) | 1.34 ms | 824.2 µs | 0 (0) |
| `search.countries.prefix` | 3.23 ms | 15.9 µs | 1,952 (16) | 62.9 µs | 24.1 µs | 83 (4) | 1.41 ms | 861.1 µs | 0 (0) |
| `search.countries.typo` | 3.17 ms | 10.5 µs | 472 (7) | 42.9 µs | 16.0 µs | 83 (4) | 1.33 ms | 787.0 µs | 0 (0) |
| `search.currencies.symbol` | 2.83 ms | 2.48 µs | 2,368 (18) | 8.68 µs | 51 ns | 144 (1) | 10.2 µs | 919 ns | 0 (0) |
| `search.currencies.text` | 2.83 ms | 12.6 µs | 192 (6) | 55.2 µs | 16.6 µs | 125 (5) | 946.4 µs | 684.0 µs | 0 (0) |
| `search.timezones.city` | 6.59 ms | 34.4 µs | 176 (6) | 93.6 µs | 38.4 µs | 157 (4) | 3.02 ms | 2.30 ms | 0 (0) |
| `search.timezones.country` | 6.29 ms | 47.0 µs | 2,288 (24) | 117.7 µs | 56.0 µs | 531 (6) | 3.09 ms | 2.56 ms | 0 (0) |
| `conformance.search` | 11.56 ms | 2.45 ms | 134,088 (1228) | 3.25 ms | 3.16 ms | 13,539 (429) | 95.08 ms | 97.62 ms | 4 (0) |
| `group.by_code` | 5.53 µs | 335 ns | 448 (1) | 6.84 µs | 15 ns | 0 (0) | 4.11 µs | 206 ns | 0 (0) |
| `group.by_country` | 16.6 µs | 2.75 µs | 4,048 (5) | 4.52 µs | 26 ns | 0 (0) | 3.68 µs | 175 ns | 0 (0) |
| `locale.by_language` | 3.47 µs | 277 ns | 160 (1) | 9.70 µs | 340 ns | 3 (1) | 4.91 µs | 289 ns | 0 (0) |
| `locale.parse_bcp47.maximize` | 5.43 µs | 542 ns | 32 (4) | 22.3 µs | 556 ns | 55 (15) | 24.8 µs | 5.06 µs | 0 (0) |
| `locale.match_accept_language` | 16.8 µs | 3.23 µs | 1,472 (16) | 37.7 µs | 2.92 µs | 1,188 (65) | 75.4 µs | 27.9 µs | 0 (0) |
| `geo.shares_border` | 8.74 µs | 96 ns | 0 (0) | 4.47 µs | 42 ns | 0 (0) | 3.69 µs | 301 ns | 0 (0) |
| `geo.distance_km` | 8.38 µs | 398 ns | 112 (7) | 16.3 µs | 94 ns | 0 (0) | 27.4 µs | 1.04 µs | 0 (0) |
| `geo.nearest` | 76.6 µs | 15.1 µs | 64 (4) | 32.5 µs | 7.79 µs | 0 (0) | 217.4 µs | 142.1 µs | 0 (0) |
| `historic.by_code` | 9.79 µs | 222 ns | 240 (1) | 1.12 µs | 17 ns | 0 (0) | 3.87 µs | 223 ns | 0 (0) |
| `historic.by_successor` | 6.41 µs | 169 ns | 144 (2) | 4.25 µs | 19 ns | 0 (0) | 3.48 µs | 217 ns | 0 (0) |
| `preferences.by_country` | 962 ns | 45 ns | 0 (0) | 3.79 µs | 28 ns | 0 (0) | 3.04 µs | 225 ns | 0 (0) |
| `preferences.add_business_days` | 2.90 µs | 143 ns | 0 (0) | 4.22 µs | 61 ns | 0 (0) | 18.3 µs | 1.74 µs | 0 (0) |
| `travel.by_country` | 1.83 µs | 121 ns | 64 (2) | 872 ns | 25 ns | 0 (0) | 2.69 µs | 222 ns | 0 (0) |
| `travel.is_emergency_number` | 39.0 µs | 226 ns | 40 (2) | 9.39 µs | 144 ns | 0 (0) | 125.1 µs | 843 ns | 0 (0) |
| `phone.validate_e164` | 181.0 µs | 1.98 µs | 568 (10) | 32.0 µs | 1.09 µs | 404 (6) | 619.8 µs | 4.94 µs | 0 (0) |
| `phone.parse_e164` | 171.4 µs | 1.85 µs | 568 (10) | 27.8 µs | 1.07 µs | 407 (6) | 604.5 µs | 5.13 µs | 0 (0) |
| `phone.format_national` | 206.4 µs | 1.67 µs | 240 (8) | 34.6 µs | 1.27 µs | 82 (9) | 715.6 µs | 5.05 µs | 0 (0) |
| `phone.format_dialing` | 93.5 µs | 411 ns | 128 (3) | 16.8 µs | 167 ns | 29 (3) | 216.2 µs | 2.04 µs | 0 (0) |
| `address.validate_postal_code` | 158.0 µs | 744 ns | 456 (2) | 19.9 µs | 3.04 µs | 8 (1) | 555.7 µs | 861 ns | 0 (0) |
| `address.validate_subdivision_postal_code` | 53.2 µs | 3.82 µs | 608 (42) | 25.9 µs | 3.06 µs | 332 (55) | 191.9 µs | 12.2 µs | 0 (0) |
| `address.render` | 8.92 µs | 545 ns | 184 (7) | 16.5 µs | 340 ns | 351 (14) | 23.8 µs | 3.06 µs | 0 (0) |
| `address.validate` | 60.5 µs | 910 ns | 93 (4) | 11.3 µs | 720 ns | 28 (11) | 234.6 µs | 4.40 µs | 0 (0) |
| `search.languages` | 9.53 ms | 49.2 µs | 1,312 (8) | 87.8 µs | 41.9 µs | 221 (5) | 162.40 ms | 5.51 ms | 5 (0) |
| `search.scripts` | 2.15 ms | 6.97 µs | 200 (4) | 40.4 µs | 11.9 µs | 89 (4) | 159.16 ms | 507.7 µs | 5 (0) |
| `search.groups` | 10.7 µs | 218 ns | 168 (3) | 9.09 µs | 35 ns | 8 (1) | 157.69 ms | 1.70 µs | 0 (0) |
| `search.subdivisions.text` | 2.74 ms | 32.5 µs | 112 (4) | 78.2 µs | 49.3 µs | 80 (4) | 40.64 ms | 1.54 ms | 6 (0) |
| `search.subdivisions.country` | 14.6 µs | 298 ns | 80 (1) | 14.3 µs | 186 ns | 106 (4) | 38.26 ms | 2.68 µs | 0 (0) |

### Key takeaways from the `1.1.0` full-parity snapshot

- **No measurable change since `0.9.0`:** The `0.9.0` set (`choros` `v1.20261230.1`) was measured again on the same machine, between two passes of the current releases. The median warm-latency ratio of current to `0.9.0` is 0.98 for Go, 1.00 for Rust, and 1.00 for Python. Only `historic.by_code` in Rust moved by more than 10% in both passes (19 ns to 17 ns). Warm allocations are unchanged, and artifact sizes moved by less than 0.3%.
- **Timing noise:** The two current passes differ by a median of 1–3% on warm latency (21% at most) and 2–10% on cold latency (up to 136% on microsecond-scale calls). Treat small cold differences as noise. The tables show the first pass.
- **Footprint:** Single-catalog Rust consumers add from 40 KiB (`historic`) to 1.9 MiB (`holidays`), with `0 µs / 0 B` init. Importing all 15 catalogs produces a `6.78 MB` Go binary (`+5.57 MB`), an `8.48 MB` Rust binary (`+8.15 MB`, including the static search tables), and `8.15 MB` of Python source (`1.16 s` / `22.75 MB` retained heap only if every lazy module is loaded).
- **Rust matcher (`travel`, `phone`, `address`):** `choros-rs` compiles no regexes at run time, so its cold validation and formatting calls take `9–35 µs`, against `39–206 µs` in Go and `125–716 µs` in Python (excluding `address.render`, which matches no patterns). It is also faster than Go on all four warm `phone.*` cases (`167 ns–1.27 µs` vs `411 ns–1.98 µs`). On large alternations such as the GB postal pattern (`address.validate_postal_code`), Go (`744 ns`) and Python (`861 ns`) beat Rust (`3.04 µs`) when warm, while Rust stays about `8×` faster than Go cold.
- **Static search tables vs lazy builders:** Rust avoids Go's first-query index build (`87.8 µs` vs `9.53 ms` cold on `search.languages`, `78.2 µs` vs `2.74 ms` on `search.subdivisions.text`). Once warm, Go is faster than Rust on most text searches, including `search.countries.exact` (`14.2 µs` vs `25.1 µs`). Python pays a one-time `38–162 ms` load on the first language, script, group, or subdivision search.

## Baseline snapshot (`v1.20261229.0`, `0.1.0` candidates)

Measured on Linux amd64 (Go 1.27.5, `rustc` 1.100.1, Python 3.15.3), 7 fresh-process trials per case, after `choros-rs` added generated static sorted code/name tables and zero-allocation ASCII code comparisons and `choros-py` switched `subdivision` import indexing from tuple concatenation to list accumulation:

### Footprint and package initialization

| Consumer | Language | Artifact (B) | Delta over baseline (B) | Init (µs) | Init heap (B) |
|---|---|---:|---:|---:|---:|
| `baseline` | go | 1,216,672 | 0 | 0 | 0 |
| `baseline` | rust | 333,440 | 0 | 0 | 0 |
| `baseline` | python | 0 | 0 | 0 | 0 |
| `country` | go | 2,125,984 | 909,312 | 0 | 0 |
| `country` | rust | 587,392 | 253,952 | 0 | 0 |
| `country` | python | 149,640 | 149,640 | 16,315 | 1,654,741 |
| `currency` | go | 2,027,680 | 811,008 | 0 | 0 |
| `currency` | rust | 398,976 | 65,536 | 0 | 0 |
| `currency` | python | 149,640 | 149,640 | 16,637 | 1,654,638 |
| `subdivision` | go | 2,478,240 | 1,261,568 | 0 | 0 |
| `subdivision` | rust | 1,341,056 | 1,007,616 | 0 | 0 |
| `subdivision` | python | 665,011 | 665,011 | 22,413 | 3,210,463 |
| `base_all` | go | 2,642,080 | 1,425,408 | 0 | 0 |
| `base_all` | rust | 1,627,776 | 1,294,336 | 0 | 0 |
| `base_all` | python | 665,011 | 665,011 | 23,724 | 3,210,395 |

### Lookup latency and heap allocations

| Case | go cold | go warm | go warm B (allocs) | rust cold | rust warm | rust warm B (allocs) | python cold | python warm |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `country.by_alpha2` | 5.14 µs | 249 ns | 72 (5) | 3.54 µs | 26 ns | 0 (0) | 6.35 µs | 192 ns |
| `country.by_alpha3` | 5.53 µs | 232 ns | 56 (4) | 3.85 µs | 24 ns | 0 (0) | 6.46 µs | 187 ns |
| `country.by_numeric` | 3.91 µs | 180 ns | 64 (4) | 4.83 µs | 62 ns | 0 (0) | 4.82 µs | 108 ns |
| `country.by_name.ascii` | 5.11 µs | 288 ns | 80 (5) | 4.14 µs | 189 ns | 14 (1) | 986.1 µs | 1.66 µs |
| `country.by_name.folded` | 7.45 µs | 640 ns | 104 (6) | 4.91 µs | 207 ns | 16 (1) | 950.9 µs | 2.15 µs |
| `country.miss` | 2.77 µs | 80 ns | 0 (0) | 3.55 µs | 27 ns | 0 (0) | 5.77 µs | 191 ns |
| `currency.by_code` | 4.30 µs | 155 ns | 24 (2) | 3.26 µs | 26 ns | 0 (0) | 5.17 µs | 190 ns |
| `currency.by_numeric` | 3.65 µs | 95 ns | 16 (1) | 3.63 µs | 61 ns | 0 (0) | 3.94 µs | 105 ns |
| `currency.by_name` | 4.91 µs | 238 ns | 40 (2) | 5.26 µs | 209 ns | 17 (1) | 368.8 µs | 2.30 µs |
| `subdivision.by_code` | 4.43 µs | 107 ns | 8 (1) | 4.84 µs | 58 ns | 0 (0) | 5.86 µs | 216 ns |
| `subdivision.by_country` | 6.33 µs | 845 ns | 2,304 (1) | 1.20 µs | 50 ns | 0 (0) | 5.51 µs | 200 ns |
| `subdivision.by_name.exact` | 10.0 µs | 3.16 µs | 536 (38) | 8.25 µs | 2.44 µs | 265 (27) | 83.3 µs | 37.0 µs |
| `subdivision.by_name.partial` | 17.9 µs | 8.32 µs | 1,472 (99) | 15.7 µs | 7.95 µs | 853 (77) | 165.9 µs | 112.2 µs |
| `subdivision.top_level` | 18.0 µs | 2.15 µs | 5,744 (6) | 1.77 µs | 64 ns | 0 (0) | 10.6 µs | 1.78 µs |
| `subdivision.children` | 8.40 µs | 229 ns | 320 (1) | 6.37 µs | 264 ns | 0 (0) | 5.10 µs | 196 ns |
| `subdivision.by_category` | 23.0 µs | 6.35 µs | 12,392 (64) | 8.59 µs | 1.01 µs | 341 (58) | 14.5 µs | 4.57 µs |
| `conformance.base` | 394.5 µs | 337.8 µs | 146,272 (3079) | 209.4 µs | 176.3 µs | 13,925 (1169) | 3.32 ms | 1.77 ms |

### Key takeaways from the `0.1.0` snapshot

- **Startup vs warm dict trade-off:** Go and Rust both initialize with **0 B heap / 0 µs** via static `.rodata` tables. Python spends ~16 ms / 1.58 MiB importing `country`/`currency` (and ~22 ms / 3.06 MiB when `subdivision` is loaded — down from ~128 ms after replacing repeated tuple concatenation with list accumulation), buying ~105–216 ns `O(1)` dict lookups on warm code queries.
- **Impact of static indexing in `choros-rs`:** Generating sorted static code and pre-folded name tables plus zero-allocation ASCII comparisons cut `choros-rs` `conformance.base` from `17.65 ms` (134,985 allocations) to **`176.3 µs`** (1,169 allocations — a **100× speedup**), dropped every code and `subdivision.{by_code,by_country,top_level,children}` lookup to **0 B / 0 allocations** (`24–64 ns`), and kept consumer binary sizes unchanged (`0 B` delta on `country`, `subdivision`, and `base_all`).
- **Defensive copy cost in Go:** Go clones returned slices (`slices.Clone` on `Country`, `Currency`, and `subdivision.ByCountry`), accounting for its small per-call allocations (`72 B` on `ByAlpha2`, `2,304 B` on `subdivision.ByCountry("BR")`), whereas Rust returns zero-copy `&'static` borrows and `impl Iterator` views (`50–64 ns`) and Python returns frozen `tuple`/`@dataclass(frozen=True, slots=True)` singletons.

## Search snapshot (`v1.20261229.3`, `0.5.0` candidates)

Measured with Go 1.27.5, `rustc` 1.100.1, and Python 3.15.3 on Linux amd64. Each latency is the median of 7 fresh-process trials (`python3 -B internal/crossbench.py --suite search --trials 7 --require-all`). `conformance.search` checks all 136 ranked search vectors (76 country, 33 currency, 27 timezone) with exact full-order comparison. Python allocation figures measure retained memory per call between `tracemalloc` snapshots and exclude temporary allocations released during the loop.

### Search consumer footprint

| Consumer | Language | Artifact (B) | Delta over baseline (B) | Init (µs) | Init heap (B) |
|---|---|---:|---:|---:|---:|
| `search` | go | 2,621,600 | 1,404,928 | 0 | 0 |
| `search` | rust | 1,025,664 | 692,224 | 0 | 0 |
| `search` | python | 743,192 | 743,192 | 115,135 | 5,168,335 |

### Search lookup latency and heap allocations

| Case | go cold | go warm | go warm B (allocs) | rust cold | rust warm | rust warm B (allocs) | python cold | python warm | python warm B (allocs) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `search.countries.code` | 7.02 µs | 416 ns | 448 (5) | 4.33 µs | 41 ns | 8 (1) | 8.60 µs | 463 ns | 0 (0) |
| `search.countries.exact` | 3.38 ms | 14.9 µs | 472 (7) | 49.6 µs | 26.2 µs | 83 (4) | 1.16 ms | 890.4 µs | 0 (0) |
| `search.countries.prefix` | 3.61 ms | 17.2 µs | 1,952 (16) | 47.7 µs | 25.8 µs | 83 (4) | 1.09 ms | 884.6 µs | 0 (0) |
| `search.countries.typo` | 3.57 ms | 11.3 µs | 472 (7) | 35.0 µs | 17.1 µs | 83 (4) | 984.9 µs | 861.8 µs | 0 (0) |
| `search.currencies.symbol` | 3.18 ms | 2.38 µs | 2,368 (18) | 9.33 µs | 53 ns | 144 (1) | 11.8 µs | 1.01 µs | 0 (0) |
| `search.currencies.text` | 2.93 ms | 13.2 µs | 192 (6) | 41.5 µs | 17.9 µs | 125 (5) | 883.3 µs | 733.4 µs | 0 (0) |
| `search.timezones.city` | 6.83 ms | 35.8 µs | 176 (6) | 74.6 µs | 38.9 µs | 157 (4) | 4.08 ms | 2.43 ms | 11 (0) |
| `search.timezones.country` | 6.76 ms | 49.5 µs | 2,288 (24) | 96.6 µs | 56.5 µs | 531 (6) | 4.12 ms | 2.72 ms | 12 (0) |
| `conformance.search` (136 rows) | 12.48 ms | 2.72 ms | 134,088 (1228) | 3.15 ms | 3.12 ms | 13,539 (429) | 105.05 ms | 101.72 ms | 119 (2) |

- **Static `.rodata` search slabs vs lazy runtime builders:** Rust pre-computes folded labels and 64-bit rune masks into static `.rodata` tables (`+692 KiB` binary delta, `0 B` init heap), avoiding Go's `2.9–6.8 ms` first-query index construction (`35–97 µs` cold in Rust) and running exact code/symbol lookups in `41–53 ns` (`1` alloc). On warm text queries, Go (`11.3–49.5 µs`) and Rust (`17.1–56.5 µs`) are close in latency while Rust allocates ~10× fewer bytes across the 136-case conformance batch (`13.5 KiB` vs `134 KiB`). Python keeps `choros.search` lazily loaded and generates standalone pre-folded tables (`743 KiB`, avoiding `_generated_names.py`).

## Names snapshot (`v1.20261229.2`, `0.4.0` candidates)

Measured with Go 1.27.5, `rustc` 1.100.1, and Python 3.15.3 on Linux amd64. Each latency is the median of 7 fresh-process trials (`python3 -B internal/crossbench.py --suite names --trials 7 --require-all`). `conformance.names` checks all 89 localized lookup cases. Python allocation figures measure retained memory per call between `tracemalloc` snapshots and exclude temporary allocations released during the loop.

### Names consumer footprint

| Consumer | Language | Artifact (B) | Delta over baseline (B) | Init (µs) | Init heap (B) |
|---|---|---:|---:|---:|---:|
| `names` | go | 2,367,648 | 1,150,976 | 0 | 0 |
| `names` | rust | 1,336,960 | 1,003,520 | 0 | 0 |
| `names` | python | 918,737 | 918,737 | 40,140 | 5,659,631 |

### Names lookup latency and heap allocations

| Case | go cold | go warm | go warm B (allocs) | rust cold | rust warm | rust warm B (allocs) | python cold | python warm | python warm B (allocs) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `names.country.fallback` | 26.2 µs | 473 ns | 117 (4) | 16.9 µs | 565 ns | 130 (10) | 26.0 µs | 3.61 µs | 0 (0) |
| `names.currency` | 21.9 µs | 387 ns | 53 (3) | 19.6 µs | 512 ns | 125 (9) | 20.8 µs | 2.49 µs | 0 (0) |
| `names.currency_symbol` | 1.94 µs | 45 ns | 0 (0) | 12.0 µs | 95 ns | 3 (1) | 5.00 µs | 266 ns | 0 (0) |
| `names.native_country` | 1.71 µs | 40 ns | 0 (0) | 6.79 µs | 77 ns | 2 (1) | 3.99 µs | 247 ns | 0 (0) |
| `conformance.names` (89 rows) | 175.3 µs | 50.3 µs | 7,264 (340) | 124.1 µs | 52.9 µs | 11,084 (810) | 407.2 µs | 289.0 µs | 0 (0) |

## Holiday snapshot (`v1.20261229.0`, `0.2.0` candidates)

Measured on the same machine (Go 1.27.5, `rustc` 1.100.1, Python 3.15.3), 7 fresh-process trials (`python3 -B internal/crossbench.py --suite holidays --trials 7 --require-all`):

### Holidays consumer footprint

| Consumer | Language | Artifact (B) | Delta over baseline (B) | Init (µs) | Init heap (B) |
|---|---|---:|---:|---:|---:|
| `holidays` | go | 2,850,976 | 1,634,304 | 0 | 0 |
| `holidays` | rust | 2,188,928 | 1,855,488 | 0 | 0 |
| `holidays` | python | 2,571,787 | 2,571,787 | 289,724 | 3,167,848 |

Non-holiday consumers (`country`, `currency`, `subdivision`, `base_all`) remained unchanged (`0 B` binary delta in Go and Rust; lazy import keeps `choros.holidays` unloaded in Python).

### Holiday latency and heap allocations

| Case | go cold | go warm | go warm B (allocs) | rust cold | rust warm | rust warm B (allocs) | python cold | python warm |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `holidays.is_holiday` | 1.93 µs | 141 ns | 0 (0) | 962 ns | 41 ns | 0 (0) | 14.2 µs | 644 ns |
| `holidays.is_business_day` | 3.91 µs | 256 ns | 0 (0) | 961 ns | 48 ns | 0 (0) | 22.8 µs | 1.36 µs |
| `holidays.business_days_between` | 6.68 µs | 1.03 µs | 0 (0) | 1.09 µs | 119 ns | 0 (0) | 36.8 µs | 3.51 µs |
| `holidays.add_business_days` | 11.6 µs | 7.22 µs | 0 (0) | 2.56 µs | 1.58 µs | 0 (0) | 58.8 µs | 30.9 µs |
| `holidays.next_holiday` | 5.52 µs | 283 ns | 0 (0) | 942 ns | 55 ns | 0 (0) | 15.6 µs | 1.07 µs |
| `conformance.holidays` | 1.89 ms | 1.87 ms | 73,891 (2735) | 308.4 µs | 278.9 µs | 0 (0) | 7.10 ms | 6.91 ms |

- **Zero-allocation holiday math in Rust:** Pre-built static `Holiday` tables, O(1) weekday bitmasks, and a `Copy` `NoCoverage` value type allow Rust to run all 2,187 `conformance.holidays` cases in **`278.9 µs` with 0 heap allocations** (6.7× faster than Go's `1.87 ms`, where Go allocates on `fmt.Errorf` error wrapping for uncovered-year paths, and 24.8× faster than Python's `6.91 ms`).

## Timezone snapshot (`v1.20261229.1`, `0.3.0` candidates)

Measured on the same machine (Go 1.27.5, `rustc` 1.100.1, Python 3.15.3), 7 fresh-process trials (`python3 -B internal/crossbench.py --suite timezone --trials 7 --require-all`):

### Timezone consumer footprint

| Consumer | Language | Artifact (B) | Delta over baseline (B) | Init (µs) | Init heap (B) |
|---|---|---:|---:|---:|---:|
| `timezone` | go | 2,064,544 | 847,872 | 0 | 0 |
| `timezone` | rust | 468,608 | 135,168 | 0 | 0 |
| `timezone` | python | 230,953 | 230,953 | 80,349 | 3,006,324 |

Non-timezone consumers (`country`, `currency`, `subdivision`, `base_all`) remained unchanged (`0 B` binary delta in Go and Rust; lazy import keeps `choros.timezone` unloaded in Python).

### Timezone latency and heap allocations

| Case | go cold | go warm | go warm B (allocs) | rust cold | rust warm | rust warm B (allocs) | python cold | python warm |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `timezone.by_id` | 103.8 µs | 197 ns | 16 (1) | 1.56 µs | 83 ns | 0 (0) | 6.96 µs | 257 ns |
| `timezone.resolve.alias` | 5.71 µs | 156 ns | 16 (1) | 2.50 µs | 100 ns | 0 (0) | 6.94 µs | 288 ns |
| `timezone.by_country` | 10.8 µs | 1.76 µs | 1,536 (17) | 851 ns | 33 ns | 0 (0) | 5.82 µs | 212 ns |
| `timezone.from_windows` | 2.84 µs | 108 ns | 0 (0) | 1.19 µs | 88 ns | 0 (0) | 6.08 µs | 411 ns |
| `timezone.to_windows` | 3.18 µs | 133 ns | 0 (0) | 2.81 µs | 106 ns | 0 (0) | 7.41 µs | 430 ns |
| `timezone.nearest` | 30.8 µs | 21.1 µs | 16 (1) | 42.0 µs | 11.4 µs | 0 (0) | 251.9 µs | 203.3 µs |
| `conformance.timezone` | 321.5 µs | 138.7 µs | 7,752 (126) | 125.1 µs | 63.7 µs | 0 (0) | 1.20 ms | 1.07 ms |

- **Zero-allocation static timezone tables in Rust:** All 312 zones, 237 legacy aliases, 141 Windows mappings, and country indexes live in static sorted `.rodata` slices (`+135 KiB` binary delta, `0 B` init heap), letting Rust run the entire `conformance.timezone` batch in **`63.7 µs` with 0 heap allocations** (2.2× faster than Go's `138.7 µs`, 16.8× faster than Python's `1.07 ms`). Go's `103.8 µs` cold `timezone.by_id` reflects lazy construction of its lowercase lookup map on the first non-canonical-case input (`"america/sao_paulo"`), whereas Rust binary-searches case-insensitively without building a runtime map.
