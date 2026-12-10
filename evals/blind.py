#!/usr/bin/env python3
"""Build blind human-rating pages for the web-landing-* and web-kanban runs.

  python3 evals/blind.py                 # every landing and kanban run in results/index.jsonl
  python3 evals/blind.py --task web-kanban --seed 7
  python3 evals/blind.py --also-index <path>/index.jsonl   # shuffle more runs into the same sheets
  python3 evals/blind.py --serve results/blind/<stamp>     # serve a sheet so its live-page links open

For each task it rebuilds each kept workspace and takes screenshots (landing: 390px and 1440px full page,
via shot.mjs; kanban: the board after adding a few cards, via shot_kanban.mjs) and writes
results/blind/<stamp>/<task>.html (landing sheets show the brief.md points and, per submission, a link to the
built page under pages/<task>/<label>/): shuffled labels (A, B, C...), the screenshots per submission,
Bad/Ok/Good/Excellent buttons and a button that downloads the ratings as JSON. The
label -> (agent, run) key goes to results/blind/<stamp>/key.json: do not open it before rating.
Rows from --also-index (for example personal runs kept outside the repository) join the same shuffled
sheet; the sheet never says where a row came from, and the key marks it (a personal flag when the
row carries the personal stamp). Output stays under results/, which git ignores.
"""
import argparse
import base64
import datetime
import functools
import html
import http.server
import json
import random
import shutil
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / "tasks" / "_web"))
import pwlib  # noqa: E402

PAGE = """<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Blind rating: __TASK__</title>
<style>
body{font-family:system-ui,sans-serif;margin:0;background:#f4f4f5;color:#18181b}
header{padding:16px 24px;background:#fff;border-bottom:1px solid #d4d4d8;position:sticky;top:0;z-index:5}
h1{font-size:1.2rem;margin:0 0 4px}.sub{color:#52525b;margin:0}
.sub2{margin:8px 0 0}.sub ol{margin:6px 0 0;padding-left:22px}.live{display:inline-block;margin-top:8px}
section{margin:24px;padding:16px;background:#fff;border-radius:10px}
h2{margin:0 0 8px}.shots{display:flex;gap:16px;flex-wrap:wrap;align-items:flex-start}
.desk{flex:1 1 640px;max-height:80vh;overflow:auto;border:1px solid #d4d4d8}.desk img{width:100%;display:block}
.board{flex:1 1 640px;border:1px solid #d4d4d8}.board img{width:100%;display:block}
.mob{flex:0 0 390px;max-height:80vh;overflow:auto;border:1px solid #d4d4d8}.mob img{width:390px;display:block}
.rate{margin-top:12px;display:flex;gap:8px;flex-wrap:wrap}
.rate label{border:2px solid #71717a;border-radius:8px;padding:8px 14px;cursor:pointer}
.rate input{margin-right:6px}.rate label:has(input:checked){background:#18181b;color:#fff;border-color:#18181b}
button{font:inherit;padding:10px 18px;border-radius:8px;border:0;background:#2563eb;color:#fff;cursor:pointer}
</style></head><body>
<header><h1>Blind rating: __TASK__</h1>
<div class="sub">Brief: __BRIEF__</div>
<p class="sub2"><span id="done">0</span> of __N__ rated. <button id="dl" type="button">Download ratings JSON</button></p></header>
__SECTIONS__
<script>
const N=__N__;
function upd(){document.getElementById("done").textContent=document.querySelectorAll("input[type=radio]:checked").length}
document.addEventListener("change",upd);
document.getElementById("dl").addEventListener("click",()=>{
  const r={};document.querySelectorAll("input[type=radio]:checked").forEach(i=>{r[i.name]=i.value});
  const blob=new Blob([JSON.stringify({task:"__TASK__",ratings:r},null,1)],{type:"application/json"});
  const a=document.createElement("a");a.href=URL.createObjectURL(blob);a.download="ratings-__TASK__.json";a.click();});
</script></body></html>"""


def b64(path):
    return "data:image/png;base64," + base64.b64encode(Path(path).read_bytes()).decode()


# task prefix -> how it is photographed and what the rater is asked to judge. Every task that has
# an entry here is rated blind; the first matching prefix wins.
TASKS = {
    "web-landing": {"script": "shot.mjs", "files": ("1440.png", "390.png"), "brief": None},
    "web-kanban": {"script": "shot_kanban.mjs", "files": ("kanban.png",),
                   "brief": "A customer-facing kanban board, shown after adding five cards. Rate how good and polished it looks."},
}


def task_kind(task):
    for prefix, cfg in TASKS.items():
        if task.startswith(prefix):
            return cfg
    return None


def read_rows(paths):
    """Rows of every index file, in order; a missing file is an error, not an empty sheet."""
    rows = []
    for p in paths:
        p = Path(p)
        if not p.exists():
            sys.exit(f"no such index: {p}")
        rows += [json.loads(line) for line in p.read_text().splitlines() if line.strip()]
    return rows


def brief_html(task, cfg):
    """What the rater is told to judge. A landing page gets the audience line and the numbered points it must deliver."""
    if cfg["brief"]:
        return html.escape(cfg["brief"])
    spec = (ROOT / "tasks" / task / "spec.md").read_text()
    audience = next((ln for ln in spec.splitlines() if ln.startswith("A ") and "audience" in ln), "").strip()
    brief = ROOT / "tasks" / task / "brief.md"
    points = [ln.split(". ", 1)[1] for ln in brief.read_text().splitlines() if ln.strip()] if brief.exists() else []
    return html.escape(audience or task) + ("<ol>" + "".join(f"<li>{html.escape(p)}</li>" for p in points) + "</ol>" if points else "")


def section_html(label, cfg, shots, live=None):
    """One submission's block: its screenshots, a link to the live page, then the rating buttons. No agent or run name."""
    if cfg["script"] == "shot.mjs":
        imgs = (f'<div class="desk"><img alt="Desktop screenshot of submission {label}" src="{b64(shots / "1440.png")}"></div>'
                f'<div class="mob"><img alt="Mobile screenshot of submission {label}" src="{b64(shots / "390.png")}"></div>')
    else:
        imgs = f'<div class="board"><img alt="Screenshot of submission {label}" src="{b64(shots / cfg["files"][0])}"></div>'
    link = f'<a class="live" href="{live}" target="_blank">Open the live page</a>' if live else ""
    return (f'<section><h2>Submission {label}</h2><div class="shots">{imgs}</div>{link}'
            f'<div class="rate" role="radiogroup" aria-label="Rating for submission {label}">'
            + "".join(f'<label><input type="radio" name="{label}" value="{v}">{v}</label>' for v in ("Bad", "Ok", "Good", "Excellent"))
            + "</div></section>")


def screenshot(ws_kept, shots, script="shot.mjs", live=None):
    """Build the kept workspace and photograph it. With live, also copy the built page there, its asset paths made
    relative so it works from any folder served over http (module scripts do not load from file://)."""
    tmp = Path(tempfile.mkdtemp(prefix="eval-blind-"))
    ws = tmp / "ws"
    shutil.copytree(ws_kept, ws, symlinks=True)
    link = ws / "node_modules"
    if link.exists() or link.is_symlink():
        link.unlink()
    link.symlink_to(pwlib.WEB / "node_modules")
    ok, log = pwlib.build(ws)
    if not ok:
        shutil.rmtree(tmp, ignore_errors=True)
        return False, log
    with pwlib.preview(ws) as url:
        pwlib.run_node(script, url, {"outDir": str(shots)})
    if live:
        shutil.copytree(ws / "dist", live)
        index = live / "index.html"
        index.write_text(index.read_text().replace('="/assets/', '="./assets/'))
    shutil.rmtree(tmp, ignore_errors=True)
    return True, ""


def build_sheets(rows, out, seed=None, task=None, shoot=screenshot):
    """Write one sheet per rated task into out and return the key. Rows of all sources are shuffled together."""
    rows = [r for r in rows if task_kind(r["task"]) and (not task or r["task"] == task)]
    if not rows:
        sys.exit("no web-landing or web-kanban runs found")
    rng = random.Random(seed)
    out.mkdir(parents=True, exist_ok=True)
    key = {}
    for t in sorted({r["task"] for r in rows}):
        cfg = task_kind(t)
        subs = [r for r in rows if r["task"] == t]
        rng.shuffle(subs)
        sections, labels = [], {}
        for r in subs:
            label = chr(ord("A") + len(labels))
            shots = Path(tempfile.mkdtemp(prefix="eval-shots-"))
            live = out / "pages" / t / label if cfg["script"] == "shot.mjs" else None
            ok, log = shoot(Path(r["rundir"]) / "workspace", shots, cfg["script"], live)
            labels[label] = {"agent": r["agent"], "run": r["run"], "rundir": r["rundir"], "score": r["score"],
                             "personal": bool(r.get("personal")), "build_failed": not ok}
            if ok:
                sections.append(section_html(label, cfg, shots, f"pages/{t}/{label}/index.html" if live else None))
            shutil.rmtree(shots, ignore_errors=True)
        key[t] = labels
        html = (PAGE.replace("__TASK__", t).replace("__BRIEF__", brief_html(t, cfg)).replace("__N__", str(len(sections)))
                .replace("__SECTIONS__", "\n".join(sections)))
        (out / f"{t}.html").write_text(html)
        print(f"wrote {out / (t + '.html')} ({len(sections)} submissions)")
    (out / "key.json").write_text(json.dumps(key, indent=1))
    print(f"key (do not open before rating): {out / 'key.json'}")
    return key


# 8765 is the default of other local tools (an agent viewer holds it); a quiet high port avoids the clash.
def serve(sheet_dir, port=47865):
    """Serve a sheet folder over http so each live page opens from the sheet (blocks until interrupted)."""
    handler = functools.partial(http.server.SimpleHTTPRequestHandler, directory=str(sheet_dir))
    with http.server.ThreadingHTTPServer(("127.0.0.1", port), handler) as srv:
        print(f"open http://127.0.0.1:{port}/<task>.html; Ctrl-C to stop")
        srv.serve_forever()


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--task", help="only this task (for example web-kanban)")
    ap.add_argument("--seed", type=int, default=None)
    ap.add_argument("--index", default=str(ROOT / "results" / "index.jsonl"))
    ap.add_argument("--also-index", action="append", default=[], help="another index.jsonl whose runs join the same sheets (repeatable)")
    ap.add_argument("--out", default=str(ROOT / "results" / "blind"))
    ap.add_argument("--port", type=int, default=47865, help="port for --serve")
    ap.add_argument("--serve", metavar="SHEET_DIR", help="serve an existing sheet folder over http so its live-page links work")
    a = ap.parse_args()
    if a.serve:
        serve(a.serve, a.port)
        return
    if not Path(a.index).exists():
        sys.exit("no results yet")
    stamp = datetime.datetime.now().strftime("%Y%m%dT%H%M%S")
    build_sheets(read_rows([a.index, *a.also_index]), Path(a.out) / stamp, a.seed, a.task)


if __name__ == "__main__":
    main()
