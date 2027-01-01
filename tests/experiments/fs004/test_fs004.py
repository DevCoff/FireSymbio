# SPDX-License-Identifier: MPL-2.0
"""Offline integrity checks, independent of the optional model runtime."""
import json
import unittest
from collections import Counter
from copy import deepcopy

from collect import inputs, MODES
from summarize import EVIDENCE, read_groups, report, summarize


class FormatTests(unittest.TestCase):
    def setUp(self):
        self.groups = read_groups(EVIDENCE / "fresh.jsonl")

    def test_recorded_totals_and_pairs(self):
        recorded = json.loads((EVIDENCE / "summary.json").read_text(encoding="utf-8"))
        self.assertEqual(report(EVIDENCE), recorded)
        for cohort in recorded.values():
            base = cohort["results"]["full"]
            for row in cohort["results"].values():
                self.assertEqual(row["correct"], base["correct"] + len(row["gained"]) - len(row["lost"]))
                self.assertEqual(row["tokens_saved"], base["tokens"] - row["tokens"])

    def test_balanced_key(self):
        _, tasks = inputs()
        self.assertEqual(len(tasks), 16)
        for project in ("jardim", "teatro"):
            key = Counter(t["answer"] for t in tasks if t["project"] == project)
            self.assertEqual(key, dict.fromkeys("ABCD", 2))

    def test_only_requested_lines_removed(self):
        for group in self.groups:
            lines = group["full"]["packet"].splitlines()
            for mode, prefix in (("no_paths", "      Caminho existente:"), ("no_reasons", "      Motivo:")):
                expected = [s for s in lines if not s.startswith(prefix)]
                self.assertLess(len(expected), len(lines))
                self.assertEqual(group[mode]["packet"].splitlines(), expected)
            self.assertIn("Decisões vigentes", group["neither"]["packet"])
            self.assertNotIn("Decisões vigentes", group["compact"]["packet"])

    def test_invalid_records(self):
        for mode in MODES:
            for change in ({"mode": "other"}, {"choice": "X"}, {"tokens": 1025}, {"chars": 0},
                           {"logits": {"A": 0}}, {"question": 99}, {"packet": "wrong"}):
                groups = deepcopy(self.groups)
                groups[0][mode].update(change)
                with self.assertRaises(ValueError):
                    summarize(groups)

    def test_duplicates_or_incomplete_runs(self):
        for groups in (self.groups[:-1], self.groups + self.groups[:1], self.groups[::-1]):
            with self.assertRaises(ValueError):
                summarize(groups)

    def test_changed_prior_result(self):
        groups = read_groups(EVIDENCE / "regression.jsonl")
        groups[0]["compact"]["tokens"] += 1
        with self.assertRaisesRegex(ValueError, "FS-003"):
            summarize(groups, replay=True)


if __name__ == "__main__":
    unittest.main()
