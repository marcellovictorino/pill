"""The landing judge: python3 -m unittest discover -s evals -p 'test_*.py'

Intent source: the maintainer's ask that landing pages be scored by an LLM against a per-task brief ("not only looks
good and consistent but delivers the intent"), calibrated against their own blind ratings. No model, no browser: the
judge call and the page build are stand-ins; expected values are worked out by hand.
"""
import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import landing_judge as lj  # noqa: E402


def answer(verdicts, audience=16, design=20, polish=12, label="Good"):
    return {"lines": [{"verdict": v, "reason": "r"} for v in verdicts], "audience_copy": audience,
            "design_fit": design, "polish": polish, "label": label, "summary": "s"}


ALL_CLEAR = ["clear"] * 7


class Scoring(unittest.TestCase):
    def test_points_are_summed_from_the_verdicts_not_taken_from_the_judge(self):
        # Brief: 40 * (5 clear + 1 partial * 0.5) / 7 = 31.43. Plus 16 + 20 + 12 = 79.4 (rounded to one place).
        res = lj.score(answer(["clear"] * 5 + ["partial", "missing"]), 7)
        self.assertAlmostEqual(res["parts"]["brief"], 40 * 5.5 / 7)
        self.assertEqual(res["score"], 79.4)

    def test_each_component_is_capped_at_its_maximum(self):
        # 40 + 20 + 25 + 15 = 100 however generous the judge is.
        self.assertEqual(lj.score(answer(ALL_CLEAR, 99, 99, 99), 7)["score"], 100)

    def test_a_page_missing_every_line_and_scoring_nothing_is_zero(self):
        self.assertEqual(lj.score(answer(["missing"] * 7, 0, 0, 0, "Bad"), 7)["score"], 0)

    def test_a_malformed_answer_is_refused(self):
        with self.assertRaises(ValueError):
            lj.score(answer(["clear"] * 6), 7)  # one line short
        with self.assertRaises(ValueError):
            lj.score(answer(["fine"] + ["clear"] * 6), 7)
        with self.assertRaises(ValueError):
            lj.score(answer(ALL_CLEAR, label="Great"), 7)

    def test_a_malformed_answer_is_asked_again_once_and_a_second_one_fails(self):
        replies = iter([{"lines": []}, answer(ALL_CLEAR)])
        res = lj.judge_page(["a"] * 7, Path("/x"), lambda prompt, page: next(replies))
        self.assertEqual(res["score"], 40 + 16 + 20 + 12)
        with self.assertRaises(ValueError):
            lj.judge_page(["a"] * 7, Path("/x"), lambda prompt, page: {"lines": []})


class Briefs(unittest.TestCase):
    def test_every_landing_task_has_seven_numbered_lines(self):
        for t in lj.LANDING_TASKS:
            self.assertEqual(len(lj.load_brief(t)), 7, t)

    def test_the_wrong_brief_is_another_landing_task_for_every_task(self):
        for t in lj.LANDING_TASKS:
            self.assertNotEqual(lj.wrong_task(t), t)
            self.assertIn(lj.wrong_task(t), lj.LANDING_TASKS)

    def test_weights_are_the_approved_forty_sixty_and_sum_to_one(self):
        self.assertEqual(lj.LANDING_WEIGHTS, {"checks": 0.4, "judge": 0.6})


def make_run(task, agent="pi:secret-model-q4"):
    d = Path(tempfile.mkdtemp()) / f"20261209-{task}-{agent.replace(':', '-')}" / "run-1"
    d.mkdir(parents=True)
    (d / "result.json").write_text(json.dumps({"task": task, "agent": agent, "run": 1, "rundir": str(d)}))
    return d


def fake_page(ok=True):
    def prepare(rundir):
        if not ok:
            return None, "tsc error"
        page = Path(tempfile.mkdtemp()) / "page"
        page.mkdir()
        (page / "text.txt").write_text("words")
        (page / "1440-1.png").write_bytes(b"x")
        return page, ""
    return prepare


class Judging(unittest.TestCase):
    def args(self, *dirs):
        return type("A", (), {"run_dir": [str(d) for d in dirs]})

    def test_the_judge_never_sees_the_model_or_the_results_path_and_gets_the_brief(self):
        # The judge is blind to the model and the check score: that is what makes its score independent of them.
        run = make_run("web-landing-nursery")
        seen = []

        def ask(prompt, page):
            seen.append((prompt, str(page)))
            return answer(ALL_CLEAR)
        lj.cmd_judge(self.args(run), ask, fake_page())
        prompt, page = seen[0]
        self.assertNotIn("secret-model", prompt + page)
        self.assertNotIn(str(run), prompt)
        for line in lj.load_brief("web-landing-nursery"):
            self.assertIn(line, prompt)
        saved = json.loads((run / lj.JUDGED_FILE).read_text())
        self.assertEqual((saved["judged"], saved["brief_task"], saved["score"]), (True, "web-landing-nursery", 88))

    def test_a_page_that_does_not_build_is_recorded_as_not_judged(self):
        run = make_run("web-landing-tax")

        def ask(prompt, page):
            raise AssertionError("a page that does not build must not reach the judge")
        lj.cmd_judge(self.args(run), ask, fake_page(ok=False))
        saved = json.loads((run / lj.JUDGED_FILE).read_text())
        self.assertEqual((saved["judged"], saved["reason"]), (False, "build failed"))

    def test_a_judge_timeout_leaves_that_run_unjudged_and_the_next_run_still_judged(self):
        # Roborev, Oct-Nov 2026: one slow judge call must not abort the batch or lose the runs already judged.
        first, second, third = (make_run("web-landing-nursery") for _ in range(3))
        calls = []

        def ask(prompt, page):
            calls.append(page)
            if len(calls) == 2:
                raise RuntimeError("judge timed out after 900s")
            return answer(ALL_CLEAR)
        lj.cmd_judge(self.args(first, second, third), ask, fake_page())
        saved = [json.loads((r / lj.JUDGED_FILE).read_text()) for r in (first, second, third)]
        self.assertEqual([s["judged"] for s in saved], [True, False, True])
        self.assertEqual(saved[1]["reason"], "judge timed out after 900s")


class SelfCheck(unittest.TestCase):
    def test_a_page_is_judged_twice_on_its_own_brief_and_once_on_the_next_tasks(self):
        prompts = []
        outcomes = iter([answer(ALL_CLEAR, label="Good"), answer(["clear"] * 6 + ["partial"], label="Ok"),
                         answer(["missing"] * 7, label="Bad")])

        def ask(prompt, page):
            prompts.append(prompt)
            return next(outcomes)
        res = lj.selfcheck_page("web-landing-mars", Path("/x"), ask)
        own, other = lj.load_brief("web-landing-mars")[0], lj.load_brief("web-landing-nursery")[0]
        self.assertTrue(own in prompts[0] and own in prompts[1] and other not in prompts[1])
        self.assertTrue(other in prompts[2] and own not in prompts[2])
        # 40 + 48 = 88 against 40 * 6.5 / 7 + 48 = 85.1: a 2.9 point gap; the wrong brief scores 0 on the brief.
        self.assertEqual((res["first"], res["second"], res["delta"]), (88, 85.1, 2.9))
        self.assertFalse(res["labels_agree"])
        self.assertTrue(res["matched_beats_wrong"])


class Agreement(unittest.TestCase):
    def setup_run(self, score, label, judged=True):
        d = Path(tempfile.mkdtemp())
        (d / lj.JUDGED_FILE).write_text(json.dumps({"judged": judged, "score": score, "label": label}))
        return str(d)

    def test_judge_scores_in_the_same_order_as_the_human_ratings_correlate_fully(self):
        runs = [self.setup_run(s, "Good") for s in (90, 70, 50, 30)]
        key = {"t": {l: {"rundir": r} for l, r in zip("ABCD", runs)}}
        ratings = {"task": "t", "ratings": dict(zip("ABCD", ("Excellent", "Good", "Ok", "Bad")))}
        res = lj.agreement(key, [ratings])
        self.assertEqual((res["rated"], res["spearman_judge_vs_human"], res["meets_target"]), (4, 1.0, True))

    def test_ties_get_average_ranks(self):
        # Judge ranks 4,3,2,1; human Good,Good,Bad,Bad rank 3.5,3.5,1.5,1.5: rho = 4 / sqrt(5 * 4) = 0.894.
        runs = [self.setup_run(s, "Good") for s in (80, 70, 60, 50)]
        key = {"t": {l: {"rundir": r} for l, r in zip("ABCD", runs)}}
        ratings = {"task": "t", "ratings": dict(zip("ABCD", ("Good", "Good", "Bad", "Bad")))}
        self.assertEqual(lj.agreement(key, [ratings])["spearman_judge_vs_human"], 0.894)

    def test_opposite_order_misses_the_target_and_pages_two_steps_apart_are_listed(self):
        runs = [self.setup_run(90, "Excellent"), self.setup_run(40, "Bad"), self.setup_run(60, "Ok", judged=False)]
        key = {"t": {l: {"rundir": r} for l, r in zip("ABC", runs)}}
        ratings = {"task": "t", "ratings": {"A": "Bad", "B": "Good", "C": "Ok"}}
        res = lj.agreement(key, [ratings])
        self.assertEqual(res["rated"], 2)  # the unjudged page is left out
        self.assertFalse(res["meets_target"])
        self.assertEqual([(p["label"], p["human"], p["judge"]) for p in res["two_or_more_steps_apart"]],
                         [("A", "Bad", "Excellent"), ("B", "Good", "Bad")])

    def test_with_fewer_than_three_pairs_there_is_no_correlation(self):
        d = self.setup_run(50, "Ok")
        res = lj.agreement({"t": {"A": {"rundir": d}}}, [{"task": "t", "ratings": {"A": "Ok"}}])
        self.assertIsNone(res["spearman_judge_vs_human"])


if __name__ == "__main__":
    unittest.main()
