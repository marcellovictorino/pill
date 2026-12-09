"""The median view: python3 -m unittest discover -s evals -p 'test_*.py'

Why it exists: the model reports compare a few samples per task by median and range, so a single bad run shows
as a range rather than dragging a mean down unnoticed. The fixture is MiniCPM's six go-notes runs of 15 October
2026, as recorded in the MiniCPM report; the expected values are worked out by hand, not by the code.
"""
import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import summary  # noqa: E402

MINICPM = "pi:minicpm-v-4-7-35b-a3b-ad-iq2-xs-iq2-xxs-64k"


def run(task, score, agent=MINICPM):
    return {"task": task, "agent": agent, "score": score, "total": 100}


class MedianView(unittest.TestCase):
    def test_six_recorded_minicpm_runs_give_their_median_and_range(self):
        # Sorted: 67, 80, 86, 89, 94, 94. The median is the mean of the two middle scores, (86 + 89) / 2.
        rows = [run("go-notes", s) for s in (80, 86, 89, 94, 67, 94)]
        self.assertIn(f"| go-notes | {MINICPM} | 87.5 | 67-94 | 6 |", summary.median_table(rows))

    def test_one_failed_run_does_not_pull_the_median_down(self):
        # The mean would be 66.7; the median stays at the two good runs and the range shows the failure.
        rows = [run("web-kanban", s, "pi:qwen38-x") for s in (100, 100, 0)]
        self.assertIn("| web-kanban | pi:qwen38-x | 100 | 0-100 | 3 |", summary.median_table(rows))

    def test_each_agent_gets_its_own_row_for_the_same_task(self):
        rows = [run("py-clean", 95, MINICPM), run("py-clean", 100, "pi:qwen38-x")]
        table = summary.median_table(rows).splitlines()
        self.assertIn(f"| py-clean | {MINICPM} | 95 | 95-95 | 1 |", table)
        self.assertIn("| py-clean | pi:qwen38-x | 100 | 100-100 | 1 |", table)


class LandingView(unittest.TestCase):
    """Intent source: the maintainer's ask for a landing score that combines the hidden checks (40%) with the
    brief-based LLM judge (60%), with older unjudged scores marked checks only."""

    def landing_run(self, task, checks, judge=None):
        d = Path(tempfile.mkdtemp())
        if judge is not None:
            (d / "landing-judge.json").write_text(json.dumps({"judged": True, "score": judge}))
        return {"task": task, "agent": "pi:x", "score": checks, "total": 100, "rundir": str(d)}

    def test_landing_score_is_forty_percent_checks_plus_sixty_percent_judge(self):
        # 0.4 * 90 + 0.6 * 70 = 36 + 42 = 78.
        table = summary.landing_table([self.landing_run("web-landing-mars", 90, 70)])
        self.assertIn("| web-landing-mars | pi:x | 1 | 1 | 90 | 70 | 78 |", table)

    def test_a_run_without_a_judgement_is_marked_checks_only(self):
        table = summary.landing_table([self.landing_run("web-landing-tax", 88)])
        self.assertIn("| web-landing-tax | pi:x | 1 | 0 | 88 | checks only | checks only |", table)

    def test_only_judged_runs_enter_the_landing_median(self):
        rows = [self.landing_run("web-landing-mars", 100, 80), self.landing_run("web-landing-mars", 0)]
        self.assertIn("| 2 | 1 | 50 | 80 | 88 |", summary.landing_table(rows))  # 0.4 * 100 + 0.6 * 80 = 88

    def test_other_tasks_are_left_out(self):
        self.assertNotIn("go-notes", summary.landing_table([run("go-notes", 90), self.landing_run("web-landing-mars", 90, 70)]))


if __name__ == "__main__":
    unittest.main()

