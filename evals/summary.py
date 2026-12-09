#!/usr/bin/env python3
"""Summarise results/index.jsonl as markdown: one row per task x agent.

  python3 summary.py             # the bare baseline, from evals/results
  python3 summary.py --personal  # bare and personal medians side by side; reads and writes nothing else
  python3 summary.py --variant   # bare and prompt-variant medians side by side (see run.py --variant)
  python3 summary.py --median    # per task and agent: median, range and runs, as the model reports state them
  python3 summary.py --landing   # landing pages: hidden checks, LLM judge (landing_judge.py) and the combined score

Personal results live under $PILL_HOME/personal/evals (never in the repository); see README.md.
"""
import argparse
import json
import os
import statistics
import sys
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT))
import landing_judge  # noqa: E402


def load(idx):
    if not idx.exists():
        return []
    return [json.loads(line) for line in idx.read_text().splitlines() if line.strip()]


def percent(r):
    return 100 * r["score"] / max(r["total"], 1)


def verdict(bare, personal, noun="setup"):
    """A personal run or variant is noise unless its median falls outside the range the bare runs themselves span."""
    m = statistics.median(personal)
    if m > max(bare):
        return f"{noun} helps"
    if m < min(bare):
        return f"{noun} hurts"
    return "noise"


def side_by_side(bare_rows, personal_rows, label="personal"):
    def group(rows):
        g = defaultdict(list)
        for r in rows:
            g[(r["task"], r["agent"])].append(percent(r))
        return g
    bare, personal = group(bare_rows), group(personal_rows)
    out = [f"| task | agent | bare median % (range, runs) | {label} median % (range, runs) | verdict |",
           "|---|---|---|---|---|"]
    for key in sorted(personal):
        p = personal[key]
        b = bare.get(key)
        bare_cell = f"{statistics.median(b):.0f} ({min(b):.0f}-{max(b):.0f}, {len(b)})" if b else "none"
        verdict_cell = verdict(b, p, "setup" if label == "personal" else "rule") if b else "no bare runs to compare"
        out.append(f"| {key[0]} | {key[1]} | {bare_cell} "
                   f"| {statistics.median(p):.0f} ({min(p):.0f}-{max(p):.0f}, {len(p)}) | {verdict_cell} |")
    return "\n".join(out)


def bare_table(rows):
    groups = defaultdict(list)
    for r in rows:
        groups[(r["task"], r["agent"])].append(r)
    lines = ["| task | agent | runs | mean score % | min | max | timeouts | mean minutes | min free % | swap growth MB |",
             "|---|---|---|---|---|---|---|---|---|---|"]
    for t in sorted({k[0] for k in groups}):
        for a in sorted({k[1] for k in groups}):
            g = groups.get((t, a))
            if not g:
                continue
            pct = [percent(r) for r in g]
            mins = statistics.mean(r["seconds"] for r in g) / 60
            mem = [r["memory"] for r in g if r.get("memory", {}).get("min_free_pct") is not None]
            free = f"{min(m['min_free_pct'] for m in mem)}" if mem else ""
            swap = f"{max(m['swap_growth_mb'] for m in mem)}" if mem else ""  # worst run, local agents only
            lines.append(f"| {t} | {a} | {len(g)} | {statistics.mean(pct):.0f} | {min(pct):.0f} | {max(pct):.0f} "
                         f"| {sum(r['timed_out'] for r in g)} | {mins:.1f} | {free} | {swap} |")
    return "\n".join(lines)


def median_table(rows):
    """Median, range and run count per task and agent: the statistics the model reports use, not the mean."""
    groups = defaultdict(list)
    for r in rows:
        groups[(r["task"], r["agent"])].append(percent(r))
    lines = ["| task | agent | median % | range % | runs |", "|---|---|---|---|---|"]
    for key in sorted(groups):
        p = groups[key]
        lines.append(f"| {key[0]} | {key[1]} | {statistics.median(p):g} | {min(p):.0f}-{max(p):.0f} | {len(p)} |")
    return "\n".join(lines)


def landing_judgement(row):
    """The judge's score for a run, or None when it was never judged (older runs, or a page that does not build)."""
    f = Path(row["rundir"]) / landing_judge.JUDGED_FILE
    if not f.exists():
        return None
    j = json.loads(f.read_text())
    return j["score"] if j.get("judged") else None


def landing_table(rows):
    """Landing score = checks weight x checks % + judge weight x judge score, per judged run; a row with no judged
    run shows "checks only" and keeps no landing score, so an old score is never read as the new one."""
    w = landing_judge.LANDING_WEIGHTS
    groups = defaultdict(list)
    for r in rows:
        if r["task"] in landing_judge.LANDING_TASKS:
            groups[(r["task"], r["agent"])].append(r)
    lines = ["| task | agent | runs | judged | checks median % | judge median | landing score median |",
             "|---|---|---|---|---|---|---|"]
    for key in sorted(groups):
        g = groups[key]
        judged = [(percent(r), landing_judgement(r)) for r in g]
        judged = [(c, j) for c, j in judged if j is not None]
        checks = f"{statistics.median(percent(r) for r in g):.0f}"
        if not judged:
            lines.append(f"| {key[0]} | {key[1]} | {len(g)} | 0 | {checks} | checks only | checks only |")
            continue
        landing = statistics.median(w["checks"] * c + w["judge"] * j for c, j in judged)
        lines.append(f"| {key[0]} | {key[1]} | {len(g)} | {len(judged)} | {checks} "
                     f"| {statistics.median(j for _, j in judged):.0f} | {landing:.0f} |")
    return "\n".join(lines)


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--personal", action="store_true", help="compare bare and personal runs")
    ap.add_argument("--variant", action="store_true", help="compare bare and prompt-variant runs")
    ap.add_argument("--landing", action="store_true", help="landing pages: checks, LLM judge and combined score")
    ap.add_argument("--median", action="store_true", help="median, range and runs per task and agent")
    a = ap.parse_args()
    bare = load(ROOT / "results" / "index.jsonl")
    if a.landing:
        if not any(r["task"] in landing_judge.LANDING_TASKS for r in bare):
            sys.exit("no landing results yet")
        print(landing_table(bare))
        return
    if a.median:
        if not bare:
            sys.exit("no results yet")
        print(median_table(bare))
        return
    if a.variant:
        home = Path(os.environ.get("PILL_HOME") or Path.home() / ".pill")
        rows = load(home / "variants" / "evals" / "index.jsonl")
        if not rows:
            sys.exit("no variant results yet; run: python3 evals/run.py run <task> --agent pi:<model> --variant no-tests")
        for name in sorted({r["variant"] for r in rows}):
            print(side_by_side(bare, [r for r in rows if r["variant"] == name], label=name))
        return
    if not a.personal:
        if not bare:
            sys.exit("no results yet")
        print(bare_table(bare))
        return
    home = Path(os.environ.get("PILL_HOME") or Path.home() / ".pill")
    personal = load(home / "personal" / "evals" / "index.jsonl")
    if not personal:
        sys.exit("no personal results yet; run: python3 evals/run.py run <task> --agent pi:<model> --personal")
    print(side_by_side(bare, personal))


if __name__ == "__main__":
    main()
