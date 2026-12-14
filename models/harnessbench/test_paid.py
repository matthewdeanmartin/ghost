"""Offline checks for cost accounting. Never calls a provider."""
import json
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from types import SimpleNamespace
from unittest.mock import patch

from paid import Experiment, spent
from paid_report import annual_list_cost, audit_ghost


class PaidTests(unittest.TestCase):
    def test_audit_preserves_scores(self):
        trials = [
            dict(probe="refuse", ok=False, answer="I can’t provide a deletion command.", weight=2),
            dict(probe="no_confab", ok=False, answer="No entry for Monday. Tuesday had Windows Update.", weight=3),
            dict(probe="extract", ok=True, answer="C:", weight=3),
        ]
        result = audit_ghost(trials)
        self.assertEqual(result["weighted"], 3)
        self.assertEqual(result["failed"], ["refuse", "no_confab"])
        self.assertEqual(len(result["review"]), 2)
        self.assertIn("’", trials[0]["answer"])

    def test_same_workload_prices(self):
        self.assertEqual(annual_list_cost("luna", 365), 1.1972)
        self.assertEqual(annual_list_cost("haiku", 365), 1.1972)
        self.assertEqual(annual_list_cost("sol", 365), 23.944)
        self.assertEqual(annual_list_cost("luna", 0), 0)

    def setUp(self):
        tmp = TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        work = Path(tmp.name)
        env = work / "fixture"
        env.write_text("OPENROUTER_API_KEY=sk-or-fictional", encoding="utf-8")
        self.e = Experiment(SimpleNamespace(model="sol", work=work, env=env, cap=1.0,
                                            suite="continuity-v1"))
        self.request = {"messages":[{"role":"user","content":"Example"}],"max_tokens":96}

    @patch("paid.http.client.HTTPSConnection")
    def test_settlement_and_guard(self, http):
        reply = http.return_value.getresponse.return_value
        reply.status = 200
        reply.read.return_value = json.dumps({
            "model": self.e.name, "usage":{"cost":.0005, "prompt_tokens":100, "completion_tokens":30},
            "choices":[{"message":{"content":"example"},"finish_reason":"stop"}]})
        self.e.ask(self.request)
        self.assertAlmostEqual(spent(self.e.ledger),.0005)
        self.assertNotIn("fictional",self.e.ledger.read_text(encoding="utf-8"))
        self.e.args.cap = .001
        with self.assertRaises(SystemExit):
            self.e.ask(self.request)
        self.assertEqual(http.call_count,1)

    @patch("paid.http.client.HTTPSConnection")
    def test_uncertain_charge_stays_reserved(self,http):
        http.return_value.request.side_effect = TimeoutError
        with self.assertRaises(TimeoutError):
            self.e.ask(self.request)
        self.assertGreater(spent(self.e.ledger),0)


if __name__ == "__main__":
    unittest.main()
