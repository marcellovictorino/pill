# Meta Muse Glimmer 1.5 30B, UD-Q4_K_XL, 64k, thinking on at low effort

## TLDR

**Verdict:** Not decided. It passes Tier 1 and Tier 2 on this Mac, so it is promising. Tier 3 (run later, on llama.cpp build 13368) scored 96 to 100 on six of seven tasks; the other effort levels are compared in [`muse-glimmer-1-5-30b-thinking-levels.md`](muse-glimmer-1-5-30b-thinking-levels.md).

| Check | Result |
|---|---|
| Tier 1 gate | Pass, 5 of 5 runs: 164, 152, 145, 150 and 141 s against the 300 s limit |
| Tier 2 (22 tasks; champion bar 22/22) | 22, 22, 22, 22, 22 (five runs, all full marks) |
| Tier 3 (7 tasks) | Run later, see [thinking levels](muse-glimmer-1-5-30b-thinking-levels.md): 100, 100, 0, 100, 96, 96, 100 |
| Quality | 22/22 in five of five runs; no repeated tool-call loops |
| Time | Tier 2 median 6.5 minutes per run (5.5 to 6.8); decode about 5 tokens per second |
| Memory pressure | Lowest free memory 8% in three runs, 11% and 13% in the other two (floor 5%); swap growth 0 MB in four runs and 266 MB in one (limit 4096 MB) |

**Against the champion:** MiniCPM-V 4.7 IQ2 with the DSpark drafter (the default) scored 22/22 in every Tier 2 run, with a median of 252 s in the earlier gate batch. Muse 1.5 takes about 6.5 minutes on the same task, with no drafter.

## Details

- **Setup:** pill 0.9.0 with `pill bench run` (bare Pi 1.10.0, no extensions), llama.cpp 1.1.1 (build 12977, the release pill pins), 64k context, no drafter. Model: `unsloth/Muse-Glimmer-1.5-30B-GGUF`, file `UD-Q4_K_XL`, 15.7 GB. 24 GB M4.
- **Thinking:** Muse 1.5's chat template has no `enable_thinking` switch; its reasoning is set by `reasoning_effort` (default `xhigh`). Registered with `reasoning_effort` `low` and `always_thinks`, so Tier 1 keeps the low effort and gets its full 16384-token budget. Sampling as Meta's card: temperature 1.0, top-p 0.95, top-k 64.
- **Quant choice:** the highest-bit quant that passed the 5% free-memory floor on this machine. `UD-Q3_K_XL` (14.1 GB) also passed one run (Tier 1 137 s, Tier 2 22/22, lowest free 13%) and was ruled out for the higher-bit file. Files of about 19 GB and up (`UD-Q5_K_M` and larger) were ruled out by memory arithmetic and were not downloaded: `UD-Q4_K_XL` left about 3 points (roughly 0.7 GB) above the floor, and a 19 GB file needs about 3.5 GB more.
- **Runs:** five cold-start runs, one command each, 19 to 20 December, on a Mac with other local-model work running beside it between runs. Each run's Tier 2 took 5.5 to 6.8 minutes (30-minute cap). The first run was the probe.
- **Caveats:** the runtime is pill's pinned llama.cpp 1.1.1; the Homebrew build 1.2.0 (build 13368) was not tested. Thinking is reduced, not off, so a thinking-off setting may differ. Only Tier 1 and 2 were measured; Tier 3 would show weaknesses that the 22-task Tier 2 cannot. The 1.0 notes used `reasoning_strength`; 1.5 uses `reasoning_effort`.

## Sources

Raw run folders are kept in pill's benchmark folder and are not committed: the five `UD-Q4_K_XL` runs (series dated 19 December 2026) and one `UD-Q3_K_XL` run on the same settings. Comparison: [`summary.md`](summary.md). Muse 1.0 for method: [`muse-glimmer-30b.md`](muse-glimmer-30b.md).
