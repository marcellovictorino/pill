# Tier 3 for the settings that pass Tier 1 and 2 (thinking sweep), 64k

## TLDR

**Verdict:** Qwen4-35B-A3B GSQ-RCO IQ3_S with thinking on at effort high is the strongest setting measured: 91.1 mean over the seven tasks in 91.5 minutes, against 84.9 in 74.7 minutes for the catalog default (MiniCPM-V 4.7, thinking off, medians of six runs). GSQ IQ3_XXS high ties the default on quality (85.6) but takes 109 minutes. The other four settings score below the default. One run per task, so every number carries run-to-run noise.

| Setting (thinking) | Tier 3 mean /100 | Total minutes | Timeouts | Verdict against the default |
|---|---|---|---|---|
| **Qwen4 GSQ-RCO IQ3_S (on, effort high)** | **91.1** | 91.5 | 0 | Better by 6 points, 17 minutes slower |
| **Qwen4 GSQ-RCO IQ3_XXS (on, effort high)** | **85.6** | 109.2 | 1 (py-insight) | Same quality, 35 minutes slower |
| Qwen3.8 27B Pi-adapted (off) | 82.0 | 164.9 | 2 (go-notes, py-insight) | Slightly lower, 90 minutes slower |
| gpt-oss-20b (medium) | 60.0 | 77.5 | 0 | 25 points lower, same time |
| MiniCPM-V 4.7 bare (on) | 59.7 | 91.1 | 1 (py-clean) | 25 points lower, 16 minutes slower |
| gpt-oss-20b (low) | 28.7 | 10.6 | 0 | Fast and weak: three tasks ended in minutes |
| Default: MiniCPM-V 4.7 IQ2 (off) | 84.9 | 74.7 | 2 of 42 runs | Reference, see below |

The default's row is the median of six earlier runs per task from `summary.md` (mean of the seven medians; minutes are the sum of the seven mean minutes). It ran before the thinking switch was enforced, so MiniCPM most likely reasoned by template default; read it as a thinking-uncontrolled reference, not a clean "off". The other rows are one run per task with the Mac awake.

## Per task

Hidden-test score out of 100, then minutes. `TO` is a run stopped by the time limit (30 minutes for Go and cleaning, 40 for the rest).

| Task | Qwen4 IQ3_S high | Qwen4 IQ3_XXS high | Qwen3.8 Pi off | gpt-oss medium | MiniCPM on (bare) | gpt-oss low | Default (median of 6) |
|---|---|---|---|---|---|---|---|
| `go-notes` | 100 / 14.5 | 100 / 15.1 | 80 / 30.0 TO | 15 / 14.9 | 92 / 27.2 | 5 / 2.1 | 88 / 21.8 |
| `py-clean` | 100 / 10.3 | 100 / 19.1 | 100 / 29.1 | 22 / 4.4 | 23 / 30.0 TO | 63 / 4.5 | 90.5 / 17.4 |
| `py-insight` | 91 / 38.9 | 47 / 40.0 TO | 6 / 40.0 TO | 0 / 5.3 | 40 / 12.6 | 0 / 0.1 | 40 / 13.7 |
| `web-kanban` | 100 / 3.7 | 100 / 4.4 | 100 / 14.8 | 100 / 11.4 | 84 / 4.9 | 84 / 1.8 | 90 / 3.5 |
| `web-landing-mars` | 100 / 8.2 | 56 / 12.1 | 96 / 20.2 | 98 / 9.3 | 56 / 5.0 | 3 / 1.9 | 95 / 6.3 |
| `web-landing-nursery` | 91 / 8.0 | 100 / 8.6 | 92 / 14.9 | 94 / 24.1 | 31 / 5.9 | 23 / 0.1 | 93 / 6.1 |
| `web-landing-tax` | 56 / 7.9 | 96 / 10.0 | 100 / 15.8 | 91 / 8.2 | 92 / 5.5 | 23 / 0.1 | 98 / 5.9 |

- **`py-insight` is the discriminator.** IQ3_S scored 91 (40 minutes, just inside the cap), the default 40 and everything else 47 or below. It is above every earlier local result on it (best 60). The score is the automated one; no Opus judge ran on these reports.
- **Qwen4 needs thinking, and the quant matters.** Both GSQ builds scored 22, 22, 22 on Tier 2 at effort high; with thinking off they scored 22, 22, 20 or lower and fail (`qwen4-35b-a3b-gsq-rco.md`). The stock IQ1_M scored 0 at the same setting.
- **Minutes are on the clock.** The Mac was kept awake; no run was marked interrupted, and each recorded duration matches its start and end times in the run log (for example go-notes 904.6 s against 02:35:42 to 02:50:48).

## Does thinking on buy enough quality for its time?

| Model | Thinking off against on | Reading |
|---|---|---|
| Qwen4 GSQ-RCO | Off fails Tier 2 on both builds (best 22, 22, 20); on passes 22, 22, 22. Tier 3 ran only with thinking on. | Yes, as the entry price. Without reasoning it is not usable; with it, IQ3_S beats the default. No off-versus-on Tier 3 comparison exists. |
| gpt-oss-20b | No off switch. Medium scored 60.0 in 77.5 min; low scored 28.7 in 10.6 min. | Medium over low: +31 points for 67 more minutes. Neither reaches the default; medium still scored 15 on Go and 0 on insight. Low gave up without a tool call on three tasks (below). |
| MiniCPM-V 4.7 | On (bare) scored 59.7 in 91 min; the default off scored 84.9 in 75 min. | No. On was lower on five of seven tasks and slower. This agrees with the earlier thinking-on rerun in `summary.md`. One run per task cannot rule out a small effect. |
| Qwen3.8 27B Pi-adapted | Only off passed Tier 1 and 2 (with thinking on, 6 of 9 Tier 2 runs hit the 30-minute cap), so no thinking-on Tier 3 ran. | Not measurable here. Off scored 82.0 but needed 165 minutes and hit the cap twice. |

## Runs checked

- **Reasoning only where the setting says (from each run's Pi transcript):** Pi-adapted Qwen3.8 off reasoned 0 characters in all seven runs. Every thinking-on run reasoned above 0 characters (gpt-oss low 45 to 2,103; gpt-oss medium 6,548 to 101,175; MiniCPM 2,297 to 19,413; Qwen4 IQ3_XXS 1,969 to 50,232; Qwen4 IQ3_S 960 to 44,304). The effort comes from each registration's server preset; the `:medium` in the agent name only turns Pi's thinking on for these templates, so it does not set the effort and the gpt-oss low rows are low.
- **gpt-oss low, three runs of about 8 seconds (`py-insight`, `web-landing-nursery`, `web-landing-tax`):** these reached the model. Each transcript holds a full assistant turn with 37 to 47 streamed updates, no tool call and a stop reason of "stop". The model's reasoning said it would skip the work ("Hard. Probably cannot fully implement") and its reply either apologised that it could not do the task or, for `py-insight`, claimed the files were written when none were. The scores (0, 23, 23) are the model's behaviour, not a harness or server failure, and are kept as measured. They are one run each, so a rerun may differ.
- **Timed-out runs:** MiniCPM `py-clean` (30 min, 23); Qwen4 IQ3_XXS `py-insight` (40 min, 47); Pi-adapted Qwen3.8 `go-notes` (30 min, 80) and `py-insight` (40 min, 6). A timed-out score is the workspace at the cap.
- **Memory:** lowest free memory 8% (IQ3_S), 13% (IQ3_XXS), 11% (Pi-adapted), 26% (gpt-oss medium), 29% (gpt-oss low), 32% (MiniCPM); all above the 5% floor.

## Details

- **Setup:** 24 GB M4, llama.cpp 1.1.1, bare Pi 1.8.0 (no extensions, skills or context files), `python3 evals/run.py run <task> --agent pi:<registration>`, one run per task, 65,536-token window, one benchmark at a time, started 7 Dec 2:35 AM and finished 11:45 AM. Thinking-on runs get a half-window output budget up to 32,768 tokens.
- **Settings:** the four that passed Tier 1 and 2 in the thinking sweep (gpt-oss low and medium, bare MiniCPM on, Pi-adapted Qwen3.8 off) and the two Qwen4 GSQ-RCO builds at effort high, which passed Tier 1 and 2 afterwards (two per model at most). Qwen4's stock IQ1_M, K2-Horizon and Xing4.0 failed Tier 1 or 2 and did not run.
- **Caveats:** a single run per task; Tier 3 runs vary by tens of points inside one model (the default's own ranges reach 18 to 40 on several tasks). The landing pages were scored by the automated checks only; no blind human rating was done for these runs. The two Qwen4 files are split GGUFs registered by hand; `pill pull` cannot fetch them yet, so they are not in `pill catalog`. The Pi-adapted Qwen3.8's seven scores are also left out of the catalog: its Tier 3 column would be wider than the 90-character row limit.

## Sources

Run folders are in `evals/results/` (not committed) under `20261207T*`. Related reports: `thinking-sweep.md`, `qwen4-35b-a3b-gsq-rco.md`, `summary.md`.
