# Cross-language performance comparison

[internal/crossbench.py](../internal/crossbench.py) compares `choros` (Go), `choros-rs` (Rust), and `choros-py` (Python) against the same pinned `choros-data` release and conformance vectors. It uses only the Python 3 standard library and builds/runs isolated probe programs inside a temporary directory so sibling checkouts (`../choros-rs`, `../choros-py`) are never modified or locked.

## Methodology and fairness rules

1. **Pinned dataset and identical inputs:** All languages run against the same `DATA_VERSION` (`v1.20261228.3` in the baseline below) and assert identical expected outputs on every call. The `conformance.base` workload embeds all 850+ non-holiday rows from `conformance.json` directly into static in-memory tables so JSON parsing is excluded from timed lookups.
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
- **Phase 2 — Holidays and business days (`--suite holidays`, staged in harness):**
  - `holidays.is_holiday`, `holidays.is_business_day`, `holidays.business_days_between`, `holidays.add_business_days`, `holidays.next_holiday`, plus `conformance.holidays` (from `conformance.json`).
  - Active for Go today (`--langs go --suite holidays`); `crossbench.py` automatically enables Rust (`src/holidays.rs`) and Python (`src/choros/holidays.py`) once those modules land.
- **Phase 3 — Extended catalogs (future parity):**
  - `names` & `search` (cold index build vs warm ranked query, mirroring [docs/performance.md](performance.md)), `phone` (`ParseE164`, formatting), `address` (postal regex validation & rendering), `timezone`, `geo` (`SharesBorder`, `Nearest`), `group`, `locale`, `preferences`, and `travel`.

## Reproduction

With `choros`, `choros-rs`, and `choros-py` checked out side by side:

```sh
python3 -B internal/crossbench.py --trials 7 --require-all
python3 -B internal/crossbench.py --format csv > /tmp/crossbench.csv
python3 -B internal/crossbench.py --langs go --suite all
python3 -B -m unittest internal.test_crossbench
```

## Baseline snapshot (`v1.20261228.3`)

Measured on Linux amd64 (Go 1.27.5, `rustc` 1.100.1, Python 3.15.3), 5 trials:

### Footprint and package initialization

| Consumer | Language | Artifact (B) | Delta over baseline (B) | Init (µs) | Init heap (B) |
|---|---|---:|---:|---:|---:|
| `baseline` | go | 1,216,672 | 0 | 0 | 0 |
| `baseline` | rust | 333,440 | 0 | 0 | 0 |
| `baseline` | python | 0 | 0 | 0 | 0 |
| `country` | go | 2,125,984 | 909,312 | 0 | 0 |
| `country` | rust | 587,392 | 253,952 | 0 | 0 |
| `country` | python | 149,683 | 149,683 | 44,687 | 1,655,264 |
| `currency` | go | 2,027,680 | 811,008 | 0 | 0 |
| `currency` | rust | 394,880 | 61,440 | 0 | 0 |
| `currency` | python | 149,683 | 149,683 | 45,976 | 1,655,269 |
| `subdivision` | go | 2,478,240 | 1,261,568 | 0 | 0 |
| `subdivision` | rust | 1,341,056 | 1,007,616 | 0 | 0 |
| `subdivision` | python | 664,819 | 664,819 | 128,079 | 3,212,321 |
| `base_all` | go | 2,642,080 | 1,425,408 | 0 | 0 |
| `base_all` | rust | 1,627,776 | 1,294,336 | 0 | 0 |
| `base_all` | python | 664,819 | 664,819 | 128,920 | 3,212,023 |

### Lookup latency and heap allocations

| Case | go cold | go warm | go warm B (allocs) | rust cold | rust warm | rust warm B (allocs) | python cold | python warm |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `country.by_alpha2` | 5.69 µs | 259 ns | 72 (5) | 3.47 µs | 52 ns | 0 (0) | 6.26 µs | 195 ns |
| `country.by_alpha3` | 5.03 µs | 248 ns | 56 (4) | 4.40 µs | 129 ns | 0 (0) | 6.22 µs | 194 ns |
| `country.by_numeric` | 4.29 µs | 201 ns | 64 (4) | 4.34 µs | 88 ns | 0 (0) | 4.94 µs | 112 ns |
| `country.by_name.ascii` | 5.91 µs | 284 ns | 80 (5) | 20.2 µs | 14.0 µs | 1,543 (106) | 917.4 µs | 1.71 µs |
| `country.by_name.folded` | 10.5 µs | 598 ns | 104 (6) | 16.9 µs | 10.6 µs | 1,206 (79) | 902.3 µs | 2.02 µs |
| `country.miss` | 3.84 µs | 85 ns | 0 (0) | 5.56 µs | 275 ns | 0 (0) | 5.73 µs | 164 ns |
| `currency.by_code` | 4.50 µs | 154 ns | 24 (2) | 3.32 µs | 40 ns | 0 (0) | 5.98 µs | 191 ns |
| `currency.by_numeric` | 4.35 µs | 99 ns | 16 (1) | 3.58 µs | 63 ns | 0 (0) | 4.09 µs | 110 ns |
| `currency.by_name` | 6.21 µs | 251 ns | 40 (2) | 20.7 µs | 17.2 µs | 1,879 (153) | 362.0 µs | 2.23 µs |
| `subdivision.by_code` | 4.71 µs | 111 ns | 8 (1) | 5.05 µs | 115 ns | 5 (1) | 5.51 µs | 198 ns |
| `subdivision.by_country` | 6.38 µs | 866 ns | 2,304 (1) | 3.52 µs | 154 ns | 2 (1) | 6.31 µs | 196 ns |
| `subdivision.by_name.exact` | 11.1 µs | 3.09 µs | 536 (38) | 8.02 µs | 2.80 µs | 267 (28) | 85.3 µs | 35.8 µs |
| `subdivision.by_name.partial` | 17.1 µs | 8.34 µs | 1,472 (99) | 17.5 µs | 8.74 µs | 855 (78) | 164.0 µs | 112.5 µs |
| `subdivision.top_level` | 21.8 µs | 2.24 µs | 5,744 (6) | 5.06 µs | 155 ns | 2 (1) | 11.5 µs | 1.78 µs |
| `subdivision.children` | 7.17 µs | 234 ns | 320 (1) | 6.74 µs | 326 ns | 7 (2) | 5.68 µs | 184 ns |
| `subdivision.by_category` | 23.0 µs | 6.55 µs | 12,392 (64) | 6.37 µs | 1.13 µs | 343 (59) | 16.7 µs | 4.51 µs |
| `conformance.base` | 388.7 µs | 348.4 µs | 146,272 (3079) | 17.68 ms | 17.65 ms | 1,940,664 (134985) | 3.11 ms | 1.71 ms |

### Key takeaways from the baseline

- **Startup vs warm dict trade-off:** Go and Rust both initialize with **0 B heap / 0 µs** via static `.rodata` tables. Python spends ~45 ms / 1.65 MB importing `country`/`currency` (and ~128 ms / 3.21 MB when `subdivision` is loaded), which buys ~110–198 ns `O(1)` dict lookups on warm code queries.
- **Why Go wins `conformance.base` by 50× over Rust today (348 µs vs 17.65 ms):** Go precomputes static sorted folded-name index tables (`byName`), whereas `choros-rs` currently linearly scans `COUNTRIES`/`CURRENCIES` in `by_name` and heap-allocates a `fold()` `String` per candidate (~135,000 allocations across the conformance batch). Emitting static sorted `(folded_name, index)` tables in `choros-gen` (and replacing `.to_ascii_uppercase()` heap `String`s in `subdivision` with ASCII case-insensitive byte comparison + binary search on `COUNTRIES`) will eliminate all 135k Rust allocations.
- **Defensive copy cost in Go:** Go clones returned slices (`slices.Clone` on `Country`, `Currency`, and `subdivision.ByCountry`), accounting for the small per-call allocations (`72 B` on `ByAlpha2`, `2,304 B` on `subdivision.ByCountry("BR")`), whereas Rust returns zero-copy `&'static` references and `impl Iterator` views (`154–155 ns` on `by_country` and `top_level`).
