# AGENTS.md

pill is a Go CLI (module `github.com/marcellovictorino/pill`) that runs the Pi coding agent against local models served by llama.cpp's `llama-server` router. Apple Silicon macOS only.

## Commands

```bash
go build ./...                 # compile
go test ./...                  # unit tests (no real model, no network)
go vet ./...
golangci-lint run ./...        # config in .golangci.yml (brew install golangci-lint)
go test ./cmd -update          # rewrite golden files after an intended output change
```

Run `go test ./...` and `golangci-lint run ./...` before every commit.

## Rules

- **Changelog:** every user-visible change adds a line under `## [Unreleased]` in `CHANGELOG.md` (Keep a Changelog). The version constant in `internal/version` and the top released section move together.
- **Releases:** After a significant change (a new command, changed output or a user-visible fix), name the next version in your summary and suggest a release. The maintainer picks the number and gives the go before any tag is pushed. To prepare one, move `## [Unreleased]` into a dated section, set `internal/version.Version` to match in the same commit, and run `go test ./...` and `golangci-lint run ./...`. Pushing `vX.Y.Z` starts `.github/workflows/release.yml`, which publishes the release and then starts the tap's update workflow (pill's `HOMEBREW_TAP_TOKEN` secret, a fine-grained token with Actions read and write on the tap only). Afterwards, check the GitHub release, that the tap formula has its checksum, and that `brew install marcellovictorino/tap/pill` works.
- **Tests never touch the real home.** Use `t.TempDir()` with `PILL_HOME`, `PI_CODING_AGENT_DIR` and `HOME` (see `newEnv` in `cmd/cmd_test.go`). Fake `llama-server`, `pi` and `launchctl` come from `internal/testutil` (test-binary re-exec); no test needs a real model.
- **No benchmark-lab references.** pill is self-contained; do not link to or depend on outside local projects or paths.
- **`evals/` is dev tooling, not part of pill.** It holds tier 3 model-evaluation tasks, their fixtures and a runner (Python, Go and Node fixtures with their own toolchains). The `pill` binary and `internal/` never import, embed or read from it, and it only talks to pill through the public CLI and the router's HTTP API. Go fixtures there are their own modules (own `go.mod`), so `go build ./...`, `go test ./...` and `golangci-lint run ./...` skip them. Changes under `evals/` are not user-visible: no changelog line.
- **Every GGUF is scanned with gguf-radar (rung 0 of the ladder).** `pill pull` scans on Hugging Face before the download and in full after it; `pill scan` covers files already on disk. A MALICIOUS file is blocked with no override, a SUSPICIOUS one until a person allows it with `--allow-suspicious` (never pass it for them), and an unscanned or failed-scan file stays blocked, never deleted unless pill just downloaded it. Blocked files stay out of `models.ini` and Pi's provider. Never skip or weaken a scan to make a benchmark or test run; tests use the fake gguf-radar in `internal/testutil`. The README, landing page and pitch video present this as "safe by default", and a clean verdict means safe to run, based on the latest safety checks.
- **Benchmark criteria:** a model is judged first on quality (the right answer and a good final product), then on the time it took. Time ranks models of similar quality: the faster one is preferred, and a model that triple-checks its work or gets stuck ranks lower. No Tier 2 build (the tic-tac-toe task) should need more than 30 minutes: a run that does means something is wrong and the model is not good, so the 30-minute cap stays as protection against a stuck run. Thinking on or off, and each reasoning effort (low, medium, high), are benchmark parameters to test per model, not a fixed default. Thinking off is a deliberate choice for small models that overthink; newer, capable models get a fair run with thinking on at a 64k window. `pill bench run` and the Tier 3 runner follow the model's registration (`reasoning` in `models.toml` for thinking on or off, and the effort in its preset, such as gpt-oss's `reasoning_effort`), so each setting is measured under its own registered name. This replaces any earlier line or habit that treated thinking as always off.
- **Benchmark ladder for a new model:** climb one rung at a time and stop at the first one it fails. (1) `pill bench run <model>` (Tier 1 and 2) checks that it loads, answers and gets a basic task right. It is **promising** only if it passes the gate (`result: passed`) over at least 5 runs (the default `--runs 5`; standing practice for now): every run's Tier 1 answers an agent-sized request within 300 s and completes the Pi tool call, Tier 2 passes in at least 80% of the runs (4 of 5) by scoring full marks (its cap is 15 minutes, or 30 for a model with thinking on; a run stopped by the cap with full marks and no tool-call loop still passes; the catalog shows its minutes), and free memory never drops below 5% in any run (below 10% is normal while someone uses the Mac, so it does not fail a run). Three runs cannot test 80% (2 of 3 is 67%), so a session of fewer than 5 runs is not enough to call a model promising. Under a job queue that reserves the machine per command, take each run as its own command so waiting work gets in between: `pill bench run <model> --one-run` repeated until it prints the verdict, and Tier 3 with `--runs 1` per command; the results are the same. Its `swap_growth_mb` must also stay at or under 4096, the limit the catalog applies on top (a model over it does not get `✓` in `pill catalog`). (2) A promising model runs the Tier 3 tasks (`python3 evals/run.py run <task> --agent pi:<model>`, see `evals/README.md`) to measure its strong and weak points. Tier 3 has no pass mark: "performs well" means its scores hold up against the models already in the catalog, ideally the current default. (3) If it performs well on Tier 3, run the personal Tier 3 (`--personal`, below) to see whether the user's own Pi setup makes it better. Steps 1 and 2 are the baseline and may be committed; step 3 stays personal.
- **Baseline and personal benchmarks:** the bare Pi run (Tier 1, 2 and 3, with no extensions, skills or context files) is the baseline. Only its results may be committed or added to the catalog, so anyone can repeat them. Personal variants (Tier 1 (personal), 2 (personal), 3 (personal)) run the same tasks with the user's own full Pi setup, to show whether that setup helps or is noise. Their results stay under pill's home folder (`$PILL_HOME/personal`, by default `~/.pill/personal`). Never commit them, quote them in reports or PR summaries, or add them to the catalog. Encourage the user to run them locally and compare with the baseline: Tier 3 with `python3 evals/run.py run <task> --agent pi:<model> --personal`, then `python3 evals/summary.py --personal`; Tier 1 and 2 with `pill bench run <model> --personal`, then `pill bench summary --personal`. The pill command is informational (no pass or fail, Tier 1 reports the tool check and its extra seconds), writes only to `$PILL_HOME/personal/results.json` and never to `results.json`, so it cannot change whether a model passes or whether Pi lists it. The runner refuses a results folder inside a git work tree, every personal record carries a `personal` marker, and CI fails if a tracked file carries it.
- **Pi's `models.json`:** pill writes only its own `pill` provider key, backs up first, writes atomically, and preserves every other key.
- **Idiom:** add a short comment where a Go feature is non-obvious (embedding, build tags, `syscall.Exec`, test-binary re-exec).
- **Model reports and PR summaries:** start with a TLDR (verdict, tiers passed, quality, time, memory pressure), then trimmed details. Follow `evals/reports/summary-template.md`. Keep them to the model, the machine load and the performance: no tracker keys, approval or scheduling notes, or personal paths.

## Rules and their enforcers

Each rule is held by the enforcer in its row. Rung ranks an enforcer from 1 (the code cannot express the mistake) to 5 (a reviewer catches it); use the highest rung that works.

| Rule | Enforcer | Rung |
|---|---|---|
| Every user-visible change adds a changelog line | `.github/scripts/check-changelog.sh` (CI); a `Changelog: none - reason` trailer opts out | 2 |
| A pass meets the gate (Tier 1 seconds, Tier 2 minutes, free-memory floor and reading, swap growth); an over-limit pass needs an inline exception with a reason and review date | `TestAPassingRecordMeetsTheDefaultGateByItsOwnNumbers` in `internal/catalog` | 3 |
| State is written only under the state lock | `Registry.apply` and `applyRouter` are private and `save` is removed; outside code uses `UpdateApply`, `Update`, `Refresh` or `RefreshRouter` | 1 |
| One slow eval call never aborts a batch | `evals/test_timeouts_handled.py`: each timed subprocess call handles its timeout where it is made | 2 |
| Reports carry no tracker keys, approval notes or personal paths | `.github/scripts/check-report-hygiene.sh` (CI) | 2 |
| Catalog tests do not pin the live catalog | Behaviour tests use a fixture catalog (`catalog.Parse`); the embedded catalog gets invariants only, such as `TestEmbeddedCatalogLoadsAndNamesEveryReference` | 1 |
| Report text agrees with its own tables | roborev review | 5 |
| "Safe to run" wording is the maintainer's decision | roborev guideline in `.roborev.toml` | 5 |

A class that recurs despite its enforcer means the enforcer is wrong; fix it rather than add a second rule.

## Agent-facing output (axi)

When stdout is not a terminal, output is TOON on stdout: minimal fields, `help[n]:` next steps, definitive empty states (`models[0]:`), errors as `error:` plus `help[n]:` on stdout. Exit codes: 0 ok, 1 failure, 2 usage error (unknown flag or command, with the valid choices listed). No prompts, ever; repeating a command is a no-op, not an error. `--format agent|toon|human` overrides detection (`agent` is TOON; `pill catalog` is the exception and prints the human table everywhere unless asked for `--format agent`); `NO_COLOR` is respected; the logo only appears on a terminal with no agent environment variable set.

## Layout

```
main.go                 calls cmd.Execute()
skills/                 the agent skill (SKILL.md), embedded in the binary
cmd/                    one cobra command per file
internal/config         paths, config.toml, models.toml, results.json (state, scan verdicts)
internal/catalog        embedded catalog.toml
internal/hf             Hugging Face client: ref parsing, resumable download, sha256 check
internal/preset         models.ini generation
internal/scan           gguf-radar: locate, run, summarise its JSON report
internal/router         llama-server start/stop/probe and HTTP calls
internal/pi             Pi models.json merge, launching pi
internal/registry       joins models.toml + results.json, regenerates models.ini and Pi's provider
internal/sysinfo        memory/GPU/process info (darwin build tag) + fake
internal/output         TOON encoder, human rendering, logo, errors
internal/bench          Tier 1 and Tier 2 benchmark, memory sampler, summary; tasks/ embedded
internal/service        launchd LaunchAgent plist and launchctl calls
internal/version        version constant
internal/testutil       fake external programs for tests
evals/                  tier 3 model evaluations (separate tooling, see evals/README.md)
```
