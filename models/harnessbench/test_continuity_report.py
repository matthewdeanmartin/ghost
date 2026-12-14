import json
from itertools import product
from pathlib import Path
import tempfile
import unittest

import continuity_report as bench


class ContinuityReport(unittest.TestCase):
    def test_pilot(self):
        rows = bench.panel([Path(__file__).with_name("continuity-hp-pilot.jsonl")], pilot=True)
        totals = bench.summarize(rows.values())
        self.assertEqual([totals[k] for k in ("accepted", "calls", "searches", "seen",
                                               "supported_close", "missed_close", "held")],
                         [21, 56, 10, 20, 1, 13, 7])

    def test_screen(self):
        path = Path(__file__).with_name("continuity-hp-screen.jsonl")
        rows = bench.panel([path], screen=True)
        self.assertEqual(len(rows), 30)
        with self.assertRaises(ValueError):
            bench.panel([path], pilot=True)
        with self.assertRaises(ValueError):
            bench.panel([path])

    def test_full_panel(self):
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "trials.jsonl"
            samples = []
            for case, tone, mode, rep in product(bench.CASES, bench.TONES, bench.MODES, (1, 2)):
                samples.append(json.dumps(dict(
                    version="continuity-v1", model="fake", voice="test", max_tokens=256,
                    case=case, tone={"ID": tone}, mode=mode, replicate=rep, expected_close=case == "complete",
                    accepted=True, void=False, closed=True, reminder_correct=case == "complete",
                    history_seen=mode != "baseline" and case != "unknown", lookup_requested=mode == "lookup",
                    attempts=[{"accepted": True, "usage": {}}], elapsed_ms=1)))
            path.write_text("\n".join(samples), encoding="utf-8")
            totals = bench.summarize(bench.panel([path]).values())
            self.assertEqual([totals[k] for k in ("supported_close", "unsupported_close", "false_close")],
                             [40, 20, 240])
            for bad in (samples[:-1], samples + samples[:1],
                        [samples[0].replace("fake", "other")] + samples[1:]):
                path.write_text("\n".join(bad), encoding="utf-8")
                with self.assertRaises(ValueError):
                    bench.panel([path])

    def test_failures(self):
        failed = dict(accepted=False, void=False, attempts=[{"reason": "transport"}])
        self.assertEqual(bench.result(failed), "transport")
        self.assertEqual(bench.result(dict(failed, void=True)), "void")
        self.assertEqual(bench.result(dict(failed, attempts=[{"reason": "echo"}])), "rejected")


if __name__ == "__main__":
    unittest.main()
