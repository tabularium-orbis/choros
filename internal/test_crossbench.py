"""Unit tests for internal.crossbench logic (runs without external checkouts)."""

import csv
import io
import unittest

from internal import crossbench


class CrossBenchTests(unittest.TestCase):
    def test_suite_selection_keeps_holidays_out_of_base(self) -> None:
        base = crossbench.select_cases("base")
        holidays = crossbench.select_cases("holidays")
        timezone = crossbench.select_cases("timezone")
        names = crossbench.select_cases("names")
        search = crossbench.select_cases("search")
        extended = crossbench.select_cases("extended")
        both = crossbench.select_cases("all")

        self.assertTrue(all(c.suite == "base" for c in base))
        self.assertTrue(all(not c.name.startswith(("holidays.", "timezone.")) for c in base))
        self.assertTrue(any(c.name == "conformance.base" for c in base))
        self.assertTrue(all(c.suite == "holidays" for c in holidays))
        self.assertTrue(all(c.suite == "timezone" for c in timezone))
        self.assertTrue(all(c.suite == "names" for c in names))
        self.assertTrue(any(c.name == "conformance.names" for c in names))
        self.assertTrue(all(c.suite == "search" for c in search))
        self.assertTrue(any(c.name == "conformance.search" for c in search))
        self.assertTrue(all(c.suite == "extended" for c in extended))
        self.assertTrue(any(c.name == "phone.parse_e164" for c in extended))
        self.assertTrue(any(c.name == "address.render" for c in extended))
        self.assertTrue(any(c.name == "search.subdivisions.text" for c in extended))
        self.assertEqual(
            len(both),
            len(base) + len(holidays) + len(timezone) + len(names) + len(search) + len(extended),
        )
        with self.assertRaises(ValueError):
            crossbench.select_cases("unknown")

    def test_encode_base_conformance_skips_other_suites_and_encodes_scalars_and_lists(self) -> None:
        sample = [
            {"function": "country.by_alpha2", "args": ["br"], "want": "BR"},
            {"function": "country.by_alpha2", "args": ["ZZ"], "want": None},
            {"function": "subdivision.by_name", "args": ["BR", "Sao Paulo"], "want": "BR-SP"},
            {"function": "subdivision.by_country", "args": ["BR"], "want": ["BR-AC", "BR-AL"]},
            {"function": "holidays.is_business_day", "args": ["BR", "2026-01-01"], "want": False},
            {"function": "timezone.by_id", "args": ["America/Sao_Paulo"], "want": "America/Sao_Paulo"},
            {"function": "names.country", "args": ["BR", "pt-BR"], "want": "Brasil"},
            {"function": "search.countries", "args": ["Brazli"], "want": ["BR"]},
            {"function": "group.by_code", "args": ["EU"], "want": "EU"},
            {"function": "locale.by_language", "args": ["por"], "want": "pt"},
            {"function": "geo.shares_border", "args": ["BR", "AR"], "want": True},
            {"function": "historic.by_code", "args": ["SUHH"], "want": "SUHH"},
            {"function": "preferences.by_country", "args": ["BR"], "want": "BR"},
            {"function": "travel.by_country", "args": ["BR"], "want": "BR"},
            {"function": "phone.by_country", "args": ["BR"], "want": "BR"},
            {"function": "address.by_country", "args": ["BR"], "want": "BR"},
        ]
        rows = crossbench.encode_base_conformance(sample)
        self.assertEqual(
            rows,
            [
                (0, "br", "", "BR", 0),
                (0, "ZZ", "", "", -1),
                (8, "BR", "Sao Paulo", "BR-SP", 0),
                (9, "BR", "", "", 2),
            ],
        )

    def test_encode_base_conformance_rejects_empty_or_unknown(self) -> None:
        with self.assertRaisesRegex(ValueError, "no base conformance"):
            crossbench.encode_base_conformance(
                [{"function": "holidays.coverage", "args": ["BR"], "want": [2026]}]
            )
        with self.assertRaisesRegex(ValueError, "unsupported conformance"):
            crossbench.encode_base_conformance(
                [{"function": "unknown.fn", "args": ["x"], "want": "y"}]
            )

    def test_encode_holiday_conformance(self) -> None:
        sample = [
            {"function": "country.by_alpha2", "args": ["br"], "want": "BR"},
            {"function": "holidays.coverage", "args": ["BR"], "want": [2026, 2027]},
            {"function": "holidays.is_holiday", "args": ["BR", "2026-01-01"], "want": True},
            {"function": "holidays.is_business_day", "args": ["AR", "2025-12-31"], "want": None, "error": "no_coverage"},
            {"function": "holidays.business_days_between", "args": ["BR", "2026-01-01", "2027-01-01"], "want": 249},
            {"function": "holidays.add_business_days", "args": ["BR", "2026-06-15", -100], "want": "2026-01-21"},
            {"function": "holidays.next_holiday", "args": ["BR", "2026-01-01"], "want": "2026-04-03"},
        ]
        rows = crossbench.encode_holiday_conformance(sample)
        self.assertEqual(len(rows), 6)
        self.assertEqual(rows[0], (0, "BR", 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0))
        self.assertEqual(rows[2], (2, "AR", 2025, 12, 31, 0, 0, 0, 0, 0, 0, 0, 0, 1))
        self.assertEqual(rows[4], (4, "BR", 2026, 6, 15, 0, 0, 0, -100, 0, 2026, 1, 21, 0))
        self.assertEqual(rows[5], (5, "BR", 2026, 1, 1, 0, 0, 0, 0, 0, 2026, 4, 3, 0))

    def test_encode_timezone_conformance(self) -> None:
        sample = [
            {"function": "country.by_alpha2", "args": ["br"], "want": "BR"},
            {"function": "timezone.by_id", "args": ["america/sao_paulo"], "want": "America/Sao_Paulo"},
            {"function": "timezone.by_id", "args": ["UTC"], "want": None},
            {"function": "timezone.is_alias", "args": ["Asia/Calcutta"], "want": True},
            {"function": "timezone.by_country", "args": ["XK"], "want": ["Europe/Belgrade"]},
            {"function": "timezone.from_windows", "args": ["Eastern Standard Time", "CA"], "want": "America/Toronto"},
            {"function": "timezone.nearest", "args": [-23.5505, -46.6333], "want": "America/Sao_Paulo"},
            {"function": "timezone.nearest", "args": [91.0, 0.0], "want": None},
        ]
        rows = crossbench.encode_timezone_conformance(sample)
        self.assertEqual(len(rows), 7)
        self.assertEqual(rows[0], (0, "america/sao_paulo", "", 0, 0.0, 0.0, "America/Sao_Paulo", 0))
        self.assertEqual(rows[1], (0, "UTC", "", 0, 0.0, 0.0, "", -1))
        self.assertEqual(rows[2], (3, "Asia/Calcutta", "", 0, 0.0, 0.0, "", 1))
        self.assertEqual(rows[3], (6, "XK", "", 0, 0.0, 0.0, "", 1))
        self.assertEqual(rows[4], (7, "Eastern Standard Time", "CA", 1, 0.0, 0.0, "America/Toronto", 0))
        self.assertEqual(rows[5], (9, "", "", 0, -23.5505, -46.6333, "America/Sao_Paulo", 0))
        self.assertEqual(rows[6], (9, "", "", 0, 91.0, 0.0, "", -1))

    def test_encode_names_conformance(self) -> None:
        rows = crossbench.encode_names_conformance([
            {"function": "names.country", "args": ["BR", "pt-BR"], "want": "Brasil"},
            {"function": "names.currency_symbol", "args": ["ZZZ", "en"], "want": None},
            {"function": "timezone.by_id", "args": ["UTC"], "want": "UTC"},
        ])
        self.assertEqual(rows, [(0, "BR", "pt-BR", "Brasil", 0), (4, "ZZZ", "en", "", -1)])
        with self.assertRaisesRegex(ValueError, "no names conformance"):
            crossbench.encode_names_conformance([])

    def test_encode_search_conformance(self) -> None:
        rows = crossbench.encode_search_conformance([
            {"function": "search.countries", "args": ["BRN"], "want": ["BN", "BH"]},
            {"function": "search.currencies", "args": ["r$"], "want": ["BRL"]},
            {"function": "search.timezones", "args": ["+999"], "want": []},
            {"function": "names.country", "args": ["BR", "pt-BR"], "want": "Brasil"},
        ])
        self.assertEqual(
            rows,
            [(0, "BRN", ("BN", "BH")), (1, "r$", ("BRL",)), (2, "+999", ())],
        )
        with self.assertRaisesRegex(ValueError, "no search conformance"):
            crossbench.encode_search_conformance([])

    def test_markdown_and_csv_formatting(self) -> None:
        footprints = [
            {
                "lang": "go",
                "consumer": "country",
                "artifact_B": 2_125_984,
                "delta_B": 909_312,
                "init_us": 0,
                "init_B": 0,
            },
            {
                "lang": "rust",
                "consumer": "country",
                "artifact_B": 420_000,
                "delta_B": 95_000,
                "init_us": 0,
                "init_B": 0,
            },
        ]
        results = [
            {
                "lang": "go",
                "case": "country.by_alpha2",
                "suite": "base",
                "cold_ns": 950,
                "cold_B": 128,
                "cold_allocs": 4,
                "warm_ns": 180,
                "warm_B": 128,
                "warm_allocs": 4,
            },
            {
                "lang": "rust",
                "case": "country.by_alpha2",
                "suite": "base",
                "cold_ns": 210,
                "cold_B": 0,
                "cold_allocs": 0,
                "warm_ns": 95,
                "warm_B": 0,
                "warm_allocs": 0,
            },
        ]

        md = crossbench.format_markdown(footprints, results)
        self.assertIn("`country.by_alpha2`", md)
        self.assertIn("2,125,984", md)
        self.assertIn("128 (4)", md)
        self.assertIn("0 (0)", md)

        raw_csv = crossbench.format_csv(footprints, results)
        parsed = list(csv.DictReader(io.StringIO(raw_csv)))
        self.assertEqual(len(parsed), 2)
        self.assertEqual(parsed[0]["lang"], "go")
        self.assertEqual(parsed[1]["warm_ns"], "95")


if __name__ == "__main__":
    unittest.main()
