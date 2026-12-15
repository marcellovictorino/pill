# Qwen4-35B-A3B GSQ-RCO IQ3_S and IQ3_XXS, thinking on (effort high), 64k: three Tier 3 runs per task, five for IQ3_S and IQ3_XXS py-insight

## TLDR

**Verdict (runs 1 to 3; the five-run figures are in the next section):** Not decided between the two builds; IQ3_S kept a small lead on the seven-task mean (92.4 against 89.8, three runs per task), and both still beat the catalog default (84.9). The lead rests on `py-insight`, the hardest task: IQ3_S scored 91, 96 and 90 inside the cap, IQ3_XXS 47, 0 and 92 with two timeouts. On the other six tasks IQ3_XXS is ahead (97.0 against 92.5).

| Check | IQ3_S high | IQ3_XXS high |
|---|---|---|
| Tier 3 mean over three runs (7 tasks) | **92.4** | **89.8** |
| Mean of each run (runs 1 to 3) | 91.1, 96.7, 89.4 | 85.6, 84.9, 98.9 |
| Minutes per full run (seven tasks, runs 1 to 3) | 91.5, 97.2, 99.2 | 109.3, 102.2, 94.6 |
| Timed-out runs (runs 1 to 3) | 0 of 21 | 2 of 21 (both `py-insight`) |
| Timed-out runs, with the five-run additions | 1 of 35 (`py-insight`) | 3 of 23 (all `py-insight`) |
| Memory pressure (runs 1 to 3) | lowest free 8%, swap growth up to 732 MB | lowest free 14%, swap growth 0 |
| Tokens per second | not recorded by the Tier 3 runner | not recorded by the Tier 3 runner |
| Landing-tax 56 repeated? (runs 1 to 3) | Yes: 56, 85, 56 | No: 96, 100, 100 |

**Against the champion:** MiniCPM-V 4.7 IQ2 (thinking uncontrolled) scored 84.9 in 74.7 minutes (medians of six runs). Both Qwen4 builds are ahead on quality and 20 to 25 minutes slower per full run.

**Five-run update:** two more runs of every IQ3_S task, and two more `py-insight` runs for IQ3_XXS, bring those cells to five. On five-run medians IQ3_S is ahead on `py-insight` (91 against 47) and faster per full run (median 92 minutes against 95 to 109 for IQ3_XXS). IQ3_XXS is ahead on the two landing pages where the builds differ, `web-landing-tax` (100 against 85) and `web-landing-nursery` (100 against 96). The 56 on `web-landing-tax` recurred: see the next section.

## Five runs: IQ3_S per task and IQ3_XXS `py-insight`

Runs 1 to 3 are as in the tables below; runs 4 and 5 are the new ones. The other six IQ3_XXS tasks still have three runs.

| Task (IQ3_S high) | Scores, runs 1 to 5 | Median | Range | Minutes per run, 1 to 5 |
|---|---|---|---|---|
| `go-notes` | 100, 100, 84, 100, 100 | 100 | 84 to 100 | 14.5, 15.4, 8.1, 10.8, 8.5 |
| `py-clean` | 100, 100, 100, 100, 92 | 100 | 92 to 100 | 10.3, 15.7, 15.6, 8.0, 8.6 |
| `py-insight` | 91, 96, 90, 0, 93 | 91 | 0 to 96 | 38.9, 37.0, 33.6, 40.0 (cap), 24.9 |
| `web-kanban` | 100, 100, 100, 100, 100 | 100 | 100 | 3.7, 3.5, 3.8, 6.6, 3.5 |
| `web-landing-mars` | 100, 100, 100, 100, 96 | 100 | 96 to 100 | 8.2, 9.0, 18.7, 8.5, 9.1 |
| `web-landing-nursery` | 91, 96, 96, 100, 100 | 96 | 91 to 100 | 8.0, 8.7, 6.9, 8.8, 7.7 |
| `web-landing-tax` | 56, 85, 56, 96, 100 | 85 | 56 to 100 | 7.9, 7.9, 12.5, 9.4, 8.4 |

- **Seven-task mean per run (IQ3_S):** 91.1, 96.7, 89.4, 85.1, 97.3. Median 91.1, mean 91.9.
- **Full run, seven tasks (IQ3_S):** 91.5, 97.2, 99.2, 92.1 and 70.7 minutes; median 92 minutes.
- **`py-insight` (IQ3_XXS high):** 47, 0, 92, 73, 0; median 47, range 0 to 92. The 40-minute cap was hit in three of five runs (47, 0 and 0). Minutes: 40.0, 40.0, 33.4, 23.8, 40.0 (cap).
- **Timeouts (IQ3_S `py-insight`):** one of five, run 4 at 0. Its training script was still running at the cap, so no predictions file was written.
- **Landing-tax 56:** it recurred. IQ3_S scored 56 in two of five runs (runs 1 and 3); runs 2, 4 and 5 scored 85, 96 and 100. Run 3's cause is in the discussion below. Run 1's records were lost, so its cause is not checked.
- **Machine load (new runs):** lowest free memory 7%. Swap growth reached 2,630 MB in one run, under the 4,096 MB limit.

## Per task

Hidden-test score out of 100 for runs 1, 2 and 3, then the mean and the range (highest minus lowest). Run 1 is the earlier single run (`tier3-thinking-settings.md`); its files were lost with that working copy, so only its score and minutes exist.

| Task | IQ3_S high | Mean | Range | IQ3_XXS high | Mean | Range |
|---|---|---|---|---|---|---|
| `go-notes` | 100, 100, 84 | 94.7 | 16 | 100, 100, 100 | 100 | 0 |
| `py-clean` | 100, 100, 100 | 100 | 0 | 100, 100, 100 | 100 | 0 |
| `py-insight` | 91, 96, 90 | 92.3 | 6 | 47 TO, 0 TO, 92 | 46.3 | 92 |
| `web-kanban` | 100, 100, 100 | 100 | 0 | 100, 100, 100 | 100 | 0 |
| `web-landing-mars` | 100, 100, 100 | 100 | 0 | 56, 98, 100 | 84.7 | 44 |
| `web-landing-nursery` | 91, 96, 96 | 94.3 | 5 | 100, 96, 100 | 98.7 | 4 |
| `web-landing-tax` | 56, 85, 56 | 65.7 | 29 | 96, 100, 100 | 98.7 | 4 |

`TO` is a run stopped at the 40-minute cap; its score is the workspace at the cap.

Minutes per task, runs 1, 2 and 3: IQ3_S `go-notes` 14.5, 15.4, 8.1; `py-clean` 10.3, 15.7, 15.6; `py-insight` 38.9, 37.0, 33.6; `web-kanban` 3.7, 3.5, 3.8; `mars` 8.2, 9.0, 18.7; `nursery` 8.0, 8.7, 6.9; `tax` 7.9, 7.9, 12.5. IQ3_XXS `go-notes` 15.1, 14.7, 6.9; `py-clean` 19.1, 18.4, 14.6; `py-insight` 40.0, 40.0, 33.4; `web-kanban` 4.4, 5.7, 3.2; `mars` 12.1, 8.4, 12.2; `nursery` 8.6, 6.4, 16.0; `tax` 10.0, 8.6, 8.3.

## Does the IQ3_S lead hold?

- **On the three-run seven-task mean, yes, by 2.6 points** (92.4 against 89.8). That is inside the spread of IQ3_XXS's own run means (84.9 to 98.9), so the mean alone cannot separate them.
- **It rests on `py-insight`.** Over runs 1 to 3, IQ3_S finished it every time in 34 to 37 minutes with 90 to 96. IQ3_XXS hit the 40-minute cap twice (47 and 0) and scored 92 once. Without `py-insight`, IQ3_XXS leads 97.0 to 92.5 over runs 1 to 3. With runs 4 and 5, IQ3_S hit the cap once (0), and the five-run medians are 91 for IQ3_S and 47 for IQ3_XXS.
- **The landing-tax 56 repeated.** IQ3_S scored 56 on two of three runs. In run 3 the page looks complete and well made (hero, four steps, three priced plans, security, testimonials, FAQ, form), but it marks its sections with `id="section-…"` where the spec requires `data-testid="section-…"`. The verifier finds no section markers, treats the page as empty and gives 56, the most a landing page can score in that case. Run 2 used the required attributes and scored 85, losing points on pricing, heading levels, contrast and FAQ toggles. The 56 is a miss of the spec's test contract, not a broken page; a judge that scores the rendered page would rate run 3 far higher.
- **`go-notes` run 3 (84)** and the IQ3_XXS `web-landing-mars` run 1 (56, same cause as above) are the other low cells.

## Details

- **Setup:** 24 GB M4, llama.cpp 1.1.1, bare Pi 1.8.0 (no extensions, skills or context files), `python3 evals/run.py run <task> --agent pi:<registration>` with `--runs 2`, one setting at a time, 65,536-token window, registrations `enable_thinking` true with `reasoning_effort` high (the `:medium` in the runner's label is Pi's on switch only), the same caps as the first report (30 minutes for Go and cleaning, 40 for the rest). Run 1 of each cell is the earlier report's run; runs 2 and 3 ran overnight, one benchmark at a time, with the Mac awake. Runs 4 and 5 used the same command, caps and setting.
- **Files:** part 2 of each build is a link to the shared 41 GB BF16 n-gram table. Its header reads split 2 of 2 with one tensor, and part 1 holds the other 911 of the declared 912, so the load is correct.
- **What was kept:** for every run 2 and 3, the agent's source, the built page, full-page screenshots at 1440 px and 390 px (web tasks), every hidden check's points and the transcript.
- **Caveats:** three runs per cell (five for the IQ3_S cells and IQ3_XXS `py-insight`) still leave single-cell noise of tens of points (`py-insight` for IQ3_XXS ranges 92). Scores are the automated hidden checks only; no blind human rating or LLM judge was run. The two files are split GGUFs that were registered by hand. Since then, IQ3_S has joined `pill catalog` as `qwen4-iq3s` (see `qwen4-35b-a3b-gsq-rco.md`), and IQ3_XXS is offered only with its MTP head (`qwen4-xxs-mtp`).

## Sources

- `tier3-thinking-settings.md` (run 1 of each cell), `qwen4-35b-a3b-gsq-rco.md` (Tier 1 and 2).
