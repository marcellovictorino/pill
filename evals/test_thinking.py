"""Tier 3 runs measure a thinking model the way it is used: python3 -m unittest discover -s evals -p 'test_*.py'

Why they exist (maintainer, 5 Dec 2026): a model registered as thinking is used with thinking on, so that is how
it has to be measured, and the time limit is protection against a stuck run. The runner started Pi with thinking
off unless the agent name asked otherwise, gave a thinking model the 8,192-token output budget, and counted its
limit on a timer that stops while the Mac sleeps.
A fake `pi`, `pill` and `caffeinate` stand in for the real programs; no model runs.
"""
import argparse
import json
import os
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parent))
import run  # noqa: E402

# The entry pill 0.7.0 wrote in Pi's models.json for gpt-oss-20b registered with reasoning = true (read from a
# 24 GB Mac on 5 Dec 2026), and the one it writes for the catalog's MiniCPM-V 4.7, registered reasoning = false.
THINKS = "gpt-oss-20b-mxfp4-medium-64k"
QUIET = "minicpm-v-4-7-35b-a3b-ad-iq2-xs-iq2-xxs-64k"
PROVIDER = {"api": "openai-completions", "apiKey": "local", "baseUrl": "http://127.0.0.1:11435/v1", "models": [
    {"id": THINKS, "name": THINKS, "reasoning": True, "input": ["text"], "contextWindow": 65536, "maxTokens": 8192},
    {"id": QUIET, "name": QUIET, "reasoning": False, "input": ["text"], "contextWindow": 65536, "maxTokens": 8192},
]}
# Registered on that Mac but failed Tier 2, so pill keeps it out of Pi's models.json.
NOT_OFFERED = "qwen4-35b-a3b-iq1-m-32k"
# Pi 1.8.0's --thinking values besides "off" (`pi --help`).
PI_ON_LEVELS = ("minimal", "low", "medium", "high", "xhigh", "max")

FAKE_PI = """#!/bin/sh
# records how it was launched and whether the keep-awake program is running, then works for a while
{ for a in "$@"; do printf '%s\\n' "$a"; done; } > "$FAKE_LOG/argv"
cp "$PI_CODING_AGENT_DIR/models.json" "$FAKE_LOG/models.json"
i=0
while [ ! -f "$FAKE_LOG/caffeinate" ] && [ $i -lt 50 ]; do sleep 0.1; i=$((i + 1)); done
if kill -0 "$(head -1 "$FAKE_LOG/caffeinate")" 2>/dev/null; then : > "$FAKE_LOG/awake_while_pi_ran"; fi
sleep "${FAKE_PI_WORKS_S:-0}"
"""

FAKE_CAFFEINATE = """#!/bin/sh
# records its process id and arguments, then stays until it is stopped (exec keeps the process id)
printf '%s\\n' "$$" "$@" > "$FAKE_LOG/caffeinate"
exec sleep 600
"""


class Env(unittest.TestCase):
    def setUp(self):
        self.tmp = Path(tempfile.mkdtemp(prefix="pill-thinking-test-"))
        self.addCleanup(lambda: subprocess.run(["rm", "-rf", str(self.tmp)]))
        self.log, self.results = self.tmp / "log", self.tmp / "results"
        agent = self.tmp / "home" / ".pi" / "agent"
        for d in (agent, self.log, self.tmp / "bin"):
            d.mkdir(parents=True)
        (agent / "models.json").write_text(json.dumps({"providers": {"pill": PROVIDER}}))
        for name, body in (("pi", FAKE_PI), ("caffeinate", FAKE_CAFFEINATE), ("pill", "#!/bin/sh\nexit 0\n")):
            p = self.tmp / "bin" / name
            p.write_text(body)
            p.chmod(0o755)
        task = self.tmp / "tasks" / "t"
        (task / "fixture").mkdir(parents=True)
        (task / "task.json").write_text(json.dumps({"id": "t", "timeout_minutes": 1}))
        (task / "spec.md").write_text("do it")
        (task / "verify.py").write_text(
            'import json\nprint(json.dumps({"score": 80, "total": 100, "checks": []}))\n')
        patches = [mock.patch.dict(os.environ, {"HOME": str(self.tmp / "home"), "FAKE_LOG": str(self.log),
                                                 "PILL_HOME": str(self.tmp / "pillhome"),
                                                 "PATH": f"{self.tmp / 'bin'}{os.pathsep}{os.environ['PATH']}"}),
                   mock.patch.object(run, "TASKS", self.tmp / "tasks"),
                   mock.patch.object(run, "RESULTS", self.results),
                   mock.patch.object(run, "MemorySampler", mock.MagicMock())]
        for p in patches:
            p.start()
            self.addCleanup(p.stop)
        run.MemorySampler.return_value.start.return_value.stop.return_value = {}
        self.addCleanup(self.stop_caffeinate)

    def stop_caffeinate(self):
        if (self.log / "caffeinate").exists():
            subprocess.run(["kill", "-9", self.caffeinate()[0]], stderr=subprocess.DEVNULL)

    def go(self, agent, ctx=0, timeout_min=0):
        run.cmd_run(argparse.Namespace(task="t", agent=agent, runs=1, timeout_min=timeout_min, personal=False,
                                       ctx=ctx, variant=""))

    def thinking(self):
        argv = (self.log / "argv").read_text().split("\n")
        return argv[argv.index("--thinking") + 1]

    def pi_entry(self, model):
        """The provider entry of the model Pi was started on, which has to be the model the run asked for."""
        argv = (self.log / "argv").read_text().split("\n")
        selected = argv[argv.index("--model") + 1]
        self.assertEqual(selected, f"pill/{model}")
        models = json.loads((self.log / "models.json").read_text())["providers"]["pill"]["models"]
        return next(m for m in models if f"pill/{m['id']}" == selected)

    def record(self):
        return json.loads((self.results / "index.jsonl").read_text())

    def caffeinate(self):
        return (self.log / "caffeinate").read_text().split()

    def clock_ahead_once_pi_runs(self, seconds):
        """A Mac that slept that long while the model worked: time.time, which counts through a sleep, jumps
        ahead once Pi has started, and time.monotonic, which stops during one, is left alone. The runner's
        own choice between the two stays in play.
        """
        started, wall = self.log / "argv", time.time
        patch = mock.patch.object(time, "time", lambda: wall() + (seconds if started.exists() else 0))
        patch.start()
        self.addCleanup(patch.stop)


class Thinking(Env):
    def test_a_model_registered_as_thinking_runs_with_thinking_on_and_room_to_reason(self):
        self.go(f"pi:{THINKS}")
        level = self.thinking()
        self.assertIn(level, PI_ON_LEVELS)
        # Half the 65,536 window is 32,768, which is also the most a thinking model gets.
        self.assertEqual(self.pi_entry(THINKS)["maxTokens"], 32768)
        # The record names the thinking state, so these runs never share a summary row with thinking-off ones.
        self.assertEqual(self.record()["agent"], f"pi:{THINKS}:{level}")

    def test_a_model_registered_with_thinking_off_runs_with_it_off_and_keeps_its_budget(self):
        self.go(f"pi:{QUIET}")
        self.assertEqual(self.thinking(), "off")
        self.assertEqual(self.pi_entry(QUIET), PROVIDER["models"][1])
        self.assertEqual(self.record()["agent"], f"pi:{QUIET}")

    def test_off_in_the_agent_name_wins_over_a_thinking_registration(self):
        self.go(f"pi:{THINKS}:off")
        self.assertEqual(self.thinking(), "off")
        self.assertEqual(self.record()["agent"], f"pi:{THINKS}")

    def test_a_level_in_the_agent_name_turns_thinking_on_for_a_model_registered_off(self):
        self.go(f"pi:{QUIET}:high")
        self.assertEqual(self.thinking(), "high")
        entry = self.pi_entry(QUIET)
        # Pi sends the thinking switch only for an entry marked as reasoning.
        self.assertEqual((entry["reasoning"], entry["maxTokens"]), (True, 32768))
        self.assertEqual(self.record()["agent"], f"pi:{QUIET}:high")

    def test_a_32k_thinking_model_gets_half_its_window(self):
        self.go(f"pi:{NOT_OFFERED}:medium", ctx=32768)
        entry = self.pi_entry(NOT_OFFERED)
        self.assertEqual((entry["contextWindow"], entry["maxTokens"]), (32768, 16384))

    def test_a_thinking_model_never_gets_more_than_32768_tokens(self):
        # Half of this window would be 49,152, and the quarter a thinking-off model gets 24,576.
        self.go(f"pi:{THINKS}", ctx=98304)
        entry = self.pi_entry(THINKS)
        self.assertEqual((entry["contextWindow"], entry["maxTokens"]), (98304, 32768))

    def test_a_model_pill_does_not_offer_to_pi_needs_its_thinking_and_window_named(self):
        # Its registration cannot be read, and thinking off by default is the unfairness these tests are about.
        with self.assertRaises(SystemExit) as stopped:
            self.go(f"pi:{NOT_OFFERED}")
        self.assertIn(f"pi:{NOT_OFFERED}:off or pi:{NOT_OFFERED}:medium", str(stopped.exception))
        # With thinking on, the budget is half a window the runner cannot know either.
        with self.assertRaises(SystemExit) as stopped:
            self.go(f"pi:{NOT_OFFERED}:medium")
        self.assertIn("--ctx", str(stopped.exception))
        self.assertFalse((self.log / "argv").exists())  # Pi never started
        self.assertFalse(self.results.exists())  # and nothing was written


class TimeLimit(Env):
    def test_the_limit_counts_on_the_clock_not_on_time_awake(self):
        # Pi works for 20 seconds, the limit is 30, and 45 pass on the clock: a Mac asleep for most of them.
        self.clock_ahead_once_pi_runs(45)
        started = time.monotonic()
        with mock.patch.dict(os.environ, {"FAKE_PI_WORKS_S": "20"}):
            self.go(f"pi:{QUIET}", timeout_min=0.5)
        self.assertLess(time.monotonic() - started, 10)  # stopped at the next look at the clock
        rec = self.record()
        self.assertTrue(rec["timed_out"])
        self.assertTrue(45 <= rec["seconds"] < 55, rec["seconds"])

    def test_a_run_that_ends_on_its_own_past_the_limit_exceeded_it(self):
        # Pi finishes at once, but 45 seconds passed on the clock against a limit of 30: the Mac woke up
        # after the deadline and the run ended before the runner's next look at the clock.
        self.clock_ahead_once_pi_runs(45)
        self.go(f"pi:{QUIET}", timeout_min=0.5)
        rec = self.record()
        self.assertEqual(rec["exit"], 0)  # Pi ended on its own; the runner did not stop it
        self.assertTrue(rec["timed_out"])
        self.assertTrue(45 <= rec["seconds"] < 55, rec["seconds"])

    def test_a_run_the_mac_slept_through_is_not_recorded(self):
        # 72 minutes: the gap measured on the night of 4 Dec 2026 (76 minutes on the clock, 231 seconds counted).
        self.clock_ahead_once_pi_runs(72 * 60)
        started = time.monotonic()
        with mock.patch.dict(os.environ, {"FAKE_PI_WORKS_S": "20"}):
            with self.assertRaises(SystemExit) as stopped:
                self.go(f"pi:{QUIET}", timeout_min=30)
        self.assertIn("interrupted: the Mac slept for 72 min during run 1", str(stopped.exception))
        self.assertLess(time.monotonic() - started, 10)  # the 30-minute limit passed on the clock
        self.assertFalse((self.results / "index.jsonl").exists())

    def test_the_mac_is_kept_awake_until_the_runs_end(self):
        self.go(f"pi:{QUIET}")
        pid, *args = self.caffeinate()
        # -i: no idle sleep; -w: for as long as the runner itself lives.
        self.assertEqual(args, ["-i", "-w", str(os.getpid())])
        self.assertTrue((self.log / "awake_while_pi_ran").exists())
        with self.assertRaises(ProcessLookupError):  # let go once the runs are over
            os.kill(int(pid), 0)


if __name__ == "__main__":
    unittest.main()
