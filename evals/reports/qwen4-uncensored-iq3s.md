# Qwen4-35B-A3B Uncensored 1.8 (abliterated) GSQ-RCO IQ3_S, thinking high, 64k

## TLDR

**Verdict:** Not decided. The Tier 1 and 2 gate passed, but all five Tier 3 `py-insight` runs timed out; the other tasks scored a median of 96 or more.

| Check | Result |
|---|---|
| Tier 1 gate | Pass, 5 of 5 runs (41.8 to 52.9 s against a 300 s limit) |
| Tier 2 (22 tasks; champion bar 22/22) | 22, 22, 22, 21, 22. Four of five at full marks |
| Tier 3 (7 tasks) | Five runs per task; median scores 100, 100, 48, 100, 100, 96, 96 (see table) |
| Quality | All five `py-insight` runs hit the cap; its scores describe the workspace at the cap |
| Time | Tier 2 median 6.8 min; Tier 3 seven-task totals 109.1 to 128.4 min, median 118.4 min |
| Memory pressure | Tier 3 lowest free memory 7%; swap growth at most 1,587 MB |

**Against stock Qwen4 IQ3_S:** stock's `py-insight` median was 91 with one timeout, against 48 with five timeouts here; stock's median seven-task total was 92 minutes against 118.4. The software versions differed, so this is not a controlled comparison.

## Details

- **Setup:** Pi 1.10.0 through pill 0.9.0, llama.cpp 1.1.1, thinking on at effort high (the same registration as `qwen4-iq3s`), 65,536-token window, free-memory floor 5%, one benchmark at a time on a 24 GB M4.
- **File:** AIMLAPI's `Qwen4-35B-A3B-Uncensored-1.8-IQ3_S-RCO-layout-control.gguf`, 28.13 GB in one file. It passed the gguf-radar scan on Hugging Face before download and in full after (CLEAN).
- **Runs:** five cold-start runs, each one command. No run hit a time cap or looped (one repeated tool call in each Tier 2 run).
- **Tier 2 miss:** run 4 scored 21 of 22. The one failed check was an invalid-input message printed as `invalid move` rather than `error: invalid move`, so it is a wording miss, not a logic failure.
- **Tier 1 detail:** the informational arithmetic answer was cut off at the 64-token reply budget in run 1, so it is not counted. The gate checks the Pi tool-calling turn, which passed in all five runs.
- **Caveats:** five runs is the minimum the Tier 1/2 gate allows; the 80% bar leaves no room for a miss. Personal Tier 3 was not run.

## Tier 3: five runs per task

| Task | Scores in run order | Median | Minutes in run order | Stock median |
|---|---|---:|---|---:|
| `go-notes` | 84, 100, 100, 100, 100 | 100 | 10.9, 16.8, 11.8, 14.1, 9.9 | 100 |
| `py-clean` | 100, 100, 100, 100, 100 | 100 | 17.5, 19.4, 13.2, 30.0, 24.9 | 100 |
| `py-insight` | 0, 52, 92, 48, 0 | 48 | 40.0, 40.0, 40.0, 40.0, 40.0 | 91 |
| `web-kanban` | 100, 91, 100, 100, 100 | 100 | 7.1, 11.3, 8.7, 5.9, 7.0 | 100 |
| `web-landing-mars` | 100, 100, 94, 100, 100 | 100 | 11.7, 13.6, 13.1, 10.7, 12.7 | 100 |
| `web-landing-nursery` | 96, 96, 96, 96, 96 | 96 | 17.0, 12.9, 11.7, 15.6, 12.8 | 96 |
| `web-landing-tax` | 96, 100, 96, 96, 96 | 96 | 13.0, 10.6, 10.6, 12.0, 11.1 | 85 |

- **Timeouts:** all five `py-insight` runs reached the 40-minute cap; the scores are from the workspace at that point. The fourth `py-clean` run also reached its 30-minute cap despite scoring 100. Stock had one timeout in 35 runs, on `py-insight`.
- **Setup:** 24 GB M4, bare Pi 1.10.0, llama.cpp 1.2.0-dev build 13368, 65,536 tokens, thinking on with registered effort high. The Pi registration was `qwen4-uncensored-iq3s-64k`; the catalog ID is `qwen4-unc-iq3s`. The runner's `:medium` label is Pi's thinking switch, not the registered effort.
- **Comparison:** stock's five-run record used Pi 1.8.0 and llama.cpp 1.1.1. The builds also differ in model weights and file layout. These version differences prevent attributing the result solely to ablation. The seven-task totals pair the first through fifth runs for each task; the tasks ran separately.
- **Limits:** scores are automated checks, not a visual or blind human review. The Tier 3 runner did not record decode speed.

## Sources

- Result folder: `~/.pill/benchmark/20261219T225449Z-qwen4-uncensored-iq3s-64k/` (`result.json`, one folder per run).
- Stock Tier 3 comparison: `evals/reports/tier3-qwen4-repeat.md`.
- Earlier stock IQ3_S record: `evals/reports/qwen4-35b-a3b-gsq-rco.md`.
