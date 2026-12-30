#!/usr/bin/env python3
"""Cross-language footprint and lookup benchmark for choros (Go, Rust, Python).

Runs strictly out-of-tree in a temporary directory so sibling checkouts of
choros-rs and choros-py remain completely untouched (no target/ locks, no .pyc
files). Defaults to the shared base catalog suite (country, currency,
subdivision, plus the full non-holiday conformance batch); holidays, timezone,
and localized names are staged behind their --suite options / --suite all.
"""

from __future__ import annotations

import argparse
import csv
from dataclasses import dataclass
import io
import json
import os
from pathlib import Path
import re
from statistics import median
import subprocess
import sys
from tempfile import TemporaryDirectory

MODULE_DECL = re.compile(r"^module\s+(\S+)\s*$", re.M)


@dataclass(frozen=True)
class Case:
    name: str
    suite: str
    warm_iters: int
    arg1: str
    arg2: str
    go_expr: str
    rs_expr: str
    py_expr: str


BASE_CASES: tuple[Case, ...] = (
    Case(
        name="country.by_alpha2",
        suite="base",
        warm_iters=50_000,
        arg1="br",
        arg2="",
        go_expr='c, ok := choros.ByAlpha2(choros.Alpha2(a)); return ok && c.Alpha2 == "BR"',
        rs_expr='matches!(choros::country::by_alpha2(a), Some(c) if c.alpha2 == "BR")',
        py_expr='(c := country.by_alpha2(a)) is not None and c.alpha2 == "BR"',
    ),
    Case(
        name="country.by_alpha3",
        suite="base",
        warm_iters=50_000,
        arg1="jpn",
        arg2="",
        go_expr='c, ok := choros.ByAlpha3(choros.Alpha3(a)); return ok && c.Alpha2 == "JP"',
        rs_expr='matches!(choros::country::by_alpha3(a), Some(c) if c.alpha2 == "JP")',
        py_expr='(c := country.by_alpha3(a)) is not None and c.alpha2 == "JP"',
    ),
    Case(
        name="country.by_numeric",
        suite="base",
        warm_iters=50_000,
        arg1="076",
        arg2="",
        go_expr='c, ok := choros.ByNumeric(choros.Numeric(a)); return ok && c.Alpha2 == "BR"',
        rs_expr='matches!(choros::country::by_numeric(a), Some(c) if c.alpha2 == "BR")',
        py_expr='(c := country.by_numeric(a)) is not None and c.alpha2 == "BR"',
    ),
    Case(
        name="country.by_name.ascii",
        suite="base",
        warm_iters=5_000,
        arg1="Czech Republic",
        arg2="",
        go_expr='c, ok := choros.ByName(a); return ok && c.Alpha2 == "CZ"',
        rs_expr='matches!(choros::country::by_name(a), Some(c) if c.alpha2 == "CZ")',
        py_expr='(c := country.by_name(a)) is not None and c.alpha2 == "CZ"',
    ),
    Case(
        name="country.by_name.folded",
        suite="base",
        warm_iters=5_000,
        arg1="Côte d’Ivoire",
        arg2="",
        go_expr='c, ok := choros.ByName(a); return ok && c.Alpha2 == "CI"',
        rs_expr='matches!(choros::country::by_name(a), Some(c) if c.alpha2 == "CI")',
        py_expr='(c := country.by_name(a)) is not None and c.alpha2 == "CI"',
    ),
    Case(
        name="country.miss",
        suite="base",
        warm_iters=50_000,
        arg1="ZZ",
        arg2="",
        go_expr="_, ok := choros.ByAlpha2(choros.Alpha2(a)); return !ok",
        rs_expr="choros::country::by_alpha2(a).is_none()",
        py_expr="country.by_alpha2(a) is None",
    ),
    Case(
        name="currency.by_code",
        suite="base",
        warm_iters=50_000,
        arg1="brl",
        arg2="",
        go_expr='c, ok := currency.ByCode(currency.Code(a)); return ok && c.Code == "BRL"',
        rs_expr='matches!(choros::currency::by_code(a), Some(c) if c.code == "BRL")',
        py_expr='(c := currency.by_code(a)) is not None and c.code == "BRL"',
    ),
    Case(
        name="currency.by_numeric",
        suite="base",
        warm_iters=50_000,
        arg1="986",
        arg2="",
        go_expr='c, ok := currency.ByNumeric(a); return ok && c.Code == "BRL"',
        rs_expr='matches!(choros::currency::by_numeric(a), Some(c) if c.code == "BRL")',
        py_expr='(c := currency.by_numeric(a)) is not None and c.code == "BRL"',
    ),
    Case(
        name="currency.by_name",
        suite="base",
        warm_iters=5_000,
        arg1="Bolívar Soberano",
        arg2="",
        go_expr='c, ok := currency.ByName(a); return ok && c.Code == "VES"',
        rs_expr='matches!(choros::currency::by_name(a), Some(c) if c.code == "VES")',
        py_expr='(c := currency.by_name(a)) is not None and c.code == "VES"',
    ),
    Case(
        name="subdivision.by_code",
        suite="base",
        warm_iters=50_000,
        arg1="br-sp",
        arg2="",
        go_expr='s, ok := subdivision.ByCode(subdivision.Code(a)); return ok && s.Code == "BR-SP"',
        rs_expr='matches!(choros::subdivision::by_code(a), Some(s) if s.code == "BR-SP")',
        py_expr='(s := subdivision.by_code(a)) is not None and s.code == "BR-SP"',
    ),
    Case(
        name="subdivision.by_country",
        suite="base",
        warm_iters=20_000,
        arg1="BR",
        arg2="",
        go_expr="return len(subdivision.ByCountry(choros.Alpha2(a))) == 27",
        rs_expr="choros::subdivision::by_country(a).len() == 27",
        py_expr="len(subdivision.by_country(a)) == 27",
    ),
    Case(
        name="subdivision.by_name.exact",
        suite="base",
        warm_iters=10_000,
        arg1="BR",
        arg2="Sao Paulo",
        go_expr='s, ok := subdivision.ByName(choros.Alpha2(a), b); return ok && s.Code == "BR-SP"',
        rs_expr='matches!(choros::subdivision::by_name(a, b), Some(s) if s.code == "BR-SP")',
        py_expr='(s := subdivision.by_name(a, b)) is not None and s.code == "BR-SP"',
    ),
    Case(
        name="subdivision.by_name.partial",
        suite="base",
        warm_iters=5_000,
        arg1="ES",
        arg2="Cataluña",
        go_expr='s, ok := subdivision.ByName(choros.Alpha2(a), b); return ok && s.Code == "ES-CT"',
        rs_expr='matches!(choros::subdivision::by_name(a, b), Some(s) if s.code == "ES-CT")',
        py_expr='(s := subdivision.by_name(a, b)) is not None and s.code == "ES-CT"',
    ),
    Case(
        name="subdivision.top_level",
        suite="base",
        warm_iters=10_000,
        arg1="ES",
        arg2="",
        go_expr="return len(subdivision.TopLevel(choros.Alpha2(a))) > 0",
        rs_expr="choros::subdivision::top_level(a).count() > 0",
        py_expr="len(subdivision.top_level(a)) > 0",
    ),
    Case(
        name="subdivision.children",
        suite="base",
        warm_iters=20_000,
        arg1="ES-CT",
        arg2="",
        go_expr="return len(subdivision.Children(subdivision.Code(a))) == 4",
        rs_expr="choros::subdivision::children(a).count() == 4",
        py_expr="len(subdivision.children(a)) == 4",
    ),
    Case(
        name="subdivision.by_category",
        suite="base",
        warm_iters=10_000,
        arg1="US",
        arg2="state",
        go_expr="return len(subdivision.ByCategory(choros.Alpha2(a), b)) == 50",
        rs_expr="choros::subdivision::by_category(a, b).count() == 50",
        py_expr="len(subdivision.by_category(a, b)) == 50",
    ),
    Case(
        name="conformance.base",
        suite="base",
        warm_iters=250,
        arg1="",
        arg2="",
        go_expr="return runConformance()",
        rs_expr="run_conformance()",
        py_expr="run_conformance()",
    ),
)

# Phase 2 holiday cases: active across Go, Rust, and Python (auto-skipped for
# checkouts that do not yet ship a holidays module).
HOLIDAY_CASES: tuple[Case, ...] = (
    Case(
        name="holidays.is_holiday",
        suite="holidays",
        warm_iters=20_000,
        arg1="BR",
        arg2="",
        go_expr="return holidays.ForCountry(choros.Alpha2(a)).IsHoliday(day(2026, 1, 1))",
        rs_expr="choros::holidays::for_country(a).is_holiday(day(2026, 1, 1))",
        py_expr="holidays.for_country(a).is_holiday(day(2026, 1, 1))",
    ),
    Case(
        name="holidays.is_business_day",
        suite="holidays",
        warm_iters=20_000,
        arg1="BR",
        arg2="",
        go_expr="got, err := holidays.ForCountry(choros.Alpha2(a)).IsBusinessDay(day(2026, 4, 21)); return err == nil && !got",
        rs_expr="matches!(choros::holidays::for_country(a).is_business_day(day(2026, 4, 21)), Ok(false))",
        py_expr="not holidays.for_country(a).is_business_day(day(2026, 4, 21))",
    ),
    Case(
        name="holidays.business_days_between",
        suite="holidays",
        warm_iters=10_000,
        arg1="BR",
        arg2="",
        go_expr="n, err := holidays.ForCountry(choros.Alpha2(a)).BusinessDaysBetween(day(2026, 1, 1), day(2027, 1, 1)); return err == nil && n > 240",
        rs_expr="matches!(choros::holidays::for_country(a).business_days_between(day(2026, 1, 1), day(2027, 1, 1)), Ok(n) if n > 240)",
        py_expr="holidays.for_country(a).business_days_between(day(2026, 1, 1), day(2027, 1, 1)) > 240",
    ),
    Case(
        name="holidays.add_business_days",
        suite="holidays",
        warm_iters=5_000,
        arg1="US",
        arg2="",
        go_expr="d, err := holidays.ForCountry(choros.Alpha2(a)).AddBusinessDays(day(2026, 6, 15), 30); return err == nil && !d.IsZero()",
        rs_expr="choros::holidays::for_country(a).add_business_days(day(2026, 6, 15), 30).is_ok()",
        py_expr="holidays.for_country(a).add_business_days(day(2026, 6, 15), 30) is not None",
    ),
    Case(
        name="holidays.next_holiday",
        suite="holidays",
        warm_iters=10_000,
        arg1="DE-BY",
        arg2="",
        go_expr="_, found := holidays.ForSubdivision(subdivision.Code(a)).NextHoliday(day(2026, 6, 15)); return found",
        rs_expr="choros::holidays::for_subdivision(a).next_holiday(day(2026, 6, 15)).is_ok()",
        py_expr="holidays.for_subdivision(a).next_holiday(day(2026, 6, 15)) is not None",
    ),
    Case(
        name="conformance.holidays",
        suite="holidays",
        warm_iters=100,
        arg1="",
        arg2="",
        go_expr="return runHolidayConformance()",
        rs_expr="run_holiday_conformance()",
        py_expr="run_holiday_conformance()",
    ),
)

# Phase 3 timezone cases: active across Go, Rust, and Python (auto-skipped for
# checkouts that do not yet ship a timezone module).
TIMEZONE_CASES: tuple[Case, ...] = (
    Case(
        name="timezone.by_id",
        suite="timezone",
        warm_iters=50_000,
        arg1="america/sao_paulo",
        arg2="",
        go_expr='z, ok := timezone.ByID(timezone.ID(a)); return ok && z.ID == "America/Sao_Paulo"',
        rs_expr='matches!(choros::timezone::by_id(a), Some(z) if z.id == "America/Sao_Paulo")',
        py_expr='(z := timezone.by_id(a)) is not None and z.id == "America/Sao_Paulo"',
    ),
    Case(
        name="timezone.resolve.alias",
        suite="timezone",
        warm_iters=50_000,
        arg1="Asia/Calcutta",
        arg2="",
        go_expr='z, ok := timezone.Resolve(a); return ok && z.ID == "Asia/Kolkata"',
        rs_expr='matches!(choros::timezone::resolve(a), Some(z) if z.id == "Asia/Kolkata")',
        py_expr='(z := timezone.resolve(a)) is not None and z.id == "Asia/Kolkata"',
    ),
    Case(
        name="timezone.by_country",
        suite="timezone",
        warm_iters=20_000,
        arg1="BR",
        arg2="",
        go_expr="return len(timezone.ByCountry(choros.Alpha2(a))) >= 10",
        rs_expr="choros::timezone::by_country(a).count() >= 10",
        py_expr="len(timezone.by_country(a)) >= 10",
    ),
    Case(
        name="timezone.from_windows",
        suite="timezone",
        warm_iters=50_000,
        arg1="Eastern Standard Time",
        arg2="CA",
        go_expr='id, ok := timezone.FromWindows(a, choros.Alpha2(b)); return ok && id == "America/Toronto"',
        rs_expr='choros::timezone::from_windows(a, Some(b)) == Some("America/Toronto")',
        py_expr='timezone.from_windows(a, b) == "America/Toronto"',
    ),
    Case(
        name="timezone.to_windows",
        suite="timezone",
        warm_iters=50_000,
        arg1="Asia/Calcutta",
        arg2="",
        go_expr='w, ok := timezone.ToWindows(timezone.ID(a)); return ok && w == "India Standard Time"',
        rs_expr='choros::timezone::to_windows(a) == Some("India Standard Time")',
        py_expr='timezone.to_windows(a) == "India Standard Time"',
    ),
    Case(
        name="timezone.nearest",
        suite="timezone",
        warm_iters=5_000,
        arg1="",
        arg2="",
        go_expr='z, _ := timezone.Nearest(choros.Coordinates{Latitude: -23.5505, Longitude: -46.6333}); return z.ID == "America/Sao_Paulo"',
        rs_expr='matches!(choros::timezone::nearest(choros::Coordinates { latitude: -23.5505, longitude: -46.6333 }), Some((z, _)) if z.id == "America/Sao_Paulo")',
        py_expr='(r := timezone.nearest(Coordinates(latitude=-23.5505, longitude=-46.6333))) is not None and r[0].id == "America/Sao_Paulo"',
    ),
    Case(
        name="conformance.timezone",
        suite="timezone",
        warm_iters=1_000,
        arg1="",
        arg2="",
        go_expr="return runTimezoneConformance()",
        rs_expr="run_timezone_conformance()",
        py_expr="run_timezone_conformance()",
    ),
)

NAMES_CASES: tuple[Case, ...] = (
    Case("names.country.fallback", "names", 10_000, "SA", "es-CO",
         'v, ok := names.Country(choros.Alpha2(a), b); return ok && v == "Arabia Saudita"',
         'choros::names::country(a, b) == Some("Arabia Saudita")',
         'names.country(a, b) == "Arabia Saudita"'),
    Case("names.currency", "names", 10_000, "USD", "pt-BR",
         'v, ok := names.Currency(currency.Code(a), b); return ok && v == "Dólar americano"',
         'choros::names::currency(a, b) == Some("Dólar americano")',
         'names.currency(a, b) == "Dólar americano"'),
    Case("names.currency_symbol", "names", 10_000, "USD", "en",
         'v, ok := names.CurrencySymbol(currency.Code(a), b); return ok && v == "$"',
         'choros::names::currency_symbol(a, b) == Some("$")',
         'names.currency_symbol(a, b) == "$"'),
    Case("names.native_country", "names", 10_000, "BR", "",
         'v, ok := names.NativeCountry(choros.Alpha2(a)); return ok && v == "Brasil"',
         'choros::names::native_country(a) == Some("Brasil")',
         'names.native_country(a) == "Brasil"'),
    Case("conformance.names", "names", 100, "", "", "return runNamesConformance()",
         "run_names_conformance()", "run_names_conformance()"),
)

NAMES_CONFORMANCE_OPS: dict[str, int] = {
    "names.country": 0,
    "names.country_short": 1,
    "names.region": 2,
    "names.currency": 3,
    "names.currency_symbol": 4,
    "names.timezone_city": 5,
    "names.native_country": 6,
}

SEARCH_CASES: tuple[Case, ...] = (
    Case(
        "search.countries.code",
        "search",
        20_000,
        "BR",
        "",
        'r := search.Countries(a); return len(r) == 1 && r[0].Alpha2 == "BR"',
        'let r = choros::search::countries(a); r.len() == 1 && r[0].alpha2 == "BR"',
        '(r := search.countries(a)) and len(r) == 1 and r[0].alpha2 == "BR"',
    ),
    Case(
        "search.countries.exact",
        "search",
        1_000,
        "Brasil",
        "",
        'r := search.Countries(a); return len(r) == 1 && r[0].Alpha2 == "BR"',
        'let r = choros::search::countries(a); r.len() == 1 && r[0].alpha2 == "BR"',
        '(r := search.countries(a)) and len(r) == 1 and r[0].alpha2 == "BR"',
    ),
    Case(
        "search.countries.prefix",
        "search",
        1_000,
        "guinea",
        "",
        'r := search.Countries(a); return len(r) == 4 && r[0].Alpha2 == "GN"',
        'let r = choros::search::countries(a); r.len() == 4 && r[0].alpha2 == "GN"',
        '(r := search.countries(a)) and len(r) == 4 and r[0].alpha2 == "GN"',
    ),
    Case(
        "search.countries.typo",
        "search",
        1_000,
        "Brazli",
        "",
        'r := search.Countries(a); return len(r) == 1 && r[0].Alpha2 == "BR"',
        'let r = choros::search::countries(a); r.len() == 1 && r[0].alpha2 == "BR"',
        '(r := search.countries(a)) and len(r) == 1 and r[0].alpha2 == "BR"',
    ),
    Case(
        "search.currencies.symbol",
        "search",
        10_000,
        "$",
        "",
        'r := search.Currencies(a); return len(r) > 0 && r[0].Code == "USD"',
        'let r = choros::search::currencies(a); !r.is_empty() && r[0].code == "USD"',
        '(r := search.currencies(a)) and r[0].code == "USD"',
    ),
    Case(
        "search.currencies.text",
        "search",
        1_000,
        "Real brasileiro",
        "",
        'r := search.Currencies(a); return len(r) == 1 && r[0].Code == "BRL"',
        'let r = choros::search::currencies(a); r.len() == 1 && r[0].code == "BRL"',
        '(r := search.currencies(a)) and len(r) == 1 and r[0].code == "BRL"',
    ),
    Case(
        "search.timezones.city",
        "search",
        1_000,
        "São Paulo",
        "",
        'r := search.Timezones(a); return len(r) == 1 && r[0].ID == "America/Sao_Paulo"',
        'let r = choros::search::timezones(a); r.len() == 1 && r[0].id == "America/Sao_Paulo"',
        '(r := search.timezones(a)) and len(r) == 1 and r[0].id == "America/Sao_Paulo"',
    ),
    Case(
        "search.timezones.country",
        "search",
        1_000,
        "Brasil",
        "",
        'r := search.Timezones(a); return len(r) > 0 && r[0].ID == "America/Araguaina"',
        'let r = choros::search::timezones(a); !r.is_empty() && r[0].id == "America/Araguaina"',
        '(r := search.timezones(a)) and r[0].id == "America/Araguaina"',
    ),
    Case(
        "conformance.search",
        "search",
        25,
        "",
        "",
        "return runSearchConformance()",
        "run_search_conformance()",
        "run_search_conformance()",
    ),
)

SEARCH_CONFORMANCE_OPS: dict[str, int] = {
    "search.countries": 0,
    "search.currencies": 1,
    "search.timezones": 2,
}

# Phase 6 extended catalog cases: covers 0.6.0–0.9.0 parity modules (group,
# locale, geo, historic, preferences, travel, phone, address) plus extended
# search catalogs (languages, scripts, groups, subdivisions).
EXTENDED_CASES: tuple[Case, ...] = (
    Case(
        "group.by_code",
        "extended",
        20_000,
        "EU",
        "",
        'g, ok := group.ByCode(group.Code(a)); return ok && len(g.Members) == 27',
        'matches!(choros::group::by_code(a), Some(g) if g.members.len() == 27)',
        '(g := group.by_code(a)) is not None and len(g.members) == 27',
    ),
    Case(
        "group.by_country",
        "extended",
        10_000,
        "BR",
        "",
        'return len(group.ByCountry(choros.Alpha2(a))) > 0',
        'choros::group::by_country(a).count() > 0',
        'len(group.by_country(a)) > 0',
    ),
    Case(
        "locale.by_language",
        "extended",
        20_000,
        "por",
        "",
        'l, ok := locale.ByLanguage(locale.LanguageCode(a)); return ok && l.Code == "pt"',
        'matches!(choros::locale::by_language(a), Some(l) if l.code == "pt")',
        '(l := locale.by_language(a)) is not None and l.code == "pt"',
    ),
    Case(
        "locale.parse_bcp47.maximize",
        "extended",
        5_000,
        "pt-BR",
        "",
        't, err := locale.ParseBCP47(a); return err == nil && t.Maximize().String() == "pt-Latn-BR"',
        'choros::locale::parse_bcp47(a).map(|t| t.maximize().to_string()).as_deref() == Ok("pt-Latn-BR")',
        'str(locale.parse_bcp47(a).maximize()) == "pt-Latn-BR"',
    ),
    Case(
        "locale.match_accept_language",
        "extended",
        5_000,
        "pt-BR,pt;q=0.9,en-US;q=0.8",
        "",
        't, ok := locale.MatchAcceptLanguage(a, acceptSupported); return ok && t.String() == "pt-BR"',
        'choros::locale::match_accept_language(a, accept_supported()).is_some_and(|t| t.to_string() == "pt-BR")',
        '(t := locale.match_accept_language(a, ACCEPT_SUPPORTED)) is not None and str(t) == "pt-BR"',
    ),
    Case(
        "geo.shares_border",
        "extended",
        50_000,
        "BR",
        "AR",
        "return geo.SharesBorder(choros.Alpha2(a), choros.Alpha2(b))",
        "choros::geo::shares_border(a, b)",
        "geo.shares_border(a, b)",
    ),
    Case(
        "geo.distance_km",
        "extended",
        20_000,
        "BR",
        "JP",
        "d, ok := geo.DistanceKm(choros.Alpha2(a), choros.Alpha2(b)); return ok && d > 18000",
        "choros::geo::distance_km(a, b).is_some_and(|d| d > 18000.0)",
        "(d := geo.distance_km(a, b)) is not None and d > 18000.0",
    ),
    Case(
        "geo.nearest",
        "extended",
        2_000,
        "",
        "",
        'c, d := geo.Nearest(choros.Coordinates{Latitude: -23.5505, Longitude: -46.6333}); return c.Alpha2 == "BR" && d < 50',
        'matches!(choros::geo::nearest(choros::Coordinates { latitude: -23.5505, longitude: -46.6333 }), Some((c, d)) if c.alpha2 == "BR" && d < 50.0)',
        '(r := geo.nearest(Coordinates(-23.5505, -46.6333))) is not None and r[0].alpha2 == "BR" and r[1] < 50.0',
    ),
    Case(
        "historic.by_code",
        "extended",
        50_000,
        "SUHH",
        "",
        'h, ok := historic.ByCode(historic.Code(a)); return ok && h.Code == "SUHH"',
        'matches!(choros::historic::by_code(a), Some(h) if h.code == "SUHH")',
        '(h := historic.by_code(a)) is not None and h.code == "SUHH"',
    ),
    Case(
        "historic.by_successor",
        "extended",
        20_000,
        "DE",
        "",
        "return len(historic.BySuccessor(choros.Alpha2(a))) > 0",
        "choros::historic::by_successor(a).count() > 0",
        "len(historic.by_successor(a)) > 0",
    ),
    Case(
        "preferences.by_country",
        "extended",
        50_000,
        "BR",
        "",
        'p, ok := preferences.ByCountry(choros.Alpha2(a)); return ok && p.Country == "BR"',
        'matches!(choros::preferences::by_country(a), Some(p) if p.country == "BR")',
        '(p := preferences.by_country(a)) is not None and p.country == "BR"',
    ),
    Case(
        "preferences.add_business_days",
        "extended",
        5_000,
        "SA",
        "",
        "d := preferences.AddBusinessDays(choros.Alpha2(a), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 10); return d.Year() == 2026 && d.Month() == 1 && d.Day() == 15",
        "let d = choros::preferences::add_business_days(a, day(2026, 1, 1), 10); d.year() == 2026 && d.month() == 1 && d.day() == 15",
        "preferences.add_business_days(a, day(2026, 1, 1), 10) == day(2026, 1, 15)",
    ),
    Case(
        "travel.by_country",
        "extended",
        50_000,
        "JP",
        "",
        't, ok := travel.ByCountry(choros.Alpha2(a)); return ok && t.Country == "JP"',
        'matches!(choros::travel::by_country(a), Some(t) if t.country == "JP")',
        '(t := travel.by_country(a)) is not None and t.country == "JP"',
    ),
    Case(
        "travel.is_emergency_number",
        "extended",
        20_000,
        "BR",
        "190",
        "return travel.IsEmergencyNumber(choros.Alpha2(a), b)",
        "choros::travel::is_emergency_number(a, b)",
        "travel.is_emergency_number(a, b)",
    ),
    Case(
        "phone.validate_e164",
        "extended",
        5_000,
        "+5511961234567",
        "",
        "return phone.ValidateE164(a)",
        "choros::phone::validate_e164(a)",
        "phone.validate_e164(a)",
    ),
    Case(
        "phone.parse_e164",
        "extended",
        5_000,
        "+55 11 96123-4567",
        "",
        'n, err := phone.ParseE164(a); return err == nil && n.Country == "BR" && n.Type == "mobile"',
        'matches!(choros::phone::parse_e164(a), Ok(n) if n.country == "BR" && n.number_type.as_str() == "mobile")',
        '(n := phone.parse_e164(a)).country == "BR" and n.type == "mobile"',
    ),
    Case(
        "phone.format_national",
        "extended",
        5_000,
        "BR",
        "11961234567",
        's, ok := phone.FormatNational(choros.Alpha2(a), b); return ok && s == "(11) 96123-4567"',
        'choros::phone::format_national(a, b).as_deref() == Some("(11) 96123-4567")',
        'phone.format_national(a, b) == "(11) 96123-4567"',
    ),
    Case(
        "phone.format_dialing",
        "extended",
        5_000,
        "US",
        "11 96123-4567",
        's, ok := phone.FormatDialing(choros.Alpha2(a), "BR", b); return ok && s == "0115511961234567"',
        'choros::phone::format_dialing(a, "BR", b).as_deref() == Some("0115511961234567")',
        'phone.format_dialing(a, "BR", b) == "0115511961234567"',
    ),
    Case(
        "address.validate_postal_code",
        "extended",
        5_000,
        "GB",
        " sw1a 1aa ",
        "return address.ValidatePostalCode(choros.Alpha2(a), b)",
        "choros::address::validate_postal_code(a, b)",
        "address.validate_postal_code(a, b)",
    ),
    Case(
        "address.validate_subdivision_postal_code",
        "extended",
        5_000,
        "BR",
        "13000-000",
        'return address.ValidateSubdivisionPostalCode(choros.Alpha2(a), "São Paulo", b)',
        'choros::address::validate_subdivision_postal_code(a, "São Paulo", b)',
        'address.validate_subdivision_postal_code(a, "São Paulo", b)',
    ),
    Case(
        "address.render",
        "extended",
        5_000,
        "US",
        "",
        'lines := address.Render(choros.Alpha2(a), usAddrInput); return len(lines) == 3 && lines[2] == "MOUNTAIN VIEW, CA 94043"',
        'let lines = choros::address::render(a, &US_ADDR_INPUT); lines.len() == 3 && lines[2] == "MOUNTAIN VIEW, CA 94043"',
        'len(lines := address.render(a, US_ADDR_INPUT)) == 3 and lines[2] == "MOUNTAIN VIEW, CA 94043"',
    ),
    Case(
        "address.validate",
        "extended",
        5_000,
        "US",
        "",
        "return len(address.Validate(choros.Alpha2(a), usAddrInput)) == 0",
        "choros::address::validate(a, &US_ADDR_INPUT).is_empty()",
        "len(address.validate(a, US_ADDR_INPUT)) == 0",
    ),
    Case(
        "search.languages",
        "extended",
        500,
        "Português",
        "",
        'r := search.Languages(a); return len(r) > 0 && r[0].Code == "pt"',
        'let r = choros::search::languages(a); !r.is_empty() && r[0].code == "pt"',
        '(r := search.languages(a)) and r[0].code == "pt"',
    ),
    Case(
        "search.scripts",
        "extended",
        2_000,
        "Cyrillic",
        "",
        'r := search.Scripts(a); return len(r) > 0 && r[0].Code == "Cyrl"',
        'let r = choros::search::scripts(a); !r.is_empty() && r[0].code == "Cyrl"',
        '(r := search.scripts(a)) and r[0].code == "Cyrl"',
    ),
    Case(
        "search.groups",
        "extended",
        5_000,
        "Mercosur",
        "",
        'r := search.Groups(a); return len(r) > 0 && r[0].Code == "MERCOSUR"',
        'let r = choros::search::groups(a); !r.is_empty() && r[0].code == "MERCOSUR"',
        '(r := search.groups(a)) and r[0].code == "MERCOSUR"',
    ),
    Case(
        "search.subdivisions.text",
        "extended",
        200,
        "Tokyo",
        "",
        'r := search.Subdivisions(a); return len(r) == 1 && r[0].Code == "JP-13"',
        'let r = choros::search::subdivisions(a, &[]); r.len() == 1 && r[0].code == "JP-13"',
        '(r := search.subdivisions(a)) and len(r) == 1 and r[0].code == "JP-13"',
    ),
    Case(
        "search.subdivisions.country",
        "extended",
        10_000,
        "CA",
        "US",
        'r := search.Subdivisions(a, choros.Alpha2(b)); return len(r) == 1 && r[0].Code == "US-CA"',
        'let r = choros::search::subdivisions(a, &[b]); r.len() == 1 && r[0].code == "US-CA"',
        '(r := search.subdivisions(a, (b,))) and len(r) == 1 and r[0].code == "US-CA"',
    ),
)

CONFORMANCE_OPS: dict[str, int] = {
    "country.by_alpha2": 0,
    "country.by_alpha3": 1,
    "country.by_numeric": 2,
    "country.by_name": 3,
    "currency.by_code": 4,
    "currency.by_numeric": 5,
    "currency.by_name": 6,
    "subdivision.by_code": 7,
    "subdivision.by_name": 8,
    "subdivision.by_country": 9,
    "subdivision.top_level": 10,
    "subdivision.children": 11,
    "subdivision.by_category": 12,
}

HOLIDAY_CONFORMANCE_OPS: dict[str, int] = {
    "holidays.coverage": 0,
    "holidays.is_holiday": 1,
    "holidays.is_business_day": 2,
    "holidays.business_days_between": 3,
    "holidays.add_business_days": 4,
    "holidays.next_holiday": 5,
}

TIMEZONE_CONFORMANCE_OPS: dict[str, int] = {
    "timezone.by_id": 0,
    "timezone.canonical": 1,
    "timezone.resolve": 2,
    "timezone.is_alias": 3,
    "timezone.aliases": 4,
    "timezone.countries_for": 5,
    "timezone.by_country": 6,
    "timezone.from_windows": 7,
    "timezone.to_windows": 8,
    "timezone.nearest": 9,
}

FOOTPRINT_CONSUMERS = (
    "baseline",
    "country",
    "currency",
    "subdivision",
    "holidays",
    "timezone",
    "names",
    "search",
    "group",
    "locale",
    "geo",
    "historic",
    "preferences",
    "travel",
    "phone",
    "address",
    "base_all",
    "all_catalogs",
)

EXTENDED_CONSUMERS = frozenset(
    {
        "group",
        "locale",
        "geo",
        "historic",
        "preferences",
        "travel",
        "phone",
        "address",
        "all_catalogs",
    }
)

FOOTPRINT_COLUMNS = (
    "lang",
    "consumer",
    "artifact_B",
    "delta_B",
    "init_us",
    "init_B",
)

BENCH_COLUMNS = (
    "lang",
    "case",
    "suite",
    "cold_ns",
    "cold_B",
    "cold_allocs",
    "warm_ns",
    "warm_B",
    "warm_allocs",
)


def select_cases(suite: str) -> list[Case]:
    if suite == "base":
        return list(BASE_CASES)
    if suite == "holidays":
        return list(HOLIDAY_CASES)
    if suite == "timezone":
        return list(TIMEZONE_CASES)
    if suite == "names":
        return list(NAMES_CASES)
    if suite == "search":
        return list(SEARCH_CASES)
    if suite == "extended":
        return list(EXTENDED_CASES)
    if suite == "all":
        return [
            *BASE_CASES,
            *HOLIDAY_CASES,
            *TIMEZONE_CASES,
            *NAMES_CASES,
            *SEARCH_CASES,
            *EXTENDED_CASES,
        ]
    raise ValueError(f"unknown suite: {suite}")


def go_module_path(go_root: Path) -> str:
    go_mod = go_root / "go.mod"
    match = MODULE_DECL.search(go_mod.read_text(encoding="utf-8"))
    if not match:
        raise ValueError(f"module declaration not found in {go_mod}")
    return match.group(1)


def encode_base_conformance(cases: list[dict]) -> list[tuple[int, str, str, str, int]]:
    """Convert base catalog conformance rows into compact static tuples.

    Returns (op_id, arg1, arg2, want_code, want_len) where scalar ops use
    want_len = -1 for null / 0 for hit, and list ops check len == want_len.
    """
    rows: list[tuple[int, str, str, str, int]] = []
    for entry in cases:
        fn = entry["function"]
        if fn.startswith(
            (
                "holidays.",
                "timezone.",
                "names.",
                "search.",
                "group.",
                "locale.",
                "geo.",
                "historic.",
                "preferences.",
                "travel.",
                "phone.",
                "address.",
            )
        ):
            continue
        if fn not in CONFORMANCE_OPS:
            raise ValueError(f"unsupported conformance function: {fn}")
        op = CONFORMANCE_OPS[fn]
        args = entry["args"]
        arg1 = str(args[0])
        arg2 = str(args[1]) if len(args) > 1 else ""
        want = entry["want"]
        if op <= 8:
            if want is None:
                rows.append((op, arg1, arg2, "", -1))
            else:
                rows.append((op, arg1, arg2, str(want), 0))
        else:
            if not isinstance(want, list):
                raise ValueError(f"expected list want for {fn}, got {want!r}")
            rows.append((op, arg1, arg2, "", len(want)))
    if not rows:
        raise ValueError("no base conformance cases found")
    return rows


def _parse_iso_ymd(value: str) -> tuple[int, int, int]:
    y, m, d = value.split("-")
    return int(y), int(m), int(d)


def encode_holiday_conformance(
    cases: list[dict],
) -> list[tuple[int, str, int, int, int, int, int, int, int, int, int, int, int, int]]:
    """Convert holiday conformance.json rows into compact pre-parsed tuples.

    Returns (op, code, y1, m1, d1, y2, m2, d2, n, want_int, wy, wm, wd, want_err).
    """
    rows: list[tuple[int, str, int, int, int, int, int, int, int, int, int, int, int, int]] = []
    for entry in cases:
        fn = entry["function"]
        if not fn.startswith("holidays."):
            continue
        if fn not in HOLIDAY_CONFORMANCE_OPS:
            raise ValueError(f"unsupported holiday conformance function: {fn}")
        op = HOLIDAY_CONFORMANCE_OPS[fn]
        args = entry["args"]
        code = str(args[0])
        want_err = 1 if entry.get("error") == "no_coverage" else 0
        want = entry.get("want")
        y1 = m1 = d1 = y2 = m2 = d2 = n = want_int = wy = wm = wd = 0
        if op == 0:
            want_int = len(want)
        elif op in (1, 2):
            y1, m1, d1 = _parse_iso_ymd(str(args[1]))
            if not want_err:
                want_int = 1 if bool(want) else 0
        elif op == 3:
            y1, m1, d1 = _parse_iso_ymd(str(args[1]))
            y2, m2, d2 = _parse_iso_ymd(str(args[2]))
            if not want_err:
                want_int = int(want)
        elif op == 4:
            y1, m1, d1 = _parse_iso_ymd(str(args[1]))
            n = int(args[2])
            if not want_err:
                wy, wm, wd = _parse_iso_ymd(str(want))
        elif op == 5:
            y1, m1, d1 = _parse_iso_ymd(str(args[1]))
            if not want_err:
                wy, wm, wd = _parse_iso_ymd(str(want))
        rows.append((op, code, y1, m1, d1, y2, m2, d2, n, want_int, wy, wm, wd, want_err))
    if not rows:
        raise ValueError("no holiday conformance cases found")
    return rows


def encode_timezone_conformance(
    cases: list[dict],
) -> list[tuple[int, str, str, int, float, float, str, int]]:
    """Convert timezone conformance.json rows into compact static tuples.

    Returns (op, a, b, has_b, lat, lon, want_str, want_int) where:
    - scalar string ops (0,1,2,7,8,9): want_int = -1 for null, 0 for hit (match want_str)
    - bool op (3): want_int = 0 or 1
    - list ops (4,5,6): want_int = expected length
    """
    rows: list[tuple[int, str, str, int, float, float, str, int]] = []
    for entry in cases:
        fn = entry["function"]
        if not fn.startswith("timezone."):
            continue
        if fn not in TIMEZONE_CONFORMANCE_OPS:
            raise ValueError(f"unsupported timezone conformance function: {fn}")
        op = TIMEZONE_CONFORMANCE_OPS[fn]
        args = entry["args"]
        want = entry.get("want")
        a = ""
        b = ""
        has_b = 0
        lat = 0.0
        lon = 0.0
        want_str = ""
        want_int = 0
        if op == 9:
            lat, lon = float(args[0]), float(args[1])
            if want is None:
                want_int = -1
            else:
                want_str = str(want)
                want_int = 0
        else:
            a = str(args[0])
            if len(args) > 1:
                b = str(args[1])
                has_b = 1
            if op == 3:
                want_int = 1 if bool(want) else 0
            elif op in (4, 5, 6):
                if not isinstance(want, list):
                    raise ValueError(f"expected list want for {fn}, got {want!r}")
                want_int = len(want)
            else:
                if want is None:
                    want_int = -1
                else:
                    want_str = str(want)
                    want_int = 0
        rows.append((op, a, b, has_b, lat, lon, want_str, want_int))
    if not rows:
        raise ValueError("no timezone conformance cases found")
    return rows


def encode_names_conformance(cases: list[dict]) -> list[tuple[int, str, str, str, int]]:
    rows = []
    for case in cases:
        op = NAMES_CONFORMANCE_OPS.get(case.get("function", ""))
        if op is None:
            continue
        args = case.get("args", [])
        a = str(args[0]) if args else ""
        b = str(args[1]) if len(args) > 1 else ""
        want = case.get("want")
        rows.append((op, a, b, "" if want is None else str(want), -1 if want is None else 0))
    if not rows:
        raise ValueError("no names conformance cases found")
    return rows


def encode_search_conformance(cases: list[dict]) -> list[tuple[int, str, tuple[str, ...]]]:
    rows: list[tuple[int, str, tuple[str, ...]]] = []
    for case in cases:
        op = SEARCH_CONFORMANCE_OPS.get(case.get("function", ""))
        if op is None:
            continue
        args = case.get("args", [])
        query = str(args[0]) if args else ""
        want = case.get("want")
        if not isinstance(want, list):
            raise ValueError(f"expected list want for {case.get('function')}, got {want!r}")
        rows.append((op, query, tuple(str(x) for x in want)))
    if not rows:
        raise ValueError("no search conformance cases found")
    return rows


def load_conformance_raw(
    go_root: Path,
    rs_root: Path | None,
    py_root: Path | None,
    temp_dir: Path,
) -> list[dict]:
    for candidate_root in (py_root, rs_root):
        if candidate_root is not None:
            path = candidate_root / "data" / "conformance.json"
            if path.is_file():
                return json.loads(path.read_text(encoding="utf-8"))
    export_out = temp_dir / "export"
    subprocess.run(
        ["go", "run", "./internal/export", "-version", "v1.00000000.0", "-out", str(export_out)],
        cwd=go_root,
        check=True,
        capture_output=True,
    )
    archive = export_out / "choros-data-v1.00000000.0.tar.gz"
    subprocess.run(["tar", "-xzf", str(archive), "-C", str(export_out)], check=True)
    generated = export_out / "choros-data-v1.00000000.0" / "conformance.json"
    return json.loads(generated.read_text(encoding="utf-8"))


def load_base_conformance(
    go_root: Path,
    rs_root: Path | None,
    py_root: Path | None,
    temp_dir: Path,
) -> list[tuple[int, str, str, str, int]]:
    return encode_base_conformance(load_conformance_raw(go_root, rs_root, py_root, temp_dir))


def _go_str(value: str) -> str:
    return json.dumps(value, ensure_ascii=False)


def _rs_str(value: str) -> str:
    escaped = (
        value.replace("\\", "\\\\")
        .replace('"', '\\"')
        .replace("\n", "\\n")
        .replace("\r", "\\r")
        .replace("\t", "\\t")
        .replace("\0", "\\0")
    )
    return f'"{escaped}"'


def measure_go(
    go_root: Path,
    cases: list[Case],
    conformance_rows: list[tuple[int, str, str, str, int]],
    holiday_rows: list[tuple[int, str, int, int, int, int, int, int, int, int, int, int, int, int]],
    timezone_rows: list[tuple[int, str, str, int, float, float, str, int]],
    names_rows: list[tuple[int, str, str, str, int]],
    search_rows: list[tuple[int, str, tuple[str, ...]]],
    trials: int,
    temp_dir: Path,
) -> tuple[list[dict], list[dict]]:
    mod = go_module_path(go_root)
    work = temp_dir / "go"
    work.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="1", CGO_ENABLED="0", GOCACHE=str(work / "gocache"))
    init_re = re.compile(
        r"^init " + re.escape(mod) + r"(?:/\S+)? @\S+ ms, ([0-9.]+) ms clock, (\d+) bytes",
        re.M,
    )

    need_holidays = any(c.suite == "holidays" for c in cases)
    need_timezone = any(c.suite == "timezone" for c in cases)
    need_names = any(c.suite == "names" for c in cases)
    need_search = any(c.suite == "search" for c in cases)
    need_extended = any(c.suite == "extended" for c in cases)
    consumer_bodies = {
        "baseline": ("", "return true"),
        "country": (f'import "{mod}"\n', '_, ok := choros.ByAlpha2("BR"); return ok'),
        "currency": (f'import "{mod}/currency"\n', '_, ok := currency.ByCode("BRL"); return ok'),
        "subdivision": (
            f'import "{mod}/subdivision"\n',
            '_, ok := subdivision.ByCode("BR-SP"); return ok',
        ),
        "holidays": (
            f'import "{mod}/holidays"\n',
            'return len(holidays.ForCountry("BR").Coverage()) > 0',
        ),
        "timezone": (
            f'import "{mod}/timezone"\n',
            '_, ok := timezone.ByID("America/Sao_Paulo"); return ok',
        ),
        "names": (f'import "{mod}/names"\n', '_, ok := names.Country("BR", "pt-BR"); return ok'),
        "search": (f'import "{mod}/search"\n', 'return len(search.Countries("Brasil")) > 0'),
        "group": (f'import "{mod}/group"\n', '_, ok := group.ByCode("EU"); return ok'),
        "locale": (f'import "{mod}/locale"\n', '_, ok := locale.ByLanguage("pt"); return ok'),
        "geo": (f'import "{mod}/geo"\n', 'return geo.SharesBorder("BR", "AR")'),
        "historic": (f'import "{mod}/historic"\n', '_, ok := historic.ByCode("SUHH"); return ok'),
        "preferences": (
            f'import "{mod}/preferences"\n',
            '_, ok := preferences.ByCountry("BR"); return ok',
        ),
        "travel": (f'import "{mod}/travel"\n', '_, ok := travel.ByCountry("JP"); return ok'),
        "phone": (f'import "{mod}/phone"\n', 'return phone.ValidateE164("+5511961234567")'),
        "address": (
            f'import "{mod}/address"\n',
            'return address.ValidatePostalCode("US", "94043")',
        ),
        "base_all": (
            f'import (\n\t"{mod}"\n\t"{mod}/currency"\n\t"{mod}/subdivision"\n)\n',
            '_, ok1 := choros.ByAlpha2("BR"); _, ok2 := currency.ByCode("BRL"); '
            '_, ok3 := subdivision.ByCode("BR-SP"); return ok1 && ok2 && ok3',
        ),
        "all_catalogs": (
            f'import (\n\t"{mod}"\n\t"{mod}/address"\n\t"{mod}/currency"\n\t"{mod}/geo"\n'
            f'\t"{mod}/group"\n\t"{mod}/historic"\n\t"{mod}/holidays"\n\t"{mod}/locale"\n'
            f'\t"{mod}/names"\n\t"{mod}/phone"\n\t"{mod}/preferences"\n\t"{mod}/search"\n'
            f'\t"{mod}/subdivision"\n\t"{mod}/timezone"\n\t"{mod}/travel"\n)\n',
            '_, ok1 := choros.ByAlpha2("BR"); _, ok2 := currency.ByCode("BRL"); '
            '_, ok3 := subdivision.ByCode("BR-SP"); ok4 := len(holidays.ForCountry("BR").Coverage()) > 0; '
            '_, ok5 := timezone.ByID("America/Sao_Paulo"); _, ok6 := names.Country("BR", "pt-BR"); '
            'ok7 := len(search.Countries("Brasil")) > 0 && len(search.Languages("pt")) > 0 && len(search.Subdivisions("Tokyo")) > 0; '
            '_, ok8 := group.ByCode("EU"); _, ok9 := locale.ByLanguage("pt"); '
            'ok10 := geo.SharesBorder("BR", "AR"); _, ok11 := historic.ByCode("SUHH"); '
            '_, ok12 := preferences.ByCountry("BR"); _, ok13 := travel.ByCountry("JP"); '
            'ok14 := phone.ValidateE164("+5511961234567"); ok15 := address.ValidatePostalCode("US", "94043"); '
            'return ok1 && ok2 && ok3 && ok4 && ok5 && ok6 && ok7 && ok8 && ok9 && ok10 && ok11 && ok12 && ok13 && ok14 && ok15',
        ),
    }

    footprints: list[dict] = []
    baseline_size = 0
    active_consumers = [
        c
        for c in FOOTPRINT_CONSUMERS
        if (c != "holidays" or need_holidays)
        and (c != "timezone" or need_timezone)
        and (c != "names" or need_names)
        and (c != "search" or need_search)
        and (c not in EXTENDED_CONSUMERS or need_extended)
    ]
    for consumer in active_consumers:
        imports, body = consumer_bodies[consumer]
        src = work / f"fp_{consumer}.go"
        exe = work / f"fp_{consumer}"
        src.write_text(
            f"package main\n{imports}"
            f'func run() bool {{ {body} }}\n'
            f'func main() {{ if !run() {{ panic("miss") }} }}\n',
            encoding="utf-8",
        )
        subprocess.run(
            ["go", "build", "-trimpath", "-ldflags=-s -w", "-o", str(exe), str(src)],
            cwd=go_root,
            env=env,
            check=True,
        )
        size = exe.stat().st_size
        if consumer == "baseline":
            baseline_size = size
        inits: list[tuple[int, int]] = []
        for _ in range(trials):
            proc = subprocess.run(
                [str(exe)],
                env=dict(env, GODEBUG="inittrace=1"),
                capture_output=True,
                text=True,
                check=True,
            )
            matches = init_re.findall(proc.stderr)
            inits.append(
                (
                    round(sum(float(ms) for ms, _ in matches) * 1000),
                    sum(int(b) for _, b in matches),
                )
            )
        med_us, med_b = (int(median(col)) for col in zip(*inits))
        footprints.append(
            {
                "lang": "go",
                "consumer": consumer,
                "artifact_B": size,
                "delta_B": size - baseline_size,
                "init_us": med_us,
                "init_B": med_b,
            }
        )

    need_conformance = any(c.name == "conformance.base" for c in cases)
    need_holiday_conf = any(c.name == "conformance.holidays" for c in cases)
    need_timezone_conf = any(c.name == "conformance.timezone" for c in cases)
    need_names_conf = any(c.name == "conformance.names" for c in cases)
    need_search_conf = any(c.name == "conformance.search" for c in cases)
    imports = [
        '"fmt"',
        '"os"',
        '"runtime"',
        '"strconv"',
        '"strings"',
        '"time"',
        f'"{mod}"',
        f'"{mod}/currency"',
        f'"{mod}/subdivision"',
    ]
    if need_holidays:
        imports.append(f'"{mod}/holidays"')
    if need_timezone:
        imports.append(f'"{mod}/timezone"')
    if need_names:
        imports.append(f'"{mod}/names"')
        if not need_timezone:
            imports.append(f'"{mod}/timezone"')
    if need_search or need_extended:
        imports.append(f'"{mod}/search"')
    if need_extended:
        for pkg in ("address", "geo", "group", "historic", "locale", "phone", "preferences", "travel"):
            imports.append(f'"{mod}/{pkg}"')

    conf_lines = ["func runConformance() bool { return true }"]
    if need_conformance:
        entries = ",\n\t".join(
            f"{{{op}, {_go_str(a1)}, {_go_str(a2)}, {_go_str(wc)}, {wl}}}"
            for op, a1, a2, wc, wl in conformance_rows
        )
        conf_lines = [
            "type confRow struct { op int; a, b, want string; wantLen int }",
            f"var confTable = []confRow{{\n\t{entries},\n}}",
            """func runConformance() bool {
	for i := range confTable {
		r := &confTable[i]
		switch r.op {
		case 0:
			c, ok := choros.ByAlpha2(choros.Alpha2(r.a))
			if (r.wantLen < 0 && ok) || (r.wantLen == 0 && (!ok || string(c.Alpha2) != r.want)) { return false }
		case 1:
			c, ok := choros.ByAlpha3(choros.Alpha3(r.a))
			if (r.wantLen < 0 && ok) || (r.wantLen == 0 && (!ok || string(c.Alpha2) != r.want)) { return false }
		case 2:
			c, ok := choros.ByNumeric(choros.Numeric(r.a))
			if (r.wantLen < 0 && ok) || (r.wantLen == 0 && (!ok || string(c.Alpha2) != r.want)) { return false }
		case 3:
			c, ok := choros.ByName(r.a)
			if (r.wantLen < 0 && ok) || (r.wantLen == 0 && (!ok || string(c.Alpha2) != r.want)) { return false }
		case 4:
			c, ok := currency.ByCode(currency.Code(r.a))
			if (r.wantLen < 0 && ok) || (r.wantLen == 0 && (!ok || string(c.Code) != r.want)) { return false }
		case 5:
			c, ok := currency.ByNumeric(r.a)
			if (r.wantLen < 0 && ok) || (r.wantLen == 0 && (!ok || string(c.Code) != r.want)) { return false }
		case 6:
			c, ok := currency.ByName(r.a)
			if (r.wantLen < 0 && ok) || (r.wantLen == 0 && (!ok || string(c.Code) != r.want)) { return false }
		case 7:
			s, ok := subdivision.ByCode(subdivision.Code(r.a))
			if (r.wantLen < 0 && ok) || (r.wantLen == 0 && (!ok || string(s.Code) != r.want)) { return false }
		case 8:
			s, ok := subdivision.ByName(choros.Alpha2(r.a), r.b)
			if (r.wantLen < 0 && ok) || (r.wantLen == 0 && (!ok || string(s.Code) != r.want)) { return false }
		case 9:
			if len(subdivision.ByCountry(choros.Alpha2(r.a))) != r.wantLen { return false }
		case 10:
			if len(subdivision.TopLevel(choros.Alpha2(r.a))) != r.wantLen { return false }
		case 11:
			if len(subdivision.Children(subdivision.Code(r.a))) != r.wantLen { return false }
		case 12:
			if len(subdivision.ByCategory(choros.Alpha2(r.a), r.b)) != r.wantLen { return false }
		}
	}
	return true
}""",
        ]

    helper_lines = [
        "func day(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC) }",
        "func runHolidayConformance() bool { return true }",
    ]
    if need_holiday_conf:
        h_entries = ",\n\t".join(
            f"{{{op}, {_go_str(code)}, {y1}, {m1}, {d1}, {y2}, {m2}, {d2}, {n}, {wi}, {wy}, {wm}, {wd}, {we}}}"
            for op, code, y1, m1, d1, y2, m2, d2, n, wi, wy, wm, wd, we in holiday_rows
        )
        helper_lines = [
            "func day(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC) }",
            "type holRow struct { op int; code string; y1, m1, d1, y2, m2, d2, n, wantInt, wy, wm, wd, wantErr int }",
            f"var holTable = []holRow{{\n\t{h_entries},\n}}",
            """func calFor(code string) holidays.Calendar {
	if strings.Contains(code, "-") {
		return holidays.ForSubdivision(subdivision.Code(code))
	}
	return holidays.ForCountry(choros.Alpha2(code))
}

func runHolidayConformance() bool {
	for i := range holTable {
		r := &holTable[i]
		c := calFor(r.code)
		switch r.op {
		case 0:
			if len(c.Coverage()) != r.wantInt { return false }
		case 1:
			got := 0
			if c.IsHoliday(day(r.y1, r.m1, r.d1)) { got = 1 }
			if got != r.wantInt { return false }
		case 2:
			v, err := c.IsBusinessDay(day(r.y1, r.m1, r.d1))
			if r.wantErr != 0 {
				if err == nil { return false }
			} else {
				got := 0
				if v { got = 1 }
				if err != nil || got != r.wantInt { return false }
			}
		case 3:
			v, err := c.BusinessDaysBetween(day(r.y1, r.m1, r.d1), day(r.y2, r.m2, r.d2))
			if r.wantErr != 0 {
				if err == nil { return false }
			} else if err != nil || v != r.wantInt {
				return false
			}
		case 4:
			v, err := c.AddBusinessDays(day(r.y1, r.m1, r.d1), r.n)
			if r.wantErr != 0 {
				if err == nil { return false }
			} else if err != nil || v.Year() != r.wy || int(v.Month()) != r.wm || v.Day() != r.wd {
				return false
			}
		case 5:
			h, ok := c.NextHoliday(day(r.y1, r.m1, r.d1))
			if r.wantErr != 0 {
				if ok { return false }
			} else if !ok || h.Date.Year() != r.wy || int(h.Date.Month()) != r.wm || h.Date.Day() != r.wd {
				return false
			}
		}
	}
	return true
}""",
        ]

    tz_conf_lines = ["func runTimezoneConformance() bool { return true }"]
    if need_timezone_conf:
        tz_entries = ",\n\t".join(
            f"{{{op}, {_go_str(a)}, {_go_str(b)}, {hb}, {lat!r}, {lon!r}, {_go_str(ws)}, {wi}}}"
            for op, a, b, hb, lat, lon, ws, wi in timezone_rows
        )
        tz_conf_lines = [
            "type tzConfRow struct { op int; a, b string; hasB int; lat, lon float64; want string; wantInt int }",
            f"var tzConfTable = []tzConfRow{{\n\t{tz_entries},\n}}",
            """func runTimezoneConformance() bool {
	for i := range tzConfTable {
		r := &tzConfTable[i]
		switch r.op {
		case 0:
			z, ok := timezone.ByID(timezone.ID(r.a))
			if (r.wantInt < 0 && ok) || (r.wantInt == 0 && (!ok || string(z.ID) != r.want)) { return false }
		case 1:
			id, ok := timezone.Canonical(r.a)
			if (r.wantInt < 0 && ok) || (r.wantInt == 0 && (!ok || string(id) != r.want)) { return false }
		case 2:
			z, ok := timezone.Resolve(r.a)
			if (r.wantInt < 0 && ok) || (r.wantInt == 0 && (!ok || string(z.ID) != r.want)) { return false }
		case 3:
			if timezone.IsAlias(r.a) != (r.wantInt != 0) { return false }
		case 4:
			if len(timezone.Aliases(timezone.ID(r.a))) != r.wantInt { return false }
		case 5:
			if len(timezone.CountriesFor(timezone.ID(r.a))) != r.wantInt { return false }
		case 6:
			if len(timezone.ByCountry(choros.Alpha2(r.a))) != r.wantInt { return false }
		case 7:
			var id timezone.ID
			var ok bool
			if r.hasB != 0 {
				id, ok = timezone.FromWindows(r.a, choros.Alpha2(r.b))
			} else {
				id, ok = timezone.FromWindows(r.a)
			}
			if (r.wantInt < 0 && ok) || (r.wantInt == 0 && (!ok || string(id) != r.want)) { return false }
		case 8:
			w, ok := timezone.ToWindows(timezone.ID(r.a))
			if (r.wantInt < 0 && ok) || (r.wantInt == 0 && (!ok || w != r.want)) { return false }
		case 9:
			z, _ := timezone.Nearest(choros.Coordinates{Latitude: r.lat, Longitude: r.lon})
			ok := z.ID != ""
			if (r.wantInt < 0 && ok) || (r.wantInt == 0 && (!ok || string(z.ID) != r.want)) { return false }
		}
	}
	return true
}""",
        ]

    switch_arms = []
    for c in cases:
        switch_arms.append(
            f'\tcase {_go_str(c.name)}:\n'
            f"\t\ta, b := sinkStr({_go_str(c.arg1)}), sinkStr({_go_str(c.arg2)})\n"
            f"\t\t_, _ = a, b\n"
            f"\t\t{c.go_expr}"
        )

    bench_src = work / "bench.go"
    bench_exe = work / "bench"
    import_block = "\n\t".join(imports)
    switch_block = "\n".join(switch_arms)
    name_conf_lines = ["func runNamesConformance() bool { return true }"]
    if need_names_conf:
        name_entries = ",\n\t".join(
            f"{{{op}, {_go_str(a)}, {_go_str(b)}, {_go_str(want)}, {want_int}}}"
            for op, a, b, want, want_int in names_rows
        )
        name_conf_lines = [
            "type namesConfRow struct { op int; a, b, want string; wantInt int }",
            f"var namesConfTable = []namesConfRow{{\n\t{name_entries},\n}}",
            """func runNamesConformance() bool {
    for _, r := range namesConfTable {
        var got string
        var ok bool
        switch r.op {
        case 0: got, ok = names.Country(choros.Alpha2(r.a), r.b)
        case 1: got, ok = names.CountryShort(choros.Alpha2(r.a), r.b)
        case 2: got, ok = names.Region(choros.RegionCode(r.a), r.b)
        case 3: got, ok = names.Currency(currency.Code(r.a), r.b)
        case 4: got, ok = names.CurrencySymbol(currency.Code(r.a), r.b)
        case 5: got, ok = names.TimezoneCity(timezone.ID(r.a), r.b)
        case 6: got, ok = names.NativeCountry(choros.Alpha2(r.a))
        }
        if (r.wantInt < 0 && ok) || (r.wantInt == 0 && (!ok || got != r.want)) { return false }
    }
    return true
}""",
        ]
    search_conf_lines = ["func runSearchConformance() bool { return true }"]
    if need_search_conf:
        search_entries = ",\n\t".join(
            f"{{{op}, {_go_str(q)}, []string{{{', '.join(_go_str(x) for x in want)}}}}}"
            for op, q, want in search_rows
        )
        search_conf_lines = [
            "type searchConfRow struct { op int; q string; want []string }",
            f"var searchConfTable = []searchConfRow{{\n\t{search_entries},\n}}",
            """func runSearchConformance() bool {
    for _, r := range searchConfTable {
        switch r.op {
        case 0:
            got := search.Countries(r.q)
            if len(got) != len(r.want) { return false }
            for i, c := range got { if string(c.Alpha2) != r.want[i] { return false } }
        case 1:
            got := search.Currencies(r.q)
            if len(got) != len(r.want) { return false }
            for i, c := range got { if string(c.Code) != r.want[i] { return false } }
        case 2:
            got := search.Timezones(r.q)
            if len(got) != len(r.want) { return false }
            for i, z := range got { if string(z.ID) != r.want[i] { return false } }
        default:
            return false
        }
    }
    return true
}""",
        ]
    ext_helper_lines: list[str] = []
    ext_ref_lines = ""
    if need_extended:
        ext_helper_lines = [
            "var acceptSupported []locale.Tag",
            'var usAddrInput = address.Input{Name: "Jane Doe", StreetLines: []string{"1600 Amphitheatre Pkwy"}, City: "Mountain View", State: "CA", PostalCode: "94043"}',
        ]
        ext_ref_lines = (
            '\tfor _, raw := range []string{"en-US", "pt-BR", "es"} {\n'
            '\t\tt, err := locale.ParseBCP47(raw)\n'
            '\t\tif err != nil { panic(err) }\n'
            '\t\tacceptSupported = append(acceptSupported, t)\n'
            "\t}\n"
            "\t_ = address.FieldName\n"
            "\t_ = geo.SharesBorder\n"
            '\t_ = group.Code("EU")\n'
            '\t_ = historic.Code("SUHH")\n'
            '\t_ = locale.LanguageCode("pt")\n'
            "\t_ = phone.ValidateE164\n"
            "\t_ = preferences.ByCountry\n"
            "\t_ = search.Countries\n"
            "\t_ = travel.ByCountry\n"
        )
    helpers_block = "\n".join(
        [
            *helper_lines,
            *ext_helper_lines,
            *conf_lines,
            *tz_conf_lines,
            *name_conf_lines,
            *search_conf_lines,
        ]
    )
    bench_src.write_text(
        f"""package main

import (
	{import_block}
)

var Sink bool
var StrGate int

//go:noinline
func sinkStr(s string) string {{
	if StrGate != 0 {{
		return s + ""
	}}
	return s
}}

{helpers_block}

//go:noinline
func dispatch(name string) bool {{
	switch name {{
{switch_block}
	default:
		panic("unknown case: " + name)
	}}
}}

func main() {{
	name := os.Args[1]
	n, err := strconv.Atoi(os.Args[2])
	if err != nil || n <= 0 {{
		panic("bad iterations")
	}}
	// Ensure packages remain referenced even when a suite subset runs.
	_ = strings.Contains
	_ = time.UTC
	_ = choros.BR
	_ = currency.Code("BRL")
	_ = subdivision.Code("BR-SP")
{ext_ref_lines}

	var start, first, live, end runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&start)
	t0 := time.Now()
	ok := dispatch(name)
	cold := time.Since(t0)
	runtime.ReadMemStats(&first)
	if !ok {{
		panic("case failed: " + name)
	}}
	Sink = ok

	runtime.GC()
	runtime.ReadMemStats(&live)
	t1 := time.Now()
	for range n {{
		ok = dispatch(name)
		if !ok {{
			panic("warm case failed: " + name)
		}}
		Sink = ok
	}}
	warm := time.Since(t1)
	runtime.ReadMemStats(&end)

	fmt.Printf("%d %d %d %d %d %d\\n",
		cold.Nanoseconds(),
		first.TotalAlloc-start.TotalAlloc,
		first.Mallocs-start.Mallocs,
		warm.Nanoseconds()/int64(n),
		(end.TotalAlloc-live.TotalAlloc)/uint64(n),
		(end.Mallocs-live.Mallocs)/uint64(n),
	)
}}
""",
        encoding="utf-8",
    )
    subprocess.run(
        ["go", "build", "-trimpath", "-ldflags=-s -w", "-o", str(bench_exe), str(bench_src)],
        cwd=go_root,
        env=env,
        check=True,
    )

    results: list[dict] = []
    for c in cases:
        runs = [
            list(
                map(
                    int,
                    subprocess.check_output(
                        [str(bench_exe), c.name, str(c.warm_iters)],
                        env=env,
                    ).split(),
                )
            )
            for _ in range(trials)
        ]
        cold_ns, cold_b, cold_allocs, warm_ns, warm_b, warm_allocs = (
            int(median(col)) for col in zip(*runs)
        )
        results.append(
            {
                "lang": "go",
                "case": c.name,
                "suite": c.suite,
                "cold_ns": cold_ns,
                "cold_B": cold_b,
                "cold_allocs": cold_allocs,
                "warm_ns": warm_ns,
                "warm_B": warm_b,
                "warm_allocs": warm_allocs,
            }
        )
    return footprints, results


def measure_rust(
    rs_root: Path,
    cases: list[Case],
    conformance_rows: list[tuple[int, str, str, str, int]],
    holiday_rows: list[tuple[int, str, int, int, int, int, int, int, int, int, int, int, int, int]],
    timezone_rows: list[tuple[int, str, str, int, float, float, str, int]],
    names_rows: list[tuple[int, str, str, str, int]],
    search_rows: list[tuple[int, str, tuple[str, ...]]],
    trials: int,
    temp_dir: Path,
) -> tuple[list[dict], list[dict]]:
    work = temp_dir / "rs"
    work.mkdir(parents=True, exist_ok=True)
    lib_src = rs_root / "src" / "lib.rs"
    rlib = work / "libchoros.rlib"

    # Compile choros-rs directly into temp_dir with rustc so choros-rs/target
    # is never touched or locked.
    subprocess.run(
        [
            "rustc",
            "--edition=2024",
            "--crate-name=choros",
            "--crate-type=rlib",
            "-C",
            "opt-level=3",
            "-C",
            "codegen-units=1",
            "-o",
            str(rlib),
            str(lib_src),
        ],
        check=True,
    )

    has_holidays = (rs_root / "src" / "holidays.rs").is_file()
    need_holidays = has_holidays and any(c.suite == "holidays" for c in cases)
    has_timezone = (rs_root / "src" / "timezone.rs").is_file()
    need_timezone = has_timezone and any(c.suite == "timezone" for c in cases)
    has_names = (rs_root / "src" / "names.rs").is_file()
    need_names = has_names and any(c.suite == "names" for c in cases)
    has_search = (rs_root / "src" / "search.rs").is_file()
    need_search = has_search and any(c.suite == "search" for c in cases)
    has_extended = all(
        (rs_root / "src" / f"{m}.rs").is_file()
        for m in ("group", "locale", "geo", "historic", "preferences", "travel", "phone", "address")
    )
    need_extended = has_extended and any(c.suite == "extended" for c in cases)
    consumer_bodies = {
        "baseline": ("false", "std::hint::black_box(true)"),
        "country": (
            "true",
            'choros::country::by_alpha2(std::hint::black_box("BR")).is_some()',
        ),
        "currency": (
            "true",
            'choros::currency::by_code(std::hint::black_box("BRL")).is_some()',
        ),
        "subdivision": (
            "true",
            'choros::subdivision::by_code(std::hint::black_box("BR-SP")).is_some()',
        ),
        "holidays": (
            "true",
            '!choros::holidays::for_country(std::hint::black_box("BR")).coverage().is_empty()',
        ),
        "timezone": (
            "true",
            'choros::timezone::by_id(std::hint::black_box("America/Sao_Paulo")).is_some()',
        ),
        "names": (
            "true",
            'choros::names::country(std::hint::black_box("BR"), std::hint::black_box("pt-BR")).is_some()',
        ),
        "search": (
            "true",
            '!choros::search::countries(std::hint::black_box("Brasil")).is_empty()',
        ),
        "group": (
            "true",
            'choros::group::by_code(std::hint::black_box("EU")).is_some()',
        ),
        "locale": (
            "true",
            'choros::locale::by_language(std::hint::black_box("pt")).is_some()',
        ),
        "geo": (
            "true",
            'choros::geo::shares_border(std::hint::black_box("BR"), std::hint::black_box("AR"))',
        ),
        "historic": (
            "true",
            'choros::historic::by_code(std::hint::black_box("SUHH")).is_some()',
        ),
        "preferences": (
            "true",
            'choros::preferences::by_country(std::hint::black_box("BR")).is_some()',
        ),
        "travel": (
            "true",
            'choros::travel::by_country(std::hint::black_box("JP")).is_some()',
        ),
        "phone": (
            "true",
            'choros::phone::validate_e164(std::hint::black_box("+5511961234567"))',
        ),
        "address": (
            "true",
            'choros::address::validate_postal_code(std::hint::black_box("US"), std::hint::black_box("94043"))',
        ),
        "base_all": (
            "true",
            'choros::country::by_alpha2(std::hint::black_box("BR")).is_some() && '
            'choros::currency::by_code(std::hint::black_box("BRL")).is_some() && '
            'choros::subdivision::by_code(std::hint::black_box("BR-SP")).is_some()',
        ),
        "all_catalogs": (
            "true",
            'choros::country::by_alpha2(std::hint::black_box("BR")).is_some() && '
            'choros::currency::by_code(std::hint::black_box("BRL")).is_some() && '
            'choros::subdivision::by_code(std::hint::black_box("BR-SP")).is_some() && '
            '!choros::holidays::for_country(std::hint::black_box("BR")).coverage().is_empty() && '
            'choros::timezone::by_id(std::hint::black_box("America/Sao_Paulo")).is_some() && '
            'choros::names::country(std::hint::black_box("BR"), std::hint::black_box("pt-BR")).is_some() && '
            '!choros::search::countries(std::hint::black_box("Brasil")).is_empty() && '
            '!choros::search::languages(std::hint::black_box("pt")).is_empty() && '
            '!choros::search::subdivisions(std::hint::black_box("Tokyo"), &[]).is_empty() && '
            'choros::group::by_code(std::hint::black_box("EU")).is_some() && '
            'choros::locale::by_language(std::hint::black_box("pt")).is_some() && '
            'choros::geo::shares_border(std::hint::black_box("BR"), std::hint::black_box("AR")) && '
            'choros::historic::by_code(std::hint::black_box("SUHH")).is_some() && '
            'choros::preferences::by_country(std::hint::black_box("BR")).is_some() && '
            'choros::travel::by_country(std::hint::black_box("JP")).is_some() && '
            'choros::phone::validate_e164(std::hint::black_box("+5511961234567")) && '
            'choros::address::validate_postal_code(std::hint::black_box("US"), std::hint::black_box("94043"))',
        ),
    }

    footprints: list[dict] = []
    baseline_size = 0
    active_consumers = [
        c
        for c in FOOTPRINT_CONSUMERS
        if (c != "holidays" or need_holidays)
        and (c != "timezone" or need_timezone)
        and (c != "names" or need_names)
        and (c != "search" or need_search)
        and (c not in EXTENDED_CONSUMERS or need_extended)
    ]
    for consumer in active_consumers:
        needs_extern, expr = consumer_bodies[consumer]
        src = work / f"fp_{consumer}.rs"
        exe = work / f"fp_{consumer}"
        extern_decl = "extern crate choros;\n" if needs_extern == "true" else ""
        src.write_text(
            f"{extern_decl}fn main() {{ assert!({expr}); }}\n",
            encoding="utf-8",
        )
        cmd = [
            "rustc",
            "--edition=2024",
            "-C",
            "opt-level=3",
            "-C",
            "codegen-units=1",
            "-C",
            "strip=symbols",
            "-o",
            str(exe),
            str(src),
        ]
        if needs_extern == "true":
            cmd.extend(["--extern", f"choros={rlib}"])
        subprocess.run(cmd, check=True)
        size = exe.stat().st_size
        if consumer == "baseline":
            baseline_size = size
        # Static &'static slices reside in .rodata with 0 dynamic init work/heap.
        footprints.append(
            {
                "lang": "rust",
                "consumer": consumer,
                "artifact_B": size,
                "delta_B": size - baseline_size,
                "init_us": 0,
                "init_B": 0,
            }
        )

    supported_cases = [
        c
        for c in cases
        if (c.suite != "holidays" or has_holidays)
        and (c.suite != "timezone" or has_timezone)
        and (c.suite != "names" or has_names)
        and (c.suite != "search" or has_search)
        and (c.suite != "extended" or has_extended)
    ]
    if not supported_cases:
        return footprints, []

    need_conformance = any(c.name == "conformance.base" for c in supported_cases)
    need_holiday_conf = has_holidays and any(c.name == "conformance.holidays" for c in supported_cases)
    need_timezone_conf = has_timezone and any(c.name == "conformance.timezone" for c in supported_cases)
    need_names_conf = any(c.name == "conformance.names" for c in supported_cases)
    need_search_conf = has_search and any(c.name == "conformance.search" for c in supported_cases)
    day_helper = (
        "#[allow(dead_code)]\nfn day(y: i32, m: u8, d: u8) -> choros::Date { choros::Date::new(y, m, d).unwrap() }\n"
        if (need_holidays or need_extended)
        else ""
    )
    ext_helpers_rs = ""
    ext_init_rs = ""
    if need_extended:
        ext_helpers_rs = """
static ACCEPT_SUPPORTED: std::sync::OnceLock<Vec<choros::locale::Tag>> = std::sync::OnceLock::new();
#[allow(dead_code)]
fn accept_supported() -> &'static [choros::locale::Tag] {
    ACCEPT_SUPPORTED.get().expect("initialized")
}
#[allow(dead_code)]
static US_ADDR_INPUT: choros::address::Input<'static> = choros::address::Input {
    name: "Jane Doe",
    organization: "",
    street_lines: &["1600 Amphitheatre Pkwy"],
    dependent_locality: "",
    city: "Mountain View",
    state: "CA",
    postal_code: "94043",
    sorting_code: "",
};
"""
        ext_init_rs = """    let _ = ACCEPT_SUPPORTED.set(vec![
        choros::locale::parse_bcp47("en-US").unwrap(),
        choros::locale::parse_bcp47("pt-BR").unwrap(),
        choros::locale::parse_bcp47("es").unwrap(),
    ]);
"""
    hol_conf_code = "#[allow(dead_code)]\nfn run_holiday_conformance() -> bool { true }"
    if need_holiday_conf:
        h_entries = ",\n    ".join(
            f"({op}u8, {_rs_str(code)}, {y1}i32, {m1}u8, {d1}u8, {y2}i32, {m2}u8, {d2}u8, {n}i32, {wi}i32, {wy}i32, {wm}u8, {wd}u8, {we}u8)"
            for op, code, y1, m1, d1, y2, m2, d2, n, wi, wy, wm, wd, we in holiday_rows
        )
        hol_conf_code = f"""static HOL_TABLE: &[(u8, &str, i32, u8, u8, i32, u8, u8, i32, i32, i32, u8, u8, u8)] = &[
    {h_entries},
];

#[inline(never)]
fn run_holiday_conformance() -> bool {{
    for &(op, code, y1, m1, d1, y2, m2, d2, n, want_int, wy, wm, wd, want_err) in std::hint::black_box(HOL_TABLE) {{
        let cal = choros::holidays::calendar(code);
        let ok = match op {{
            0 => cal.coverage().len() == want_int as usize,
            1 => (cal.is_holiday(day(y1, m1, d1)) as i32) == want_int,
            2 => match cal.is_business_day(day(y1, m1, d1)) {{
                Ok(v) => want_err == 0 && (v as i32) == want_int,
                Err(_) => want_err != 0,
            }},
            3 => match cal.business_days_between(day(y1, m1, d1), day(y2, m2, d2)) {{
                Ok(v) => want_err == 0 && v == want_int,
                Err(_) => want_err != 0,
            }},
            4 => match cal.add_business_days(day(y1, m1, d1), n) {{
                Ok(d) => want_err == 0 && d.year() == wy && d.month() == wm && d.day() == wd,
                Err(_) => want_err != 0,
            }},
            5 => match cal.next_holiday(day(y1, m1, d1)) {{
                Ok(h) => want_err == 0 && h.date.year() == wy && h.date.month() == wm && h.date.day() == wd,
                Err(_) => want_err != 0,
            }},
            _ => false,
        }};
        if !ok {{
            return false;
        }}
    }}
    true
}}"""
    conf_code = "#[allow(dead_code)]\nfn run_conformance() -> bool { true }"
    if need_conformance:
        entries = ",\n    ".join(
            f"({op}u8, {_rs_str(a1)}, {_rs_str(a2)}, {_rs_str(wc)}, {wl}isize)"
            for op, a1, a2, wc, wl in conformance_rows
        )
        conf_code = f"""static CONF_TABLE: &[(u8, &str, &str, &str, isize)] = &[
    {entries},
];

#[inline(never)]
fn run_conformance() -> bool {{
    for &(op, a, b, want, want_len) in std::hint::black_box(CONF_TABLE) {{
        let ok = match op {{
            0 => match choros::country::by_alpha2(a) {{
                None => want_len < 0,
                Some(c) => want_len == 0 && c.alpha2 == want,
            }},
            1 => match choros::country::by_alpha3(a) {{
                None => want_len < 0,
                Some(c) => want_len == 0 && c.alpha2 == want,
            }},
            2 => match choros::country::by_numeric(a) {{
                None => want_len < 0,
                Some(c) => want_len == 0 && c.alpha2 == want,
            }},
            3 => match choros::country::by_name(a) {{
                None => want_len < 0,
                Some(c) => want_len == 0 && c.alpha2 == want,
            }},
            4 => match choros::currency::by_code(a) {{
                None => want_len < 0,
                Some(c) => want_len == 0 && c.code == want,
            }},
            5 => match choros::currency::by_numeric(a) {{
                None => want_len < 0,
                Some(c) => want_len == 0 && c.code == want,
            }},
            6 => match choros::currency::by_name(a) {{
                None => want_len < 0,
                Some(c) => want_len == 0 && c.code == want,
            }},
            7 => match choros::subdivision::by_code(a) {{
                None => want_len < 0,
                Some(s) => want_len == 0 && s.code == want,
            }},
            8 => match choros::subdivision::by_name(a, b) {{
                None => want_len < 0,
                Some(s) => want_len == 0 && s.code == want,
            }},
            9 => choros::subdivision::by_country(a).len() == want_len as usize,
            10 => choros::subdivision::top_level(a).count() == want_len as usize,
            11 => choros::subdivision::children(a).count() == want_len as usize,
            12 => choros::subdivision::by_category(a, b).count() == want_len as usize,
            _ => false,
        }};
        if !ok {{
            return false;
        }}
    }}
    true
}}"""

    tz_conf_code = "#[allow(dead_code)]\nfn run_timezone_conformance() -> bool { true }"
    if need_timezone_conf:
        tz_entries = ",\n    ".join(
            f"({op}u8, {_rs_str(a)}, {_rs_str(b)}, {hb}u8, {lat!r}f64, {lon!r}f64, {_rs_str(ws)}, {wi}isize)"
            for op, a, b, hb, lat, lon, ws, wi in timezone_rows
        )
        tz_conf_code = f"""static TZ_TABLE: &[(u8, &str, &str, u8, f64, f64, &str, isize)] = &[
    {tz_entries},
];

#[inline(never)]
fn run_timezone_conformance() -> bool {{
    for &(op, a, b, has_b, lat, lon, want, want_int) in std::hint::black_box(TZ_TABLE) {{
        let ok = match op {{
            0 => match choros::timezone::by_id(a) {{
                None => want_int < 0,
                Some(z) => want_int == 0 && z.id == want,
            }},
            1 => match choros::timezone::canonical(a) {{
                None => want_int < 0,
                Some(id) => want_int == 0 && id == want,
            }},
            2 => match choros::timezone::resolve(a) {{
                None => want_int < 0,
                Some(z) => want_int == 0 && z.id == want,
            }},
            3 => (choros::timezone::is_alias(a) as isize) == want_int,
            4 => choros::timezone::aliases(a).len() == want_int as usize,
            5 => choros::timezone::countries_for(a).len() == want_int as usize,
            6 => choros::timezone::by_country(a).count() == want_int as usize,
            7 => match choros::timezone::from_windows(a, if has_b != 0 {{ Some(b) }} else {{ None }}) {{
                None => want_int < 0,
                Some(id) => want_int == 0 && id == want,
            }},
            8 => match choros::timezone::to_windows(a) {{
                None => want_int < 0,
                Some(w) => want_int == 0 && w == want,
            }},
            9 => match choros::timezone::nearest(choros::Coordinates {{ latitude: lat, longitude: lon }}) {{
                None => want_int < 0,
                Some((z, _)) => want_int == 0 && z.id == want,
            }},
            _ => false,
        }};
        if !ok {{
            return false;
        }}
    }}
    true
}}"""

    name_conf_code = "#[allow(dead_code)]\nfn run_names_conformance() -> bool { true }"
    if need_names_conf:
        name_entries = ",\n    ".join(
            f"({op}u8, {_rs_str(a)}, {_rs_str(b)}, {_rs_str(want)}, {want_int}i8)"
            for op, a, b, want, want_int in names_rows
        )
        name_conf_code = f"""static NAME_TABLE: &[(u8, &str, &str, &str, i8)] = &[{name_entries}];
fn run_names_conformance() -> bool {{
    for &(op, a, b, want, want_int) in NAME_TABLE {{
        let got: Option<String> = match op {{
            0 => choros::names::country(a, b).map(str::to_owned),
            1 => choros::names::country_short(a, b).map(str::to_owned),
            2 => choros::names::region(a, b).map(str::to_owned),
            3 => choros::names::currency(a, b).map(str::to_owned),
            4 => choros::names::currency_symbol(a, b).map(str::to_owned),
            5 => choros::names::timezone_city(a, b),
            6 => choros::names::native_country(a).map(str::to_owned),
            _ => return false,
        }};
        if (got.is_none() && want_int >= 0) || (got.is_some() && (want_int < 0 || got.as_deref() != Some(want))) {{ return false; }}
    }}
    true
}}"""

    search_conf_code = "#[allow(dead_code)]\nfn run_search_conformance() -> bool { true }"
    if need_search_conf:
        search_entries = ",\n    ".join(
            f"({op}u8, {_rs_str(q)}, &[{', '.join(_rs_str(x) for x in want)}])"
            for op, q, want in search_rows
        )
        search_conf_code = f"""static SEARCH_TABLE: &[(u8, &str, &[&str])] = &[
    {search_entries},
];

#[inline(never)]
fn run_search_conformance() -> bool {{
    for &(op, q, want) in std::hint::black_box(SEARCH_TABLE) {{
        let ok = match op {{
            0 => {{
                let got = choros::search::countries(q);
                got.len() == want.len() && got.iter().zip(want.iter()).all(|(c, &w)| c.alpha2 == w)
            }},
            1 => {{
                let got = choros::search::currencies(q);
                got.len() == want.len() && got.iter().zip(want.iter()).all(|(c, &w)| c.code == w)
            }},
            2 => {{
                let got = choros::search::timezones(q);
                got.len() == want.len() && got.iter().zip(want.iter()).all(|(z, &w)| z.id == w)
            }},
            _ => false,
        }};
        if !ok {{
            return false;
        }}
    }}
    true
}}"""

    arms = []
    for c in supported_cases:
        arms.append(
            f"        {_rs_str(c.name)} => {{\n"
            f"            let a = std::hint::black_box({_rs_str(c.arg1)});\n"
            f"            let b = std::hint::black_box({_rs_str(c.arg2)});\n"
            f"            let _ = (a, b);\n"
            f"            {c.rs_expr}\n"
            f"        }}"
        )
    arms_block = "\n".join(arms)

    bench_src = work / "bench.rs"
    bench_exe = work / "bench"
    bench_src.write_text(
        f"""extern crate choros;

use std::alloc::{{GlobalAlloc, Layout, System}};
use std::sync::atomic::{{AtomicU64, Ordering::Relaxed}};
use std::time::Instant;

struct CountingAlloc;

static ALLOC_BYTES: AtomicU64 = AtomicU64::new(0);
static ALLOC_COUNT: AtomicU64 = AtomicU64::new(0);

unsafe impl GlobalAlloc for CountingAlloc {{
    unsafe fn alloc(&self, layout: Layout) -> *mut u8 {{
        let ptr = unsafe {{ System.alloc(layout) }};
        if !ptr.is_null() {{
            ALLOC_BYTES.fetch_add(layout.size() as u64, Relaxed);
            ALLOC_COUNT.fetch_add(1, Relaxed);
        }}
        ptr
    }}
    unsafe fn alloc_zeroed(&self, layout: Layout) -> *mut u8 {{
        let ptr = unsafe {{ System.alloc_zeroed(layout) }};
        if !ptr.is_null() {{
            ALLOC_BYTES.fetch_add(layout.size() as u64, Relaxed);
            ALLOC_COUNT.fetch_add(1, Relaxed);
        }}
        ptr
    }}
    unsafe fn dealloc(&self, ptr: *mut u8, layout: Layout) {{
        unsafe {{ System.dealloc(ptr, layout) }};
    }}
    unsafe fn realloc(&self, ptr: *mut u8, layout: Layout, new_size: usize) -> *mut u8 {{
        let out = unsafe {{ System.realloc(ptr, layout, new_size) }};
        if !out.is_null() && new_size > layout.size() {{
            ALLOC_BYTES.fetch_add((new_size - layout.size()) as u64, Relaxed);
            ALLOC_COUNT.fetch_add(1, Relaxed);
        }}
        out
    }}
}}

#[global_allocator]
static GLOBAL: CountingAlloc = CountingAlloc;

fn snap() -> (u64, u64) {{
    (ALLOC_BYTES.load(Relaxed), ALLOC_COUNT.load(Relaxed))
}}

{day_helper}
{ext_helpers_rs}
{conf_code}
{hol_conf_code}
{tz_conf_code}
{name_conf_code}
{search_conf_code}

#[inline(never)]
fn dispatch(name: &str) -> bool {{
    match name {{
{arms_block}
        _ => panic!("unknown case"),
    }}
}}

fn main() {{
    let mut args = std::env::args().skip(1);
    let name = args.next().expect("case");
    let n: u64 = args.next().expect("iters").parse().expect("u64");
{ext_init_rs}
    let (b0, c0) = snap();
    let t0 = Instant::now();
    let ok = std::hint::black_box(dispatch(&name));
    let cold_ns = t0.elapsed().as_nanos() as u64;
    let (b1, c1) = snap();
    assert!(ok, "cold case failed");

    let (b2, c2) = snap();
    let t1 = Instant::now();
    for _ in 0..n {{
        let ok = std::hint::black_box(dispatch(&name));
        assert!(ok, "warm case failed");
    }}
    let warm_ns = (t1.elapsed().as_nanos() as u64) / n;
    let (b3, c3) = snap();

    println!(
        "{{}} {{}} {{}} {{}} {{}} {{}}",
        cold_ns,
        b1 - b0,
        c1 - c0,
        warm_ns,
        (b3 - b2) / n,
        (c3 - c2) / n,
    );
}}
""",
        encoding="utf-8",
    )
    subprocess.run(
        [
            "rustc",
            "--edition=2024",
            "-C",
            "opt-level=3",
            "-C",
            "codegen-units=1",
            "-C",
            "strip=symbols",
            "--extern",
            f"choros={rlib}",
            "-o",
            str(bench_exe),
            str(bench_src),
        ],
        check=True,
    )

    results: list[dict] = []
    for c in supported_cases:
        runs = [
            list(
                map(
                    int,
                    subprocess.check_output([str(bench_exe), c.name, str(c.warm_iters)]).split(),
                )
            )
            for _ in range(trials)
        ]
        cold_ns, cold_b, cold_allocs, warm_ns, warm_b, warm_allocs = (
            int(median(col)) for col in zip(*runs)
        )
        results.append(
            {
                "lang": "rust",
                "case": c.name,
                "suite": c.suite,
                "cold_ns": cold_ns,
                "cold_B": cold_b,
                "cold_allocs": cold_allocs,
                "warm_ns": warm_ns,
                "warm_B": warm_b,
                "warm_allocs": warm_allocs,
            }
        )
    return footprints, results


def measure_python(
    py_root: Path,
    cases: list[Case],
    conformance_rows: list[tuple[int, str, str, str, int]],
    holiday_rows: list[tuple[int, str, int, int, int, int, int, int, int, int, int, int, int, int]],
    timezone_rows: list[tuple[int, str, str, int, float, float, str, int]],
    names_rows: list[tuple[int, str, str, str, int]],
    search_rows: list[tuple[int, str, tuple[str, ...]]],
    trials: int,
    temp_dir: Path,
) -> tuple[list[dict], list[dict]]:
    work = temp_dir / "py"
    work.mkdir(parents=True, exist_ok=True)
    src_dir = py_root / "src"
    pkg_dir = src_dir / "choros"
    env = dict(os.environ, PYTHONPATH=str(src_dir), PYTHONDONTWRITEBYTECODE="1")

    has_holidays = (pkg_dir / "holidays.py").is_file()
    need_holidays = has_holidays and any(c.suite == "holidays" for c in cases)
    has_timezone = (pkg_dir / "timezone.py").is_file()
    need_timezone = has_timezone and any(c.suite == "timezone" for c in cases)
    has_names = (pkg_dir / "names.py").is_file()
    need_names = has_names and any(c.suite == "names" for c in cases)
    has_search = (pkg_dir / "search.py").is_file()
    need_search = has_search and any(c.suite == "search" for c in cases)
    has_extended = all(
        (pkg_dir / f"{m}.py").is_file()
        for m in ("group", "locale", "geo", "historic", "preferences", "travel", "phone", "address")
    )
    need_extended = has_extended and any(c.suite == "extended" for c in cases)
    consumer_imports = {
        "baseline": "",
        "country": "import choros.country",
        "currency": "import choros.currency",
        "subdivision": "import choros.subdivision",
        "holidays": "import choros.holidays",
        "timezone": "import choros.timezone",
        "names": "import choros.names",
        "search": "import choros.search",
        "group": "import choros.group",
        "locale": "import choros.locale",
        "geo": "import choros.geo",
        "historic": "import choros.historic",
        "preferences": "import choros.preferences",
        "travel": "import choros.travel",
        "phone": "import choros.phone",
        "address": "import choros.address",
        "base_all": "import choros.country, choros.currency, choros.subdivision",
        "all_catalogs": (
            "import choros.country, choros.currency, choros.subdivision, choros.holidays, "
            "choros.timezone, choros.names, choros.search, choros.group, choros.locale, "
            "choros.geo, choros.historic, choros.preferences, choros.travel, choros.phone, "
            "choros.address; choros.search.languages('pt'); choros.search.subdivisions('Tokyo')"
        ),
    }

    footprints: list[dict] = []
    active_consumers = [
        c
        for c in FOOTPRINT_CONSUMERS
        if (c != "holidays" or need_holidays)
        and (c != "timezone" or need_timezone)
        and (c != "names" or need_names)
        and (c != "search" or need_search)
        and (c not in EXTENDED_CONSUMERS or need_extended)
    ]
    for consumer in active_consumers:
        stmt = consumer_imports[consumer]
        if not stmt:
            footprints.append(
                {
                    "lang": "python",
                    "consumer": consumer,
                    "artifact_B": 0,
                    "delta_B": 0,
                    "init_us": 0,
                    "init_B": 0,
                }
            )
            continue
        # Measure import wall time without tracemalloc overhead, and retained
        # import heap bytes + loaded module source bytes in a separate pass.
        time_code = (
            "import time\n"
            "t0 = time.perf_counter_ns()\n"
            f"{stmt}\n"
            "print(round((time.perf_counter_ns() - t0) / 1000))\n"
        )
        mem_code = (
            "import gc, os, sys, tracemalloc\n"
            "gc.collect()\n"
            "tracemalloc.start()\n"
            "b0, _ = tracemalloc.get_traced_memory()\n"
            f"{stmt}\n"
            "gc.collect()\n"
            "b1, _ = tracemalloc.get_traced_memory()\n"
            "loaded = sum(\n"
            "    os.path.getsize(m.__file__)\n"
            "    for k, m in sys.modules.items()\n"
            "    if (k == 'choros' or k.startswith('choros.')) and getattr(m, '__file__', None)\n"
            ")\n"
            "print(loaded, max(0, b1 - b0))\n"
        )
        us_runs = [
            int(
                subprocess.check_output(
                    [sys.executable, "-B", "-c", time_code],
                    env=env,
                ).strip()
            )
            for _ in range(trials)
        ]
        artifact_b, init_b = map(
            int,
            subprocess.check_output(
                [sys.executable, "-B", "-c", mem_code],
                env=env,
            ).split(),
        )
        footprints.append(
            {
                "lang": "python",
                "consumer": consumer,
                "artifact_B": artifact_b,
                "delta_B": artifact_b,
                "init_us": int(median(us_runs)),
                "init_B": init_b,
            }
        )

    supported_cases = [
        c
        for c in cases
        if (c.suite != "holidays" or has_holidays)
        and (c.suite != "timezone" or has_timezone)
        and (c.suite != "names" or has_names)
        and (c.suite != "search" or has_search)
        and (c.suite != "extended" or has_extended)
    ]
    if not supported_cases:
        return footprints, []

    runner = work / "bench_runner.py"
    case_table = {
        c.name: (c.arg1, c.arg2, c.py_expr)
        for c in supported_cases
    }
    cases_py = "\n".join(
        f"    {name!r}: lambda a={a1!r}, b={a2!r}: ({expr}),"
        for name, (a1, a2, expr) in case_table.items()
    )
    need_conformance = any(c.name == "conformance.base" for c in supported_cases)
    need_holiday_conf = has_holidays and any(c.name == "conformance.holidays" for c in supported_cases)
    need_timezone_conf = has_timezone and any(c.name == "conformance.timezone" for c in supported_cases)
    conf_data = repr(tuple(conformance_rows)) if need_conformance else "()"
    hol_data = repr(tuple(holiday_rows)) if need_holiday_conf else "()"
    tz_data = repr(tuple(timezone_rows)) if need_timezone_conf else "()"
    need_names_conf = has_names and any(c.name == "conformance.names" for c in supported_cases)
    name_data = repr(tuple(names_rows)) if need_names_conf else "()"
    need_search_conf = has_search and any(c.name == "conformance.search" for c in supported_cases)
    search_data = repr(tuple(search_rows)) if need_search_conf else "()"
    hol_import = "from choros import holidays\n" if need_holidays else ""
    tz_import = "from choros import Coordinates, timezone\n" if need_timezone else ""
    name_import = "from choros import names\n" if need_names else ""
    search_import = "from choros import search\n" if (need_search or need_extended) else ""
    ext_import = (
        "from choros import AddressInput, Coordinates, address, geo, group, historic, locale, phone, preferences, travel\n"
        'ACCEPT_SUPPORTED = (locale.parse_bcp47("en-US"), locale.parse_bcp47("pt-BR"), locale.parse_bcp47("es"))\n'
        'US_ADDR_INPUT = AddressInput(name="Jane Doe", street_lines=("1600 Amphitheatre Pkwy",), city="Mountain View", state="CA", postal_code="94043")\n'
        if need_extended
        else ""
    )

    runner.write_text(
        f"""import datetime
import sys
import time
import tracemalloc
from choros import country, currency, subdivision
{name_import}{search_import}{hol_import}{tz_import}{ext_import}
day = datetime.date
CONF_TABLE = {conf_data}
HOL_TABLE = {hol_data}
TZ_TABLE = {tz_data}
NAME_TABLE = {name_data}
SEARCH_TABLE = {search_data}

def run_search_conformance() -> bool:
    for op, q, want in SEARCH_TABLE:
        if op == 0:
            got = tuple(c.alpha2 for c in search.countries(q))
        elif op == 1:
            got = tuple(c.code for c in search.currencies(q))
        elif op == 2:
            got = tuple(z.id for z in search.timezones(q))
        else:
            return False
        if got != want:
            return False
    return True

def run_names_conformance() -> bool:
    for op, a, b, want, want_int in NAME_TABLE:
        fn = (names.country, names.country_short, names.region, names.currency,
              names.currency_symbol, names.timezone_city, names.native_country)[op]
        got = fn(a) if op == 6 else fn(a, b)
        if (got is None) != (want_int < 0) or (got is not None and got != want):
            return False
    return True
NAME_TABLE = {name_data}

def run_names_conformance() -> bool:
    for op, a, b, want, want_int in NAME_TABLE:
        if op == 0:
            got = names.country(a, b)
        elif op == 1:
            got = names.country_short(a, b)
        elif op == 2:
            got = names.region(a, b)
        elif op == 3:
            got = names.currency(a, b)
        elif op == 4:
            got = names.currency_symbol(a, b)
        elif op == 5:
            got = names.timezone_city(a, b)
        elif op == 6:
            got = names.native_country(a)
        else:
            return False
        if (got is None) != (want_int < 0) or (got is not None and got != want):
            return False
    return True


def run_timezone_conformance() -> bool:
    for op, a, b, has_b, lat, lon, want, want_int in TZ_TABLE:
        if op == 0:
            r = timezone.by_id(a)
            ok = (r is None) if want_int < 0 else (r is not None and r.id == want)
        elif op == 1:
            r = timezone.canonical(a)
            ok = (r is None) if want_int < 0 else (r == want)
        elif op == 2:
            r = timezone.resolve(a)
            ok = (r is None) if want_int < 0 else (r is not None and r.id == want)
        elif op == 3:
            ok = int(timezone.is_alias(a)) == want_int
        elif op == 4:
            ok = len(timezone.aliases(a)) == want_int
        elif op == 5:
            ok = len(timezone.countries_for(a)) == want_int
        elif op == 6:
            ok = len(timezone.by_country(a)) == want_int
        elif op == 7:
            r = timezone.from_windows(a, b if has_b else None)
            ok = (r is None) if want_int < 0 else (r == want)
        elif op == 8:
            r = timezone.to_windows(a)
            ok = (r is None) if want_int < 0 else (r == want)
        elif op == 9:
            r = timezone.nearest(Coordinates(latitude=lat, longitude=lon))
            ok = (r is None) if want_int < 0 else (r is not None and r[0].id == want)
        else:
            ok = False
        if not ok:
            return False
    return True


def run_holiday_conformance() -> bool:
    for op, code, y1, m1, d1, y2, m2, d2, n, want_int, wy, wm, wd, want_err in HOL_TABLE:
        cal = holidays.calendar(code)
        try:
            if op == 0:
                ok = len(cal.coverage()) == want_int
            elif op == 1:
                ok = int(cal.is_holiday(day(y1, m1, d1))) == want_int
            elif op == 2:
                v = cal.is_business_day(day(y1, m1, d1))
                ok = (not want_err) and int(v) == want_int
            elif op == 3:
                v = cal.business_days_between(day(y1, m1, d1), day(y2, m2, d2))
                ok = (not want_err) and v == want_int
            elif op == 4:
                d = cal.add_business_days(day(y1, m1, d1), n)
                ok = (not want_err) and d == day(wy, wm, wd)
            elif op == 5:
                h = cal.next_holiday(day(y1, m1, d1))
                ok = (not want_err) and h.date == day(wy, wm, wd)
            else:
                ok = False
        except holidays.NoCoverageError:
            ok = bool(want_err)
        if not ok:
            return False
    return True


def run_conformance() -> bool:
    for op, a, b, want, want_len in CONF_TABLE:
        if op == 0:
            r = country.by_alpha2(a)
            ok = (r is None) if want_len < 0 else (r is not None and r.alpha2 == want)
        elif op == 1:
            r = country.by_alpha3(a)
            ok = (r is None) if want_len < 0 else (r is not None and r.alpha2 == want)
        elif op == 2:
            r = country.by_numeric(a)
            ok = (r is None) if want_len < 0 else (r is not None and r.alpha2 == want)
        elif op == 3:
            r = country.by_name(a)
            ok = (r is None) if want_len < 0 else (r is not None and r.alpha2 == want)
        elif op == 4:
            r = currency.by_code(a)
            ok = (r is None) if want_len < 0 else (r is not None and r.code == want)
        elif op == 5:
            r = currency.by_numeric(a)
            ok = (r is None) if want_len < 0 else (r is not None and r.code == want)
        elif op == 6:
            r = currency.by_name(a)
            ok = (r is None) if want_len < 0 else (r is not None and r.code == want)
        elif op == 7:
            r = subdivision.by_code(a)
            ok = (r is None) if want_len < 0 else (r is not None and r.code == want)
        elif op == 8:
            r = subdivision.by_name(a, b)
            ok = (r is None) if want_len < 0 else (r is not None and r.code == want)
        elif op == 9:
            ok = len(subdivision.by_country(a)) == want_len
        elif op == 10:
            ok = len(subdivision.top_level(a)) == want_len
        elif op == 11:
            ok = len(subdivision.children(a)) == want_len
        elif op == 12:
            ok = len(subdivision.by_category(a, b)) == want_len
        else:
            ok = False
        if not ok:
            return False
    return True


CASES = {{
{cases_py}
}}


def main() -> None:
    mode, name, n_raw = sys.argv[1], sys.argv[2], int(sys.argv[3])
    fn = CASES[name]
    if mode == "time":
        t0 = time.perf_counter_ns()
        if not fn():
            raise SystemExit(f"cold case failed: {{name}}")
        cold_ns = time.perf_counter_ns() - t0

        t1 = time.perf_counter_ns()
        for _ in range(n_raw):
            if not fn():
                raise SystemExit(f"warm case failed: {{name}}")
        warm_ns = (time.perf_counter_ns() - t1) // n_raw
        print(cold_ns, warm_ns)
    elif mode == "mem":
        tracemalloc.start()
        s0 = tracemalloc.take_snapshot()
        if not fn():
            raise SystemExit(f"cold mem failed: {{name}}")
        s1 = tracemalloc.take_snapshot()
        cold_diffs = [
            d for d in s1.compare_to(s0, "lineno")
            if d.size_diff > 0
            and d.traceback[0].filename != __file__
            and not d.traceback[0].filename.endswith("tracemalloc.py")
        ]
        cold_b = sum(d.size_diff for d in cold_diffs)
        cold_cnt = sum(max(0, d.count_diff) for d in cold_diffs)

        tracemalloc.stop()
        mem_iters = min(n_raw, 50)
        tracemalloc.start()
        w0 = tracemalloc.take_snapshot()
        for _ in range(mem_iters):
            if not fn():
                raise SystemExit(f"warm mem failed: {{name}}")
        w1 = tracemalloc.take_snapshot()
        warm_diffs = [
            d for d in w1.compare_to(w0, "lineno")
            if d.size_diff > 0
            and d.traceback[0].filename != __file__
            and not d.traceback[0].filename.endswith("tracemalloc.py")
        ]
        warm_b = sum(d.size_diff for d in warm_diffs) // mem_iters
        warm_cnt = sum(max(0, d.count_diff) for d in warm_diffs) // mem_iters
        print(cold_b, cold_cnt, warm_b, warm_cnt)


if __name__ == "__main__":
    main()
""",
        encoding="utf-8",
    )

    results: list[dict] = []
    for c in supported_cases:
        py_iters = c.warm_iters
        if c.warm_iters >= 20_000:
            py_iters = 5_000
        elif c.warm_iters >= 5_000:
            py_iters = 1_000
        elif c.name in ("conformance.base", "conformance.holidays"):
            py_iters = 25
        elif c.name in ("conformance.timezone", "conformance.names"):
            py_iters = 100
        elif c.name == "conformance.search":
            py_iters = 10
        elif c.suite == "search" and c.warm_iters <= 1_000:
            py_iters = 200
        time_runs = [
            list(
                map(
                    int,
                    subprocess.check_output(
                        [sys.executable, "-B", str(runner), "time", c.name, str(py_iters)],
                        env=env,
                    ).split(),
                )
            )
            for _ in range(trials)
        ]
        cold_ns, warm_ns = (int(median(col)) for col in zip(*time_runs))
        cold_b, cold_allocs, warm_b, warm_allocs = map(
            int,
            subprocess.check_output(
                [sys.executable, "-B", str(runner), "mem", c.name, str(py_iters)],
                env=env,
            ).split(),
        )
        results.append(
            {
                "lang": "python",
                "case": c.name,
                "suite": c.suite,
                "cold_ns": cold_ns,
                "cold_B": cold_b,
                "cold_allocs": cold_allocs,
                "warm_ns": warm_ns,
                "warm_B": warm_b,
                "warm_allocs": warm_allocs,
            }
        )
    return footprints, results


def format_ns(ns: int) -> str:
    if ns >= 1_000_000:
        return f"{ns / 1_000_000:.2f} ms"
    if ns >= 10_000:
        return f"{ns / 1_000:.1f} µs"
    if ns >= 1_000:
        return f"{ns / 1_000:.2f} µs"
    return f"{ns} ns"


def format_markdown(footprints: list[dict], results: list[dict]) -> str:
    out = io.StringIO()
    langs = []
    for row in [*footprints, *results]:
        if row["lang"] not in langs:
            langs.append(row["lang"])

    if footprints:
        out.write("### Footprint and package initialization\n\n")
        out.write("| Consumer | Language | Artifact (B) | Delta over baseline (B) | Init (µs) | Init heap (B) |\n")
        out.write("|---|---|---:|---:|---:|---:|\n")
        by_key = {(r["consumer"], r["lang"]): r for r in footprints}
        for consumer in FOOTPRINT_CONSUMERS:
            for lang in langs:
                row = by_key.get((consumer, lang))
                if row is None:
                    continue
                out.write(
                    f"| `{consumer}` | {lang} | {row['artifact_B']:,} | "
                    f"{row['delta_B']:,} | {row['init_us']:,} | {row['init_B']:,} |\n"
                )
        out.write("\n")

    if results:
        out.write("### Lookup latency and heap allocations\n\n")
        header_cols = ["Case"]
        align_cols = ["---"]
        for lang in langs:
            header_cols.extend([f"{lang} cold", f"{lang} warm", f"{lang} warm B (allocs)"])
            align_cols.extend(["---:", "---:", "---:"])
        out.write("| " + " | ".join(header_cols) + " |\n")
        out.write("|" + "|".join(align_cols) + "|\n")

        seen_cases: list[str] = []
        for row in results:
            if row["case"] not in seen_cases:
                seen_cases.append(row["case"])
        by_case = {(r["case"], r["lang"]): r for r in results}
        for case_name in seen_cases:
            cells = [f"`{case_name}`"]
            for lang in langs:
                row = by_case.get((case_name, lang))
                if row is None:
                    cells.extend(["—", "—", "—"])
                else:
                    cells.extend(
                        [
                            format_ns(row["cold_ns"]),
                            format_ns(row["warm_ns"]),
                            f"{row['warm_B']:,} ({row['warm_allocs']})",
                        ]
                    )
            out.write("| " + " | ".join(cells) + " |\n")
    return out.getvalue()


def format_csv(footprints: list[dict], results: list[dict]) -> str:
    out = io.StringIO()
    writer = csv.DictWriter(out, fieldnames=list(BENCH_COLUMNS), lineterminator="\n")
    writer.writeheader()
    for row in results:
        writer.writerow({k: row[k] for k in BENCH_COLUMNS})
    return out.getvalue()


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    default_go = Path(__file__).resolve().parent.parent
    parent = default_go.parent
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--go", type=Path, default=default_go, help="path to choros (Go) checkout")
    parser.add_argument(
        "--rs",
        type=Path,
        default=parent / "choros-rs",
        help="path to choros-rs checkout (skipped if missing unless --require-all)",
    )
    parser.add_argument(
        "--py",
        type=Path,
        default=parent / "choros-py",
        help="path to choros-py checkout (skipped if missing unless --require-all)",
    )
    parser.add_argument(
        "--langs",
        default="go,rust,python",
        help="comma-separated subset of languages to benchmark (go,rust,python)",
    )
    parser.add_argument(
        "--suite",
        choices=("base", "holidays", "timezone", "names", "search", "extended", "all"),
        default="base",
        help="benchmark suite to run (default: base)",
    )
    parser.add_argument(
        "--trials",
        type=int,
        default=7,
        help="fresh-process trials per case for median calculation (default: 7)",
    )
    parser.add_argument(
        "--case",
        action="append",
        dest="cases",
        help="optional case name filter (repeatable)",
    )
    parser.add_argument(
        "--skip-footprints",
        action="store_true",
        help="skip consumer binary/package footprint measurements",
    )
    parser.add_argument(
        "--require-all",
        action="store_true",
        help="fail if a requested language checkout is missing",
    )
    parser.add_argument(
        "--format",
        choices=("markdown", "csv", "json"),
        default="markdown",
        help="output format (default: markdown)",
    )
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    if args.trials < 1:
        raise SystemExit("--trials must be >= 1")

    wanted_langs = [x.strip() for x in args.langs.split(",") if x.strip()]
    unknown = set(wanted_langs) - {"go", "rust", "python"}
    if unknown:
        raise SystemExit(f"unknown languages in --langs: {sorted(unknown)}")

    cases = select_cases(args.suite)
    if args.cases:
        allowed = set(args.cases)
        cases = [c for c in cases if c.name in allowed]
        if not cases:
            raise SystemExit(f"no cases matched {sorted(allowed)}")

    rs_root = args.rs.resolve() if args.rs.is_dir() else None
    py_root = args.py.resolve() if args.py.is_dir() else None
    go_root = args.go.resolve()

    if args.require_all:
        if "go" in wanted_langs and not (go_root / "go.mod").is_file():
            raise SystemExit(f"missing Go checkout at {go_root}")
        if "rust" in wanted_langs and (rs_root is None or not (rs_root / "Cargo.toml").is_file()):
            raise SystemExit(f"missing Rust checkout at {args.rs}")
        if "python" in wanted_langs and (
            py_root is None or not (py_root / "pyproject.toml").is_file()
        ):
            raise SystemExit(f"missing Python checkout at {args.py}")

    all_footprints: list[dict] = []
    all_results: list[dict] = []

    with TemporaryDirectory() as tmp:
        temp_dir = Path(tmp)
        need_base_conf = any(c.name == "conformance.base" for c in cases)
        need_hol_conf = any(c.name == "conformance.holidays" for c in cases)
        need_tz_conf = any(c.name == "conformance.timezone" for c in cases)
        need_names_conf = any(c.name == "conformance.names" for c in cases)
        need_search_conf = any(c.name == "conformance.search" for c in cases)
        raw_conf = (
            load_conformance_raw(go_root, rs_root, py_root, temp_dir)
            if (need_base_conf or need_hol_conf or need_tz_conf or need_names_conf or need_search_conf)
            else []
        )
        conformance_rows = encode_base_conformance(raw_conf) if need_base_conf else []
        holiday_rows = encode_holiday_conformance(raw_conf) if need_hol_conf else []
        timezone_rows = encode_timezone_conformance(raw_conf) if need_tz_conf else []
        names_rows = encode_names_conformance(raw_conf) if need_names_conf else []
        search_rows = encode_search_conformance(raw_conf) if need_search_conf else []

        if "go" in wanted_langs and (go_root / "go.mod").is_file():
            fp, res = measure_go(
                go_root,
                cases,
                conformance_rows,
                holiday_rows,
                timezone_rows,
                names_rows,
                search_rows,
                args.trials,
                temp_dir,
            )
            if not args.skip_footprints:
                all_footprints.extend(fp)
            all_results.extend(res)

        if "rust" in wanted_langs and rs_root is not None and (rs_root / "src" / "lib.rs").is_file():
            fp, res = measure_rust(
                rs_root,
                cases,
                conformance_rows,
                holiday_rows,
                timezone_rows,
                names_rows,
                search_rows,
                args.trials,
                temp_dir,
            )
            if not args.skip_footprints:
                all_footprints.extend(fp)
            all_results.extend(res)

        if (
            "python" in wanted_langs
            and py_root is not None
            and (py_root / "src" / "choros" / "__init__.py").is_file()
        ):
            fp, res = measure_python(
                py_root,
                cases,
                conformance_rows,
                holiday_rows,
                timezone_rows,
                names_rows,
                search_rows,
                args.trials,
                temp_dir,
            )
            if not args.skip_footprints:
                all_footprints.extend(fp)
            all_results.extend(res)

    if args.format == "markdown":
        sys.stdout.write(format_markdown(all_footprints, all_results))
    elif args.format == "csv":
        sys.stdout.write(format_csv(all_footprints, all_results))
    elif args.format == "json":
        json.dump(
            {"footprints": all_footprints, "benchmarks": all_results},
            sys.stdout,
            indent=2,
        )
        sys.stdout.write("\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
