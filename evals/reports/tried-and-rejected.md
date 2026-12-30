# Tried and not adopted

Models that were benchmarked on this machine (24 GB M4) and did not beat the current default, so nobody
spends time re-running them. Re-test only after a significant change: a new release of the model, a
different quantisation, a faster machine, or an engine fix that changes the cause below.

## Seen issues

Every model that lost or could not run, with the numbers pill recorded. Tier 1 is the time for a 7,400-token agent prompt (limit 60 s
by default). Tier 2 is the 22-task hidden test. "Lowest free" is the lowest free memory during the run.

Issue kinds: latency (Tier 1 time, or Tier 2 hitting its cap), accuracy (Tier 2 score, or a loop), memory (lowest free, swap
growth), load (the engine cannot open the file), thinking (the model thinks although thinking is off).

| Model | Result and build | Tier 1 time | Tier 2 | Decode tok/s | Lowest free | Issues seen |
|---|---|---|---|---|---|---|
| Devstral Small 2 24B Q3_K_M, 32k and 64k | Failed, 3 runs, build 11429, 14 Oct | 128–131 s (32k); 131–141 s (64k) | Not run | 5.2–5.3 | 16–17% (32k); 6–7% (64k) | Latency; swap up to 2.1 GB |
| Devstral Small 2 24B UD-Q3_K_XL, 64k | Failed, 3 runs, build 11429, 14 Oct | 130–143 s | Not run | 5.5–5.6 | 6% | Latency; swap up to 2.7 GB |
| Devstral Small 2 24B UD-Q3_K_XL, 64k, 7 Dec retest | Failed, 3 runs, build 12977 (llama.cpp 1.1.1), 7 Dec (Tier 1 300 s, free memory floor 5%) | 137–146 s | 22/22, 20/22, 3/22; all three hit the 15-min cap | 5 | 6% | Latency; accuracy (run 3 repeated one tool call 91 times); swap up 940 MB. Tier 1 now passes; Tier 2 never finishes in time at 5 tok/s |
| MiniCPM5-15B-A2.5B Q4_K_M, 64k, thinking off | Failed, 3 runs, build 12977, 7 Dec (Tier 1 300 s, free memory floor 5%) | 17–22 s | 20/22, 20/22, 5/22; all three hit the 15-min cap | 43 | 37% | Accuracy and latency (run 2 repeated one tool call 128 times) |
| MiniCPM5-15B-A2.5B Q4_K_M, 64k, thinking on | Failed, 3 runs, build 12977, 7 Dec (Tier 1 300 s, free memory floor 5%) | 17–18 s | 22/22 in 5.2 min; 21/22 in 22.1 min; 20/22 in 13.6 min | 42 | 41% | Accuracy: one wrong label, one wrong winning move |
| MiniCPM5-15B-A2.5B Q8_0, 64k, thinking off | Failed, 3 runs, build 12977, 7 Dec (Tier 1 300 s, free memory floor 5%); the higher quant did not fix it | 17–35 s | 19/22, 16/22, 15/22; all three hit the 15-min cap | 26 | 7% | Accuracy and latency (the same tool call repeated 117 to 233 times in a row); swap up 1879 MB in run 1 |
| ZAYA1.5-8B-Diffusion Q8_0 (Zyphra, 9.5 GB), 64k, thinking off | Failed, 3 runs, build 12977 (llama.cpp 1.1.1), 11-12 Dec (Tier 1 300 s, free memory floor 5%); runs the autoregressive path only ([report](zaya15-8b-diffusion.md)) | 10–11 s | 22/22, 21/22, 19/22; all three hit the 15-min cap | 38 | 32% | Accuracy and latency: `bestMove` wrong in two runs; swap 0 |
| ZAYA1.5-8B-Diffusion Q8_0, 64k, thinking on | Failed, 3 runs, build 12977, 11-12 Dec (Tier 1 300 s, Tier 2 cap 30 min, free memory floor 5%); three more runs with a rejected Gemma-3-270M drafter scored 20, 22, 22; five more on 12-13 Dec scored 21, 22, 22, 21, 18, all at the cap: 2 of 5 passed, under the 80% rule (4 of 5) | 11–16 s | 22/22 at the 30-min cap; 18/22 in 10.4 min (no `cli.mjs`); 22/22 at the cap | 35–40 | 30% | Latency and accuracy: runs reach 22/22 but keep working until the cap; swap 0. Tier 3 (three runs per task, 12-13 Dec): mean 29 |
| Gemma 4 26B UD-IQ3_S, 64k | Failed, 3 runs, build 11429, 14 Oct | 27–29 s | 22/22 on all runs; runs 1 and 2 hit the 15-min cap | 24–25 | 19–22% | Latency (Tier 2 over the cap) |
| Gemma 4 26B UD-Q3_K_XL, 64k | Passed once, 1 run, build 11429, 9 Oct | 48 s | 22/22 in 294 s | 22.4 | 11% | Swap 4.75 GB in the run; not re-run on build 11669 |
| GLM-4.7 Flash UD-IQ2_M, 64k | Failed, 3 runs, build 11429, 14 Oct | 37 s | 18/22, 18/22, 14/22; all hit the cap | 2–14 | 16–19% | Accuracy and latency |
| Ornith 1.5 35B-A3B IQ3_XXS-IQ2_S, 64k | Failed, 3 runs, build 11429, 14 Oct | 22–32 s | 20/22; 22/22 in 372 s; 22/22 at the cap | 24–25 | 11% | Accuracy on run 1; swap up to 533 MB |
| Qwen3.6 35B-A3B UD-IQ2_M, 64k | Failed, 3 runs, build 11429, 14 Oct | 22–29 s | 0/22 in 528 s; 22/22 in 650 s; 22/22 at the cap | 31–32 | 18–22% | Accuracy: 0/22 on run 1 |
| Qwen3.6 35B-A3B UD-IQ2_M, 64k, build 12359 retest | Failed, 3 runs, build 12359, 23 Nov (default gate, free memory floor 5%) | 22–26 s | 22/22 in 11.4 min; 22/22 in 4.0 min; 0/22 in 8.6 min | 29 | 13% | Accuracy: run 3 scored 0/22 again, so the 14 Oct 0/22 is not a build 11429 outlier; 0 swap |
| Qwen3.6 35B-A3B UD-IQ2_M, 64k, DFlash drafter | Failed, 3 runs, build 12359, 23 Nov (default gate, free memory floor 5%); ggml-org drafter, 3 guesses ahead (8 ahead measured 16.5–19.2 tok/s against 48.6–51.4) | 24–26 s | 21/22 in 4.6 min; 22/22 in 8.9 min; 22/22 at the cap | 50 | 8% | Accuracy on run 1; latency on run 3; swap up 1.5 GB in run 1 (the first drafter run, with the lowest free memory); draft acceptance 71–77% in the speed check |
| MiniCPM-V 4.7 AD-IQ2_XS/IQ2_XXS, 64k, Qwen3.6 DFlash drafter | Failed, 3 runs, build 12359, 23–24 Nov (default gate, free memory floor 5%); the drafter loads and runs | 23 s | 22/22 in 6.5 min; 22/22 in 10.9 min; 21/22 in 11.9 min | 13 | 12% | Accuracy on run 3; decode is half the 27 tok/s of the same file without the drafter; 0 swap |
| Qwen3.8 27B UD-IQ3_XXS, 32k, MTP head, 26 Nov retest | Failed, 1 run, build 12359, 26 Nov (relaxed Tier 1 300 s, free memory floor 5%) | 147 s | 22/22 at the 15-min cap | 14 | 12% | Latency: Tier 2 reached 22/22 only at the cap; 0 swap |
| Qwen3.8 27B UD-IQ4_XS, 32k, MTP head, 26 Nov | Failed, 1 run, build 12359, 26 Nov (relaxed Tier 1 300 s, free memory floor 5%) | 148 s | 21/22 at the 15-min cap | 14 | 6% | Latency and accuracy; swap up 1686 MB |
| Qwen3.6 27B UD-IQ3_XXS, 64k | Failed, 3 runs, build 11669, 25 Oct | 130–147 s | Not run at the default limits; one relaxed run 20/22 at the 30-min cap | 6.3–6.6 | 9–10% | Latency; swap up to 2.4 GB; thinking partly on in the relaxed run |
| Qwen3.8 27B UD-IQ3_XXS, 32k, thinking off, DFlash2 drafter | Passed the repo gate by hand count, 3 runs, build 12359, 25 Nov (Tier 1 300 s, free memory floor 5%); pill 0.6.0 printed failed | 132–144 s | 22/22 at the cap; 22/22 in 8.6 min; 22/22 at the cap | 29 | 8% | Latency: two runs at the cap; swap up 0.6–1.4 GB; Tier 1 answer wrong in 2 of 3 (informational) |
| Kintsugi-27B (Qwen3.8 27B at 2.47 bits per weight, 10.5 GB), 64k, thinking off, own MLX kit | Failed, 3 runs, 28 Nov (Tier 1 300 s, free memory floor 5%); stock llama.cpp cannot load the file, so it ran on the model's Mac kit (escha-mlx 69f7218 with the kit's patch, mlx 0.32.0, MTP on) | 186–189 s | 22/22 at the cap with one tool call repeated 19 times; 20/22 in 6.6 min; 22/22 in 14.1 min | 9.6–11.1 (prompt 50 tok/s) | 24% | Latency and accuracy: 1 of 3 runs passed; 0 swap; Tier 1 answer wrong in 1 of 3 (informational) |
| Qwen3.8 27B UD-IQ3_XXS, 64k, 4-bit cache, DFlash2 drafter | Failed, 3 runs, build 12774, 28 Nov (Tier 1 300 s, Tier 2 cap 60 min, free memory floor 5%); `cache-type-k` and `cache-type-v` q4_0; run 1 lost its Tier 1 request when the router stopped the model | 136 s | 22/22 at the 60-min cap in runs 2 and 3; run 3 repeated one tool call 44 times | 30 | 13% | Accuracy and latency: runs to the cap and loops; swap up 225 MB |
| gpt-oss-20b MXFP4 (ggml-org, 12.1 GB), 64k, reasoning effort low | Failed, 3 runs, build 12774, 4 Dec (Tier 1 300 s, free memory floor 5%); thinking cannot be switched off, so reasoning effort low | 21–33 s | 22/22 in 2.0 min; 21/22 in 0.8 min; 14/22 in 1.0 min | 25–28 | 14% | Accuracy: the agent stops early, 1 of 3 runs passed; swap up 1398 MB in run 1 |
| Xing4.0-29B-A4B IQ3_XXS (XingChen-AGI, 14.0 GB), 64k, thinking off | Failed, 3 runs, build 12774, 4 Dec (Tier 1 300 s, free memory floor 5%); Venastine-Research's 11.6 GB IQ3_XXS does not load on this build | 82–94 s | Not run in 2 runs (Tier 1 tool answer wrong); 0/22 at the 15-min cap in run 3 | 23–25 | 12% | Accuracy: miscopies short strings (codes, file paths); swap up 1571 MB in run 1 |
| gpt-oss-20b MXFP4, 64k, reasoning effort low, EAGLE3 drafter | Failed, 3 runs, build 12774, 4 Dec (Tier 1 300 s, free memory floor 5%); a Q5_K_M conversion of nebius's EAGLE3 drafter, 6 tokens ahead | 25–26 s | 18/22 in 1.1 min; 22/22 in 1.1 min; 17/22 in 1.1 min | 20–26 | 11% | Accuracy: 1 of 3 runs passed, as without the drafter; decode no faster than the 25–28 without it (draft acceptance 20–28%); swap up 1020 MB in run 1 |
| gpt-oss-20b MXFP4, 64k, reasoning effort medium or high, with and without EAGLE3 | Failed, 12 runs (3 per setup), build 12774, 4 Dec (Tier 1 300 s, free memory floor 5%) | 20–27 s | Not run (Tier 1 failed) | Not measured | 11–21% | Thinking: Tier 1 asks for a 64-token reply and all 64 tokens went to reasoning, so every reply was empty; swap up 426 MB at most |
| K2-Horizon-MoVA-36B-A4B Q2_K (bartowski, 13.6 GB), 64k, reasoning effort low | Failed, 1 run, build 12774, 4 Dec (Tier 1 300 s, free memory floor 5%); both IQ2_M uploads tried were flagged SUSPICIOUS by gguf-radar and deleted | 264 s | 0/22 at the 15-min cap | 0.12 (router log; the speed check timed out) | 7% | Memory: the weights and the 64k cache do not fit in GPU memory, so decoding crawls; swap up 414 MB |
| K2-Horizon-MoVA-36B-A4B Q2_K, 64k, reasoning effort low, 4-bit cache | Failed, 1 run, build 12774, 4 Dec (Tier 1 300 s, free memory floor 5%); `cache-type-k` and `cache-type-v` q4_0 | 54 s | Not run (Tier 1 failed) | 22.9 | 6% | Thinking: in Pi's tool check the model wrote a correct `read` call inside its unclosed thinking block, so Pi saw no tool call; agent-sized answer wrong; swap up 2684 MB |
| Qwen3.8 27B UD-IQ3_XXS, 64k, thinking on | Failed, 3 runs, build 11429, 14 Oct | 130–144 s | Not run; one relaxed run 0/22 | 6.7–6.8 | 13–18% | Thinking: an 8,192-token thinking block and no tool call |
| Qwen3.8 27B UD-IQ3_XXS, 64k, thinking off | Relaxed gate, 3 runs, scratch home, 25 Oct | 133–142 s (limit 300 s) | 22/22 in 4.3 min; 22/22 and 20/22 at the 30-min cap | 6.7 | 12% | Latency; Tier 1 answer wrong in every run (informational) |
| Qwen3.8 27B UD-IQ3_XXS, 64k, thinking off, MTP, 32k | Failed gate, 3 runs, 25 Oct | 151–159 s (limit 300 s) | 20/22; 22/22 in 11.4 min; 20/22; two runs repeated one shell command 90–105 times | 6.7 without MTP; 14.8 with MTP | 8–10% | Latency; loops; swap up 4.5 GB in run 1 |
| Qwen3.8 27B UD-IQ4_XS (unsloth, 14.3 GB), 32k, thinking off, no MTP | Not adopted, 6 runs, build 11960, 4–5 Nov (relaxed 300 s / 30 min; memory floor 10% on runs 1–3, 5% on runs 4–6). Runs 1–2 failed Tier 1 on memory; runs 3–6 passed Tier 1 | 183, 156, 150 s; then 148, 140, 135 s (limit 300 s) | Run 3: 22/22 at the 30-min cap; runs 4–6: 21/22 in 24.5 min, 21/22 at the cap, 22/22 in 28.3 min; runs 1–2 not run | 3.8–6.4 in short probes | 8–10% | Latency: Tier 1 2.3–3x the 60 s default and Tier 2 takes 24–30 min (never under 24 min). Memory: swap up 9.9 and 7.0 GB in runs 1–2 (Mac in use), 0.0–3.0 GB in runs 3–6. Accuracy stable at 21–22/22. Tier 3 not run |
| Qwen3.8 27B UD-IQ4_XS, Unsloth Dynamic 3.1 (14.4 GB), 32k, thinking off, no MTP | Not adopted, 4 runs, build 12359, 16–17 Nov ([report](qwen38-27b.md)). Run 1 at the default gate failed Tier 1; runs 2–4 at the relaxed gate (300 s / 30 min, memory floor 5%) | 155 s (limit 60 s); then 144, 137, 137 s (limit 300 s) | Run 1 not run; runs 2–4: 22/22, 22/22 and 20/22, all at the 30-min cap | 5.8–6.1 | 9–10% | Latency: no faster than the 4–5 Nov file, and every Tier 2 run hit the cap. Accuracy: run 4 missed two `bestMove` checks. Memory: swap up 3.8 GB in run 1, 0.2–1.0 GB in runs 2–4 |
| Qwen3.8 27B UD-Q3_K_XL, Unsloth Dynamic 3.1 (13.1 GB), 32k, thinking off, no MTP | Not adopted, 4 runs, build 12359, 16–17 Nov ([report](qwen38-27b.md)). Run 1 at the default gate failed Tier 1; runs 2–4 at the relaxed gate (300 s / 30 min, memory floor 5%) | 152 s (limit 60 s); then 152, 146, 146 s (limit 300 s) | Run 1 not run; runs 2–4: 22/22 in 8.5 min, 21/22 in 25.4 min, 22/22 at the 30-min cap | 6.3–6.6 | 12–18% | Latency: Tier 1 about 2.5x the 60 s default. Accuracy: run 3 missed `bestMove blocks`. Memory fits: no swap growth in any run |
| Qwen3.8 27B pi-adapted LoRA (harness-hub, F16 GGUF adapter) on UD-IQ3_XXS (10.9 GB), 32k, thinking off, no MTP | Passes the gate of 300 s and full marks at the cap (slow; never the default): 3 runs, build 12359, 18 Nov, and bare runs 19-20 Nov ([report](qwen38-27b-pi-adapted.md)); relaxed gate (300 s / 30 min, memory floor 7%) | 146, 138, 146 s (limit 300 s) | 22/22 in 12.6 min, 22/22 at the 30-min cap, 22/22 in 13.5 min | 6.6–7.0 | 12–17% | Latency: Tier 1 about 2.4x the 60 s default and one Tier 2 run hit the cap. Accuracy: 22/22 in every run, with 24–39 tool calls against 52–97 for base Qwen3.8 27B. Memory: swap up 0.7 GB in runs 2 and 3; on UD-IQ4_XS the adapter pushed swap up 5.5 GB at load, so that base was not benchmarked. Tier 3 with the MTP head (19 Nov, one run): Go 100, cleaning 100, insight 53, Kanban 95, nursery 54, Mars 100, tax 96, ahead of MiniCPM's medians on 5 of 7; ubatch 1024 or 2048 and a 16k context left Tier 1 at 143–157 s |
| Qwen3.8 27B pi-adapted LoRA on UD-IQ3_XXS, 64k, 4-bit cache, DFlash2 drafter | Passes the gate (slow; never the default): 3 runs, build 12774, 2 Dec (Tier 1 300 s, Tier 2 cap 15 min, free memory floor 5%); `cache-type-k` and `cache-type-v` q4_0 ([report](qwen38-27b-pi-adapted.md)) | 155, 148, 160 s | 22/22 at the 15-min cap in all three runs | 24 on pill's decode check; 10.6 across agent replies | 8% | Latency: every Tier 2 run at the cap. Memory: swap up 3354 MB in run 1 and about 830 MB in runs 2 and 3. 40% of drafts accepted; no tool call repeated more than four times. Tier 3, one run each: Go 100, cleaning 100, insight 0 (timeout), Kanban 100, nursery 100, Mars 96, tax 97; ahead of MiniCPM's medians on 5 of 7. |
| Qwen3.8 27B pi-adapted LoRA on UD-IQ3_XXS, 64k, 4-bit cache, MTP head | Failed, 3 runs, build 12774, 2 Dec (same gate and cache) | 166, 162, 162 s | 22/22 in 5.7 min; 0/22 at the cap; run 3 did not reach Tier 2 | 12 | 11% | Accuracy: run 2 wrote one 22,500-character reply and never called a tool before the cap; run 3 repeated one sentence 134 times in Tier 1's Pi tool turn until its 600 s limit. 74% of drafts accepted; swap up 349 MB |
| Qwen3.8 Flash Next GSQ-RCO Coder IQ1_M (ISTA-DASLab, 256 of 512 experts, 29.6 GB plus a 28.8 GB n-gram shard), 32k, `cpu-moe`, mmap | Failed, 2 runs, build 11960, 1 Nov ([report](qwen38-flash-next.md)) | No answer in the limit (default); 632 s (relaxed, limit 900 s) | Not run (default); 20/22 in 33.1 min (relaxed, 90-min cap) | 4.1; 2.3–2.6 on code with or without MTP | 17% | Latency: experts read from memory pages; every full Flash Next file is 70 GB or more |
| flint (RecursiveSI) IQ2_XXS, 64k | Failed, 3 runs, build 11669, 23 Oct; build 11804 runs in the [Flint report](recursive-flint-iq2xxs.md) | Load failed in 0.2–0.3 s on 11669 | Not run on 11669 | Not measured on 11669 | 43–44% | Load on 11669: `unknown model architecture: 'flint'`, so no timing limit applies |
| LiquidAI LFM2.5-24B-A2B UD-Q3_K_XL (unsloth, 10.9 GB), 64k, `reasoning-budget 0` | Failed, 3 runs, build 11669, 28 Oct | 13–28 s | 17/22 at the cap; 21/22 in 7.4 min; 16/22 at the cap; two runs repeated one tool call 154 and 320 times | 36 | 17–18% | Accuracy and loops; Tier 1 answer wrong in every run (informational) |
| LiquidAI LFM2.5-24B-A2B Q4_K_M (LiquidAI, 14.5 GB), 64k, `reasoning-budget 0` | Failed, 3 runs, build 11669, 28 Oct | 13–30 s | Not run on run 1 (Tier 1 memory gate); 19/22 and 21/22, both at the cap, repeating one tool call 105 and 182 times | 48 | 8–9% | Memory (below the 10% limit; swap up to 1.0 GB); accuracy and loops |
| NVIDIA Nemotron 3.5 Bolt E4B UD-Q8_K_XL (unsloth, 8.2 GB), 64k | Failed, 3 runs, build 11960, 29 Oct | 26–30 s | 16/22 in 4.1 min; 19/22 in 7.4 min; 21/22 in 6.6 min | 16–17 | 32–40% | Accuracy: never 22/22; no cap, no loops |
| Meta Muse Glimmer 30B UD-IQ2_XXS (unsloth, 10.7 GB), 64k, dense | Failed, 9 runs, build 11960, 29 Oct (3 standard, 6 relaxed at 300 s / 30 min) | 113–140 s | Not run in 8 of 9; one relaxed run 22/22 in 11.1 min | 5–7 | 14–17% | Latency; thinking: empty visible reply in 8 of 9 runs |
| Meta Muse Glimmer 30B UD-IQ2_XXS, 64k, dense, thinking-off template | Failed relaxed gate, 3 runs, build 11960, 30 Oct (300 s / 30 min) | 108–127 s | 22/22, 20/22, 22/22 in 17.7–18.2 min | 7 | 14–16% | Latency (about double the default limits); accuracy on run 2 |
| Meta Muse Glimmer 30B UD-IQ2_XXS, 64k, dense, thinking-off template, DFlash drafter | Passed relaxed gate only, 3 runs, build 11960, 30 Oct (300 s / 30 min) | 107–111 s | 22/22 in 5.9, 6.3 and 13.2 min | 12.8 in a 300-token probe (6.8 without) | 11% | Latency: Tier 1 still about twice the 60 s limit; memory close to the 10% floor; Tier 1 answer wrong in every run (informational) |
| Gemma 4 26B-A4B UD-Q4_K_S (unsloth, 16.5 GB), 32k | Failed, 3 runs, build 12110, 8 Nov ([report](bigger-models.md)) | 26–27 s | Not run (Tier 1 memory gate) | 24.6 | 6–7% | Memory: 17.4 GB on the GPU; swap up to 729 MB |
| Qwen3.6 35B-A3B UD-Q3_K_S (unsloth, 15.4 GB), 32k | Failed, 3 runs, build 12110, 8 Nov ([report](bigger-models.md)) | 20–21 s | 22/22 in 14.6 min; 22/22 in 9.0 min; 20/22 at the 15-min cap | 29–30 | 9–11% | Latency and accuracy: one run at the cap; 0 swap |
| SenseNova-Loop-9B Q4_K_M (official GGUF, 5.8 GB), 32k, own llama.cpp fork | Failed, 1 run, fork build 12467 (OpenSenseNova/llama.cpp 24ea7bb78), 20 Nov. Needs that fork: stock llama.cpp cannot load the `sensenova_loop` architecture. Run through a scratch pill home with `PILL_LLAMA_SERVER`. No-go: do not re-test unless the fork or upstream gets faster Metal kernels for it | 86 s (relaxed rerun, limit 150 s: 75 s) | Not run at the default gate; relaxed rerun 19/22 at the 15-min cap | 6 (prompt 96 tok/s) | 31–35% | Latency; KV type, flash attention and batch size did not change speed (5.4–6.0 tok/s) |
| Nemotron 3.5 Lightning 30B-A3B Q4_0 (ggml-org, 18.9 GB), 32k | Failed, 3 runs, build 12110, 10 Nov | 23–27 s | Not run (Tier 1 memory gate) | 23.5–24.4 | 3–4% | Memory: swap growth 441–728 MB; Tier 1 time and answers passed in all runs |
| MiniCPM-o 5.5 mix_q3gud_im (openbmb, 15.5 GB), 64k, thinking off | Failed, 2 of 5 runs, build 13368 (llama.cpp 1.2.0-dev), 30 Dec (Tier 1 300 s, free memory floor 5%); stopped once 4 of 5 was out of reach | 30–45 s | 18/22 at the 15-min cap; 20/22 in 1.7 min | 28.5–29.2 | 7% | Accuracy: `bestMove` wrong in both runs, and the CLI exited 0 on an invalid move; swap up 1604 MB in run 1 |
| MiniCPM-o 5.5 mix_q3gud_im, 64k, thinking on | Failed, 4 of 5 runs, build 13368, 30 Dec (Tier 1 300 s, Tier 2 cap 30 min, free memory floor 5%); run 5 not needed | 41–50 s | 22/22 in 3.4 min; 20/22 in 6.4 min; 20/22 in 10.3 min; 18/22 in 5.2 min | 17.7–26.6 | 7% | Accuracy: `bestMove` wrong in runs 2 to 4; swap up 2034 MB in run 2 |

## Qwen3.8-27B: thinking and MTP

- With thinking off, the model writes correct code when it finishes: 22/22 in 4.3 minutes in one of three relaxed runs, and 22/22 or
  20/22 at the 30-minute cap in the other two. Its quality matches MiniCPM's 22/22 when it finishes; its speed does not (6.7 tok/s
  against 25).
- MTP (`--spec-type draft-mtp`) raised decoding from 6.7 to 14.8 tok/s at 32k, with 94% of drafts accepted (llama-server's own
  timings). An earlier run measured 16–18 tok/s at a 16k context. Even so, it is well under MiniCPM's 25 tok/s.
- The MTP gate failed: Tier 1 took 151–159 s, and two of the three Tier 2 runs repeated one shell command 90–105 times without
  fixing a `bestMove` bug. Without MTP, two of the three relaxed runs also kept re-running their own tests until the cap, so MTP
  is not proven to cause the loops.
- Memory: MTP cut the lowest free memory from about 30% to 7% at 16k, and it was 8–10% at 32k.
- Not tried: MTP with the thinking leak fixed, or MTP at 16k context through a full gate run.
- Tier 3, one run with thinking off and MTP at 32k (1 November): Go 100, cleaning 80, insight 0, Kanban 71, nursery 100,
  Mars 100, tax 93, every task inside its cap. It has potential but is limited on this machine: the gate still fails on
  Tier 1. Do not re-test here unless the machine or the Tier 1 rule changes; the full list of what was tried is in the
  [Qwen3.8 27B report](qwen38-27b.md).

## Qwen3.8 Flash Next: the Coder IQ1_M file, 2026-11-01

- The full model does not fit: the smallest GGUFs found are about 70 GB (Bartowski IQ1_S) and 74 GB (Unsloth UD-IQ1_S).
  The ISTA-DASLab Coder pack keeps 256 of 512 experts and loads with experts in CPU memory (`cpu-moe`, `no-repack`,
  mmap, `lazy-mode on`) in 19 s with no swap. `--fit on` and all layers on the GPU both ran out of memory.
- It is too slow for the agent loop: about 10 tok/s prompt processing and 2.3–4.1 tok/s decoding. MTP is available in
  llama.cpp for this model and helps simple text (4.8–7.1 to 6.4–8.4 tok/s) but not code (2.6 to 2.3–2.6 tok/s).
- Re-test only on a machine with 64 GB or more, which can hold a full file. Details in the [report](qwen38-flash-next.md).

## LiquidAI LFM2.5-24B-A2B: Q3_K_XL and Q4_K_M

- Both ran with `temp 0.1`, `top-k 50`, `repeat-penalty 1.05` (model card) and `reasoning-budget 0`, set under `[model.preset]` in
  `models.toml`; the chat template always opens `<think>` and ignores `enable_thinking:false`. Neither is adopted: MiniCPM scores
  22/22 every run; LFM2.5 never did.
- It is fast: 36 tok/s (Q3) and 48 tok/s (Q4) against MiniCPM's 25, and Tier 1 takes 13–30 s. The loss is accuracy, not speed.
- Tier 2 scores were 17, 21, 16 (Q3) and 19, 21 (Q4; run 1 failed Tier 1 on memory before Tier 2). Four of the five scored runs
  ended at the 15-minute cap with the agent repeating one tool call 105–320 times in a row.
- Q4_K_M (14.5 GB) does not fit with 64k context and q8_0 KV: lowest free memory 8–9% and swap up 0.3–1.0 GB. Q3 fit (17–18%).
- Not tried: a run with thinking on; the unsloth UD-Q4_K_XL (14.9 GB) and LiquidAI QAD-Q4_0 (13.6 GB) files; a smaller context.
  Tier 3 was not run, as Tier 2 never reached 22/22.
- Re-pull with `pill pull hf.co/unsloth/LFM2.5-24B-A2B-GGUF:UD-Q3_K_XL` or
  `pill pull hf.co/LiquidAI/LFM2.5-24B-A2B-GGUF:Q4_K_M`.

## Nemotron 3.5 Bolt E4B and Muse Glimmer 30B, 2026-10-29

Neither is adopted. Bolt E4B fits easily but never scores 22/22. Muse Glimmer's chat template cannot turn thinking off
(a template change, below, mostly does); with its DFlash drafter it passes a relaxed gate 3 of 3, but Tier 1 still
takes about twice the default limit.

| | MiniCPM (default), rerun today | Bolt E4B UD-Q8_K_XL | Muse Glimmer 30B UD-IQ2_XXS |
|---|---|---|---|
| Gate | Passed, 1 of 1 | Failed, 0 of 3 | Failed, 0 of 3 standard and 0 of 6 relaxed |
| Tier 1 time (limit 60 s) | 36 s | 26–30 s | 113–140 s |
| Tier 1 answer (informational) | Wrong (`58`) | Right in 3 of 3 | Empty in 8 of 9; right in 1 |
| Tier 2 (22) | 22/22 in 3.6 min | 16, 19, 21; 4.1–7.4 min | 22/22 in 11.1 min, in its one relaxed run that reached Tier 2 |
| Decoding speed | 25.8 tok/s | 16–17 tok/s | 5–7 tok/s |
| Lowest free memory | 14% | 32–40% | 14–17% |
| Swap growth | 3.4 GB | 0 | 0–1.8 GB per run |

- **Comparability:** all runs on 29 October, same machine, llama.cpp build 11960, Pi 1.4.0, pill 0.4.1, 64k
  context, q8_0 KV, thinking off in Pi. MiniCPM was rerun once as the reference: it still scores 22/22 at 25.8 tok/s,
  but with 14% free memory and 3.4 GB swap growth against 22% and 0 on 13 October, so other apps held about
  8 points more memory today. Swap readings are system-wide; swap was already 5.4 GB used before the first run.
- **Bolt E4B** (Gemma 4 E4B post-trained by NVIDIA, 7.5B total): every Tier 2 run finished inside 7.4 minutes
  with no repeated tool calls, but missed checks each time: `bestMove`, `render` and CLI checks on run 1
  (16/22), `render` and CLI on run 2 (19/22), draw detection on run 3 (21/22). It is slower to decode than
  MiniCPM (16–17 against 25.8 tok/s) despite the smaller file.
- **Muse Glimmer** (Meta, 29.6B dense): its chat template ignores `enable_thinking:false` and has no off switch;
  it always reasons, at `reasoning_strength` `high` by default. `--reasoning-budget 0` did not change that
  (3 relaxed runs, all empty). With `chat-template-kwargs = '{"reasoning_strength":"low"}'` under
  `[model.preset]` in `models.toml`, a short probe answered in 42 tokens, but two of three relaxed runs still
  spent Tier 1's 64-token reply on reasoning. Its 64 generated tokens take about 10 s of the 113–140 s;
  the rest is load and prefill of the 5,800-token prompt on a dense model, as with the dense 27B models above,
  so a lower reasoning setting would not bring Tier 1 under 60 s.
- **Muse with thinking off (30 October):** the template writes reasoning as an assistant message addressed
  `to=self`, and its generation prompt (`<|start|>assistant`) lets the model choose it. A copy of the template
  that appends an empty reasoning message when `enable_thinking` is false,
  `{%- if enable_thinking is defined and enable_thinking is false -%}{{- ' to=self<|message|><|eom|><|start|>assistant' -}}{%- endif -%}`,
  set as `chat-template-file` under `[model.preset]`, answered a probe in 5 tokens instead of 42 and kept tool calls
  working; thinking on still reasons. In multi-turn Tier 2 the model still writes short `to=self` notes between
  tool calls (23–43 per run), so thinking is reduced, not off. Three clean relaxed runs: Tier 1 108–127 s with a
  visible reply every run (correct in 2 of 3); Tier 2 22/22, 20/22 (missed both `bestMove` checks), 22/22, each in
  17.7–18.2 minutes; 7 tok/s; lowest free 14–16%; swap up 3.5 GB in run 1. It is accurate, but needs about twice
  the 60 s and 15-minute limits, and MiniCPM does the same task in 3.6 minutes.
- **Muse with the DFlash drafter (30 October):** the GGUF has no MTP layers, so `draft-mtp` does not apply. Meta ships
  a DFlash block-diffusion drafter; Unsloth's `dflash-kquant.gguf` (1.6 GB) loads in build 11960 with
  `spec-type = "draft-dflash"`, `spec-draft-model = "<path>"` and `spec-draft-ngl = 99` under `[model.preset]`. On a
  300-token coding prompt, decoding rose from 6.8 to 12.8 tok/s with 151 of 216 drafted tokens accepted and the
  same output. Three clean relaxed runs all passed: Tier 2 22/22 in 5.9, 6.3 and 13.2 minutes (inside the default
  15-minute cap); Tier 1 107–111 s, because drafting does not speed up prefill; lowest free memory 11%, with both
  models loaded; swap up to 0.8 GB. Not adopted: Tier 1 still fails the default 60 s limit, and MiniCPM is faster on
  both tiers (36 s and 3.6 minutes) with the same score.
- **Muse Tier 3 (30–31 October), with the DFlash drafter:** one run per task: Go 77 and cleaning 53 (both timed out),
  insight 35, Kanban 84, nursery 99, Mars 100, tax 90. Ahead of MiniCPM's median on two landing pages, behind on the
  rest and two to three times slower, so it is not adopted. Details in [the Muse report](muse-glimmer-30b.md).
- **Not tried:** Bolt E4B UD-Q4_K_XL (5.1 GB; a smaller quant would not fix accuracy); Muse with thinking left
  at `high` through a relaxed Tier 2; Tier 3 for Bolt E4B.
- The Bolt E4B file was removed, and the Muse file and its drafter were kept; re-pull with
  `pill pull hf.co/unsloth/NVIDIA-Nemotron-3.5-Bolt-E4B-GGUF:UD-Q8_K_XL` or
  `pill pull hf.co/unsloth/Muse-Glimmer-30B-GGUF:UD-IQ2_XXS`.

## flint (RecursiveSI) IQ2_XXS

- Recorded result on build 11669: three Tier 1 runs on 23 October, all failed at load. Tier 2 never ran on that build. The
  corrected build 11804 runs, in isolated roots, are in [the Flint report](recursive-flint-iq2xxs.md) (Tier 2 0–22 of 22; not adopted).
- The GGUF declares `general.architecture = flint`. The llama-server in build 11669 has no flint support, and a direct load on
  25 October failed with the same `unknown model architecture: 'flint'` in under 0.3 s.
- Relaxing the Tier 1 limits would not change this. A gate run needs an engine that supports the architecture, so check that
  before scheduling one.

## Ternary Bonsai 2 27B (PrismML), PQ2_0, 2026-10-24

Not adopted. It is slower than the default and no better in quality.

- **Model and engine:** `prism-ml/Ternary-Bonsai-2-27B-gguf`, `Ternary-Bonsai-2-27B-PQ2_0.gguf` (7.2 GB,
  about 2 bits per weight, dense 27B). Stock llama.cpp cannot load it; it ran on PrismML's fork, release
  `prism-b10787` (build 10787), through `PILL_LLAMA_SERVER`. Thinking off, the model card's non-thinking
  sampling (temp 0.7, top-p 0.8, top-k 20, presence penalty 1.5), 64k context.
- **Gate at default limits:** fails Tier 1 on time (141 s against the 60 s limit); a dense model reads all
  its weights for every token, and most of that is prefill of Pi's 7,400-token prompt at about 55 tok/s.
- **Gate with `--tier1-max-seconds 180`, 5 runs:** 0 of 5 passed.

| | MiniCPM (default) | Ternary Bonsai 2 27B |
|---|---|---|
| Gate passes | 5 of 5 | 0 of 5 |
| Tier 1 time | 21–28 s | 137–144 s |
| Tier 2 accuracy | 22/22 every run | 22, 21, 20, 22, 22 (mean 21.4) |
| Tier 2 time | 4.7 min mean (slowest 8.9) | hit the 15 min cap in all 5 |
| Output tokens per run | 7,334 | about 14,600 |
| Decoding speed | about 25 tok/s | about 10 tok/s |
| Min free memory | 22–27% | 16–19% |

- **Latency:** not only the cold start. Warm decoding is 10 tok/s, so it is not faster once loaded.
- **Quality:** it never finished Tier 2 inside the cap. Two runs repeated the same tool call 19 and 23
  times in a row, and three runs reached 22/22 but kept working until the cap. An earlier single run that
  finished in 5.4 min (20/22) did not reproduce.
- **Not tried:** the smaller `PTQ1_0` file (5.9 GB); PrismML measures it slower at reading prompts, so it
  would not fix the cold start. A faster Mac (M4 Pro or later) might fit the Tier 1 limit but would not
  change the decoding speed or the Tier 2 behaviour.

## 16 GB M2 Pro, 2026-11-04

Everything above ran on a 24 GB M4. This block is the first batch on a 16 GB M2 Pro (macOS 27.2, pill 0.4.1, llama.cpp
build 11960, one run each, 32k context unless noted). None passed both tiers, so none is adopted; the default MiniCPM-V 4.7
also fails Tier 1 on this Mac (6% free, 845 MB swap growth), so there is no champion to beat here. Full table, setup and
caveats in [the report](m2-pro-16gb-2026-11-04.md). Re-pull with the references below the table.

| Model | Result | Tier 1 | Tier 2 | tok/s | Lowest free | Issues seen |
|---|---|---|---|---|---|---|
| NVIDIA Nemotron 3.5 Bolt E4B UD-Q8_K_XL | Failed | 28 s | 20/22 in 7.1 min | 25 | 22% | Accuracy |
| Ornith 1.5 9B Q6_K | Failed | 38 s | 18/22 in 10.8 min | 23 | 16% | Accuracy; swap up 911 MB |
| Qwen3.5 9B UD-Q4_K_XL | Failed | 31 s | 21/22, hit the 15-min cap | 24 | 24% | Latency |
| Qwen3.5 9B UD-Q4_K_XL, MTP (spec-type draft-mtp) | Failed | 33 s | 18/22, hit the 15-min cap | 43 | 32% | Accuracy and latency; MTP nearly doubled decoding but not the score |
| Qwen3.6 35B-A3B UD-IQ1_M | Failed | 31 s | Not run | 42 | 8% | Memory (a `go test` run overlapped); swap up 544 MB |
| Qwen3.6 35B-A3B UD-IQ1_M, 16k context | Failed | 27 s | 19/22 in 5.0 min | 43 | 11% | Accuracy; the closest MoE run, fastest finish |
| Qwen3.8 27B UD-IQ2_S | Failed | 116 s | Not run | 8 | 10% | Latency (dense prefill); swap up 1080 MB |
| MiniCPM-V 4.7 AD-IQ2_XS/IQ2_XXS (default) | Failed | 31 s | Not run | 30 | 6% | Memory; swap up 845 MB |
| LiquidAI LFM2.5 24B-A2B UD-Q3_K_XL | Failed | 22 s | Not run | - | 7% | Empty reply; memory |
| Meta Muse Glimmer 30B UD-IQ2_XXS | Failed | 97 s | Not run | - | 15% | Latency; empty reply (thinking) |
| flint (RecursiveSI) UD-IQ2_XXS | Failed | 13 s | Not run | - | 5% | Load/compute: HTTP 500 `Compute error`; memory; swap up 198 MB |
| LiquidAI LFM2.5 24B-A2B Q4_K_M | Failed | 8 s | Not run | - | 51% | Load/compute: HTTP 500 `Compute error` |

- **References:** Hugging Face files are `hf.co/unsloth/NVIDIA-Nemotron-3.5-Bolt-E4B-GGUF:UD-Q8_K_XL`, `hf.co/ornith-ai/Ornith-1.5-9B-GGUF:Q6_K`,
  `hf.co/unsloth/Qwen3.5-9B-GGUF:UD-Q4_K_XL`, `hf.co/unsloth/Qwen3.5-9B-MTP-GGUF:UD-Q4_K_XL`,
  `hf.co/unsloth/Qwen3.6-35B-A3B-GGUF:UD-IQ1_M`, `hf.co/unsloth/Qwen3.8-27B-GGUF:UD-IQ2_S`,
  `hf.co/unsloth/LFM2.5-24B-A2B-GGUF:UD-Q3_K_XL`, `hf.co/LiquidAI/LFM2.5-24B-A2B-GGUF:Q4_K_M`,
  `hf.co/unsloth/Muse-Glimmer-30B-GGUF:UD-IQ2_XXS` and `hf.co/unsloth/flint-GGUF:UD-IQ2_XXS`.
- **Skipped:** Qwen3.8 Flash Next (about 70 GB), Ternary Bonsai 2 (needs PrismML's fork), and the Ornith 1.5 35B-A3B, Qwen3.6 35B
  IQ2_M and Qwen3.8 27B IQ3_XXS quants from the 24 GB runs (10.9 to 13 GB with a KV cache exceed this Mac's roughly 10.7 GB Metal limit).
- **Tier 3 for Qwen3.5 9B UD-Q4_K_XL (one run each):** Go 15, cleaning 21, insight 0, Kanban 2, nursery 90, Mars 95, tax 76. Good on landing pages, poor on multi-step tool tasks; MiniCPM's medians on the M4 are far higher on four tasks. Details in [the report](m2-pro-16gb-2026-11-04.md).
- **Re-test only after:** a smaller KV cache or quant for Qwen3.6 35B (16k got 19/22 in 5 min), an MTP file for a 9B model that
  scores 22/22 without it, or a 24 GB Mac.
## DaisyRose-27B on the 16 GB M2 Pro, 2026-11-21

RadixArk's DaisyRose-27B is a fine-tune of Qwen3.8 27B. It ran on the 16 GB M2 Pro with llama.cpp build 12359, pill 0.6.0 and the
current gate (Tier 1 300 s, Tier 2 15 min, 10% free memory). Each arm had one run at 32k context with thinking off, using
bartowski's quants `hf.co/bartowski/RadixArk_DaisyRose-27B-GGUF`. None passed both tiers. Details are in
[the report](daisyrose-27b.md).

| Model | Result | Tier 1 | Tier 2 | tok/s | Lowest free | Issues seen |
|---|---|---|---|---|---|---|
| DaisyRose-27B IQ2_S | Failed | 127 s | Not run | 8 | 8% | Memory; swap up 2225 MB |
| DaisyRose-27B IQ2_XS | Failed | 121 s | 21/22, hit the 15-min cap | 8 | 9% | Latency and accuracy (tie-break); swap up 82 MB |
| DaisyRose-27B IQ2_XXS | Failed | 116 s | 20/22, hit the 15-min cap | 9 | 11% | Accuracy; repeated one tool call 84 times |
| DaisyRose-27B IQ2_XXS, MTP (spec-type draft-mtp) | Failed | 119 s | Not run | 16 | 7% | Memory; MTP nearly doubled decoding; swap up 338 MB |

- **MTP:** the model's own one-layer head is in the GGUF, so `spec-type = "draft-mtp"` works without a separate file.
- **Re-test only on:** a 24 GB Mac, where Arete-27B (the same base) scored 22/22 at IQ4_XS.

## Inkling 2 Mini on the 24 GB M4, 2026-11-21

Thinking Machines' Inkling 2 Mini (26.4B mixture of experts, 5.4B active, looped layers) was released on 20 November. I used
Unsloth's UD-IQ4_XS (15.7 GB, `Mainline_Support` layout), the largest quant with the lowest quality loss that leaves room for
64k context on 24 GB: its KLD against Q8 is 0.0109, the same as Q4_K_M (0.0108) at 0.9 GB less, and Q3_K_XL (13.6 GB) is 0.0174.
The installed llama.cpp (build 12359) cannot load the model, so the run used mainline b12606 through `PILL_LLAMA_SERVER`.
Three cold-start runs, pill 0.6.0, current gate (Tier 1 300 s, Tier 2 15 min, 10% free memory). Not a good model here: it
failed Tier 1, so Tier 2 and Tier 3 were not run.

| Model | Result | Tier 1 | Tier 2 | tok/s | Lowest free | Issues seen |
|---|---|---|---|---|---|---|
| Inkling 2 Mini UD-IQ4_XS, 64k | Failed (3 of 3 runs) | 630-700 s | Not run | Not measured | 14% | Latency; empty reply; swap up 28-450 MB |

- **Latency:** the 6,815-token request took 628-635 s to process (10.7 to 10.9 tok/s) against 30 to 37 tok/s for the 27B models, then
  returned no text within the 64-token reply limit. The Pi tool turn timed out at 600 s. Memory stayed healthy.
- **Not tested:** thinking off (the model replied with nothing visible, which fits a reasoning model spending its 64 tokens on thinking;
  the prompt time alone fails the gate), other quants, and a faster llama.cpp build.
- **Re-test only after:** mainline llama.cpp speeds up the looped layers on Metal, then try UD-Q3_K_XL or UD-IQ3_XXS.

## Inkling 2 Mini retest on the 24 GB M4, 2026-11-22

A retest of the 21 November run with thinking off, the model's MTP drafter and the smaller UD-Q3_K_XL quant. One cold-start
run each, pill 0.6.0 built from main, current gate (Tier 1 300 s, Tier 2 15 min, 10% free memory). Still not a good model on
24 GB: nothing passed, so Tier 3 was not run. Another job was rendering on the same Mac during these runs, so the free-memory
figures are lower than the model alone would cause.

| Model | Result | Tier 1 | Tier 2 | tok/s | Lowest free | Issues seen |
|---|---|---|---|---|---|---|
| Inkling 2 Mini UD-IQ4_XS, thinking off, 32k | Failed | 93 s | Not run | 16 | 4% | Memory; garbled reply; swap up 3502 MB |
| Inkling 2 Mini UD-Q3_K_XL, thinking off, 32k | Failed | 83 s | 20/22 at the 15-min cap | 12 | 7% | Speed; memory in Tier 2; garbled reply |
| Inkling 2 Mini UD-Q3_K_XL, thinking off, 32k, DSpark MTP | Failed | 76 s | Not run | 16 | 8% | Memory; garbled reply; swap up 1035 MB |
| Ternary Bonsai 2.5 27B Q2_0, thinking off, 32k | Failed | 144 s | 20/22 at the 15-min cap | 9 | 18% | Latency; accuracy; swap up 2310 MB |
| Ternary Bonsai 2.5 27B Q2_0 with MTP head, thinking off, 32k | Passed at relaxed Tier 1 (300 s); weak Tier 3 | 160 s | 22/22 at the 15-min cap | 11 | 15% | Latency; Python tasks; swap up 2463 MB |

- **Why the first run was slow:** the 64k context on mainline llama.cpp. For one 2,400-token prompt on b12606, prompt
  processing falls from 31 tok/s at 8k to 13 at 64k, and decoding from 10.7 to 2.1 tok/s (b12619 is the same). llama-bench
  shows 33-35 tok/s at 4k depth, so the model's compute is not the problem.
- **Build:** Unsloth's own llama.cpp build (b12588-mix) with the root-layout GGUFs processes prompts at 112-119 tok/s and decodes
  at 14.5-15 tok/s up to 32k, about 4 times mainline. At 32k it needs `ubatch-size = 256` or Metal runs out of memory; at 64k
  (ubatch 128) decoding drops to 3.4 tok/s, so these runs use 32k. The Tier 1 request now takes 76-93 s against 630-700 s.
- **Thinking off:** the chat template defaults to a reasoning effort of 0.9. `reasoning_effort = "none"` alone still thinks and
  fills the 64-token Tier 1 reply with thinking (empty reply). Adding `reasoning-budget = 0` stops the thinking but the reply
  becomes a loop of empty thinking blocks. Pi's tool-call turn returns the right answer in every configuration.
- **MTP:** Inkling ships its multi-token prediction head as a separate DSpark drafter (`dspark-Inkling-2-Mini-Q8_0.gguf`,
  0.4 GB), not a `draft-mtp` head, and only Unsloth's build runs it (`spec-type = "draft-dspark"`, `spec-draft-n-max = 3`).
  Draft acceptance was 46-89% and decoding rose from 12 to 16 tok/s, but the extra memory failed Tier 1.
- **Tier 2 misses (Q3_K_XL):** `bestMove` returned -1 instead of blocking or answering the centre with a corner.
- **Re-test only after:** mainline llama.cpp gets Unsloth's speed-ups, or on a Mac with more than 24 GB. UD-Q3_K_XL with DSpark is
  the configuration to try first.

## Inkling 2 Mini UD-IQ4_XS on pill 0.9.0, 19 December 2026

The first run of a five-run series on the current gate (Tier 1 300 s, Tier 2 15 min, free memory floor 5%) at 64k context, on
llama.cpp 1.1.1, the build the pill router uses. The registration has thinking off, but the model reasoned anyway. The file
scanned CLEAN with gguf-radar.

| Model | Result | Tier 1 | Tier 2 | tok/s | Lowest free | Issues seen |
|---|---|---|---|---|---|---|
| Inkling 2 Mini UD-IQ4_XS, 64k, pill 0.9.0 | Failed (run 1 of 5) | 290 s | Not run | Not measured | 6% | Empty reply: all 64 tokens went to reasoning; swap up 2363 MB |

- **Why the series stopped at run 1:** the gate needs every run to pass Tier 1, so one failed run fails the model. The other
  four runs and Tier 2 were not run.
- **Tier 1 detail:** the chat request took 290 s against the 300 s limit, for 6,815 prompt tokens and 64 generated tokens, all
  of them reasoning. The Pi tool turn passed in 74 s (one tool call, correct answer).
- **Change since 22 November:** the chat request took 290 s at 64k, against 630 to 700 s on 21 November (mainline build, 10%
  floor) and 93 s at 32k on 22 November, which failed on memory. Pill 0.9.0 sets the 64k context by default, the free-memory floor
  is now 5%, and llama.cpp 1.1.1 loads the model without Unsloth's build.
- **Re-test only after:** the model is registered as always thinking (`always_thinks`), so Tier 1 gets its full reply budget. That
  registration is a choice for the maintainer.

## Inkling 2 Mini UD-IQ4_XS, Tier 2 only, 20 December 2026

One cold-start build on pill 0.9.0 with the informational `--tier2-only` option (added on this branch), llama.cpp 1.1.1, 64k context, 24 GB M4. Tier 1 was skipped on purpose, so this measures Tier 2 quality only: it is not a pass of the ladder, and the 19 December run above is the Tier 1 result.

| Model | Result | Tier 1 | Tier 2 | tok/s | Lowest free | Issues seen |
|---|---|---|---|---|---|---|
| Inkling 2 Mini UD-IQ4_XS, 64k, tier 2 only | Not gated (Tier 1 skipped; Tier 2 timed out) | Skipped | 0/22 at the 15-min cap | Not measured | 8% | Reasoned 19,895 characters with thinking off; one tool call, then no file |

- **What the build did:** the first turn was one tool call (`ls -la && node --version`). The second turn streamed about 19,900 characters of reasoning and never wrote a file or answered, so the verifier found no `engine.mjs` and scored 0 of 22.
- **Thinking:** the registration has thinking off, but the model reasoned anyway, and the run recorded that mismatch. With thinking off pill gives Tier 2 a 15-minute cap and an 8,192-token output budget; a thinking-on registration gets 30 minutes and 32,768 tokens. One run cannot say which budget the model needs, and the registration is a maintainer decision.
- **Memory:** lowest free 8% against the 5% floor; swap growth 0 MB. The floor is enforced in Tier 1 only, so it was not a gate here.
- **Peak memory:** the wrapper's last line read 24 MiB for a run that used the GPU, so it measured only the wrapper process. The same reading was noted for the 19 December run. Not fixed here.
- **Not done:** no Tier 3 (Tier 2 did not pass), no further runs, and no registration change.
- **Re-test only after:** the maintainer settles the registration, so the cap and budget match what the model does.

## Ornith 1.5 and Qwen3.6 35B re-run on build 12110, 11 November (no result)

The re-run of the two 35B models from the 14 October table did not finish on the 24 GB M4, so neither has a new
result. The table rows above still stand as the build 11429 results.

- **Ornith, two attempts:** each load pushed free memory to 13–14% (memory pressure at warning) within about 25–50 seconds.
  The run was stopped by the memory gate both times, so nothing was recorded. Swap was 3.6 GB before each start, and it
  did not fall while the machine was idle.
- **Qwen3.6 35B:** not run. The sweep stops after the first interrupted model.
- **MiniCPM control, 10 November, build 12110:** Tier 1 passed in all six runs. Tier 2 scored 22, 17 and 22 at the start of
  the batch and 17, 22 and 22 at the end, so two of six runs missed the 22/22 record. The record in the catalog is kept
  as measured, with a note, and MiniCPM stays the recommendation by a maintainer decision.

## Qwen3.6 with and without the DFlash drafter, MiniCPM with Qwen3.6's drafter, 2026-11-23

On the 24 GB M4, llama.cpp 1.0.0 (build 12359), pill 0.6.0, default gate except the free memory floor of 5%. Localcode
recommends Qwen3.6 35B-A3B UD-IQ2_M with ggml-org's DFlash drafter on 24 GB, so I re-tested that pair. The drafter file's
sha256 matches Localcode's pin. A 5-minute speed check first compared 3 and 8 guesses ahead: 3 gave 48.6–51.4 tok/s with
71–77% accepted, 8 gave 16.5–19.2 tok/s with 40–47% accepted, so 3 stayed.

- **Qwen3.6 plain:** 2 of 3 runs reached 22/22, one scored 0/22 again. The 14 Oct 0/22 was not a build 11429 outlier.
- **Qwen3.6 with the drafter:** decode rose from 29 to 50 tok/s and Tier 1 stayed at 24–26 s. Tier 2 scored 21/22, 22/22 and 22/22
  at the cap, so 2 of 3 runs passed. Free memory fell to 8%, and the first run grew swap by 1.5 GB.
- **MiniCPM control:** 17/22 on Tier 2 in this single run (rows `row win`, `column win`, `diagonal win`, `draw detection` and
  `move after game over` failed), in line with the 10 November control that missed 22/22 in two of six runs.
- **MiniCPM with Qwen3.6's drafter:** the file loads and runs (the vocabularies match), but decode fell to 13 tok/s from 27.
  Tier 2 scored 22/22, 22/22 and 21/22, so 2 of 3 runs passed.
- **Tier 3, Qwen3.6 with the drafter (25 Nov, build 12359, one run per task, 5% floor):** Go 40, cleaning 0, insight 0, Kanban 86,
  nursery 94, Mars 93, tax 85. The landing pages and Kanban are close to MiniCPM's medians (93, 95, 98, 90), but both Python tasks
  scored 0 and Go 40, against MiniCPM's 88 and 90.5 on Go and cleaning. In both Python runs the model's last turn stopped with
  `stopReason: length` after 1 output token (a reasoning block that never reached a reply) with no output file written
  (cleaning) or no predictions or report (insight). Run times 5.6 to 13.5 minutes, none at its cap; lowest free memory 8%, swap up
  3.5 GB on Go, 1.0 GB on insight, 1.5 GB on Kanban and 2.0 GB on nursery.
- **Verdict:** no setup passed 3 of 3 on Tier 2. The Qwen3.6 drafter setup was run through Tier 3 anyway at the maintainer's
  request: it is a landing-page and Kanban model, unreliable on multi-step Python and Go tool work (one run per task, so read
  as a signal, not a median). Nothing replaces the default.
- **Re-test only on:** a Qwen3.6 drafter or engine change that removes the 0/22 and 21/22 misses.

## Qwen3.6 Tier 3 control and drafter repeat, Qwen3.8 27B with MTP, 2026-11-26

Run one model at a time on the 24 GB M4 (llama.cpp 1.0.0, build 12359, free memory floor 5%).

- **Tier 3, Qwen3.6 plain control (one run per task, 64k):** Go 66, cleaning 0, insight 0, Kanban 98, nursery 91, Mars 3, tax 56.
- **Tier 3, Qwen3.6 with the DFlash drafter (two runs per task, 64k, mean of the two):** Go 74 (63, 84), cleaning 0, insight 0, Kanban 89, nursery 96, Mars 72 (56, 87), tax 94 (93, 96). Against the plain control the drafter is steadier on the landing pages (Mars 72 against 3, tax 94 against 56); both still score 0 on both Python tasks. One run per task for the control, so read it as a signal.
- **Qwen3.8 27B UD-IQ3_XXS with the MTP head, 32k:** Tier 1 passed in 147 s; Tier 2 22/22 but only at the 15-minute cap, 14 tok/s, lowest free memory 12%, no swap growth. Failed the gate; Tier 3 not run.
- **Qwen3.8 27B UD-IQ4_XS with the MTP head, 32k:** Tier 1 passed in 148 s; Tier 2 21/22 at the cap, 14 tok/s, lowest free memory 6%, swap up 1.7 GB. Failed the gate; Tier 3 not run.
- **Qwen3.8 with the DFlash2 drafter:** not repeated here; the separate run of 25 Nov (`qwen3-8-27b-iq3xxs-dflash2-32k`, 22/22 at the cap) is in the catalog.
- **Verdict:** nothing replaces the default. The MTP head doubles decode over plain Qwen3.8 (14 against 6 to 7 tok/s) but Tier 2 still reaches the cap.

## NariQ Qwen3.8-27B, not run, 2026-11-24

- **NariQ Qwen3.8-27B** (10.1 GB file, saving 0.8 GB against UD-IQ3_XXS; TRL1-TRL6 tensor types; Nari Labs fork only;
  Metal experimental; estimated Tier 1 300-390 s against the 300 s limit): not worth running here, no measurement.

## Ternary Bonsai 2.5 27B (PrismML), Q2_0 with and without the MTP head, 2026-11-25

Not adopted. The MTP file is the first Bonsai to reach 22/22 on Tier 2, but it needs the 15-minute cap, takes 160 s on Tier 1,
and its Tier 3 run scored 0 on both Python tasks. Details in [the report](ternary-bonsai-2-5-27b.md).

- **Model and engine:** `prism-ml/Ternary-Bonsai-2.5-27B-GGUF` (Qwen3.8-27B base, ternary, dense). `Q2_0` (7.7 GB) and
  `Q2_0-mtp` (7.9 GB, includes the draft head) run on stock llama.cpp 1.0.0 (build 12359; the card requires b11556 or newer).
  The `PQ2_0` and `PTQ1_0` files need PrismML's fork and were not run. Thinking off, 32k context, `--spec-type draft-mtp` for the MTP file.
- **Gate:** Tier 1 limit 300 s, Tier 2 15 min, free memory floor 5%, one run per file (the default 60 s Tier 1 limit would fail both).
- **Results:** plain Tier 1 144 s, Tier 2 20/22 at the cap (`bestMove blocks` and `bestMove replies to centre with a corner`), 9 tok/s.
  With MTP, Tier 1 160 s, Tier 2 22/22 at the cap, 11 tok/s, 95–99% of drafted tokens accepted. MTP lifts decoding 22%, but Tier 1 is
  bound by prefill and got no faster.
- **Tier 3 (MTP, one run per task, 25 Nov):** Go 80, cleaning 0 (timed out at 30 min), insight 0, Kanban 86, nursery 96, Mars 93, tax 96.
  Landing pages match MiniCPM's medians (93, 95, 98); Go, cleaning, Kanban and insight do not (88, 91, 90, 40).
  Personal Tier 3 was not run because the baseline Tier 3 did not hold up against MiniCPM.
- **Re-test only on:** a fork or engine change that speeds prefill of Pi's 7,400-token prompt, or a Bonsai release that fixes multi-step Python work.

## Qwen3.8 27B with the DFlash2 drafter, 2026-11-25

On the 24 GB M4, llama.cpp 1.0.0 (build 12359), pill 0.6.0, UD-IQ3_XXS at 32k with thinking off. The drafter is
z-lab's Qwen3.8-27B-DFlash2 Q4_K_M (1.1 GB) with `spec-type = "draft-dflash"`, `spec-draft-n-max = 7` and `spec-draft-ngl = 99`.
It loads in the installed llama.cpp, which corrects the earlier note that DFlash2 needs the BeeLlama fork (that holds for
Anbeeld's GGUFs only). Gate: Tier 1 300 s, Tier 2 15 min, free memory floor 5%, three runs.

- **Speed:** decode 29 tok/s on the Tier 1 request, against 14.8 with the MTP head and 6.7 without. Tier 1 took 144, 134 and
  133 s.
- **Tier 2:** 22/22 in all three runs, in 15.0 min (cap), 8.6 min and 15.0 min. Each run repeated a tool call once, so none
  looped (MTP looped 90 to 105 times).
- **Memory:** lowest free memory 8% in every run; swap grew 1.4, 0.6 and 0.7 GB, under the 4 GB limit (MTP: 4.5 GB).
- **Gate verdict:** the pill 0.6.0 binary printed `failed` for the two runs at the cap. Since 20 November the repository's
  gate counts a run stopped by the cap with full marks and no tool-call loop as a pass, so by the repository's rule all three
  runs pass. I counted that by hand from `results.json`; the installed binary predates it.
- **Tier 1 answer** (informational) was wrong in two of three runs (48 and 58, against 168 in the right run).
- **Tier 3:** run on 26 November, one run per task; scores and the caveats are in [the Qwen3.8 27B report](qwen38-27b.md#update-tier-3-with-the-dflash2-drafter-26-november).

## Kintsugi-27B (Qwen3.8 27B repack), 2026-11-28

**TLDR:** failed the gate, 1 of 3 runs passed. Tier 1 passed in every run (186–189 s); Tier 2 scored 22/22 at the cap with a
tool-call loop, 20/22, and 22/22 in 14.1 min. Decode 10 tok/s, lowest free memory 24%, no swap. Not promising, so Tier 3 was
not run.

- **Model:** CaryPalmer/Kintsugi-27B on Hugging Face (Apache-2.0), Qwen3.8 27B re-quantised to 2.47 bits per weight in one
  10.5 GB file (`Kintsugi-27B-12G.gguf`). It is a repack of the base model, not a fine-tune. There is no Q3 or Q4 build.
- **Engine:** stock llama.cpp cannot load the file and the model's own llama.cpp fork has no Metal kernels, so pill's router
  cannot serve it. On a Mac it runs only on the model's MLX kit (escha-mlx 69f7218 with the kit's patch, mlx 0.32.0), with
  MTP on, Qwen's sampling (temperature 1.0, top_p 0.95, top_k 20), thinking off and the context capped at 64k. Tier 1 and 2
  ran through `evals/engine_compare.py kintsugi`, which ports pill's tiers and gate to an outside engine.
- **Machine load:** 24 GB M4, three cold runs with nothing else loaded (82% free memory at the start). An earlier attempt
  overlapped another benchmark on the same machine and was discarded.
- **Speed:** the model loads in 32–41 s and reads the 7,364-token Tier 1 prompt at about 50 tok/s (147–149 s), so Tier 1 took
  186–189 s against the 300 s limit. Decode 9.6–11.1 tok/s on the speed probe and 12–15 tok/s during Tier 2.
- **Tier 2:** run 1 reached 22/22 but hit the 15-min cap after repeating one tool call 19 times; run 2 finished in 6.6 min at
  20/22 (`bestMove takes the win` and `cli --best prints the chosen index` failed); run 3 passed with 22/22 in 14.1 min.
- **Memory:** lowest free memory 24–29%, swap growth 0 in every run.
- **Against the alternatives:** faster than Qwen3.8 27B UD-IQ3_XXS on llama.cpp without a drafter (6.7 tok/s) and with MTP
  (14.8), slower than with the DFlash2 drafter (29 tok/s, 3 of 3 passes). Tier 1 is slower than all three (186–189 s against
  132–159 s): the kit's prompt reading on the M4 is the bottleneck.
- **Re-test only on:** a faster kit prefill on M-series chips, or Kintsugi support in stock llama.cpp so pill can serve it.

## Qwen3.8 27B with the DFlash2 drafter and a 4-bit cache at 64k, 2026-11-28

On the 24 GB M4, llama.cpp 1.1.0 (build 12774), pill 0.6.0 reading the repository's rules, UD-IQ3_XXS at 65,536 tokens with
thinking off and the same DFlash2 drafter and keys as the 32k run. The only changes are `ctx = 65536` and, as per-model preset
keys, `cache-type-k = "q4_0"` and `cache-type-v = "q4_0"` (the shared header stays q8_0 for every other model). The drafter's
own cache (`-ctkd`, `-ctvd`) was left at its default. Gate: Tier 1 300 s, free memory floor 5%, three runs; the Tier 2 cap was
raised from 15 to 60 minutes so that slow runs are scored on correctness, with the time reported separately. Run overnight
with nothing else using the model.

- **Speed:** decode 30.5 and 30.7 tok/s on the Tier 1 request (32k with a q8_0 cache: 29). Tier 1 took 136 s in both runs
  that finished it.
- **Run 1:** the Tier 1 request failed after 47 s with a connection error because the router stopped the model while it was
  still processing the prompt. It is not a model result; the cause was not found, and the run was not repeated.
- **Tier 2:** 22/22 in runs 2 and 3, but both ran to the 60-minute cap. Run 2 repeated a tool call twice; run 3 repeated one
  tool call 44 times in a row, which is the loop the repository's gate counts as a failure. So the 4-bit cache did not cure the
  endless-tool-call behaviour; the output was correct, the agent did not stop.
- **Memory:** lowest free memory 13% (24% in run 1); swap grew 0 and 0.2 GB. The 32k run with a q8_0 cache bottomed at 8% and
  swapped up to 1.4 GB, so 64k at 4 bits used less pressure than 32k at 8 bits.
- **Tier 3** (one run per task; caps 30 min for py-clean and 40 min for py-insight): `py-clean` scored 100 in
  27.6 min (32k: 0, a context overflow), the 64k window removing that cause. `py-insight` scored 0 at the 40-minute cap
  while still emitting a tool call, with no output written (32k: 0, output limit).
- **Against the same window with a q8_0 cache** (the 64k Python run in [the Qwen3.8 27B report](qwen38-27b.md)): `py-clean`
  100 in 17.0 min with lowest free memory 8%, `py-insight` 0 at the cap with 5% and 2.3 GB of swap. The 4-bit run scored the
  same, kept more memory free (14% in both tasks, no swap growth) and took longer on `py-clean` (27.6 min against 17.0).
  These two Tier 3 runs were made without the runner's `--ctx` option, so Pi was not told the 64k window or its output
  limit; the comparison is indicative, from one run per task.
- **Verdict:** not adopted. Quality at the 4-bit cache held (22/22, py-clean 100), and the window doubled inside the same
  memory, but Tier 2 still loops, so it does not pass 3 of 3. The 128k window and the q8_0-keys, q4_0-values arm were not
  run: the second was only for a quality drop, which did not appear, and the first was dropped from the plan.

## gpt-oss-20b and Xing4.0-29B-A4B, 2026-12-04

**TLDR:** neither is promising, so Tier 3 was not run. gpt-oss-20b passed Tier 1 in every run (21–33 s) but scored 22/22,
21/22 and 14/22 on Tier 2, stopping after 1–2 minutes. Xing4.0 answered Pi's tool check wrongly in 2 of 3 runs, and the run
that passed Tier 1 scored 0/22 at the Tier 2 cap.

| Check | gpt-oss-20b MXFP4 | Xing4.0-29B-A4B IQ3_XXS |
|---|---|---|
| Tier 1 gate | 3 of 3 passed (21–33 s) | 1 of 3 passed (82–94 s); tool answer wrong in 2 |
| Tier 2 (champion bar 22/22) | 22, 21, 14 | 0 at the 15-min cap (one run) |
| Time | Tier 2 0.8–2.0 min; 25–28 tok/s | Tier 2 15 min (cap); 23–25 tok/s |
| Memory pressure | lowest free 14%; swap up 0–1.4 GB | lowest free 12%; swap up 0.04–1.6 GB |

**Against the champion:** MiniCPM-V 4.7 IQ2 passes Tier 1 in about 31–36 s and Tier 2 at 22/22 in 3.6–9.6 min.

- **Setup:** 24 GB M4, llama.cpp 1.1.0 (build 12774), pill 0.7.0, 65,536-token window, bare Pi, three cold-start runs each,
  gate Tier 1 300 s, Tier 2 15 min, free memory floor 5%. Both files scanned clean with gguf-radar. Run overnight with no
  other model loaded; free memory was 75–81% before each run.
- **gpt-oss-20b:** ggml-org's MXFP4 file (12.1 GB). Its chat template has no thinking switch, so it ran with
  `chat-template-kwargs = {"reasoning_effort":"low"}`, the lightest setting. Tier 2 run 2 missed only `draw detection`; run 3
  left `bestMove` and the command-line tool unfinished (8 checks). In both failed runs the agent declared the task done after
  under a minute, so it is fast but careless here. Medium or high reasoning effort was not tested.
- **Xing4.0:** Venastine-Research's IQ3_XXS (11.6 GB) does not load on build 12774 (953 tensors expected, 947 found), and
  their IQ3_XXS-MTP upload starts with zero bytes instead of a GGUF header, so the run used the model maker's own IQ3_XXS
  (XingChen-AGI, 14.0 GB) with `enable_thinking` false. The model miscopies short strings: Pi's tool check got `PIL-FEACC68B`
  and a six-character code where the file held eight, and in Tier 2 it wrote files under garbled copies of the workspace path,
  so the verifier found nothing. The run that passed Tier 1 spent 479 s on the tool turn (9 tool calls).
- **Not tested:** K2-Horizon-MoVA-36B-A4B, the third model planned for this batch: bartowski's IQ2_M file was flagged
  SUSPICIOUS by gguf-radar's full scan and deleted. Xing4.0 at a larger quant (IQ4_XS, 18.3 GB) was not tried; whether the
  copying errors come from the 3-bit quantisation is open.
- **Re-test only on:** for gpt-oss-20b, reasoning effort medium; for Xing4.0, a higher-bit quant on a machine with more memory.

## gpt-oss-20b drafters and reasoning effort, and K2-Horizon-MoVA-36B-A4B, 2026-12-04

**TLDR:** nothing here is promising, so Tier 3 was not run. The EAGLE3 drafter did not speed gpt-oss-20b up and left its
Tier 2 spread as it was (18, 22, 17 of 22). The DFlash drafter does not load. At reasoning effort medium or high,
gpt-oss-20b cannot pass Tier 1 because its 64-token reply is spent on reasoning, so Tier 2 accuracy at those efforts is still
unmeasured. K2-Horizon Q2_K does not fit in GPU memory at 64k with a 16-bit cache; with a 4-bit cache it decodes at 23 tok/s,
but its tool call lands inside its thinking block.

| Check | gpt-oss-20b, EAGLE3, effort low | gpt-oss-20b, effort medium or high | K2-Horizon Q2_K | K2-Horizon Q2_K, 4-bit cache |
|---|---|---|---|---|
| Tier 1 gate | 3 of 3 passed (25–26 s) | 0 of 12 passed (empty reply) | Passed (264 s) | Failed (no tool call) |
| Tier 2 (champion bar 22/22) | 18, 22, 17 | Not run | 0 at the 15-min cap | Not run |
| Time | Tier 2 1.1 min; 20–26 tok/s | Not measured | 0.12 tok/s | 22.9 tok/s |
| Memory pressure | lowest free 11%; swap up 0.3–1.0 GB | lowest free 11–21%; swap up 0–0.4 GB | lowest free 7%; swap up 0.4 GB | lowest free 6%; swap up 2.7 GB |

- **Setup:** 24 GB M4, llama.cpp 1.1.0 (build 12774), pill 0.7.0, 65,536-token window, bare Pi, cold-start runs, gate Tier 1
  300 s, Tier 2 15 min, free memory floor 5%. Every file scanned clean with gguf-radar. Run overnight, one model at a time.
- **Drafters:** EAGLE3 is a Q5_K_M conversion of nebius's EAGLE3-gpt-oss-20b (336 MB), run with `spec-type = "draft-eagle3"`
  and 6 tokens ahead. The router logged 20–28% of drafted tokens accepted, too few to gain speed. DFlash is a Q5_K_M
  conversion of z-lab's gpt-oss-20b-DFlash (599 MB); build 12774 refuses it with "wrong number of tensors; expected 123, got
  91", so all nine DFlash runs failed at load and are not counted above.
- **Reasoning effort:** the chat template accepts low, medium or high and has no off switch. Tier 1's agent-sized request
  allows 64 tokens; at medium and high the model generated all 64 as reasoning and returned no answer, with or without
  EAGLE3. The gate works as designed here, but it means these efforts were never measured on Tier 2.
- **K2-Horizon file:** bartowski's IQ2_M and a second upload's IQ2_M were both flagged SUSPICIOUS by gguf-radar's full scan,
  each with the same 37 zero-scale blocks holding bytes that do not look like quantiser output, and both were deleted.
  bartowski's Q2_K scanned clean. The model has no thinking switch; reasoning effort low is its lightest setting.
- **K2-Horizon memory:** with the default 16-bit cache, the router could not fit the model in GPU memory. The cached state for
  a 5,897-token prompt was 589 MiB, so a full 64k window needs about 6.4 GB on top of the 13.6 GB file. Decoding ran at
  0.12 tok/s and Tier 2 wrote no files.
- **K2-Horizon tool calls:** with a 4-bit cache it loaded fully and decoded at 22.9 tok/s. In Pi's tool check it wrote a
  correct `read` call, but inside its thinking block, which it never closed, so llama.cpp returned the call as reasoning and
  Pi saw none. The agent-sized answer was also wrong. A direct request with a tool definition did not answer within 10
  minutes.
- **Re-test only on:** for gpt-oss-20b at medium or high effort, a Tier 1 reply budget that leaves room for reasoning; for
  DFlash, a conversion this build can load; for K2-Horizon, a llama.cpp fix that closes or parses its thinking block before a
  tool call, or a machine with more memory.

## ZAYA1.5-8B-Diffusion Q8_0, 2026-12-12 and 13

- Not adopted: Tier 1 passes in 10–16 s, but Tier 2 scored 22, 21, 19 (thinking off) and 22, 18, 22 (thinking on), eight of nine runs ending at the cap. Tier 3 was not run then. Details in the [report](zaya15-8b-diffusion.md).
- Five more runs with thinking on (12–13 Dec) passed Tier 2 in 2 of 5 (21, 22, 22, 21, 18; all at the 30-minute cap), under the 80% rule (4 of 5); with the earlier thinking-on runs it is 6 of 11. Each miss was a different case: draw detection, `bestMove blocks` (6, wanted 2), and a `ReferenceError` in `cli.mjs` that failed four CLI checks. No more runs are needed for this file.
- Tier 3 with thinking on, three runs per task: go-notes 38, py-clean 23, py-insight 15, web-kanban 2, landing Mars 60, nursery 30, tax 33 (landing pages on checks only, no judge); mean 29, against 92 for Qwen4-35B-A3B GSQ-RCO IQ3_S and 85 for the default on the same tasks. 19 of 21 runs hit the time cap.
- No drafter works: the model's own diffusion draft heads have no GGUF, and Gemma-3-270M is rejected at load (SentencePiece against BPE vocabulary).
- Re-test only after llama.cpp supports the model's self-speculative diffusion decoding. Re-pull with `pill pull hf.co/Zyphra/ZAYA1.5-8B-Diffusion-GGUF:Q8_0`.

## Five-run Tier 2 re-trial, 13–14 December 2026

Models that failed Tier 2 before, re-run under the five-run rule (Tier 2 in at least 4 of 5 runs, Tier 1 and the memory floor in every run) on llama.cpp 1.1.1 (build 12977), pill 0.8.0, one model at a time. Full numbers in [the report](tier2-five-run-retrial.md). Gemma 4 26B UD-Q3_K_XL, Qwen3.6 35B-A3B UD-Q3_K_S and Qwen3.8 27B UD-IQ3_XXS with MTP passed, so they are not rejected; they are promising, and Tier 3 is the next step for them. The two below failed.

| Model | Runs passed | Tier 2 by run | Tier 1 | Lowest free | Issues seen |
|---|---|---|---|---|---|
| Arete-27B IQ4_XS, 32k, thinking off | 3 of 5 | 22, 18, 20, 22, 22 | 157–187 s | 8% | Latency and memory: swap up 3.9 GB, decode 4 tok/s; accuracy in runs 2 and 3 |
| Qwen3.6 35B-A3B UD-IQ2_M, 64k, thinking off | 3 of 5 | 20 (at the cap), 21, 22, 22, 22 | 24–30 s | 25% | Accuracy in runs 1 and 2; registered thinking off but reasoned about 9,000 characters in Tier 2 |

- **Arete-27B IQ4_XS:** the relaxed-limit result (3 of 3 at 22/22, earlier build) did not hold on the five-run gate. Tier 1 now takes 157–187 s against the 300 s limit, the file grows swap by 3.9 GB, and decoding runs at 4 tok/s.
- **Qwen3.6 35B-A3B UD-IQ2_M:** steadier than the earlier 0/22 runs, but still under 4 of 5. The reasoning it does in Tier 2 is not what its thinking-off registration says.
- **Earlier rows superseded:** the Gemma 4 UD-Q3_K_XL row (one run, 22/22), the Qwen3.6 UD-Q3_K_S row (2 of 3 at 32k, build 12110) and the Qwen3.8 MTP 32k row (one run) are replaced by the five-run results above. Their Tier 2 numbers stay as recorded; only their verdict changes.
- **Re-test only on:** for Arete, a memory situation without the swap growth; for Qwen3.6 UD-IQ2_M, a thinking-off setting that actually stops the reasoning, then another five runs.

## MiniCPM-o 5.5 mix_q3gud_im, 30 December 2026

OpenBMB's omni model on the same 35B-A3B MoE base (`qwen35moe`) as the default, MiniCPM-V 4.7. Tested on pill 0.9.0 with
llama.cpp 1.2.0-dev (build 13368), a 64k context and no drafter, on the five-run gate (Tier 1 300 s, Tier 2 in at least 4 of
5 runs, free memory floor 5%). The file scanned CLEAN with gguf-radar, on Hugging Face before the download and in full after.

- **Not adopted:** Tier 1 passes in every run (30–50 s, Pi tool call correct), but Tier 2 passed in 0 of 2 runs with thinking
  off and 1 of 4 with thinking on. Each series had already missed the 80% rule when it stopped, so the remaining runs were not
  taken. Tier 3 was not run.
- **The miss is the same function:** `bestMove` picked the wrong cell in five of the six runs (for example 6 or 5 where the
  winning or blocking move is 2). The rest of the engine and CLI scored full marks, apart from one thinking-off run whose CLI
  exited 0 on an invalid move. Thinking on lifted the best run to 22/22 in 3.4 minutes but not the run-to-run accuracy.
- **Quant choice:** `mix_q3gud_im` (15.5 GB) is the largest file that fits. `Q4_K_M` (21.2 GB) was ruled out by memory
  arithmetic and not downloaded: the 15.5 GB file left 7–8% free at 64k, and 5.7 GB more would put the run far below the 5%
  floor. The same-sized `LCO-` files in the repository were not tested.
- **Memory:** lowest free memory 7% in every run; swap grew by up to 2034 MB (limit 4096 MB). Decode ran at 28–29 tok/s with
  thinking off and 18–27 tok/s with thinking on.
- **Tier 1 answer:** the agent-sized request (informational, not part of the gate) got the wrong answer, 58, in all six runs.
- **Re-test only after:** a higher-bit file that fits in 24 GB, or OpenBMB's DSpark drafter (text and vision only) for a speed
  comparison once the accuracy holds. Re-pull with `pill pull openbmb/MiniCPM-o-5_5-gguf/MiniCPM-o-5_5-mix_q3gud_im.gguf`.
