# SPDX-License-Identifier: MPL-2.0
import json
import tempfile
import unittest
from pathlib import Path

import collect
import summarize


class PilotTests(unittest.TestCase):
    def test_fixtures_cannot_escape(self):
        with tempfile.TemporaryDirectory() as folder:
            base = Path(folder).resolve()
            with self.assertRaises(ValueError):
                collect.fixtures(base, [{"project": "p1", "ref": "../outside"}])
            self.assertFalse((base / "outside").exists())

    def test_frozen_design(self):
        collect.verify_inputs()
        tasks = collect.read_table("tasks.tsv")
        for key in "ABCD":
            self.assertEqual(sum(t["answer"] == key for t in tasks), 5)
        for pid in collect.IDS:
            local = [t for t in tasks if t["project"] == pid]
            self.assertEqual(len(local), 4)
            self.assertEqual({t["kind"] for t in local}, {"direct", "paraphrase", "pair", "indirect"})
            self.assertEqual([t["expected"] for t in local], ["1", "2", "3,4", "5"])

    def test_recompute_and_reject_incomplete_or_swapped_predictions(self):
        evidence = collect.HERE.parents[2] / "docs" / "evidence" / "fs-002"
        tasks = json.loads((evidence / "packets.json").read_text(encoding="utf-8"))["tasks"]
        rows = [json.loads(line) for line in (evidence / "predictions.jsonl").read_text().splitlines()]
        summary = json.loads((evidence / "summary.json").read_text())
        self.assertEqual(summarize.summarize(tasks, rows), summary)
        with self.assertRaises(ValueError):
            summarize.summarize(tasks, rows[1:])
        rows[0], rows[1] = rows[1], rows[0]
        with self.assertRaises(ValueError):
            summarize.summarize(tasks, rows)


if __name__ == "__main__":
    unittest.main()
