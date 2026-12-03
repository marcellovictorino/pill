"""The median view: python3 -m unittest discover -s evals -p 'test_*.py'

Why it exists: the model reports compare a few samples per task by median and range, so a single bad run shows
as a range rather than dragging a mean down unnoticed. The fixture is MiniCPM's six go-notes runs of 15 October
2026, as recorded in the MiniCPM report; the expected values are worked out by hand, not by the code.
"""
import sys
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


if __name__ == "__main__":
    unittest.main()
