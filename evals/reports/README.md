# Model reports

One focused report per model, plus a comparison across models. These are written from Tier 3 runs
(`../README.md`) and are reference material, not tooling the `pill` binary uses.

| File | What it is |
|---|---|
| `summary.md` | Which local models pass Tiers 1 to 3 and where each is strong, then scores per task for every model run, with run counts, timings and blind ratings |
| `minicpm-v-4-7-35b-a3b.md` | MiniCPM-V 4.7 IQ2 without a drafter: the earlier six-run record |
| `minicpm-v-4-7-35b-a3b-dspark.md` | MiniCPM-V 4.7 IQ2 with DSpark, thinking off at 64k: five Tier 3 runs per task |
| `gemma-4-26b-a4b.md` | Gemma 4 26B-A4B (UD-IQ3_S), the local comparison |
| `muse-glimmer-30b.md` | Meta Muse Glimmer 30B (UD-IQ2_XXS) with its DFlash drafter: one Tier 3 run, TLDR first |
| `muse-glimmer-1-5-30b.md` | Meta Muse Glimmer 1.5 30B (UD-Q4_K_XL, 64k, thinking on at low effort): Tier 1 and 2 pass in five of five runs (Tier 3 not run), TLDR first |
| `muse-glimmer-1-5-30b-thinking-levels.md` | Muse Glimmer 1.5 30B (UD-Q4_K_XL, 64k) at low, medium, high and xhigh effort: all pass Tier 1 and 2, low finishes six of seven Tier 3 tasks in time, the others one or none, TLDR first |
| `qwen38-27b.md` | Qwen3.8 27B (UD-IQ3_XXS) with MTP, thinking off: one Tier 3 run, TLDR first; also the UD-IQ4_XS test and the Unsloth Dynamic 3.1 UD-IQ4_XS and UD-Q3_K_XL tests, none adopted |
| `qwen36-35b-a3b-ud-q3ks.md` | Qwen3.6 35B-A3B UD-Q3_K_S at 32k, thinking off: Tier 3 with one run per task (mean 67.9 against the default's 84.9), TLDR first |
| `arete-27b.md` | Nous Research Arete-27B (Qwen3.8 27B fine-tune), IQ3_XXS with the base model's MTP head and IQ4_XS: Tier 1/2, TLDR first (Tier 3 not run) |
| `qwen38-27b-pi-adapted.md` | Qwen3.8 27B with harness-hub's Pi-adapted LoRA on UD-IQ3_XXS: Tier 1/2, a batch-size and MTP speed probe, and one Tier 3 run with MTP; TLDR first |
| `qwen38-flash-next.md` | Qwen3.8 Flash Next Coder IQ1_M on 24 GB: llama.cpp offload flags, MTP speed, Tier 1/2 (Tier 3 not run) |
| `m2-pro-16gb-2026-11-04.md` | Recent models on a 16 GB M2 Pro, Tier 1 and 2 (twelve runs, none passed both) and Tier 3 for Qwen3.5 9B; TLDR first |
| `daisyrose-27b.md` | RadixArk DaisyRose-27B (Qwen3.8 27B fine-tune) on the 16 GB M2 Pro: IQ2 quants with and without its own MTP head, Tier 1/2, TLDR first (none passed, Tier 3 not run) |
| `ternary-bonsai-2-5-27b.md` | PrismML Ternary Bonsai 2.5 27B (Q2_0, with and without its MTP head) on stock llama.cpp: Tier 1/2, MTP speed effect, one Tier 3 run; TLDR first |
| `tried-and-rejected.md` | Models benchmarked and not adopted, with dates, numbers and what would justify a re-test |
| `thinking-sweep.md` | Tier 1 and 2 for 21 thinking settings of seven models at 64k, ranked by quality then time |
| `tier3-thinking-settings.md` | Tier 3 (one run per task) for six thinking settings that passed Tier 1 and 2, beside the default, with whether thinking on pays for its minutes |
| `tier3-minicpm5-q8.md` | MiniCPM5-15B-A2.5B Q8_0 with thinking on, Tier 3 (one run per task, 74.3 mean in 229.9 minutes) beside the other settings; TLDR first |
| `gemma4-26b-q3kxl-tier3.md` | Gemma 4 26B-A4B UD-Q3_K_XL at 64k, thinking on (registered): Tier 3 with one run per task (mean 76.6 against the default's 84.9); its single run is replaced by the five-pass medians in `gemma4-26b-q3kxl-tier3-five-pass.md`; TLDR first |
| `gemma4-26b-q3kxl-tier3-five-pass.md` | Gemma 4 26B-A4B UD-Q3_K_XL at 64k, thinking on: Tier 3 over five passes (one run per task each pass), per-task medians and ranges, against the champion; TLDR first |
| `qwen36-dflash-tier2-five-run.md` | Qwen3.6 35B-A3B UD-IQ2_M with the DFlash drafter at 64k: fresh five-run Tier 2 series under the 5% floor, 3 of 5 at 22/22 (the 80% rule needs 4); no Tier 3 run; TLDR first |
| `qwen4-35b-a3b-gsq-rco.md` | Qwen4-35B-A3B GSQ-RCO IQ3_XXS and IQ3_S (two-part GGUFs) at 64k: thinking on at effort high passes Tier 1/2, thinking off and the model card's sampling do not; TLDR first (Tier 3 not run) |
| `tier3-qwen4-repeat.md` | Qwen4-35B-A3B GSQ-RCO IQ3_S and IQ3_XXS at effort high: three Tier 3 runs per task, per-task scores, means and ranges, and whether IQ3_S's lead holds; TLDR first |
| `minicpm5-devstral2.md` | MiniCPM5-15B-A2.5B (Q4_K_M, thinking off and on) and Devstral Small 2 24B (UD-Q3_K_XL) on llama.cpp 1.1.1, Tier 1 and 2: none passed at Q4_K_M; a Q8_0 retest passes with thinking on (22/22 in all three runs), Tier 3 not run; TLDR first |
| `zaya15-8b-diffusion.md` | Zyphra ZAYA1.5-8B-Diffusion Q8_0 (autoregressive in llama.cpp) at 64k, thinking off and on: Tier 1 passes, Tier 2 does not (22, 21, 19 and 22, 18, 22, most runs at the cap; five more thinking-on runs passed 2 of 5), Tier 3 with thinking on mean 29; no usable drafter or MTP (Gemma-3-270M rejected at load); TLDR first |
| `llama-cpp-overnight-batch.md` | Follow-up batch on MiniCPM and Qwen3.6: DSpark 7 against base over five pairs (prompt reading and decode split per run), MiniCPM model-card sampling and Qwen thinking off, Tier 2 only; TLDR first |
| `llama-cpp-1-2-0-rebench.md` | llama.cpp 1.2.0 (build 13368) against the 1.1.1 build in use on the default MiniCPM-V 4.7 setup, Tier 1 and 2 with five runs each: 1.2.0 passes 5 of 5, 1.1.1 passes 2 of 5; TLDR first |
| `llama-cpp-1-0-rebench.md` | MiniCPM (default), Gemma 4 UD-Q4_K_S and Qwen3.6 UD-Q3_K_S on llama.cpp 1.0.0 against the build 12110 records, including the MoE expert cache on the memory gate; TLDR first |
| `recursive-flint-iq2xxs.md` | RecursiveSI Flint Bartowski and Unsloth IQ2 variants, Tier 1/2 comparison (Tier 3 not run) |
| `image-generation.md` | FLUX 3 Image Klein against Qwen-Image 2.1 Turbo on three prompts, Opus 5.5 scores and timings |
| `benchmark-report.html` | The same findings as one readable page (images in `img/`) |
| `img/<task>/<agent>.webp` | Screenshots of each model's saved web output |
| `TEMPLATE.md` | Skeleton for a new model report |
| `summary-template.md` | TLDR-first layout for model reports and PR summaries; required by `AGENTS.md` |
| `render_shots.py` | Rebuilds saved web workspaces and writes the screenshots |

## Adding a model

1. Run the tasks: `python3 evals/run.py run <task> --agent <spec> --runs N` for all seven tasks
   (`python3 evals/run.py list`). Use the same agent settings as the other models so the comparison is
   fair, and note them in the report. Local models need `pill add` first; `pi:<pill-model-name>`
   runs through the router.
2. Grade the insight run: `python3 evals/judge.py <results/.../run-1>` (an Opus judge; single sample, so
   treat it as plus or minus 8 points).
3. Take screenshots: `python3 evals/reports/render_shots.py --agent <spec>`. It uses the earliest saved
   run per task and writes small WebP files (width 800, cropped to 2400 px). Commit only those images.
4. Rate the landing pages by eye if you want a taste score: `python3 evals/blind.py` builds anonymised
   pages; open them, rate, download the JSON, and only then open `key.json`.
5. Copy `summary-template.md` to `<model>.md` and fill it in, TLDR first. Add a row to `summary.md`.

## Rules for the numbers

- **Say how many runs every figure rests on.** A single run is a single run: label it, and do not present
  differences of a few points as findings. Report median and range when there are several.
- Separate **automated** scores (hidden verifiers) from **human** ratings and from the **LLM judge**.
- Keep screenshots small (about 30 to 60 KB each) and name the model, the automated score and any
  blind rating in the caption.
- Raw results (`evals/results/`) are not committed; the reports are the record. Quote the date and the
  agent settings so a rerun can be compared.
