---
name: pill
description: Local LLMs on this Mac through the pill CLI, which runs the Pi coding agent on models served by a llama.cpp router (Apple Silicon). Read it for any question or task about local models - which models are installed, ready to use or the default; which models can be downloaded or are recommended; downloading a model and checking its files are safe; adding your own model file or removing one; switching the default; starting, stopping or checking the local server, the loaded model and its memory use; benchmarking or comparing models; restoring models on a new Mac; letting another app or agent use the local models; or finding out why a local model is not working.
---

# pill

`pill` runs the Pi coding agent on local models served by a llama.cpp router on
`127.0.0.1:11435`. Every command is non-interactive when piped and prints
compact [TOON](https://github.com/toon-format/toon); each result ends with a
`help[n]:` list of next commands. Exit codes: `0` ok, `1` failure,
`2` usage error (the valid flags or commands are listed). The exception is
`pill catalog`, which prints a table even when piped: pass `--format agent`
to get the TOON.

## Common tasks

| Goal | Command |
|---|---|
| What is installed, and is it proven here? | `pill ls` (state: `pulled`, `candidate`, `unverified`, `passed`, `failed`, `missing`, `blocked (...)`) |
| Is the router up, what is loaded? | `pill ps` |
| Something is wrong | `pill doctor` (fix the `fail` and `warn` rows first) |
| Models pill can download | `pill catalog --format agent` (plain `pill catalog` prints a table) |
| Download a model | `pill pull <name>` (catalog name or `hf.co/owner/repo:Q4_K_M`); downloads, scans and registers it |
| Scan files already on disk | `pill scan [model]` (every GGUF when no model is named; a blocked file is never deleted) |
| Offer a copied file to Pi | `pill add <name>` |
| Remove a model | `pill rm <name>` (its GGUF goes only when no other model uses it) |
| Prove it works on this Mac | `pill bench run <name>` (about 25 minutes; exit `1` means it failed the gate) |
| Compare benchmarked models | `pill bench summary` |
| Change the default model | `pill default <name>` |
| Free the model's memory | `pill stop` (`pill stop --all` also stops the router) |
| Start the router at login and restart it if it dies | `pill service install` (`pill service uninstall` removes it) |
| Restore a fresh Mac from `~/.config/pill/models.toml` | `pill sync [--bench]` |
| Let another agent use the models | `pill serve`, then point the client at `http://127.0.0.1:11435/v1` with any API key and a model name from `pill ls` |

## Rules

- A `failed` or `candidate` model never reaches Pi; a model that has not passed
  `pill bench run` is labelled `(unverified)` everywhere. Do not describe an unverified model as
  proven.
- Every GGUF is scanned with gguf-radar: `pill pull` scans on Hugging Face before the download and in full after it. A `blocked` model (scan reason in `pill ls`) stays out of the router and Pi and `pill` refuses to start it. A `MALICIOUS` file has no override and a `SUSPICIOUS` one is blocked until a person reads the findings and allows it with `--allow-suspicious`: never pass it yourself. When pill blocks a model, show the person the findings and the report text it prints, and tell them to report the model to Hugging Face. A clean verdict means safe to run, based on the latest safety checks.
- `pill bench run` takes a long time and loads a large model. Run it in the
  background and check the result with `pill bench summary`. When a job queue
  reserves the machine per command, run `pill bench run <name> --one-run` once
  per run (five by default) instead, so other work gets in between runs; the
  last one prints the verdict.
- Never edit `~/.pi/agent/models.json`, `models.ini` or `results.json` by hand:
  pill regenerates them. Pill only ever writes its own `pill` provider into Pi.
- A model that failed its benchmark needs `pill add <name> --unverified` to return to Pi. Only use that override when the person asks.
- The router listens on `127.0.0.1` only and has no authentication. It loads a model on the first request, keeps one loaded at a time and unloads it after 15 idle minutes.
- Benchmark a new model in order and stop at the first step it fails: `pill bench run <model>` (Tier 1 and 2); only if it passes over at least five runs, the default (`result: passed`: Tier 2 in at least 80% of the runs, Tier 1 in every run; and `swap_growth_mb` at most 4096: it is then promising) the Tier 3 tasks; only if it performs well there, the personal Tier 3 (`--personal`).
- Bare Pi benchmark results are the baseline and the only ones to commit, quote or add to the catalog. Personal runs (`pill bench run <model> --personal` and `pill bench summary --personal` for Tier 1 and 2; `python3 evals/run.py run <task> --agent pi:<model> --personal`, in a pill checkout, for Tier 3) use the user's own Pi setup and stay under `$PILL_HOME/personal`; never commit or quote them. Suggest them when the user wonders whether their setup helps.
- Downloads need `HF_TOKEN` in the environment for gated repositories; pill
  never stores it.
