# Qwen4-35B-A3B Uncensored 1.8 (abliterated) GSQ-RCO IQ3_S, thinking high, 64k

## TLDR

**Verdict:** Not decided (promising; Tier 3 not run). Five cold-start runs pass the Tier 1 and Tier 2 gate: four of five reached full Tier 2 marks, which clears the 80% bar.

| Check | Result |
|---|---|
| Tier 1 gate | Pass, 5 of 5 runs (41.8 to 52.9 s against a 300 s limit) |
| Tier 2 (22 tasks; champion bar 22/22) | 22, 22, 22, 21, 22. Four of five at full marks |
| Tier 3 (7 tasks) | Not run; it is the next rung for a promising model |
| Quality | Gate passed, 4 of 5 at full marks (80% needed) |
| Time | Tier 2 minutes 5.8, 8.6, 12.4, 6.8, 4.7 (median 6.8); 24.1 tok/s mean decode |
| Memory pressure | Lowest free memory 7%; swap growth at most 497 MB |

**Against the champion:** the stock Qwen4-35B-A3B GSQ-RCO IQ3_S (`qwen4-iq3s`) scored 22/22 in five runs, 7.8 to 27.7 minutes, 25.3 tok/s, lowest free memory 8%. This build is about as fast on decode and its median Tier 2 time is shorter, but it scored 21 once.

## Details

- **Setup:** Pi 1.10.0 through pill 0.9.0, llama.cpp 1.1.1, thinking on at effort high (the same registration as `qwen4-iq3s`), 65,536-token window, free-memory floor 5%, one benchmark at a time on a 24 GB M4.
- **File:** AIMLAPI's `Qwen4-35B-A3B-Uncensored-1.8-IQ3_S-RCO-layout-control.gguf`, 28.13 GB in one file. It passed the gguf-radar scan on Hugging Face before download and in full after (CLEAN).
- **Runs:** five cold-start runs, each one command. No run hit a time cap or looped (one repeated tool call in each Tier 2 run).
- **Tier 2 miss:** run 4 scored 21 of 22. The one failed check was an invalid-input message printed as `invalid move` rather than `error: invalid move`, so it is a wording miss, not a logic failure.
- **Tier 1 detail:** the informational arithmetic answer was cut off at the 64-token reply budget in run 1, so it is not counted. The gate checks the Pi tool-calling turn, which passed in all five runs.
- **Caveats:** five runs is the minimum the gate allows; the 80% bar leaves no room for a miss. Tier 3 and the personal Tier 3 were not run.

## Sources

- Result folder: `~/.pill/benchmark/20261219T225449Z-qwen4-uncensored-iq3s-64k/` (`result.json`, one folder per run).
- Earlier stock IQ3_S record: `evals/reports/qwen4-35b-a3b-gsq-rco.md`.
