# llama.cpp 1.2.0 against 1.1.1 on the default model

## TLDR

**Verdict:** Good, for this model. llama.cpp 1.2.0 (build 13368) passes pill's Tier 1 and 2 gate on the default MiniCPM-V 4.7 setup in 5 of 5 runs, scoring full marks every time. The 1.1.1 build the router ran before passed 2 of 5, so the router now runs 1.2.0.

| Check | 1.2.0 (b13368) | 1.1.1 in use (build 1, commit 1579b02) |
|---|---|---|
| Tier 1 gate | pass, 5 of 5 | pass, 5 of 5 |
| Tier 2 (22 tasks, full marks needed) | 22, 22, 22, 22, 22 | 17, 17, 22, 17, 22 |
| Tier 2 gate (4 of 5 at full marks) | pass, 5 of 5 | **fail**, 2 of 5 |
| Tier 1 seconds (limit 300) | 29 to 31 | 25 to 30 |
| Tier 2 minutes per run | 2.1, 2.4, 1.4, 1.5, 1.8 | 0.9, 3.4, 2.8, 1.5, 3.0 |
| Tokens per second | 63, 69, 63, 63, 24 | 64, 68, 65, 68, 39 |
| Lowest free memory | 20% | 20% |
| Swap growth | 0 to 0.3 MB | 0 MB |

**Against the champion:** the same default setup (MiniCPM-V 4.7 IQ2, drafter on, thinking off, 64k). On 1.1.1 it scored 17 or 22 of 22 across the five runs; on 1.2.0 it scored 22 of 22 in every run.

## Details

- **Setup:** pill 0.9.0 and Pi 1.10.0 for both builds, bare Pi, default model `minicpm-v-4-7-35b-a3b-ad-iq2-xs-iq2-xxs-dspark-off-64k` (IQ2_XS with IQ2_XXS and the DSpark drafter, 7 tokens ahead), thinking off as registered, 65,536-token window, cold start per run, Tier 1 limit 300 s, Tier 2 cap 15 minutes, free-memory floor 5%. Mac: 24 GB M4, macOS 27.2.1.
- **Runs:** five per build, one command per run, each in its own scratch pill home, so the live router's models and results were not used. The two builds ran one after the other, not together.
- **Caveats:** the 1.1.1 baseline is the build the router ran (a development build, commit 1579b02), not the stable build b12977 that the earlier catalog records name. Other tasks used the machine during both sets, including a 6.5 GB job, so speed is indicative. Run 5 was the slowest in tokens per second for each build, while the Tier 2 scores held. Tier 3 was not run. One model and one comparison: the result says nothing about other models.

## Sources

- Raw results: `1.2.0` and `1.1.1` per-run records in the task's evidence folder (`b13368-results.json`, `in-use-1.1.1-results.json`), with the run logs beside them.
- Benchmark runs: `pill bench run <model> --one-run`, five commands per build.
