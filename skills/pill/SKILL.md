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

## Commands

Pick the row whose "Use it when" matches the request, then run its command.

| Command | What it does | Use it when the person wants to |
|---|---|---|
| `pill ls` | Lists the models on this Mac with their state, size and which one is the default. | know which local models they have, or whether one is ready to use. |
| `pill default [name]` | Shows the default model, or makes `<name>` the default: the model `pill` opens Pi on. Only a `passed` or `unverified` model can be the default. | see or change the model they use by default. |
| `pill catalog --format agent` | Lists the models pill can download, with their benchmark results on this kind of Mac. Plain `pill catalog` prints a table for people. | choose a model to download, or see which ones are recommended. |
| `pill pull <name>` | Downloads a model (a catalog name, `hf.co/owner/repo:Q4_K_M` or `owner/repo/file.gguf`), checks it against Hugging Face's sha256, scans it and registers it. The first model pulled becomes the default. | get a new model. |
| `pill scan [name]` | Scans a model's GGUF files with gguf-radar, or every GGUF when no name is given, and records the verdict. | check files pill did not just download, such as copied files or a model `pill ls` shows as `blocked (unscanned)`. |
| `pill add <name>` | Registers a GGUF that is already in the models folder, so Pi can use it. The model is `unverified` until it passes `pill bench run`. | use a model file they copied in themselves. |
| `pill rm <name>` | Removes a model from pill and Pi and deletes its GGUF, unless another registered model still uses the file. | delete a model or free disk space. |
| `pill ps` | Shows whether the router is up, its port, and the loaded model with its memory use. | know what is running or how much memory the model takes. |
| `pill serve` | Starts the router in the background. Running `pill` starts it too, so this is rarely needed. | let another app or agent use the local models: point it at `http://127.0.0.1:11435/v1` with any API key and a model name from `pill ls`. |
| `pill stop` | Unloads the loaded model to free its memory; the next request loads it again. `pill stop --all` also stops the router. | free memory, or shut the local server down. |
| `pill service install` | Runs the router as a login item that restarts if it dies. `pill service uninstall` removes it. | keep the local models available all the time. |
| `pill bench run <name>` | Benchmarks a model on this Mac (Tier 1 and 2) and marks it `passed` or `failed`. Five runs by default, each up to about 25 minutes (40 with thinking on). Exit `1` means it failed. | prove a model works well on their Mac. |
| `pill bench summary` | Ranks the benchmarked models by their results on this Mac. | compare models they have benchmarked. |
| `pill sync [--bench]` | Downloads every model declared in `~/.config/pill/models.toml` that is missing here; `--bench` then benchmarks them. | set up a new Mac with the same models. |
| `pill doctor` | Checks llama-server, Pi, the port, the router and Pi's configuration. Fix its `fail` rows first, then `warn`. | find out why a local model or Pi is not working. |
| `pill skill install` | Writes this skill into Pi's skills folder, replacing an older copy. | update this skill after upgrading pill. |

`pill` on its own starts the router if needed and opens Pi on the default model.

## Model states

`pill ls` shows one state per model:

- `passed`: passed `pill bench run` on this Mac; Pi lists it.
- `unverified`: registered without a benchmark; Pi lists it, labelled `(unverified)`.
- `failed`: failed `pill bench run`; Pi does not list it.
- `candidate`: being benchmarked, or a failed model whose settings or file changed; Pi does not list it.
- `pulled`: a downloaded GGUF that is not registered; `pill add` registers it.
- `missing`: declared in `models.toml`, but its file is not here; `pill sync` downloads it.
- `blocked (reason)`: gguf-radar has not cleared the file (`unscanned`, `scan-failed`, `suspicious` or `malicious`); `pill scan <name>` checks it.

## Rules

- Describe only a `passed` model as proven on this Mac; an `unverified` one has
  not been benchmarked here.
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
- To benchmark a new model, climb these steps and stop at the first one it fails:
  1. `pill bench run <model>` (Tier 1 and 2, five runs). The model is promising when the result is `passed` (Tier 1 in every run, Tier 2 in at least 80% of them) and `swap_growth_mb` is at most 4096.
  2. The Tier 3 tasks: `python3 evals/run.py run <task> --agent pi:<model>`, in a pill checkout.
  3. If it performs well on Tier 3, the personal Tier 3 (`--personal`).
- Bare Pi benchmark results are the baseline and the only ones to commit, quote or add to the catalog. Personal runs (`pill bench run <model> --personal` and `pill bench summary --personal` for Tier 1 and 2; `python3 evals/run.py run <task> --agent pi:<model> --personal`, in a pill checkout, for Tier 3) use the user's own Pi setup and stay under `$PILL_HOME/personal`; never commit or quote them. Suggest them when the user wonders whether their setup helps.
- Downloads need `HF_TOKEN` in the environment for gated repositories; pill
  never stores it.
