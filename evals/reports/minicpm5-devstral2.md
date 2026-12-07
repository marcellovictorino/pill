# MiniCPM5-15B-A2.5B Q4_K_M and Devstral Small 2 24B UD-Q3_K_XL, 64k

## TLDR

**Verdict:** Not a good model, for all three settings. None passed Tier 2 in all three runs, so Tier 3 was not run. MiniCPM5 with thinking on came closest (22, 21, 20 of 22); Devstral Small 2 now passes Tier 1 but is too slow at 5 tok/s to finish Tier 2 inside the cap.

| Check | Result |
|---|---|
| Tier 1 gate | MiniCPM5 off: 3 of 3 (17-22 s). MiniCPM5 on: 3 of 3 (17-18 s). Devstral2: 3 of 3 (137-146 s, limit 300 s) |
| Tier 2 (22 tasks; champion bar 22/22) | MiniCPM5 off: 20, 20, 5. MiniCPM5 on: 22, 21, 20. Devstral2: 22, 20, 3 |
| Tier 3 (7 tasks) | Not run: no setting passed Tier 2 |
| Quality | Best single setting: MiniCPM5 on, 1 of 3 runs at 22/22 |
| Time | MiniCPM5 off: 15.0 min (cap) in every run, 43 tok/s. MiniCPM5 on: 5.2, 22.1, 13.6 min, 42 tok/s. Devstral2: 15.0 min (cap) in every run, 5 tok/s |
| Memory pressure | MiniCPM5: lowest free 37% (off) and 41% (on), swap growth 0 MB. Devstral2: lowest free 6%, swap growth up to 940 MB |

**Against the champion:** bare MiniCPM-V 4.7 IQ2 with thinking on passed this gate at 22, 22, 22 in 5.5 to 8.0 min (26 tok/s), and the Pi-adapted Qwen3.8 27B with thinking off passed at 22, 22, 22 in 2.7 to 15.0 min (`thinking-sweep.md`). MiniCPM5 is faster per token (42-43 tok/s) but less reliable.

## Details

- **Setup:** pill 0.8.0, llama.cpp 1.1.1 (build 12977; MiniCPM5 needs b12847 or later), Pi 1.8.0, bare Pi, 24 GB M4, 65,536-token window, q8_0 cache, cold start per run, gate Tier 1 300 s, Tier 2 15 min (30 min with thinking on), free-memory floor 5%. Files: MiniCPM5-15B-A2.5B-Q4_K_M (9.1 GB, openbmb) and Devstral-Small-2-24B-Instruct-2512-UD-Q3_K_XL (11.9 GB, unsloth); sha256 matched the published values and gguf-radar scanned both clean, remotely before download and in full after. Run on 7 Dec, one model at a time, with no other benchmark running.
- **Sampling:** MiniCPM5 off: temp 0.7, top-p 0.8, top-k 20, min-p 0, presence penalty 1.5, `enable_thinking` false. MiniCPM5 on: temp 1.0, top-p 0.95, min-p 0, `enable_thinking` true. Devstral2: temp 0.15, min-p 0 (no thinking mode).
- **Thinking switch works:** reasoning characters were 0 in every MiniCPM5-off run and 17,705, 46,448 and 28,816 in the three thinking-on runs; Devstral2 recorded 0.
- **MiniCPM5 off:** all three runs hit the 15-minute cap. Runs 1 and 2 scored 20/22 (run 1 missed draw detection and the bestMove tie-break; run 2 missed the bestMove winning move and the CLI's `--best` output). Run 2 repeated one tool call 128 times in a row. Run 3 scored 5/22: `render` was undefined and the move logic overflowed the stack.
- **MiniCPM5 on:** run 1 scored 22/22 in 5.2 min. Run 2 scored 21/22 in 22.1 min (`winner: null` where `winner: none` was expected). Run 3 scored 20/22 in 13.6 min (bestMove picked 5, not 2).
- **Devstral2:** run 1 reached 22/22 exactly at the cap with 940 MB of swap growth; run 2 scored 20/22; run 3 scored 3/22 and repeated one tool call 91 times. At 5 tok/s Tier 2 cannot finish inside 15 minutes. October's Tier 1 failure (130-143 s against a 60 s limit) no longer applies at 300 s.
- **q4_0 fallback not needed:** the plan reruns Devstral2 with a q4_0 cache only if it fails to load, drops under 5% free or swaps more than 4,096 MB. It loaded, the lowest free memory was 6% and swap growth was 940 MB at most, so `devstral2-kv4` was not run.
- **DSpark drafter not run:** the drafter run applies to MiniCPM5 settings that pass; none did.
- **Why MiniCPM5 scored below the champion (from the run transcripts).** With thinking off, none of the three runs ended on its own and each got stuck within about two minutes: run 1 rewrote a correct minimax and chased its own wrong self-test, run 2 sent one invalid test command 128 times, run 3 rewrote `engine.mjs` 14 times while the error was in `cli.mjs`. Sampling matched the model card in both modes, no tool call was malformed, memory stayed at 37 to 41% free, and the thinking switch worked. During Tier 2 it decoded at a median of 23 to 27 tok/s, not the 43 tok/s of the short Tier 1 check, and wrote 3 to 4 times more output tokens than the champion with thinking off. Both models are mixture-of-experts: MiniCPM5 has 15B parameters (2.5B active) against the champion's 35B (3B active), and its imatrix used 92 calibration chunks against 9,354. The smaller model is the likely main cause; this is an inference, not a measurement. Not checked: whether Pi returns earlier thinking between turns, which the model card recommends.
- **Higher quant:** Q8_0 (about 8.5 bits per weight against about 4.9 for Q4_K_M) is the only larger published quant; it was not tested in this report.
- **Caveats:** three runs per setting; MiniCPM5's 22/22 run shows the model can build the task, but not reliably. A different quant or a newer llama.cpp could change the result; Devstral at a smaller quant or with a drafter might close the time gap.

## Q8_0 retest (8 Dec)

**Verdict:** Q8_0 with thinking on is **promising**: 22/22 in all three runs (7.9, 26.4 and 23.2 min; Q4_K_M scored 22, 21, 20). Thinking off still fails: 19, 16 and 15 of 22, every run at the 15-minute cap. Tier 3 was not started; it waits for a go.

| Check | Q8_0 thinking off | Q8_0 thinking on | Q4_K_M off / on (above) |
|---|---|---|---|
| File | MiniCPM5-15B-A2.5B-Q8_0 (16.0 GB, openbmb), gguf-radar clean before and after download | same file | 9.1 GB |
| Tier 1 gate | 3 of 3 (17-35 s) | 3 of 3 (18 s) | 17-22 s / 17-18 s |
| Tier 2 (22 tasks) | 19, 16, 15; all at the 15.0 min cap | 22, 22, 22 in 7.9, 26.4, 23.2 min | 20, 20, 5 / 22, 21, 20 |
| Decode speed | 26 tok/s | 25 tok/s | 43 / 42 tok/s |
| Lowest free memory | 7% | 7% | 37% / 41% |
| Swap growth | 1879, 0, 81 MB | 0 MB | 0 MB |

- **Setup:** same as above (pill 0.8.0, llama.cpp 1.1.1, Pi 1.8.0, 64k, bare Pi, 24 GB M4, Tier 1 300 s, Tier 2 cap 15 min off and 30 min on, floor 5%), same sampling as the Q4_K_M settings (`minicpm5-q8`, `minicpm5-q8-think` in `models.toml`). Run on 7 Dec, one setting at a time, with no other benchmark running; the router still held Devstral Small 2 (11.9 GB) from the earlier run, which counts against free memory.
- **Thinking off:** all three runs hit the cap with one tool call repeated 126, 233 and 117 times in a row. Failed checks were bestMove blocking and the corner reply, plus the CLI's `winner: none` label in run 1.
- **Thinking on:** every run finished by itself and scored full marks. The two slow runs (26.4 and 23.2 min) are inside the 30-minute cap but near the Tier 2 bar for time; reasoning used 20,487, 63,031 and 59,402 characters.
- **Cost of Q8_0:** decode speed dropped from 42-43 to 25-26 tok/s and the lowest free memory from 37-41% to 7%, above the 5% floor but below the 10% of the default gate, so the pass holds under the 5% floor only. Part of that is the Devstral Small 2 model still resident on the router, not the file alone; free memory with nothing else loaded was not measured.
- **Caveats:** three runs per setting. The Tier 2 task has one verifier; Tier 3 will show whether the pass holds on harder work.

## Sources

- Full runs: `~/.pill/benchmark/20261207T124050Z-minicpm5`, `20261207T132721Z-minicpm5-think` and `20261207T140938Z-devstral2`; Q8_0: `20261207T215150Z-minicpm5-q8` and `20261207T223833Z-minicpm5-q8-think` (`result.json` per run).
- Related: `thinking-sweep.md` (champion comparison), `tried-and-rejected.md` (October Devstral runs).
