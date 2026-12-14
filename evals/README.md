# evals: tier 3 model evaluations

Dev tooling for comparing models on realistic coding work. It is **not part of pill**: nothing in the
`pill` binary imports, embeds or reads it, and it only talks to pill through the public CLI (`pill pull`,
`pill add`, `pill stop`) and the router's OpenAI-compatible API (through Pi). Go fixtures are their own
modules, so `go build ./...`, `go test ./...` and `golangci-lint run ./...` skip this folder.

Tier 1 and 2 (`pill bench run`) answer "is this model usable on this machine". Tier 3 answers "what is it
good at": one capability profile per domain, with objective hidden tests carrying most of the score.

## Run

```bash
python3 evals/run.py list
python3 evals/run.py selftest go-notes                       # reference solution must score ~100, blank fixture low
python3 evals/run.py run go-notes --agent pi:minicpm-v-4-7-35b-a3b-ad-iq2-xs-iq2-xxs-64k --runs 3
python3 evals/run.py run go-notes --agent pi:minicpm-v-4-7-35b-a3b-ad-iq2-xs-iq2-xxs-64k:medium   # thinking on, whatever its registration
python3 evals/run.py run go-notes --agent pi:gpt-oss-20b-mxfp4-medium-64k:off                      # thinking off, whatever its registration
python3 evals/run.py run go-notes --agent claude:opus:medium
python3 evals/run.py run go-notes --agent codex:gpt-5.6-luna:high
python3 evals/summary.py                                      # markdown table over results/index.jsonl
```

Each run is recorded on its own, so three `--runs 1` commands give the same records as one `--runs 3`. Under a job
queue that reserves the machine per command, run them that way so other work gets in between runs.

Only one local model can be loaded at a time on a 24 GB machine: run local agents one at a time
(the runner calls `pill stop` first so every run is a cold start).

## Thinking and the time limit

A `pi:<model>` run follows the model's registration, as `pill pi` and `pill bench run` do: thinking on for a
model registered as thinking (`reasoning = true`), off otherwise. Thinking on or off is a parameter to test per
model, so the agent name can set it: `:off`, or a Pi level such as `:medium` (with pill's chat-template format the
level is an on/off switch for the model's reasoning).

- With thinking on, Pi gets an output budget of half the context window, up to 32,768 tokens, the rule
  `pill bench run` uses: the model reasons before it writes and needs the room.
- Every record names what ran: `pi:<model>` with thinking off and `pi:<model>:<level>` with it on, however the run
  was asked for, so runs with and without thinking never share a row in the summary.
- The runner reads the registration from the entry pill keeps for the model in Pi's `models.json`. A model pill
  does not offer to Pi (its benchmark failed) has no entry: name its thinking in the agent name, and with thinking
  on pass its window with `--ctx`.
- The time limit is protection against a stuck run. The runner keeps the Mac from sleeping on idle (`caffeinate`)
  and counts the limit and each run's seconds on the clock. A run the Mac still slept through for over a minute (a
  closed lid) is interrupted and not recorded.

## Prompt variants

A **variant** run is a bare run with a named rule appended to Pi's system prompt (`pi --append-system-prompt`).
The only variant is `no-tests`: "Write no tests and do not use TDD; check your work once, then stop." It exists to
test whether a local model that re-runs its own checks in a loop finishes sooner without that habit.

```bash
python3 evals/run.py run <task> --agent pi:<model> --variant no-tests --runs 3
python3 evals/summary.py --variant        # bare and variant medians side by side
```

Results go to `$PILL_HOME/variants/evals/`, never to `results/`, and every record carries the variant's name, so a
variant run cannot count as a baseline. Compare it with bare runs of the same model, context size and settings.

## Personal runs

The bare Pi run above (no extensions, skills or context files, offline) is the **baseline**: only its results
may be committed or added to the catalog. A **personal** run gives Pi a copy of your own `~/.pi/agent` setup, as
you use it day to day, to show whether that setup helps or is noise. The task, workspace, time cap and hidden
tests are identical; only Pi changes.

```bash
python3 evals/run.py run go-notes --agent pi:<model> --personal --runs 3
python3 evals/summary.py --personal      # bare and personal medians side by side
```

- The copy leaves out `sessions/`, backups, `web-search-cache/` and any Hindsight entry (its memory service
  would otherwise read and write your real memory). Your real folder is only read. The copy is deleted after each run
  once its setup hash is recorded.
- Pi drops `--no-extensions`, `--no-skills`, `--no-context-files` and `--offline`; `--no-session` stays.
- Results go to `$PILL_HOME/personal/evals/` (default `~/.pill/personal/evals/`), never to `results/`. The runner
  refuses a results folder inside a git work tree. Every record carries a `personal` marker set to true and a
  hash of the copied setup, and CI fails if a tracked file carries the marker.
- `summary.py --personal` calls a difference noise unless the personal median falls outside the range the bare
  runs themselves span. Run the bare task three or more times first.
- Do not commit, quote in reports or add personal results to the catalog. Personal runs add the size of your setup
  to every prompt, so they are slower than bare runs; run them one model at a time on an otherwise idle machine.
- `python3 -m unittest discover -s evals -p 'test_*.py'` tests this (fake `pi`, no model).

## Tasks

| id | domain | what the agent builds | score |
|---|---|---|---|
| `go-notes` | 3B Go CLI | adds `stats` and `rm` and fixes a bug in a small cobra CLI, following the repo's conventions | hidden `go test` + binary behaviour + lint/convention checks |
| `py-clean` | 3A1 Python + DuckDB | cleans, joins and aggregates four dirty parquet tables | exact output tables vs generator truth |
| `py-insight` | 3A2 Python + DuckDB + scikit-learn | EDA, features, churn model, written insights with charts | holdout AUC (leak-free) + planted-pattern checklist (LLM judge) |
| `web-kanban` | 3C React + TS | Trello-style kanban SPA | hidden Playwright tests + `tsc` + build; a screenshot of the board for **blind human rating** (`blind.py`) |
| `web-landing-nursery`, `web-landing-mars`, `web-landing-tax` | 3C taste | landing page for three fictional companies, each with a different audience | build + structure + a11y + responsive checks, plus a brief-based LLM judge (`landing_judge.py`); screenshots for **blind human rating** (`blind.py`) |

## Landing pages: brief-based LLM judge

The landing score does not rest on the hidden checks alone: a page can build, pass every check and still miss what
the company asked for. Each `web-landing-*` task has a `brief.md` of seven numbered lines the page must deliver
(drawn from its spec), and `landing_judge.py` has an LLM judge the page against it.

```bash
python3 evals/landing_judge.py judge <run-dir>...         # PAID: writes landing-judge.json in each run dir
python3 evals/landing_judge.py selfcheck <run-dir>...     # PAID: self-checks, below
python3 evals/blind.py --task web-landing-mars            # blind sheets: shows the brief and a link to each live page
python3 evals/blind.py --serve results/blind/<stamp>      # serve a sheet so the live-page links open
python3 evals/landing_judge.py agreement results/blind/<stamp>/key.json ratings-web-landing-*.json
python3 evals/summary.py --landing                        # checks, judge and landing score per task and agent
```

- **What the judge sees:** the brief, the page's visible text (every `<details>` opened) and 1440 px and 390 px
  screenshot slices, copied into a folder with neutral names. It never sees the model, the run or the check score.
  It uses Opus 5.5 through the `claude` command, so a judging counts against plan allowance (about $0.16 at API
  prices). Only runs whose workspace was kept can be judged. A page that does not build is not judged.
- **Scoring, 100 points,** added up in code from the judge's answers: the brief 40 (each line missing 0, partly
  0.5, clearly 1), audience and copy 20, design fit 25, polish 15. The judge also gives an overall label (Bad, Ok,
  Good, Excellent), the scale the blind sheets use.
- **Landing score** = 0.4 x hidden checks % + 0.6 x judge score, per judged run (`summary.py --landing`). A run with
  no judgement shows "checks only": scores from before the judge are never read as the new score. No page gets a
  pass mark, because Tier 3 keeps none.
- **Self-checks** (`selfcheck`): each page is judged twice (the gap between the two scores and whether the labels
  agree show the judge's noise), and once against another task's brief (the brief points should drop).
- **Calibration** (`agreement`): Spearman correlation between the judge's score and your blind rating
  (Bad 1 to Excellent 4), target at least 0.7. It lists every page the judge and you put two or more steps apart,
  each to be explained before the judge is trusted. Rate on the sheets from `blind.py`, then pass `key.json` and the
  downloaded ratings files.
  First calibration (12 pages, one rater): Spearman 0.912, no page two steps apart, no revision needed; see
  `reports/landing-judge-calibration.md`.

## Task layout

```
tasks/<id>/
  brief.md      landing tasks only: seven lines the page must deliver (read by the judge and shown on blind sheets)
  task.json     id, title, timeout_minutes, setup (script), prepare (script), path_prepend, fixture, reference
  spec.md       the prompt, given to the agent verbatim after a short shared preamble
  fixture/      files copied into the throwaway workspace
  prepare.py    optional: python3 prepare.py <workspace>  (e.g. generate seeded data into the workspace)
  setup.sh      optional, idempotent, run once (venv, npm install); marker file .setup-done
  verify.py     python3 verify.py <workspace>  -> last stdout line is JSON {"score","total","checks":[{"name","pass","detail"}]}
  reference/    overlay on the fixture that makes a perfect solution (selftest proves the verifier works)
```

Hidden tests live in `verify.py` and its helpers, outside the workspace: the agent runs in a copy of
`fixture/` under the system temp dir (so it cannot see them, nor this repo's `AGENTS.md`).

## Scoring and caveats

- Hidden tests carry most of the score; an LLM or human rubric is a secondary signal. One run says little:
  use at least 3 runs per cell when a conclusion matters.
- Cloud baselines run with permissions bypassed inside the temp workspace; local models run through Pi.
- Results (`results/`) are gitignored. Personal results never live in the repository (see Personal runs).

## Image generation

`imagegen/` is a separate benchmark for text-to-image models (FLUX 3 Image Klein and Qwen-Image 2.1 Turbo
through `draw-things-cli`): three fixed prompts, three seeds, Opus 5.5 rubric scoring, a blind human sheet and
self-validation of the judge. See the docstring in `imagegen/imagegen.py` and `reports/image-generation.md`.
`python3 evals/imagegen/imagegen.py selftest` checks the pipeline with a fake generator.

## Reports

`reports/` holds the written results: one report per model, a comparison across models, screenshots of the
web outputs and a readable HTML page. See `reports/README.md` for how to add a model.
