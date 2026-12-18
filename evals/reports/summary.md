# Model comparison: Tier 3

Ten models on the seven Tier 3 tasks (Qwen3.5 9B on a different device, see the note under Scores). Scores are hidden-test scores out of 100 unless noted. **Read the
run counts:** every cloud model, Gemma, Muse and both Qwen3.8 27B setups have a **single run** per task (one run can land well away from
the typical result). The earlier bare MiniCPM report has six runs per task; the current DSpark default has five. Both use medians and ranges. Task
descriptions are in `../README.md`. Both Flint IQ2_XXS variants were retested with llama.cpp b11804 `--reasoning-budget 0` after the template left the default 64-token reply in reasoning. Both passed the corrected Pill Tier 1 gate 3/3, but neither met the stable Tier 2 bar: Bartowski scored 0/22, 13/22, 19/22; Unsloth scored 22/22, 17/22, 19/22 versus MiniCPM's 22/22. Neither reached Tier 3, so Flint has no task scores here. See [the Flint report](recursive-flint-iq2xxs.md) for diagnosis, per-run memory and recommendations.

## Local models that pass, and where each is strong

Only models that pass Tier 1 and Tier 2 reach Tier 3. Tier 3 has no pass mark; it shows where a model is strong.
Every other local model tried is in [tried-and-rejected.md](tried-and-rejected.md).

| Model | Tier 1 (60 s first reply) | Tier 2 (22/22, 15 min) | Tier 3 | Best at | Weakest at |
|---|---|---|---|---|---|
| [MiniCPM-V 4.7 IQ2 with DSpark (default)](minicpm-v-4-7-35b-a3b-dspark.md) | Pass | 4 of 5 gate runs (22/22 Tier 2 in all; one reached 4% free memory) | 5 runs per task; mean 82.7 | Landing pages: medians 93–97; Go 80, cleaning 77, Kanban 84 | Insight 52; 8 of 35 scores below 70; four runs hit the 30-minute cap |
| Qwen4-35B-A3B GSQ-RCO IQ3_S (thinking high, 64k): **highly recommended, the best so far, uses more resources** | Pass (33–43 s) | Pass, 5 of 5 under the current gate (15 December; up to 27.7 min with thinking on) | 5 runs per task; mean 91.9 against 82.7 for the default | Insight 91 (the default 52); Mars 100 and nursery 96; 92-minute median full run (MiniCPM task-mean sum: 80.7) | Tax 85 (two pages used `id` where the spec needs `data-testid`); lowest free memory 7 to 8% and swap up to 2.6 GB |
| Muse Glimmer 30B IQ2 (DFlash drafter) | Relaxed limit only (107–111 s) | Pass, 3 of 3 | 1 run per task | Nursery 99 and Mars 100, above MiniCPM's 93 and 96 | Go 77, cleaning 53 and insight 35 below MiniCPM's 80, 77 and 52; Kanban 84 ties; two to three times slower |
| Qwen3.8 27B UD-IQ3_XXS (DFlash2 drafter, 32k, thinking off) | Relaxed limit only (132–144 s) | Pass, 3 of 3 (two at the 15-minute cap) | 1 run per task | Go 100, Kanban 100 and Mars 100 exceed MiniCPM's 80, 84 and 96; tax 96 is below 97 | Insight 0 (output limit) and cleaning 0 (context overflow at 32k), nursery 56 against 93; 15 to 40 minutes per task |
| Qwen3.8 27B UD-IQ3_XXS (MTP head, 32k, thinking off) | Relaxed limit only (154–160 s) | Pass, 4 of 5 (22, 22, 22, 22, 19 at the cap) | 1 run per task | Go 100, cleaning 95, Kanban 100, nursery 98 and tax 100 beat MiniCPM's medians; Mars 96 ties | Insight 0 (output limit); 10 to 31 minutes per task |
| Qwen3.6 35B-A3B UD-Q3_K_S (32k, thinking off) | Pass (24–32 s) | Pass, 5 of 5 | 1 run per task | Nursery 96 beats MiniCPM's 93; Mars 96 ties | Kanban 20 and insight 0 (both output limit); mean 67.9, against MiniCPM's 82.7 |
| Gemma 4 26B-A4B UD-Q3_K_XL (64k, thinking on) | Pass (28–51 s) | Pass, 5 of 5 | 1 run per task; mean 76.6 against 82.7 for the default | Go 94, Kanban 92 and nursery 95, at or above MiniCPM's medians; insight 47 (the default 52) | Cleaning 23 (30-minute cap, three outputs never written); Kanban stopped at its 40-minute cap; 155 minutes for all seven tasks |

Muse against MiniCPM's medians, task by task, from Muse's single run:

- **Ahead on two landing pages:** nursery 99 against 93, Mars 100 against 96. Behind on the third: tax 90 against 97.
- **On the single-page app:** Kanban 84 matches MiniCPM's median and falls inside its 40–90 range.
- **Behind on Go and Python:** Go 77 against 80 and cleaning 53 against 77; both timed out. Insight 35 is below 52.

Gemma 4 UD-IQ3_S also has Tier 3 scores (Kanban 100, nursery 92) but failed Tier 2 on the 15-minute cap, so it is not
listed as passing. Qwen3.5 9B UD-Q4_K_XL (32k, thinking off, run on a 16 GB M2 Pro, not the 24 GB M4 of the other columns) is not listed either: Tier 2 scored 21/22 at the 15-minute cap, and its Tier 3 run is landing pages 76 to 95 but Go 15, cleaning 21, insight 0 and Kanban 2 (see [the M2 Pro report](m2-pro-16gb-2026-11-04.md)). Qwen3.8 27B UD-IQ3_XXS (thinking off, MTP, 32k) is listed above, since its five-run Tier 2 retrial passed (22, 22, 22, 22, 19);
its earlier one-run Tier 3 record and the 14 December run are in [the Qwen3.8 27B report](qwen38-27b.md). The same base with harness-hub's Pi-adapted LoRA and the MTP head
(Tier 1 143–157 s; Tier 2 22, 22, 22 at the relaxed caps) scored Go 100, cleaning 100, insight 53, Kanban 95 and Mars
100 in one run, above MiniCPM's medians on five of seven tasks, but nursery 54 and tax 96 trail the current medians of 93 and 97; runs take 1.2 to 5.5 times as long; see
[the Pi-adapted report](qwen38-27b-pi-adapted.md). At 64k with a 4-bit cache and z-lab's DFlash2 drafter the same setup passed 3 of 3 runs (Tier 1 148–160 s, Tier 2 22/22 at the 15-minute cap). Over three Tier 3 runs its medians are Go 100, cleaning 100, insight 0 (every run timed out, the best at 48), Kanban 98, nursery 100, Mars 100 and tax 97. Against MiniCPM's medians it is ahead on five tasks, behind on insight (0 against 52), and tied on tax (97); it is slower than MiniCPM on every task. The base Qwen3.8 27B DFlash2 run, without the adapter, does not change the default. Muse would fail the default Tier 1 limit, so MiniCPM stays the default; use Muse only where a
landing page is worth a slower run.

Qwen4-35B-A3B GSQ-RCO IQ3_S (thinking high, 64k) is the highly recommended model: the best result so far, but heavier than the default, which stays MiniCPM with the DSpark drafter. Its Tier 3 mean is 91.9 over five runs against 82.7 for the default and 84.1 for Qwen3.8 27B MTP (one run). Its median full Tier 3 run takes 92 minutes. MiniCPM's five-run task means sum to 80.7 minutes; Qwen3.8's median full run is 137 minutes. Qwen3.8 ties or beats it on the six build tasks and loses on py-insight (0 against 91). It needs 16.6 GB plus the shared 41 GB n-gram table on disk, and free memory fell to 7 to 8% with swap up to 2.6 GB; Tier 1 took 33 to 43 s and Tier 2 passed 5 of 5 under the current gate. It is in `pill catalog` as `qwen4-iq3s` (see [the Qwen4 repeat report](tier3-qwen4-repeat.md) and [the Tier 1 and 2 report](qwen4-35b-a3b-gsq-rco.md)).

## Scores

| Task | Opus 5.5 (medium) | Sonnet 5.5 (medium) | Haiku 5.5 (high) | GPT-5.6 Luna (high) | Gemma 4 UD-IQ3_S | Muse Glimmer 30B IQ2 (DFlash) | Qwen3.8 27B IQ3_XXS (MTP) | Qwen3.8 27B IQ3_XXS (DFlash2) | Qwen3.8 27B Pi-adapted IQ3_XXS (MTP) | Qwen3.5 9B UD-Q4_K_XL (M2 Pro 16 GB) | Qwen3.8 27B Pi-adapted IQ3_XXS (DFlash2, 64k) | MiniCPM-V 4.7 IQ2 with DSpark |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Runs per cell | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 3 | **5** |
| `go-notes` (Go CLI feature) | 100 | 100 | 100 | 100 | 13 (timeout) | 77 (timeout) | 100 | 100 | 100 | 15 | 100 median (100–100) | 80 median (76–94) |
| `py-clean` (data cleaning) | 100 | 100 | 100 | 100 | 68 | 53 (timeout) | 80 | 0 (context limit) | 100 | 21 | 100 median (100–100) | 77 median (0–94) |
| `py-insight` (automated) | 100 | 92 | 95 | 90 | 0 (timeout) | 35 | 0 (output limit) | 0 (output limit) | 53 (timeout) | 0 (no report) | 0 median (0–48; timed out 3 of 3) | 52 median (52–66) |
| `py-insight` (Opus judge) | 96 | 87 | 91 | 64 | 0 (no report) | not judged | 0 (no report) | not judged | 0 (no report) | not judged | not judged | not judged |
| `web-kanban` | 100 | 100 | 100 | 98 | 100 | 84 | 71 | 100 | 95 | 2 (timeout) | 98 median (98–100) | 84 median (40–90) |
| `web-landing-nursery` | 100 | 96 | 100 | 89 | 92 | 99 | 100 | 56 | 54 | 90 | 100 median (100–100; timed out 1 of 3) | 93 median (31–95) |
| `web-landing-mars` | 100 | 100 | 100 | 93 | 3 (timeout) | 100 | 100 | 100 (timeout) | 100 | 95 | 100 median (96–100) | 96 median (90–100) |
| `web-landing-tax` | 100 | 100 | 100 | 88 | 3 (timeout) | 90 | 93 | 96 | 96 | 76 | 97 median (96–100) | 97 median (90–100) |

The MiniCPM score column is the current DSpark default, measured in five runs per task on 18 December; the earlier bare-model report remains separate. The Qwen3.5 9B column is a different device: one run per task on a 16 GB M2 Pro (32k, thinking off, 5 November), while every other column ran on the 24 GB M4. Read its scores as a profile of that model, not as a like-for-like comparison; it did not pass the Tier 2 gate (21/22 at the cap), so it is also absent from the passing-models table above. Setup in [the M2 Pro report](m2-pro-16gb-2026-11-04.md).

Agent settings: Claude models through Claude Code with the effort shown, GPT-5.6 Luna through Codex, local models
through Pi with thinking off and a throwaway Pi config. Cloud agents ran with permissions bypassed in temporary
workspaces. The model versions behind the Claude aliases were not independently verified (the Sonnet transcript reports
`claude-sonnet-5-5`).

## Time per run (minutes, mean)

| Task | Opus | Sonnet | Haiku | GPT-5.6 Luna | Muse (1 run) | Qwen3.8 27B (1 run) | Qwen3.8 27B Pi-adapted (1 run) | Qwen3.5 9B (1 run) | Pi-adapted DFlash2 64k (3 runs) | MiniCPM DSpark (5 runs) |
|---|---|---|---|---|---|---|---|---|---|---|
| `go-notes` | 1.1 | 0.7 | 2.0 | 1.8 | 30.0 | 18.1 | 25.6 | 15.7 | 23.5 | 24.7 |
| `py-clean` | 1.0 | 0.7 | 2.4 | 1.6 | 30.0 | 21.8 | 23.7 | 30.0 | 20.4 | 17.6 |
| `py-insight` | 5.3 | 1.9 | 10.5 | 3.1 | 21.5 | 23.5 | 40.0 | 25.8 | 40.0 | 15.8 |
| `web-kanban` | 0.9 | 0.4 | 1.4 | 2.2 | 7.3 | 7.5 | 16.2 | 40.0 | 9.5 | 4.8 |
| `web-landing-nursery` | 2.9 | 1.0 | 4.3 | 1.5 | 14.6 | 21.2 | 33.5 | 14.4 | 25.4 | 6.2 |
| `web-landing-mars` | 3.3 | 0.8 | 4.8 | 2.6 | 17.4 | 21.9 | 15.2 | 12.0 | 20.4 | 5.1 |
| `web-landing-tax` | 3.0 | 0.8 | 4.2 | 2.9 | 9.7 | 18.6 | 23.2 | 12.7 | 15.9 | 6.5 |

Gemma timed out on 4 of 7 tasks (30 or 40 minute caps); on the three it finished it took 3.6 to 7.5 minutes. Muse timed out on Go and cleaning (30-minute caps) and took 7.3 to 21.5 minutes on the rest; see [the Muse report](muse-glimmer-30b.md). Qwen3.8 27B finished every task inside its cap, in 7.5 to 23.5 minutes. The Pi-adapted setup took 15.2 to 33.5 minutes and
hit the 40-minute cap on insight; at 64k with DFlash2 the three-run means were 9.5 to 25.4 minutes, and insight hit the cap in all three runs.

## Blind human ratings of the landing pages

Rated blind by one person, one page per cell. MiniCPM's rated page is its first run.

| Agent | Nursery | Mars | Tax | Total /9 |
|---|---|---|---|---|
| Opus 5.5 | Excellent | Excellent | Good | 8 |
| Haiku 5.5 | Excellent | Good | Excellent | 8 |
| GPT-5.6 Luna | Excellent | Good | Excellent | 8 |
| Sonnet 5.5 | not rated | not rated | not rated | n/a |
| Gemma 4 UD-IQ3_S | Good | not built | not built | n/a |
| MiniCPM-V 4.7 IQ2 bare (earlier report: 31, 96, 98) | Bad | Ok | Ok | 2 |
| MiniCPM-V 4.7 IQ2 with DSpark (five-run batch) | not rated | not rated | not rated | n/a |

## Local models: pill gate results (Tier 1 and 2, 64k context)

| Model | Result | Runs | Tier 2 | Min free memory | Swap | tok/s |
|---|---|---|---|---|---|---|
| MiniCPM IQ2 bare 11.3 GB | pass | 5 of 5 | 22/22 ×5 | 22% | 0 | 25 |
| MiniCPM IQ2 with DSpark 11.7 GB | adopted default; 4 of 5 gate passes | 5 | 22/22 ×5 | 4% | 727 MB | 34.6 |
| MiniCPM IQ3_XXS 13.7 GB | fail (20/22, swap) | 5 | 22/22 ×4, 20/22 ×1 (r5) | 11% | 7.2 GB | 24 |
| Gemma 4 UD-IQ3_S 11.3 GB | fail (two runs over the 15-minute cap) | 3 | 22/22 ×3 (two over cap) | 19% | 0 | 24 |
| Gemma 4 Q3_K_XL | passed once, then failed | 1, 3 | single: 22/22; 3-run: 22/22, skipped, skipped | 11%, 6% | 4.8–7.7 GB | 22 |
| Gemma 4 IQ4_XS | fail | 5 | 22/22 ×4, 21/22 ×1 (r5) | 9% | 765 MB | 21 |
| Muse Glimmer 30B UD-IQ2_XXS 10.7 GB (thinking-off template, DFlash drafter) | fail at default limits (Tier 1 107–111 s); pass relaxed 300 s / 30 min | 3 | 22/22 ×3 (5.9–13.2 min) | 11% | up to 0.8 GB | 12.8 |
| Flint Bartowski IQ2_XXS 12.0 GB (b11804, reasoning budget 0) | fail (Tier 2 below champion) | 3 | 0/22, 13/22, 19/22 | 11% full-run | 172–638 MB per run | 34.7–36.3 |
| Flint Unsloth UD-IQ2_XXS 11.9 GB (b11804, reasoning budget 0) | fail (unstable Tier 2) | 3 | 22/22, 17/22, 19/22 | 11–12% full-run | 67–1,663 MB per run | 34.0–37.6 |

Tier 2 score sequences are from the saved original `result.json` files. For Gemma Q3_K_XL, the standalone run and run 1 of the later three-run series scored 22/22; series runs 2–3 failed Tier 1 on memory and did not run Tier 2. Gemma IQ4_XS's five-run series scored 22/22 in runs 1–4 and 21/22 in run 5. The old summary's final-column 22 and 21 were throughput tok/s, not Tier 2 scores. Flint diagnosis (b11669 load failure, template reasoning behaviour, RSS/GPU peaks, swap) is in [the Flint report](recursive-flint-iq2xxs.md). Neither quantisation matched MiniCPM's stable 22/22, so Tier 3 was gated off for both.

## Thinking settings on Tier 3 (7 Dec 2026, 64k, one run per task)

This dated comparison uses the earlier six-run MiniCPM record as its reference; it does not include the 18 December DSpark batch above. Six settings that passed Tier 1 and 2, with the mean of the seven task scores and the total minutes. Full per-task table, checks and the thinking-on-or-off reading are in [the report](tier3-thinking-settings.md).

| Setting | Mean /100 | Minutes | Timeouts |
|---|---|---|---|
| Qwen4 GSQ-RCO IQ3_S, thinking on (high) | 91.1 | 91.5 | 0 |
| Qwen4 GSQ-RCO IQ3_XXS, thinking on (high) | 85.6 | 109.2 | 1 |
| Earlier bare MiniCPM-V 4.7 IQ2 record (medians of 6) | 84.9 | 74.7 | 2 of 42 runs |
| Qwen3.8 27B Pi-adapted, thinking off | 82.0 | 164.9 | 2 |
| MiniCPM5 Q8_0, thinking on ([report](tier3-minicpm5-q8.md)) | 74.3 | 229.9 | 5 |
| gpt-oss-20b, effort medium | 60.0 | 77.5 | 0 |
| MiniCPM-V 4.7 IQ2 bare, thinking on | 59.7 | 91.1 | 1 |
| gpt-oss-20b, effort low | 28.7 | 10.6 | 0 |

## Reading the table

- The three Claude models and GPT-5.6 Luna are near the ceiling on most tasks, so the build tasks separate local
  models but barely separate cloud ones. The insight task is the best discriminator (judge 64 to 96).
- Sonnet 5.5 was the fastest cloud model on every task (under 2 minutes).
- The earlier bare MiniCPM batch timed out twice on Go (2 of 42). The current DSpark batch timed out four times in 35 runs (two Go, two cleaning); 8 scores were below 70, including all five insight runs.
- Gemma is as good as MiniCPM on the web tasks it finished, but timed out on long ones.
- Muse (one run) scored 99 and 100 on nursery and Mars, above MiniCPM's medians of 93 and 96, but timed out on Go and cleaning and
  was two to three times slower; it also fails the default gate, so MiniCPM stays the default.

## Historical MiniCPM: thinking on or off

This section covers earlier bare-model and thinking-sweep runs; it is separate from the current DSpark batch. llama.cpp supports reasoning for this model (`enable_thinking` in the chat template);
Pi turns it on with `--thinking medium` (`--agent pi:<model>:medium` in `run.py`). The same tasks were rerun with thinking on,
interleaved with a fresh thinking-off round, so drift in machine load affects both. Thinking on: 22 runs (3 per task, 4 for Kanban).
Thinking off: the 7 runs per task of this model (the six above plus one taken with the memory sampler).

| Task | Thinking on: runs | median | range | timeouts | mean min | Thinking off: runs | median | range | timeouts | mean min |
|---|---|---|---|---|---|---|---|---|---|---|
| `go-notes` | 3 | 82 | 15–86 | 1 | 24.4 | 7 | 89 | 67–94 | 2 | 20.7 |
| `py-clean` | 3 | 91 | 80–91 | 0 | 11.2 | 7 | 92 | 57–99 | 0 | 17.0 |
| `py-insight` (automated) | 3 | 48 | 45–54 | 0 | 11.5 | 7 | 40 | 35–60 | 0 | 13.2 |
| `web-kanban` | 4 | 88 | 34–90 | 0 | 3.8 | 7 | 90 | 40–92 | 0 | 3.5 |
| `web-landing-nursery` | 3 | 90 | 31–96 | 0 | 5.5 | 7 | 94 | 18–96 | 0 | 6.0 |
| `web-landing-mars` | 3 | 91 | 38–100 | 0 | 5.2 | 7 | 96 | 87–100 | 0 | 6.3 |
| `web-landing-tax` | 3 | 94 | 48–94 | 0 | 6.5 | 7 | 98 | 54–100 | 0 | 6.3 |
Runs under 70 outside the insight task: 5 of 19 with thinking on, 8 of 42 with it off. Opus judge on the insight reports: thinking on 17, 7, 15;
thinking off about 20 on average (7 reports).

**Result: no measurable gain from thinking.** The thinking-on median is equal or lower on six of seven tasks, one Go run hit the
30-minute cap, and times were otherwise about the same. With three runs per cell a large effect is ruled out but a small one is not.
**Recommendation: keep thinking off.**

### Memory pressure

Sampled system-wide every 5 seconds during each local run (`memory_pressure`, `sysctl vm.swapusage`):

| | Thinking on (22 runs) | Thinking off (7 runs) |
|---|---|---|
| Lowest free memory seen | 9% | 10% |
| Average of each run's minimum | 12.4% | 12.9% |
| Swap growth during a run (mean, max) | 0.6 GB, 2.4 GB | 0.9 GB, 2.2 GB |
| Swap in use at the start of a run (mean) | 12.5 GB | 11.8 GB |
| Highest pressure level | 2 (warn) | 2 (warn) |

Thinking does not change the memory the model needs: the weights are the same and llama.cpp reserves the cache for the full context
at load time, so extra reasoning tokens cost time, not memory. These readings cover the **whole machine**: during all of these runs other
apps already held swap near the 13 GB limit and pressure at "warn", so they describe a loaded machine, not the model alone. The earlier pill
gate runs on a quiet machine saw 22% free memory and no swap with thinking off.
