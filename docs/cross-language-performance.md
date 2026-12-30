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

## Full 15-package parity snapshot (`v1.20261230.1`, `0.9.0`)

Measured on Linux amd64 (Go 1.27.5, `rustc` 1.100.1, Python 3.15.3) with 7 fresh-process trials (`python3 -B internal/crossbench.py --suite all --trials 7 --require-all`) against `choros` `v1.20261230.1`, `choros-rs` `0.9.0`, and `choros-py` `0.9.0`. Python allocation figures measure net retained heap growth per call between `tracemalloc` snapshots.

### Consumer footprints across all 15 catalogs

| Consumer | Language | Artifact (B) | Delta over baseline (B) | Init (µs) | Init heap (B) |
|---|---|---:|---:|---:|---:|
| `baseline` | go | 1,216,672 | 0 | 0 | 0 |
| `baseline` | rust | 333,440 | 0 | 0 | 0 |
| `baseline` | python | 0 | 0 | 0 | 0 |
| `country` | go | 2,125,984 | 909,312 | 0 | 0 |
| `country` | rust | 685,696 | 352,256 | 0 | 0 |
| `country` | python | 166,785 | 166,785 | 40,106 | 3,218,274 |
| `currency` | go | 2,027,680 | 811,008 | 0 | 0 |
| `currency` | rust | 489,088 | 155,648 | 0 | 0 |
| `currency` | python | 166,785 | 166,785 | 37,785 | 3,218,174 |
| `subdivision` | go | 2,478,240 | 1,261,568 | 0 | 0 |
| `subdivision` | rust | 1,439,360 | 1,105,920 | 0 | 0 |
| `subdivision` | python | 682,156 | 682,156 | 146,472 | 4,359,014 |
| `holidays` | go | 2,850,976 | 1,634,304 | 0 | 0 |
| `holidays` | rust | 2,287,232 | 1,953,792 | 0 | 0 |
| `holidays` | python | 2,588,321 | 2,588,321 | 383,075 | 4,688,888 |
| `timezone` | go | 2,064,544 | 847,872 | 0 | 0 |
| `timezone` | rust | 562,816 | 229,376 | 0 | 0 |
| `timezone` | python | 246,215 | 246,215 | 39,811 | 3,501,873 |
| `names` | go | 2,367,648 | 1,150,976 | 0 | 0 |
| `names` | rust | 1,414,784 | 1,081,344 | 0 | 0 |
| `names` | python | 1,413,087 | 1,413,087 | 58,302 | 7,566,109 |
| `search` | go | 2,621,600 | 1,404,928 | 0 | 0 |
| `search` | rust | 1,091,200 | 757,760 | 0 | 0 |
| `search` | python | 757,629 | 757,629 | 167,065 | 5,564,012 |
| `group` | go | 2,011,296 | 794,624 | 0 | 0 |
| `group` | rust | 423,552 | 90,112 | 0 | 0 |
| `group` | python | 175,281 | 175,281 | 40,861 | 3,283,688 |
| `locale` | go | 3,063,968 | 1,847,296 | 0 | 0 |
| `locale` | rust | 1,853,056 | 1,519,616 | 0 | 0 |
| `locale` | python | 1,347,859 | 1,347,859 | 346,512 | 6,420,188 |
| `geo` | go | 2,019,488 | 802,816 | 0 | 0 |
| `geo` | rust | 382,592 | 49,152 | 0 | 0 |
| `geo` | python | 176,545 | 176,545 | 40,403 | 3,275,595 |
| `historic` | go | 2,003,104 | 786,432 | 0 | 0 |
| `historic` | rust | 374,400 | 40,960 | 0 | 0 |
| `historic` | python | 173,439 | 173,439 | 40,390 | 3,264,287 |
| `preferences` | go | 2,060,448 | 843,776 | 0 | 0 |
| `preferences` | rust | 456,320 | 122,880 | 0 | 0 |
| `preferences` | python | 269,759 | 269,759 | 55,489 | 3,310,351 |
| `travel` | go | 2,052,256 | 835,584 | 0 | 0 |
| `travel` | rust | 501,376 | 167,936 | 0 | 0 |
| `travel` | python | 362,919 | 362,919 | 74,365 | 3,469,690 |
| `phone` | go | 2,470,048 | 1,253,376 | 0 | 0 |
| `phone` | rust | 710,272 | 376,832 | 0 | 0 |
| `phone` | python | 422,264 | 422,264 | 74,565 | 3,706,628 |
| `address` | go | 2,338,976 | 1,122,304 | 0 | 0 |
| `address` | rust | 542,336 | 208,896 | 0 | 0 |
| `address` | python | 1,044,186 | 1,044,186 | 211,931 | 4,887,348 |
| `base_all` | go | 2,642,080 | 1,425,408 | 0 | 0 |
| `base_all` | rust | 1,730,176 | 1,396,736 | 0 | 0 |
| `base_all` | python | 682,156 | 682,156 | 145,419 | 4,359,140 |
| `all_catalogs` | go | 6,783,136 | 5,566,464 | 0 | 0 |
| `all_catalogs` | rust | 8,492,672 | 8,159,232 | 0 | 0 |
| `all_catalogs` | python | 8,141,467 | 8,141,467 | 1,244,744 | 22,749,994 |

### Extended catalog lookup latency and heap allocations (`0.6.0`–`0.9.0`)

| Case | go cold | go warm | go warm B (allocs) | rust cold | rust warm | rust warm B (allocs) | python cold | python warm | python warm B (allocs) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `group.by_code` | 10.2 µs | 396 ns | 448 (1) | 7.74 µs | 16 ns | 0 (0) | 5.15 µs | 216 ns | 0 (0) |
| `group.by_country` | 25.3 µs | 3.50 µs | 4,048 (5) | 1.82 µs | 28 ns | 0 (0) | 4.12 µs | 187 ns | 0 (0) |
| `locale.by_language` | 6.75 µs | 346 ns | 160 (1) | 9.93 µs | 409 ns | 3 (1) | 6.80 µs | 326 ns | 0 (0) |
| `locale.parse_bcp47.maximize` | 10.3 µs | 642 ns | 32 (4) | 27.4 µs | 707 ns | 55 (15) | 38.3 µs | 5.84 µs | 0 (0) |
| `locale.match_accept_language` | 28.6 µs | 4.11 µs | 1,472 (16) | 41.6 µs | 3.39 µs | 1,188 (65) | 98.1 µs | 33.3 µs | 0 (0) |
| `geo.shares_border` | 7.72 µs | 110 ns | 0 (0) | 4.91 µs | 49 ns | 0 (0) | 5.72 µs | 332 ns | 0 (0) |
| `geo.distance_km` | 13.8 µs | 470 ns | 112 (7) | 17.8 µs | 111 ns | 0 (0) | 33.7 µs | 1.22 µs | 0 (0) |
| `geo.nearest` | 96.2 µs | 16.9 µs | 64 (4) | 43.9 µs | 9.23 µs | 0 (0) | 276.6 µs | 159.4 µs | 0 (0) |
| `historic.by_code` | 16.8 µs | 270 ns | 240 (1) | 4.03 µs | 22 ns | 0 (0) | 4.84 µs | 250 ns | 0 (0) |
| `historic.by_successor` | 9.92 µs | 195 ns | 144 (2) | 3.89 µs | 21 ns | 0 (0) | 5.11 µs | 232 ns | 0 (0) |
| `preferences.by_country` | 2.12 µs | 51 ns | 0 (0) | 4.55 µs | 31 ns | 0 (0) | 3.43 µs | 239 ns | 0 (0) |
| `preferences.add_business_days` | 4.73 µs | 163 ns | 0 (0) | 4.28 µs | 67 ns | 0 (0) | 29.2 µs | 1.88 µs | 0 (0) |
| `travel.by_country` | 4.66 µs | 145 ns | 64 (2) | 1.74 µs | 33 ns | 0 (0) | 3.38 µs | 248 ns | 0 (0) |
| `travel.is_emergency_number` | 58.3 µs | 263 ns | 40 (2) | 13.1 µs | 173 ns | 0 (0) | 143.9 µs | 998 ns | 0 (0) |
| `phone.validate_e164` | 212.1 µs | 2.27 µs | 568 (10) | 34.1 µs | 1.28 µs | 404 (6) | 762.6 µs | 5.63 µs | 0 (0) |
| `phone.parse_e164` | 234.3 µs | 2.28 µs | 568 (10) | 36.9 µs | 1.30 µs | 407 (6) | 915.1 µs | 6.36 µs | 0 (0) |
| `phone.format_national` | 298.2 µs | 1.95 µs | 240 (8) | 36.8 µs | 1.55 µs | 82 (9) | 843.5 µs | 6.00 µs | 0 (0) |
| `phone.format_dialing` | 150.7 µs | 500 ns | 128 (3) | 23.0 µs | 206 ns | 29 (3) | 295.4 µs | 2.42 µs | 0 (0) |
| `address.validate_postal_code` | 193.5 µs | 918 ns | 456 (2) | 21.1 µs | 3.79 µs | 8 (1) | 777.6 µs | 1.00 µs | 0 (0) |
| `address.validate_subdivision_postal_code` | 80.8 µs | 4.63 µs | 608 (42) | 32.9 µs | 3.71 µs | 332 (55) | 281.6 µs | 14.5 µs | 0 (0) |
| `address.render` | 14.8 µs | 595 ns | 184 (7) | 23.9 µs | 427 ns | 351 (14) | 31.7 µs | 3.44 µs | 0 (0) |
| `address.validate` | 77.1 µs | 1.07 µs | 93 (4) | 22.9 µs | 867 ns | 28 (11) | 319.3 µs | 4.97 µs | 0 (0) |
| `search.languages` | 12.01 ms | 58.7 µs | 1,312 (8) | 118.3 µs | 51.8 µs | 221 (5) | 230.06 ms | 7.38 ms | 5 (0) |
| `search.scripts` | 2.84 ms | 8.34 µs | 200 (4) | 52.0 µs | 14.0 µs | 89 (4) | 221.09 ms | 615.9 µs | 5 (0) |
| `search.groups` | 16.9 µs | 267 ns | 168 (3) | 9.85 µs | 37 ns | 8 (1) | 158.29 ms | 1.81 µs | 0 (0) |
| `search.subdivisions.text` | 3.61 ms | 41.5 µs | 112 (4) | 102.0 µs | 63.4 µs | 80 (4) | 42.13 ms | 1.57 ms | 6 (0) |
| `search.subdivisions.country` | 20.6 µs | 350 ns | 80 (1) | 23.2 µs | 239 ns | 106 (4) | 42.56 ms | 2.88 µs | 0 (0) |

### Key takeaways from the `0.9.0` full-parity snapshot

- **Per-module dead-code elimination vs full-library footprint:** Individual Rust consumers stay tiny (`+40 KiB` for `historic`, `+48 KiB` for `geo`, `+88 KiB` for `group`, `+120 KiB` for `preferences`, `+164 KiB` for `travel`, `+204 KiB` for `address`, `+368 KiB` for `phone`) with `0 µs / 0 B` init. Importing all 15 catalogs together (`all_catalogs`) produces a `6.78 MB` Go binary (`+5.57 MB` delta), an `8.49 MB` Rust binary (`+8.16 MB` delta, including static pre-folded `.rodata` search slabs for all 7 search domains), and `8.14 MB` of Python source (`1.24 s` / `22.75 MB` retained heap only if every lazy module is eagerly loaded).
- **Zero-dependency Rust matcher (`travel`, `phone`, `address`):** `choros-rs`'s shared zero-allocation backtracking matcher (`src/pattern.rs`, validated at generation time by `choros-gen`) eliminates cold regex compilation (`13–37 µs` cold vs `58–298 µs` in Go and `144–915 µs` in Python) and outperforms Go on warm `travel.is_emergency_number` (`173 ns` / `0 B` vs `263 ns`) and all four `phone.*` benchmarks (`206 ns–1.55 µs` vs `500 ns–2.28 µs`). On large alternation postal regexes like GB (`address.validate_postal_code`), Go's cached RE2 DFA (`918 ns`) and Python's C `re` engine (`1.00 µs`) win warm throughput against Rust's backtracking matcher (`3.79 µs`), while Rust stays `9×` faster cold (`21.1 µs` vs `193.5 µs`).
- **Static `.rodata` search slabs vs lazy builders (`languages`, `scripts`, `subdivisions`):** Rust's pre-folded `.rodata` tables avoid Go's first-query index build (`118 µs` vs `12.01 ms` cold on `search.languages` — **101× faster cold**; `102 µs` vs `3.61 ms` on `search.subdivisions.text` — **35× faster cold**) and keep `search.groups` at `37 ns` warm. Python's separate lazy `_generated_search_locales.py` and `_generated_search_subdivisions.py` modules keep `import choros` (`167 KB`) and `search.countries` (`758 KB`) light while paying a one-time `42–230 ms` lazy load when language/subdivision search is first invoked.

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
