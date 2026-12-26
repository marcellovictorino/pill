"""Every subprocess call with a timeout must handle the timeout where it is made.

Run: python3 -m unittest discover -s evals -p 'test_timeouts_handled.py'
Intent source: roborev flagged this seven times (Oct-Nov 2026): a slow run raised TimeoutExpired out of a batch loop,
aborting the batch and losing the results already gathered. The maintainer asked for a build-failing check.

The check is lexical: a call with a `timeout=` keyword to subprocess.run/check_output/check_call/call or to
Popen.wait/communicate must sit in the body of a `try` whose handler catches TimeoutExpired, SubprocessError or
Exception (or is bare). A function body is judged on its own, so a call inside a helper is not excused by a
`try` around the helper's caller; list such a helper in ALLOWED with the reason the caller covers it.
"""
import ast
import subprocess
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

CATCHES = {"TimeoutExpired", "SubprocessError", "Exception", "BaseException"}
TIMED_CALLS = {"run", "check_output", "check_call", "call", "wait", "communicate"}

# (path, enclosing function or "<module>") -> why aborting or deferring to the caller is right.
ALLOWED = {
    ("evals/imagegen/imagegen.py", "validate_determinism"):
        "A one-off two-image reproducibility probe: a timeout means the answer is unknown, so aborting is right "
        "(check=True already aborts on a failed render).",
    ("evals/tasks/go-notes/verify.py", "sh"):
        "Every caller runs inside check(), which turns any exception, TimeoutExpired included, into one failed check.",
    ("evals/tasks/go-notes/verify.py", "nt"):
        "Every caller runs inside check(), which turns any exception, TimeoutExpired included, into one failed check.",
    ("scripts/llama_cpp.py", "server_version"):
        "A one-off `--version` probe of a binary just installed: a hang means the build is unusable, so aborting is right.",
    ("scripts/llama_cpp.py", "try_build"):
        "A single hand-run comparison, not a batch: its finally block stops the router and removes the scratch home, "
        "and the traceback names the timeout.",
}


def _catches(handler):
    if handler.type is None:
        return True
    names = handler.type.elts if isinstance(handler.type, ast.Tuple) else [handler.type]
    return any((n.attr if isinstance(n, ast.Attribute) else getattr(n, "id", "")) in CATCHES for n in names)


def _is_timed_call(node):
    f = node.func
    return (isinstance(f, ast.Attribute) and f.attr in TIMED_CALLS
            and any(k.arg == "timeout" for k in node.keywords))


def unhandled_timeouts(source, filename="<source>"):
    """Return [(line, enclosing function or "<module>")] for each timed subprocess call outside a catching try."""
    found = []

    def walk(node, func, guarded):
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.Lambda)):
            func = getattr(node, "name", "<lambda>")
            guarded = False
        if isinstance(node, ast.Call) and _is_timed_call(node) and not guarded:
            found.append((node.lineno, func))
        if isinstance(node, ast.Try):
            inner = guarded or any(_catches(h) for h in node.handlers)
            for n in node.body:
                walk(n, func, inner)
            for n in node.handlers + node.orelse + node.finalbody:
                walk(n, func, guarded)
            return
        for child in ast.iter_child_nodes(node):
            walk(child, func, guarded)

    walk(ast.parse(source, filename), "<module>", False)
    return found


def checked_files():
    out = subprocess.run(["git", "ls-files", "evals/*.py", "scripts/*.py"], cwd=ROOT, capture_output=True,
                         text=True, check=True, timeout=60).stdout.split()
    return [p for p in out if not Path(p).name.startswith("test_")]


class TimeoutsHandled(unittest.TestCase):
    def test_every_timed_subprocess_call_handles_the_timeout(self):
        problems, used = [], set()
        for path in checked_files():
            for line, func in unhandled_timeouts((ROOT / path).read_text(), path):
                if (path, func) in ALLOWED:
                    used.add((path, func))
                else:
                    problems.append(f"{path}:{line}: subprocess call with timeout= is not inside a try that catches "
                                    f"subprocess.TimeoutExpired (in {func}); one slow run would abort the whole batch")
        if problems:
            self.fail("\n" + "\n".join(problems) + "\nFix: wrap the call in try/except subprocess.TimeoutExpired, "
                      "record that run as timed out and continue with the next. A call where aborting is right "
                      "goes in ALLOWED in evals/test_timeouts_handled.py with the reason.")
        stale = sorted(set(ALLOWED) - used)
        self.assertEqual(stale, [], "ALLOWED entries that no longer match an unhandled call; remove them")

    def test_detector_flags_the_roborev_shapes(self):
        # fa7ba6d: a timed run inside the batch loop with no handler.
        loop = "import subprocess\nfor t in tasks:\n    r = subprocess.run(['x'], timeout=5)\n"
        self.assertEqual(unhandled_timeouts(loop), [(3, "<module>")])
        wait = "def f(p):\n    p.wait(timeout=3)\n    p.communicate(timeout=3)\n"
        self.assertEqual(unhandled_timeouts(wait), [(2, "f"), (3, "f")])
        # A try around the caller does not cover the helper's body.
        helper = ("try:\n    def h():\n        return subprocess.check_output(['x'], timeout=5)\n"
                  "    h()\nexcept Exception:\n    pass\n")
        self.assertEqual(unhandled_timeouts(helper), [(3, "h")])
        # A handler for an unrelated error does not count, and a timed call in a handler or finally is unguarded.
        other = ("try:\n    subprocess.run(['x'], timeout=5)\nexcept ValueError:\n"
                 "    subprocess.run(['y'], timeout=5)\nfinally:\n    subprocess.run(['z'], timeout=5)\n")
        self.assertEqual(unhandled_timeouts(other), [(2, "<module>"), (4, "<module>"), (6, "<module>")])

    def test_detector_accepts_handled_calls(self):
        for exc in ("subprocess.TimeoutExpired", "TimeoutExpired", "subprocess.SubprocessError", "Exception",
                    "(ValueError, subprocess.TimeoutExpired)"):
            src = f"try:\n    subprocess.run(['x'], timeout=5)\nexcept {exc}:\n    pass\n"
            self.assertEqual(unhandled_timeouts(src), [], exc)
        self.assertEqual(unhandled_timeouts("try:\n    subprocess.run(['x'], timeout=5)\nexcept:\n    pass\n"), [])
        self.assertEqual(unhandled_timeouts("subprocess.run(['x'])\n"), [])  # no timeout= means no TimeoutExpired


if __name__ == "__main__":
    unittest.main()
