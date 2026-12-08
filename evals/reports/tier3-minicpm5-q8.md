# MiniCPM5-15B-A2.5B Q8_0, thinking on, Tier 3, 64k

## TLDR

**Verdict:** Not a good model for agent builds on this machine. It passed Tier 2 at 22 of 22 in all three runs, but on Tier 3 it scores 74.3 mean over the seven tasks in 229.9 minutes, against 84.9 in 74.7 minutes for the catalog default. It reaches 97 or 98 on two tasks but needs the whole time cap for them, and it scores 6 on `py-insight`. One run per task, so every number carries run-to-run noise.

| Check | Result |
|---|---|
| Tier 1 gate | Passed, 3 of 3 (18 s) |
| Tier 2 (22 tasks; champion bar 22/22) | 22, 22, 22 (7.9, 26.4 and 23.2 min) |
| Tier 3 (7 tasks) | 63, 98, 6, 87, 97, 86, 83 (one run each) |
| Quality | 74.3 mean /100 |
| Time | 229.9 min over the seven tasks; five of seven hit the cap; 25 tok/s |
| Memory pressure | Lowest free 6% (`py-clean`), above the 5% floor; swap growth up to 2,957 MB |

**Against the others measured the same way** (one run per task, 64k): Qwen4 GSQ-RCO IQ3_S 91.1, IQ3_XXS 85.6, default 84.9 (median of six), Qwen3.8 27B Pi-adapted off 82.0, then this setting at 74.3, gpt-oss medium 60.0, bare MiniCPM-V 4.7 on 59.7, gpt-oss low 28.7. See [the other Tier 3 settings](tier3-thinking-settings.md).

## Per task

Hidden-test score out of 100, then minutes. `TO` is a run stopped by the time limit (30 minutes for Go and cleaning, 40 for the rest).

| Task | Score / minutes | Lowest free % | Swap growth MB |
|---|---|---|---|
| `go-notes` | 63 / 30.0 TO | 9 | 0 |
| `py-clean` | 98 / 30.0 TO | 6 | 2957 |
| `py-insight` | 6 / 40.0 TO | 7 | 37 |
| `web-kanban` | 87 / 23.6 | 7 | 26 |
| `web-landing-mars` | 97 / 40.0 TO | 7 | 0 |
| `web-landing-nursery` | 86 / 40.0 TO | 7 | 76 |
| `web-landing-tax` | 83 / 26.3 | 7 | 307 |

- **`py-insight` scored 6:** the run made four valid charts (6 points) but wrote no `predictions.csv` and no `report.md`, so the 50-point holdout AUC check and the report checks scored 0. It was still exploring the data when the cap stopped it.
- **Five timeouts:** `go-notes`, `py-clean`, `py-insight`, `web-landing-mars` and `web-landing-nursery`. A timed-out score is the workspace at the cap, so `py-clean` (98) and `web-landing-mars` (97) may have been finished well before it; the pages and workspaces are kept so a person can check.
- **Pace:** at 25 tok/s the Q8_0 file is slower than the Q4_K_M build (42 tok/s) and the default, and thinking on spends most minutes reasoning.

## Details

- **Setup:** 24 GB M4, llama.cpp 1.1.1, bare Pi (no extensions, skills or context files), `python3 evals/run.py run <task> --agent pi:minicpm5-q8-think`, one run per task, 65,536-token window, one benchmark at a time, thinking on, file scanned CLEAN by gguf-radar.
- **Runs:** `go-notes` ran on the morning of 8 Dec while the Mac was in use. The run was then stopped at the owner's request; the `py-clean` run in progress was cut off and discarded and run again from scratch that evening, with the other five tasks. Free memory was lower during the day (swap near 4 to 7 GB at the stop), so `go-notes` timing may be slower than an idle run.
- **Caveats:** a single run per task; Tier 3 runs vary by tens of points inside one model. Automated checks only: no blind human rating of the landing pages yet. A router with another model resident (Devstral Small 2) may have added memory pressure earlier in the Tier 2 series, so the 6 to 9% lows are not Q8_0 alone.
- **Personal Tier 3 not run:** the model does not perform well enough on Tier 3 to justify the next rung.

## Sources

Raw run folders (per task: `result.json`, `verify.json`, transcript, workspace, built pages and screenshots for web tasks) are kept on the benchmark machine under `~/.pill/benchmark/tier3-minicpm5-q8-20261208/`. Tier 1 and 2: [minicpm5-devstral2.md](minicpm5-devstral2.md).
