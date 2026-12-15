# Tier 2 five-run re-trial of models that failed Tier 2 before, 13–14 December 2026

## TLDR

**Verdict:** two models pass the new rule (Tier 2 in at least 4 of 5 runs, Tier 1 and the memory floor in every run): Gemma 4 26B UD-Q3_K_XL (5 of 5) and Qwen3.6 35B-A3B UD-Q3_K_S at 32k (5 of 5). Qwen3.8 27B UD-IQ3_XXS with MTP at 32k passes too, with 4 of 5. Arete-27B IQ4_XS (3 of 5) and Qwen3.6 35B-A3B UD-IQ2_M (3 of 5) fail. None is adopted yet: Tier 3 has not been run on any of them, and the default stays MiniCPM.

| Model | Runs passed | Tier 2 scores by run | Tier 1 | Verdict |
|---|---|---|---|---|
| Gemma 4 26B UD-Q3_K_XL, 64k | 5 of 5 | 22, 22, 22, 22, 22 | 28–51 s | Passed; Tier 3 run on 15 December (see [the Tier 3 report](gemma4-26b-q3kxl-tier3.md)) |
| Qwen3.6 35B-A3B UD-Q3_K_S, 32k | 5 of 5 | 22, 22, 22, 22, 22 | 24–32 s | Passed; Tier 3 run, see [the Qwen3.6 report](qwen36-35b-a3b-ud-q3ks.md) |
| Qwen3.8 27B UD-IQ3_XXS, MTP head, 32k | 4 of 5 | 22, 22, 22, 22, 19 (cap) | 154–160 s | Passed; Tier 3 run, see [the Qwen3.8 report](qwen38-27b.md) |
| Arete-27B IQ4_XS, 32k | 3 of 5 | 22, 18, 20, 22, 22 | 157–187 s | Failed |
| Qwen3.6 35B-A3B UD-IQ2_M, 64k | 3 of 5 | 20 (cap), 21, 22, 22, 22 | 24–30 s | Failed |

**Quality:** the passing runs were 22/22 every time. Arete and Qwen3.6 UD-IQ2_M each lost checks in some runs, and the Qwen3.8 MTP model reached its cap once with 19/22.
**Time:** Tier 1 passed in every run (the limit is 300 s). Tier 2 runs at the cap still count as passes when they score full marks, so Gemma's slowest run took 30.0 minutes (thinking on), and the 32k Qwen3.6 Q3_K_S took 15.0 minutes at the cap in its slowest run.
**Memory:** lowest free memory was 8–25%, against the 5% floor. Arete grew swap by 3.9 GB and Qwen3.6 Q3_K_S by 0.5 GB; the other models grew swap by 0.4 GB or less.

## Setup

- Machine: Apple M4, 24 GB, macOS 27.2, llama.cpp 1.1.1 (build 12977), pill 0.8.0 built from this branch at f74eb96.
- Gate: Tier 1 limit 300 s, Tier 2 cap 15 minutes (30 for thinking on), free memory floor 5%, five cold-start runs each, pass at 4 of 5.
- Pi 1.9.0. Each model was benched alone, one at a time, after a clean gguf-radar scan.
- Thinking: Gemma 4 is registered with reasoning on and reasoned in Tier 2. Qwen3.8 MTP is registered with thinking off and produced no reasoning. Qwen3.6 UD-IQ2_M and UD-Q3_K_S are registered with thinking off but reasoned in Tier 2 (about 9,000 and 21,000 reasoning characters in the summary, and pill warned about this). Their passes therefore include reasoning that the registration does not declare. Read them with that caveat.

## Strong points

- **Gemma 4 26B UD-Q3_K_XL:** 22/22 in all five runs, with swap growth of 0.4 GB and decode at 19 tokens a second.
- **Qwen3.6 35B-A3B UD-Q3_K_S at 32k:** 22/22 in all five runs and Tier 1 at 24–32 s. Its earlier 2-of-3 record (build 12110, 8 November) did not repeat on build 12977.
- **Qwen3.8 27B with MTP at 32k:** four clean 22/22 runs before the one cap miss, with no swap growth and 13 tokens a second.

## Weak points

- **Arete-27B IQ4_XS:** Tier 1 at 157–187 s, 4 tokens a second, swap up 3.9 GB, minimum free memory 8%. Runs scored 22, 18, 20, 22 and 22; the two misses were 18/22 and 20/22.
- **Qwen3.6 35B-A3B UD-IQ2_M:** run 1 scored 20/22 at the 15-minute cap, and runs 2 to 5 scored 21, 22, 22 and 22. It passed 3 of 5 on this build, a steadier result than the 0/22 runs seen on earlier builds, but still short.
- **Qwen3.8 27B with MTP:** run 5 hit the cap at 19/22, which is the only miss that kept it at 4 of 5 and not 5 of 5.

## Recommended use

- Good fit: Gemma 4 26B UD-Q3_K_XL and Qwen3.6 35B-A3B UD-Q3_K_S are candidates for Tier 3 on this Mac, after the thinking setting of Qwen3.6 is settled.
- Poor fit: Arete-27B IQ4_XS on 24 GB (swap growth and decode speed).

## Caveats

- Five runs per model, one task (the 22-task Tier 2). Tier 3 is not run on any of them, so none is a recommendation yet.
- Qwen3.6 models are registered with thinking off but reasoned during Tier 2. Settle that registration before reading their pass as a thinking-off result.
- Gemma 4 26B UD-Q3_K_XL is registered with thinking on, so its runs took up to 30 minutes.
- The memory floor used is 5%. The repository's AGENTS.md still states a 10% floor, so these results should be read against 5%.
- Free memory and swap are system-wide readings taken while other apps were open.
