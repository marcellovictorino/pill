#!/usr/bin/env python3
"""LLM judge for the web-landing-* pages: does the page deliver its brief, and does it look right for the audience?

  python3 evals/landing_judge.py judge <run-dir>...        # PAID: judge each kept workspace blind; writes landing-judge.json in it
  python3 evals/landing_judge.py selfcheck <run-dir>...    # PAID: each page twice, and once against the wrong task's brief
  python3 evals/landing_judge.py agreement <key.json> <ratings.json>...   # judge vs the human blind ratings (Spearman)

The brief is tasks/<id>/brief.md: seven lines the page must deliver. The judge sees the brief, the page text and
1440 px and 390 px screenshot slices, copied into a folder with neutral names: it never sees the model, the run, the
check score or a path of the results tree. Scoring is 100 points, added up here from the judge's answers, not by the
judge: the brief 40 (each line missing 0, partly 0.5, clearly 1), audience and copy 20, design fit 25, polish 15. It
also gives an overall label (Bad, Ok, Good, Excellent). A page that does not build is not judged.
summary.py --landing combines this with the hidden checks at LANDING_WEIGHTS. Calls the Claude CLI with Opus 5.5.
"""
import argparse
import json
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / "tasks" / "_web"))
import pwlib  # noqa: E402

JUDGE_MODEL = "claude-opus-5-5"
LANDING_WEIGHTS = {"checks": 0.4, "judge": 0.6}  # approved weights: 40% hidden checks, 60% judge
MAX_POINTS = {"brief": 40, "audience_copy": 20, "design_fit": 25, "polish": 15}
LINE_VALUE = {"missing": 0.0, "partial": 0.5, "clear": 1.0}
LABELS = ["Bad", "Ok", "Good", "Excellent"]
LANDING_TASKS = ["web-landing-mars", "web-landing-nursery", "web-landing-tax"]
JUDGED_FILE = "landing-judge.json"


def load_brief(task):
    path = ROOT / "tasks" / task / "brief.md"
    if not path.exists():
        sys.exit(f"no brief for {task}: expected {path}")
    return [ln.split(". ", 1)[1].strip() for ln in path.read_text().splitlines() if ln.strip()]


def wrong_task(task):
    """The next landing task: a brief that is real but does not fit the page, for the mismatch self-check."""
    return LANDING_TASKS[(LANDING_TASKS.index(task) + 1) % len(LANDING_TASKS)]


def prompt_for(brief, page_dir):
    lines = "\n".join(f"{i}. {t}" for i, t in enumerate(brief, 1))
    shots = ", ".join(sorted(p.name for p in page_dir.glob("*.png")))
    return f"""You are a strict art director and copy chief judging one marketing landing page against what its client asked for.

THE BRIEF: the page must deliver these {len(brief)} points.
{lines}

The page is in {page_dir}. Read text.txt (all the visible text) and look at every screenshot with your Read tool:
{shots}
Files named 1440-N.png are a desktop page cut into slices from top to bottom; 390-N.png are the same page on a phone.
Judge only what you see and read. You know nothing else about who made the page.

Answer these:
- "lines": for each brief point in order, "clear" (delivered in substance, specifically), "partial" (touched on, vague or incomplete) or "missing", with a short reason.
- "audience_copy" 0-20: the words are specific, credible and right for the audience and tone in the brief; no filler.
- "design_fit" 0-25: the look (colour, type, spacing, hierarchy, tone) fits the brief's audience and feels deliberate, not a template.
- "polish" 0-15: consistent, no broken layout, clipping, overlap or awkward spacing at either width.
- "label": your overall verdict, one of Bad, Ok, Good, Excellent.
Be strict and use the full range.

Reply with ONLY one JSON object, no prose, no code fence:
{{"lines": [{{"verdict": "clear|partial|missing", "reason": "..."}} , ... {len(brief)} entries],
 "audience_copy": int, "design_fit": int, "polish": int, "label": "Bad|Ok|Good|Excellent", "summary": "two sentences"}}"""


def ask_judge(prompt, page_dir, timeout=900):
    """One Opus 5.5 call through the Claude CLI; returns the parsed JSON object."""
    cmd = ["claude", "-p", "--model", JUDGE_MODEL, "--effort", "medium", "--setting-sources", "project",
           "--strict-mcp-config", "--disable-slash-commands", "--no-session-persistence",
           "--allowedTools", "Read", "--add-dir", str(page_dir)]
    try:
        r = subprocess.run(cmd, input=prompt, capture_output=True, text=True, timeout=timeout)  # stdin: --add-dir is variadic
    except subprocess.TimeoutExpired:
        raise RuntimeError(f"judge timed out after {timeout}s") from None
    text = r.stdout.strip()
    s, e = text.find("{"), text.rfind("}")
    if r.returncode != 0 or s < 0:
        raise RuntimeError(f"judge failed: {(r.stderr or text)[-400:]}")
    return json.loads(text[s:e + 1])


def score(answer, n_lines):
    """The judge's answer as points. The sum is made here so the judge's arithmetic never counts."""
    verdicts = [str(x.get("verdict", "")).lower() for x in answer["lines"]]
    if len(verdicts) != n_lines or any(v not in LINE_VALUE for v in verdicts):
        raise ValueError(f"expected {n_lines} line verdicts of clear, partial or missing; got {verdicts}")
    if answer["label"] not in LABELS:
        raise ValueError(f"label must be one of {LABELS}; got {answer['label']!r}")
    parts = {"brief": MAX_POINTS["brief"] * sum(LINE_VALUE[v] for v in verdicts) / n_lines}
    for k in ("audience_copy", "design_fit", "polish"):
        parts[k] = max(0, min(MAX_POINTS[k], int(answer[k])))
    return {"score": round(sum(parts.values()), 1), "parts": parts, "label": answer["label"],
            "lines": answer["lines"], "summary": answer.get("summary", "")}


def judge_page(brief, page_dir, ask=ask_judge):
    prompt = prompt_for(brief, page_dir)
    try:
        answer = ask(prompt, page_dir)
        return score(answer, len(brief))
    except (ValueError, KeyError, TypeError, json.JSONDecodeError):
        return score(ask(prompt, page_dir), len(brief))  # one retry for a malformed answer; a second failure is an error


def prepare_page(rundir):
    """Build the kept workspace and write the judge's inputs into a folder with neutral names.
    Returns (folder, "") or (None, build log tail) when the page does not build."""
    tmp = Path(tempfile.mkdtemp(prefix="eval-landing-judge-"))
    ws = tmp / "ws"
    shutil.copytree(Path(rundir) / "workspace", ws, symlinks=True)
    link = ws / "node_modules"
    if link.exists() or link.is_symlink():
        link.unlink()
    link.symlink_to(pwlib.WEB / "node_modules")
    ok, log = pwlib.build(ws)
    if not ok:
        shutil.rmtree(tmp, ignore_errors=True)
        return None, log
    page = tmp / "page"
    with pwlib.preview(ws) as url:
        pwlib.run_node("shot_tiles.mjs", url, {"outDir": str(page)})
    shutil.rmtree(ws, ignore_errors=True)
    return page, ""


def run_task(rundir):
    return json.loads((Path(rundir) / "result.json").read_text())["task"]


def cmd_judge(a, ask=ask_judge, prepare=prepare_page):
    for d in a.run_dir:
        task = run_task(d)
        page, log = prepare(d)
        if page is None:
            res = {"judged": False, "reason": "build failed", "log": log}
        else:
            try:
                res = {"judged": True, "judge": JUDGE_MODEL, "brief_task": task, **judge_page(load_brief(task), page, ask)}
            except RuntimeError as e:  # a slow or failed judge call leaves this run unjudged; the other runs go on
                res = {"judged": False, "reason": str(e)}
            finally:
                shutil.rmtree(page.parent, ignore_errors=True)
        (Path(d) / JUDGED_FILE).write_text(json.dumps(res, indent=1))
        print(d, res["score"] if res["judged"] else res["reason"], flush=True)


def selfcheck_page(task, page, ask=ask_judge):
    """Judge the page twice against its own brief and once against another task's brief."""
    first, second = (judge_page(load_brief(task), page, ask) for _ in range(2))
    wrong = judge_page(load_brief(wrong_task(task)), page, ask)
    return {"first": first["score"], "second": second["score"], "delta": round(abs(first["score"] - second["score"]), 1),
            "labels_agree": first["label"] == second["label"], "wrong_brief_task": wrong_task(task),
            "wrong_brief_score": wrong["score"], "matched_beats_wrong": first["parts"]["brief"] > wrong["parts"]["brief"]}


def cmd_selfcheck(a, ask=ask_judge, prepare=prepare_page):
    rows = []
    for d in a.run_dir:
        task = run_task(d)
        page, log = prepare(d)
        if page is None:
            print(f"{d}: build failed, not judged")
            continue
        try:
            rows.append({"rundir": d, "task": task, **selfcheck_page(task, page, ask)})
        finally:
            shutil.rmtree(page.parent, ignore_errors=True)
        print(rows[-1], flush=True)
    summary = {"pages": len(rows), "max_double_judging_delta": max((r["delta"] for r in rows), default=None),
               "labels_agree": f"{sum(r['labels_agree'] for r in rows)}/{len(rows)}",
               "matched_beats_wrong_brief": f"{sum(r['matched_beats_wrong'] for r in rows)}/{len(rows)}"}
    Path(a.out).write_text(json.dumps({"summary": summary, "pages": rows}, indent=1))
    print(json.dumps(summary))


def spearman(xs, ys):
    """Spearman rank correlation with average ranks for ties; None when either side has no spread."""
    def ranks(v):
        order = sorted(range(len(v)), key=lambda i: v[i])
        r = [0.0] * len(v)
        i = 0
        while i < len(order):
            j = i
            while j + 1 < len(order) and v[order[j + 1]] == v[order[i]]:
                j += 1
            for k in range(i, j + 1):
                r[order[k]] = (i + j) / 2 + 1
            i = j + 1
        return r
    rx, ry = ranks(xs), ranks(ys)
    mx, my = sum(rx) / len(rx), sum(ry) / len(ry)
    num = sum((a - mx) * (b - my) for a, b in zip(rx, ry))
    den = (sum((a - mx) ** 2 for a in rx) * sum((b - my) ** 2 for b in ry)) ** 0.5
    return round(num / den, 3) if den else None


def agreement(key, ratings_list):
    """Judge vs human over every rated page that has a judgement. Pages the judge and the human put two or more
    steps apart (Bad..Excellent) are listed so each gets explained."""
    pairs, apart = [], []
    for ratings in ratings_list:
        task = ratings["task"]
        for label, human in ratings["ratings"].items():
            entry = key[task][label]
            f = Path(entry["rundir"]) / JUDGED_FILE
            if not f.exists():
                continue
            j = json.loads(f.read_text())
            if not j.get("judged"):
                continue
            pairs.append((j["score"], LABELS.index(human) + 1))
            gap = abs(LABELS.index(j["label"]) - LABELS.index(human))
            if gap >= 2:
                apart.append({"task": task, "label": label, "human": human, "judge": j["label"], "judge_score": j["score"],
                              "rundir": entry["rundir"]})
    rho = spearman([p[0] for p in pairs], [p[1] for p in pairs]) if len(pairs) > 2 else None
    return {"rated": len(pairs), "spearman_judge_vs_human": rho, "target": 0.7,
            "meets_target": rho is not None and rho >= 0.7, "two_or_more_steps_apart": apart}


def cmd_agreement(a):
    key = json.loads(Path(a.key).read_text())
    print(json.dumps(agreement(key, [json.loads(Path(p).read_text()) for p in a.ratings]), indent=1))


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest="cmd", required=True)
    j = sub.add_parser("judge")
    j.add_argument("run_dir", nargs="+")
    j.set_defaults(fn=cmd_judge)
    s = sub.add_parser("selfcheck")
    s.add_argument("run_dir", nargs="+")
    s.add_argument("--out", default=str(ROOT / "results" / "landing-judge-selfcheck.json"))
    s.set_defaults(fn=cmd_selfcheck)
    g = sub.add_parser("agreement")
    g.add_argument("key")
    g.add_argument("ratings", nargs="+")
    g.set_defaults(fn=cmd_agreement)
    a = ap.parse_args()
    a.fn(a)


if __name__ == "__main__":
    main()
