# pill

**Your coding agent, offline and private.** On a plane, your coding agent stops working. On sensitive code, you may not be allowed to use one at all. pill runs one on your own Mac instead:

- **Works offline.** Once a model is downloaded, it needs no internet.
- **Your code stays on your Mac.** Nothing is sent to an outside provider.
- **Runs on the chip you already have.** Apple Silicon, with no subscription or per-token bill.

Every model is scanned for hidden attacks before it runs, and you can benchmark any open model on your Mac in tiers.

A CLI that runs the [Pi](https://github.com/badlogic/pi-mono) coding agent with local models served by [llama.cpp](https://github.com/ggml-org/llama.cpp).

> Issues are welcome. Pull requests are not accepted; please open an issue instead.

`pill` keeps a small llama.cpp router running, registers your local GGUF models with it and with Pi, and opens Pi on your default model. The router also serves other agents: see [Use the models from another agent](#use-the-models-from-another-agent).

Apple Silicon macOS only for now.

## Safe by default

Attackers have hidden commands in open-weight model files on Hugging Face, and Pi can run shell commands. So pill scans every GGUF it uses with [gguf-radar](https://github.com/Root0ne/gguf-radar), and you do nothing to turn it on:

1. `pill pull` scans the file on Hugging Face before it downloads anything (a few megabytes, read with HTTP range requests). A flagged file is never downloaded.
2. After the download, pill scans the whole file on your Mac. A flagged file it just downloaded is deleted.
3. A file pill has not cleared is blocked: it stays out of the router and Pi, `pill` refuses to start it, and `pill ls` shows `blocked`. Files already on your disk get one full scan with `pill scan [model]`; a file pill did not download is blocked, never deleted.

A `MALICIOUS` file is blocked with no override. A `SUSPICIOUS` file is blocked until a person reads the findings and allows it with `--allow-suspicious` (`pill pull` or `pill scan`). If a scan cannot finish, the file stays blocked until `pill scan` succeeds. Blocked files are scanned again when gguf-radar is updated. The verdict, gguf-radar version and sha256 of each file are in `~/.pill/results.json`.

A blocked model prints the findings, then how to report it to Hugging Face (the repository's ⋯ menu > Report the repository > Other, which opens a public discussion and needs an account, or an email to safety@huggingface.co), and ends with a report you can paste: repository, file, revision, sha256, verdict, gguf-radar version and findings. Agents get the same content in TOON.

Homebrew installs gguf-radar with pill. With `go install`, install it yourself (`pipx install gguf-radar`); `pill pull` refuses without it, and `pill doctor` shows the version and where pill found it.

A clean verdict means safe to run, based on the latest safety checks. gguf-radar reads the chat template as code, looks for bytes after the last tensor and for unused bits in the weights; it will miss an attack it has no rule for, such as a template that only advises Pi to use a look-alike package. It flagged none of the 118 readable files in a trial: one file from each of the 100 most-downloaded GGUF repositories, plus the 21 files pill had on disk.

## Requirements

pill needs [llama.cpp](https://github.com/ggml-org/llama.cpp) (`llama-server`), [Pi](https://github.com/badlogic/pi-mono) (`pi`) and [gguf-radar](https://github.com/Root0ne/gguf-radar). Homebrew installs all three as dependencies. pill does not patch them.

pill is tested with the llama.cpp release named in [`.github/llama-cpp-version`](.github/llama-cpp-version). A daily
workflow opens an issue when a newer release is out, with steps to benchmark it; the version moves only after someone
tests it and decides to bump. The workflow never upgrades anything.

## Install

Once the first release is available in the tap, install with Homebrew:

```bash
brew install marcellovictorino/tap/pill
```

Alternatively, install the dependencies and build with Go:

```bash
brew install llama.cpp pi-coding-agent go
pipx install gguf-radar    # pill pull refuses to download without it
go install github.com/marcellovictorino/pill@latest
# make sure Go's bin directory is on your PATH:
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc
```

While developing, `go install .` from a checkout does the same.

## Quick start

```bash
pill catalog                                 # what pill can download, and what is measured on this Mac
pill pull gemma4-26b                         # download the recommended variant (13.6 GB)
pill doctor                                  # check prerequisites and configuration
pill                                         # start the router if needed, open Pi
```

Models outside the catalog work too: `pill pull hf.co/owner/repo:Q4_K_M --ctx 65536`. Gated repos need `HF_TOKEN` in your environment (it is never stored).

A model that has not passed `pill bench run` on this machine shows `(unverified)` everywhere. A `candidate` is not offered to Pi: it is being benchmarked, or it failed and its settings or file changed since. Use `pill add <name>` to offer it; a model whose benchmark failed requires `--unverified`.

If you already have the GGUF files, skip `pill pull` and move them into place:

```bash
mkdir -p ~/.pill/models && mv ~/models/*.gguf ~/.pill/models/
pill add my-model.gguf                       # scans and registers the copied model
```

Files pill did not download are blocked until a scan clears them; `pill`, `pill add` and `pill bench run` scan a model's files for you the first time.

## Reading `pill catalog`

```
Chip    Apple M4
Memory  24GB RAM

 ID               QUANT CTX TIER 1    TIER 2     TIER 3                       TPS  FREE
*minicpm✓         Q2    64k pass 31s  22/22 9.6m - -|85|-|-(-,-,-)            34.6 4%
 qwen4-iq3s✓      Q3    64k pass 41s  22/22 28m  97 100|100|91|100(96,100,85) 25.3 8%
```

On a terminal the facts at the top, the column headings, the Tier 3 headline and the verdict marks are in colour; piped output and `NO_COLOR` print plain text.

- **ID** is the short name every command accepts (`pill bench run minicpm`, `pill default minicpm`). `*` to its left marks your default. The last character is the verdict: `✓` passed both tiers, `✗` Tier 1 reads `fail` (including a run that passed only with looser limits than pill's), nothing otherwise. A run with no mark and a Tier 1 `pass` still failed (for example it pushed more than 4 GB to swap, whatever its times say); the agent format's `verdict` reads `FAIL` for it. A variant gets a suffix (`qwen3.5-9b-mtp`). The old long names keep working. `minicpm` is MiniCPM with its DSpark drafter, a small model that proposes 7 tokens ahead for MiniCPM to check: `pill pull minicpm` downloads both files and pill serves them together. `minicpm-base` is MiniCPM alone. `internal/catalog/catalog.toml` maps each ID to its Hugging Face repository and file; the agent format (`--format agent`) also prints that reference as `source`.
- **QUANT** is the bit width (`Q2` to `Q8`). When two files of one model share a bit width, it shows the exact quant (`IQ3S`, `Q3KXL`) and commands take it after a colon: `pill bench run gemma4-26b:q3kxl`.
- **CTX** is the context window the result was measured at.
- **TIER 1** is `pass` or `fail`, then the seconds to the first reply (`pass 48s`; the agent format keeps the brackets, `pass (48s)`). A run over the Tier 1 time limit (300 s) reads `fail` with its time. A slow model can pass: `pass 157s` with `22/22 30m` is correct but slow, and the seconds and minutes are how you tell it from a fast one. **TIER 2** is hidden tests passed out of the task's total, then the minutes the run took (`22/22 4.9m`). The agent format (`--format agent`) adds a `verdict` field: `ok`, `FAIL` or `-`.
- **TIER 3** starts with one headline score out of 100, in bold cyan on a terminal, then the score for each task in this fixed order: Go notes | data cleaning | data insight | Kanban (landing pages: nursery, Mars, tax). Higher is better; there is no pass mark. `-` means that task was not run. The headline is the one number to compare models by: it takes each task's median over its runs, averages them within four groups (Go notes; data cleaning and insight; Kanban; the three landing pages) and averages the groups, so each kind of work counts a quarter. It is `-` unless all seven tasks ran.
- **TPS** is decoding speed.
- **FREE** is the lowest share of memory left free during the run. Near 0% means the Mac was starved.

`-` always means "not measured", never zero. Models that were tried but are not offered for download have no source yet, so `pill bench run` does not accept their IDs.

## Highly recommended: Qwen4-35B-A3B GSQ-RCO IQ3_S

The default stays MiniCPM with the DSpark drafter because it is lighter. The best model measured so far is Qwen4-35B-A3B GSQ-RCO IQ3_S (thinking high, 64k), and it uses more resources. Its Tier 3 mean is 91.9 over five runs against 84.9 for the default; it needs 16.6 GB plus a shared 41 GB n-gram table on disk, free memory fell to 7 to 8% with swap up to 2.6 GB, and its median full Tier 3 run takes 92 minutes. It passed Tier 2 in 5 of 5 runs under the current gate. Install it with `pill pull qwen4-iq3s`, which downloads 57.6 GB, or 16.6 GB if the n-gram table is already there. See [the comparison](evals/reports/summary.md).

## Use the models from another agent

`pill serve` starts the router and returns. Any client that speaks the OpenAI API can then use your registered models, with or without Pi.

```bash
pill serve     # start the router (no-op when it is already running)
pill ps        # port, loaded model and its memory
```

Point the other tool at:

| Setting | Value |
|---|---|
| Base URL | `http://127.0.0.1:11435/v1` (chat completions at `/v1/chat/completions`, model list at `/v1/models`) |
| API key | anything, for example `local`. The router does not check it, but most clients insist on one. |
| Model | a name from `pill ls`, such as `gemma4-26b-iq4xs-64k` |

```bash
curl http://127.0.0.1:11435/v1/chat/completions \
  -H 'Content-Type: application/json' -H 'Authorization: Bearer local' \
  -d '{"model": "gemma4-26b-iq4xs-64k", "messages": [{"role": "user", "content": "Say hi"}]}'
```

Things to know:

- The port is `11435`, or whatever `PILL_PORT` or `port` in `config.toml` says. `pill ps` prints the one in use.
- The router listens on `127.0.0.1` only and has no authentication. Other machines cannot reach it; every program on this Mac can.
- `pill serve` starts the router, not a model. The first request to a model loads it, which takes a while on a cold start. The router unloads it after 15 idle minutes (`idle_seconds` in `config.toml`) and reloads it on the next request.
- One model is loaded at a time. A request for another model unloads the current one, so two agents on different models take turns.
- The router stays up until `pill stop --all`. For one that starts at login and restarts if it dies, run `pill service install`.

## Commands

| Command | What it does |
|---|---|
| `pill`, `pill pi [pi args…]` | Start the router if needed, then open Pi on the default model. Thinking follows the model's registration: on for a model registered as thinking (`reasoning = true` in `models.toml`), off for any other. Your own `--model`/`--thinking` win, and so does a level in `--model <name>:<level>`. |
| `pill serve [--foreground]` | Start the router (no-op when running). |
| `pill stop [--all]` | Unload the loaded model; `--all` also stops the router. |
| `pill ps` | Router state, port, loaded model and its memory. |
| `pill ls` | Local models: name, state, size and default. `unverified` means the model has not passed the benchmark on this Mac; `blocked` means its scan has not cleared it. |
| `pill pull <id>` | Download, scan and register a GGUF (catalog ID, long name or Hugging Face reference). Resumes downloads and verifies sha256. |
| `pill scan [model] [--allow-suspicious] [--rescan]` | Full gguf-radar scan of a model's files (every GGUF when no model is named); records the verdicts. See [Safe by default](#safe-by-default). |
| `pill rm <name>` | Remove the entry and its Pi registration; delete the GGUF when no other entry uses it. |
| `pill catalog` | One row per model that was measured on this exact chip and memory, plus catalog models that fit but were not measured (see [Reading `pill catalog`](#reading-pill-catalog)). Nothing is guessed: no result shows `-`. |
| `pill bench run <name> [--runs N]` | Gate a model over five cold-start runs by default: agent-sized request, Pi tool-calling turn, then a Tier 2 coding task scored by a hidden verifier (needs Node), which must pass in at least 80% of the runs. A failure exits 1 and removes the model from Pi. |
| `pill bench run <name> --one-run` | Take the same series one run per command: each command runs the next cold-start run, unloads the model and exits; the last one records the verdict, the same as one command would. A job queue that reserves the machine per command then lets other work in between runs. |
| `pill bench run <name> --tier2-only [--runs N]` | Skip Tier 1 and build the Tier 2 task on each run, to measure a model whose Tier 1 failed. Informational: no pass or fail, no change to the model's state, and no benchmark result is added to `results.json` (a GGUF that needs a scan is still scanned and recorded); results stay in `~/.pill/tier2-only`. |
| `pill bench summary [--all]` | Rank benchmarked models by Tier 2 score, speed and memory headroom. |
| `pill bench run <name> --personal`, `pill bench summary --personal` | Run Tier 1 and 2 with a copy of your own Pi setup and compare with the bare run. Informational: no pass or fail, never changes the gate; results stay in `~/.pill/personal/results.json`. |
| `pill sync [--bench]` | Restore a new machine from `~/.config/pill/models.toml`: download missing models and register them as unverified; `--bench` benchmarks the candidate and unverified ones. |
| `pill service install\|uninstall` | Run the router as a launchd LaunchAgent (starts at login, restarts if it dies). |
| `pill skill install [--dir]` | Install the pill skill for Pi (`~/.pi/agent/skills/pill/SKILL.md`). |
| `pill add <name>` | Scan and register a local GGUF. Use `--unverified` to override a failed benchmark. |
| `pill default [name]` | Set or show the default model. |
| `pill doctor` | Check prerequisites (including gguf-radar's version and location), router health and Pi's provider. |
| `pill version` | Print the version. |

Add `--format agent|human` to force an output format (`agent` is TOON; `toon` also works). `pill catalog` is the exception: it prints the table everywhere, piped or not, and `pill catalog --format agent` gives the TOON. On a terminal you get tables and colour; when piped, or run by an agent, you get compact [TOON](https://github.com/toon-format/toon) with `help[n]:` next steps, and exit codes `0` (ok), `1` (failure), `2` (usage error).

## Benchmarks

To test and evaluate a new open model on your Mac, run `pill bench run <model>`.

`pill bench` gates chat models (Tier 1 and 2). Deeper, separate evaluations live in [`evals/`](evals/README.md) and are
dev tooling, not part of the binary:

- Tier 3 coding and web tasks: [`evals/README.md`](evals/README.md).
- Local image-generation models (prompts, Opus 5.5 scoring, blind human sheet, how to add a model, best samples; the
  models have non-commercial licences): [`evals/imagegen/README.md`](evals/imagegen/README.md).

### Benchmark ladder for a new model

Climb one rung at a time and stop at the first one the model fails:

1. **Tier 1 and 2** (`pill bench run <model>`): does it load, answer and get a basic task right? It is
   *promising* only if it passes the gate (`result: passed`, `swap_growth_mb` at or under 4096) over at least five
   runs (the default): Tier 1 and the memory floor in every run, and Tier 2 in at least 80% of them (4 of 5).
2. **Tier 3** ([`evals/`](evals/README.md)): for a promising model, measure its strong and weak points. There is no
   pass mark; compare its scores with the models already in the catalog.
3. **Personal Tier 3** (`--personal`, below): if it still performs well, see whether your own Pi setup makes it better.

### Benchmarks: baseline and personal

The bare Pi run (no extensions, skills or context files) is the baseline, and the only one whose results belong in
the repository or the catalog, so anyone can repeat it. To see whether your own Pi setup (skills, `AGENTS.md`,
extensions) helps or is just noise, run the same tasks with a copy of it and compare. Tier 1 and 2:

```bash
pill bench run <model> --personal
pill bench summary --personal
```

Tier 3:

```bash
python3 evals/run.py run go-notes --agent pi:<model> --personal --runs 3
python3 evals/summary.py --personal
```

Personal results stay on your computer under `~/.pill/personal` (`$PILL_HOME/personal`). Do not commit, quote or
catalogue them. Details: [`evals/README.md`](evals/README.md#personal-runs).

## Where things live

| Path | Purpose |
|---|---|
| `~/.config/pill/` (or `$XDG_CONFIG_HOME/pill`) | Portable, small: `config.toml`, `models.toml`. Safe to keep in dotfiles. |
| `~/.pill/` | Machine-local: `models/` (GGUFs), generated `models.ini`, `results.json`, `benchmark/`, `logs/` (the router's `server.log`, trimmed to its newest 16 MiB in `server.log.1` once over 64 MiB), `run/`. |

pill only ever writes its own `pill` provider into `~/.pi/agent/models.json` (after backing the file up to `models.json.bak`). Other providers are never touched.

Environment: `PILL_PORT` (default `11435`), `PILL_HOME` (relocates everything, used by tests), `NO_COLOR`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Bug reports, model results and ideas are welcome as issues.

## Licence

MIT, see [LICENSE](LICENSE).
