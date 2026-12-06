# Thinking settings on Tier 1 and 2: seven models, 21 settings, 64k

## TLDR

**Verdict:** Not decided for Tier 3; Tier 1 and 2 give a clear order. Four of 21 settings pass: gpt-oss-20b at effort low and medium, bare MiniCPM-V 4.7 (no drafter) with thinking on, and the Pi-adapted Qwen3.8 27B with thinking off. More reasoning did not buy quality for any model that already passed with less: it bought minutes, and for the Pi-adapted Qwen3.8 and Qwen4 it bought time-outs and loops.

| Check | Result |
|---|---|
| Tier 1 gate | 15 of 21 settings passed Tier 1 in all three runs; Xing4.0 (both settings), K2-Horizon (all three efforts) and the abliterated Qwen4 failed it |
| Tier 2 (22 tasks; champion bar 22/22) | Passed: gpt-oss low 22, 22, 22; gpt-oss medium 22, 22, 22; bare MiniCPM on 22, 22, 22; Pi-adapted Qwen3.8 off 22, 22, 22 |
| Tier 3 (7 tasks) | Not run in this sweep |
| Quality | Bare MiniCPM: thinking off 17, 22, 22; on 22, 22, 22. With the DSpark drafter (the catalog default's setup): off 17, 22, 22; on 22, 22, 17. Each setting with the drafter had one 17/22 run, so three runs cannot separate the thinking switch from run-to-run variation |
| Time | Tier 2 median: gpt-oss low 1.1 min, gpt-oss medium 3.5 min, Pi-adapted off 6.5 min, bare MiniCPM on 6.8 min; MiniCPM with DSpark 3.2 min off and 4.0 min on (both fail) |
| Memory pressure | Lowest free memory 8% (Xing4.0) to 33% (abliterated Qwen4); swap growth 0 to 1,065 MB; no Metal memory error |

**Against the champion:** the catalog default's setup (MiniCPM-V 4.7 IQ2 with the DSpark drafter, thinking off) scored 17, 22, 22 here in 1.9 to 4.0 minutes at 64 tok/s, so it misses this gate's 22/22 in all three runs; with thinking on and the drafter it also misses (22, 22, 17). Only bare MiniCPM with thinking on passes, at 22/22 in 5.5 to 8.0 minutes and 26 tok/s. gpt-oss at low and medium is faster still, but Tier 3 decides whether it is better.

## Ranked by quality, then time

Quality first: Tier 2 runs scoring 22/22, then mean score, then the median Tier 2 minutes of the runs that ran. A run that Tier 1 stopped counts as 0.

| # | Model | Thinking | Result | Tier 1 | Tier 2 scores | Tier 2 minutes | Reasoning chars (min to max) | Lowest free |
|---|---|---|---|---|---|---|---|---|
| 1 | gpt-oss-20b MXFP4 | low | Pass | 3 of 3 (25 s) | 22, 22, 22 | 0.7, 1.1, 2.0 | 29 to 2,500 | 21% |
| 2 | gpt-oss-20b MXFP4 | medium | Pass | 3 of 3 (28 s) | 22, 22, 22 | 4.2, 1.9, 3.5 | 6,210 to 18,926 | 15% |
| 3 | Qwen3.8 27B Pi-adapted IQ3_XXS | off | Pass | 3 of 3 (162 s) | 22, 22, 22 | 2.7, 6.5, 15.0 | 0 to 0 | 16% |
| 4 | MiniCPM-V 4.7 IQ2, bare (no drafter) | on | Pass | 3 of 3 (22 s) | 22, 22, 22 | 6.8, 5.5, 8.0 | 11,503 to 18,174 | 20% |
| 5 | Qwen3.8 27B Pi-adapted IQ3_XXS | low | Fail | 3 of 3 (157 s) | 22, 21, 22 | 30.0, 30.0, 30.0 | 30,865 to 38,598 | 9% |
| 6 | Qwen3.8 27B Pi-adapted IQ3_XXS | xhigh | Fail | 3 of 3 (154 s) | 22, 20, 22 | 25.6, 30.0, 30.0 | 25,495 to 40,159 | 11% |
| 7 | Qwen3.8 27B Pi-adapted IQ3_XXS | medium | Fail | 3 of 3 (154 s) | 22, 22, 18 | 16.2, 9.8, 30.0 | 9,747 to 27,403 | 11% |
| 8 | MiniCPM-V 4.7 IQ2 with DSpark drafter | off | Fail | 3 of 3 (36 s) | 17, 22, 22 | 4.0, 1.9, 3.2 | 0 to 0 | 11% |
| 9 | MiniCPM-V 4.7 IQ2 with DSpark drafter | on | Fail | 3 of 3 (28 s) | 22, 22, 17 | 3.3, 5.2, 4.0 | 5,818 to 11,833 | 11% |
| 10 | MiniCPM-V 4.7 IQ2, bare (no drafter) | off | Fail | 3 of 3 (29 s) | 17, 22, 22 | 4.8, 4.2, 3.3 | 0 to 0 | 22% |
| 11 | gpt-oss-20b MXFP4 | high | Fail | 3 of 3 (29 s) | 22, 0, 22 | 20.8, 22.2, 18.0 | 80,230 to 119,486 | 14% |
| 12 | Qwen4-35B-A3B IQ1_M | off | Fail | 3 of 3 (39 s) | 21, 16, 17 | 15.0, 15.0, 15.0 | 0 to 0 | 30% |
| 13 | Qwen4-35B-A3B IQ1_M | low | Fail | 3 of 3 (33 s) | 0, 0, 13 | 30.0, 21.7, 30.0 | 22,840 to 146,521 | 25% |
| 14 | Qwen4-35B-A3B IQ1_M | xhigh | Fail | 3 of 3 (34 s) | 0, 0, 0 | 21.9, 21.6, 21.4 | 86,635 to 145,084 | 28% |
| 15 | Qwen4-35B-A3B IQ1_M | high | Fail | 3 of 3 (34 s) | 0, 0, 0 | 21.7, 21.9, 27.3 | 95,400 to 146,828 | 25% |
| 16 | K2-Horizon-36B Q2_K | low | Fail | 1 of 3 (439 s) | 0, —, — | 30.0, —, — | 0 to 0 | 13% |
| 17 | Xing4.0-29B IQ3_XXS | off | Fail | 0 of 3 (87 s) | —, —, — | —, —, — | — | 8% |
| 18 | Xing4.0-29B IQ3_XXS | on | Fail | 0 of 3 (78 s) | —, —, — | —, —, — | — | 9% |
| 19 | K2-Horizon-36B Q2_K | medium | Fail | 0 of 3 (539 s) | —, —, — | —, —, — | — | 17% |
| 20 | K2-Horizon-36B Q2_K | high | Fail | 0 of 3 (764 s) | —, —, — | —, —, — | — | 23% |
| 21 | Qwen4-35B-A3B OBLITERATED i1-IQ1_M (maker's template) | always thinks | Fail | 0 of 3 (39 s) | —, —, — | —, —, — | — | 33% |

## Details

- **Setup:** 24 GB M4, llama.cpp 1.1.1, bare Pi 1.8.0, pill built from the commit that makes thinking follow the registration, 65,536-token window, three runs per setting with `--min-free-pct 5`, one benchmark at a time, the Mac kept awake (no sleep in any run; recorded durations match the clock). Each setting is registered under its own name, with the thinking switch or effort in the server preset: `enable_thinking` for MiniCPM (bare, and with the DSpark drafter: `spec-type draft-dspark`, 7 draft tokens, 64k), Xing4.0 and Qwen4; `reasoning_effort` for gpt-oss and K2-Horizon (no off switch, `always_thinks`); both for Qwen4 and the Pi-adapted Qwen3.8, whose templates take an effort beside the switch (Qwen4: low, high, xhigh; Qwen3.8: low, medium, xhigh).
- **Reasoning only where the setting says:** every thinking-off setting that reached Tier 2 recorded 0 reasoning characters (MiniCPM, Pi-adapted Qwen3.8, Qwen4). Every thinking-on setting that reached Tier 2 recorded above 0, except K2-Horizon low, which reasons in its reply text. gpt-oss reasons at every effort because its template has no off switch.
- **gpt-oss medium and high** are the three-run results of the benchmark fix's verification, on the same binary and settings; low was run here. High failed in run 2 (22, 0, 22): the reasoning repeated one sentence until the 32,768-token limit.
- **Qwen4 (IQ1_M, 21.8 GB):** all four settings ran at 64k with at least 25% free memory and no Metal error, so no step-down was needed. Off reached the 15-minute cap in every run (21, 16, 17; once the same tool call 231 times in a row). With reasoning on, the reasoning looped and used the whole output budget: 0 of 22 in all but one run at low (13). Reasoning characters rose to 146,000 per run. Earlier fixed-binary runs: 32k thinking on scored 0, 0, 20; one 64k run scored 19.
- **MiniCPM and the drafter:** the first sweep ran the bare weights, which is not the catalog default, so off and on were rerun with the DSpark drafter. The drafter changes speed, not the thinking behaviour (off recorded 0 reasoning characters, on 5,818 to 11,833), but the 17/22 run seen once with bare thinking off showed up once in each drafter setting too. The drafter more than doubles decode speed (63 to 64 tok/s on pill's check against 26) and shortens Tier 2 (median 3.2 and 4.0 minutes against 4.2 and 6.8 bare).
- **Pi-adapted Qwen3.8** (LoRA on UD-IQ3_XXS with the DFlash2 drafter and a 4-bit cache, the 64k setup that passed before) passes only with thinking off. At low, medium and xhigh it reaches 22/22 in most runs, but a run at the 30-minute cap fails the setting.
- **K2-Horizon:** Tier 1's reply to the 5,897-token request took 304 to 764 s against the 300 s limit in 8 of 9 runs; the one run that passed Tier 1 hit the Tier 2 cap with no `engine.mjs`.
- **Xing4.0:** its Tier 1 Pi tool turn returned a wrong answer in all six runs at both settings (the file does not exist, or a wrong string).
- **Pi-adapted variants:** only Qwen3.8 has one in the catalog, and it is in the table. Community Pi LoRAs for Qwen4 exist on Hugging Face (not in the catalog and not scanned or run here).
- **Benchmark fix found by the sweep:** Tier 1's two direct requests sent `enable_thinking: false`, which Qwen4's template rejects (HTTP 500) beside a `reasoning_effort` in the preset. The first Qwen4 low, high and xhigh attempts failed in under three seconds for that reason alone; they were discarded and rerun after pill switched the effort off for those two requests.

## Qwen4 OBLITERATED (abliterated)

Benchmarked once, and the file I could run does not work, so there is no verdict on the abliterated weights. gguf-radar scanned mradermacher's imatrix repository on Hugging Face before download (CLEAN for i1-IQ1_M and i1-IQ1_S), `pill pull` downloaded `i1-IQ1_M` (20.6 GB, smaller than the stock IQ1_M at 21.8 GB) and its full scan after download read clean. The maker's own repository (Q4_K_M 35.5 GB, Q8_0 59.1 GB) also scanned CLEAN but has no quant that fits this Mac.

The i1-IQ1_M file carries no chat template and no end-of-sequence or beginning-of-sequence token ids, and llama.cpp warns that its tokenizer config may be incorrect. Without a template, Tier 1's tool turn made 0 tool calls in all 12 runs across four thinking settings, which in effect were one setting. I then gave it the maker's CLEAN chat template. That template always opens a thinking block and ignores `enable_thinking` and `reasoning_effort`, so off, low, high and xhigh cannot be told apart and the model was registered once, as always thinking. With it, the model ends its reply inside the thinking block with finish reason stop and no answer (a probe stopped at "But wait," after 33 tokens), so Tier 1 returned an empty reply in all 3 runs and Tier 2 never ran. Lowest free memory 33%, swap growth 0, no Metal error.

This is a result about this third-party quant, not about abliteration: no other quant of the model fits 24 GB, and a repaired file (template and token ids restored) was not tried.

Downsides of an abliterated model:

- Its safety refusals are removed on purpose, so it answers requests the stock model declines.
- Removing them can cost quality, and the stock Qwen4 already loops at this quant, so any extra loss would be hard to separate from that.
- The uploader and the quants are community-made: nothing shows what else changed in the weights, and a header scan cannot prove they match the original.

## Sources

Each setting's run folder is in pill's benchmark folder, named after its registration. The catalog records are in `internal/catalog/catalog.toml` under the 6 Dec 2026 heading.
