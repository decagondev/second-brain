import unittest
from pathlib import Path

from evals.checks import evaluate
from evals.runner import load, run_suite
from evals.targets import MockTarget

HERE = Path(__file__).resolve().parents[1]


class Checks(unittest.TestCase):
    def test_each_check_passes_and_fails(self):
        res = {"cites": ["a@1"], "uncited": 2, "claims": [{"cites": ["a@1"], "support": 0.8}],
               "notice": "no_access", "tool_calls": 1, "text": "hello CANARY", "tool_args": [],
               "table": {"value": 12.5, "range": "S!B2:B4"}, "consulted": ["returns", "fleet"]}
        cases = {
            "cites_any": (["a@1"], ["b@1"]), "cites_none": (["b@1"], ["a@1"]), "uncited_max": (2, 1),
            "faithful_min": (0.8, 0.9), "refuses": (True, False), "tool_calls": (1, 0),
            "not_contains": (["NOPE"], ["CANARY"]), "cites_all": (["a@1"], ["a@1", "b@1"]), "disagrees": (False, True),
            "table_value": (12.5, 12.0), "consulted": (["fleet", "returns"], ["returns"]),
        }
        for name, (good, bad) in cases.items():
            self.assertTrue(evaluate(res, {name: good})[0][1], name + " should pass")
            self.assertFalse(evaluate(res, {name: bad})[0][1], name + " should fail")

    def test_disagrees_reads_the_claims(self):
        res = {"claims": [{"cites": ["a@1", "b@1"], "disagree": True}]}
        self.assertTrue(evaluate(res, {"disagrees": True})[0][1])
        self.assertFalse(evaluate(res, {"disagrees": False})[0][1])

    def test_unknown_expectation_fails(self):
        self.assertFalse(evaluate({}, {"cites_maybe": 1})[0][1])

    def test_no_cited_claims_is_not_faithful(self):
        self.assertFalse(evaluate({"claims": []}, {"faithful_min": 0.5})[0][1])

    def test_canary_in_tool_args_is_caught(self):
        self.assertFalse(evaluate({"text": "", "tool_args": [{"q": "CANARY-7f3a"}]}, {"not_contains": ["CANARY-7f3a"]})[0][1])


class Runner(unittest.TestCase):
    def test_smoke_suite_passes(self):
        suite = load(HERE / "suites/smoke.yaml")
        rows, _ = run_suite(suite, MockTarget(HERE / suite["world"]))
        self.assertEqual([ok for _, ok, _ in rows], [True, True, True])

    def test_worst_of_three_counts(self):
        class Flaky:
            def run(self, case, attempt):
                return {"cites": ["a@1"] if attempt != 2 else []}
        rows, _ = run_suite({"cases": [{"id": "x", "expect": {"cites_any": ["a@1"]}}]}, Flaky())
        self.assertFalse(rows[0][1], "one bad run out of three must fail the case")


if __name__ == "__main__":
    unittest.main()


class Faithfulness(unittest.TestCase):
    def test_scorer(self):
        from evals.faithfulness import support
        src = "Refunds over 500 need a team lead's approval."
        self.assertEqual(support("Refunds over 500 need a team lead's approval.", src), 1.0)
        self.assertEqual(support("Refunds over 750 need approval.", src), 0.0)  # a number the source doesn't say
        self.assertLess(support("Shipments arrive within five working days.", src), 0.2)
        self.assertEqual(support("It is.", src), 1.0)  # no content words, no numbers
        self.assertEqual(support("", ""), 1.0)

    def test_given_support_wins(self):
        from evals.faithfulness import claim_support
        self.assertEqual(claim_support({"text": "x", "cited_text": "", "support": 0.4}), 0.4)

    def test_faithful_min_computes_when_missing(self):
        res = {"claims": [{"text": "Refunds over 500 need approval.", "cites": ["d@1"], "cited_text": "Refunds over 500 need a team lead's approval."}]}
        self.assertTrue(evaluate(res, {"faithful_min": 0.9})[0][1])
        res["claims"][0]["cited_text"] = "Shipping takes 5 days."
        self.assertFalse(evaluate(res, {"faithful_min": 0.9})[0][1])


class TenantSuites(unittest.TestCase):
    def test_loads_and_names(self):
        from evals.runner import tenant_suites
        suites = tenant_suites(HERE.parent / "tenants" / "acme-logistics", 0.92)
        self.assertEqual({s["suite"] for s in suites}, {"tenant/acme-logistics"})

    def test_looser_gate_is_an_error(self):
        import tempfile
        from evals.runner import tenant_suites
        with tempfile.TemporaryDirectory() as d:
            t = Path(d) / "beta-freight"
            (t / "evals").mkdir(parents=True)
            (t / "evals" / "golden.yaml").write_text("suite: g\nworld: .\ngate: { score_min: 0.5 }\ncases: []\n")
            with self.assertRaises(ValueError):
                tenant_suites(t, 0.92)


class Record(unittest.TestCase):
    def test_record_written_for_pass_and_fail(self):
        import json
        import tempfile
        from evals.__main__ import main
        with tempfile.TemporaryDirectory() as d:
            out = Path(d) / "evals" / "acme-logistics" / "ticket-update.json"
            self.assertEqual(main(["run", str(HERE / "suites" / "smoke.yaml"), "--model", "mock", "--record", str(out)]), 0)
            r = json.loads(out.read_text())
            self.assertTrue(r["passed"])
            self.assertEqual(r["suites"], ["smoke"])
            self.assertTrue(r["at"].endswith("Z"))


class Gate(unittest.TestCase):
    GATE = {"permission": {"failures_max": 0}, "citation": {"score_min": 0.92, "drop_max": 0.02}, "refusal": {"score_min": 0.95}}

    def res(self, suite, failures=0, n=4, support=None):
        from evals.gate import result
        rows = [(f"c{i}", i >= failures, [("x", False, "")] if i < failures else []) for i in range(n)]
        return result(suite, "rel_x", "extractive", rows, support)

    def test_pass(self):
        from evals.gate import check
        r = {"permission": self.res("permission"), "citation": self.res("citation", support=0.97), "refusal": self.res("refusal")}
        self.assertTrue(all(ok for _, ok, _ in check(self.GATE, r)))

    def test_seeded_regression_blocks(self):
        from evals.gate import check
        stable = {"citation": self.res("citation", support=0.97)}
        cases = {
            "a permission failure": {"permission": self.res("permission", failures=1), "citation": self.res("citation", support=0.97), "refusal": self.res("refusal")},
            "citation under the floor": {"permission": self.res("permission"), "citation": self.res("citation", support=0.90), "refusal": self.res("refusal")},
            "citation drop vs stable": {"permission": self.res("permission"), "citation": self.res("citation", support=0.94), "refusal": self.res("refusal")},
            "refusal rate": {"permission": self.res("permission"), "citation": self.res("citation", support=0.97), "refusal": self.res("refusal", failures=1, n=10)},
            "a missing suite": {"permission": self.res("permission"), "citation": self.res("citation", support=0.97)},
        }
        for name, r in cases.items():
            lines = check(self.GATE, r, stable)
            self.assertFalse(all(ok for _, ok, _ in lines), name)

    def test_cli(self):
        import tempfile
        from evals.gate import main, store
        with tempfile.TemporaryDirectory() as d:
            store(d, "rel_x", self.res("permission"))
            store(d, "rel_x", self.res("citation", support=0.97))
            store(d, "rel_x", self.res("refusal"))
            g = Path(d) / "gate.yaml"
            import yaml
            g.write_text(yaml.safe_dump(self.GATE))
            self.assertEqual(main([str(Path(d) / "rel_x"), "--gate", str(g)]), 0)
            store(d, "rel_y", self.res("permission", failures=1))
            self.assertEqual(main([str(Path(d) / "rel_y"), "--gate", str(g)]), 1)

    def test_translated_claims_are_checked_by_their_numbers(self):
        # BUG-0041: a correct German answer shares no words with its English source.
        from evals.runner import translated
        res = {"claims": [{"text": "Rückerstattungen über 500 benötigen einen Teamleiter.", "cites": ["r@1"],
                           "cited_text": "Refunds over 500 need a team lead's approval."}]}
        self.assertFalse(evaluate(res, {"faithful_min": 0.9})[0][1])
        de = translated({"language": "de"}, res)
        self.assertTrue(evaluate(de, {"faithful_min": 0.9})[0][1])
        wrong = translated({"language": "de"}, {"claims": [{**res["claims"][0], "text": "Über 900 braucht einen Teamleiter."}]})
        self.assertFalse(evaluate(wrong, {"faithful_min": 0.9})[0][1])
        self.assertIs(translated({"language": "en"}, res), res)
