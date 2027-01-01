# SPDX-License-Identifier: MPL-2.0
"""Check the evidence and fail closed on incomplete or misaligned runs."""
import json
import unittest

from measure import inputs
from summarize import EVIDENCE, summary, totals


class EvidenceTests(unittest.TestCase):
    def setUp(self):
        _, self.tasks = inputs()
        with (EVIDENCE / "full.jsonl").open(encoding="utf-8") as stream:
            self.rows = [json.loads(line) for line in stream]

    def test_recorded_totals(self):
        saved = json.loads((EVIDENCE / "summary.json").read_text(encoding="utf-8"))
        self.assertEqual(summary(EVIDENCE), saved)
        self.assertEqual(saved["matching_selections"], len(self.tasks))

    def test_missing_and_reordered(self):
        for rows in (self.rows[1:], self.rows[:-1], self.rows[::-1]):
            with self.assertRaises(ValueError):
                totals(self.tasks, rows, False)

    def test_invalid_fields(self):
        for change in ({"selected": []}, {"choice": "X"}, {"tokens": 1025},
                       {"chars": 0}, {"logits": {"B": 1}}):
            rows = [dict(self.rows[0], **change), *self.rows[1:]]
            with self.assertRaises(ValueError):
                totals(self.tasks, rows, False)

    def test_unscored_controls(self):
        self.rows[-1]["choice"] = "D"
        with self.assertRaises(ValueError):
            totals(self.tasks, self.rows, False)


if __name__ == "__main__":
    unittest.main()
