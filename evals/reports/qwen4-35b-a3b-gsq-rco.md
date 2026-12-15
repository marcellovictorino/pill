# Qwen4-35B-A3B GSQ-RCO (IQ3_XXS and IQ3_S), 64k

## TLDR

**Verdict:** Not decided (promising; Tier 3 not run). With thinking on at effort high, both ISTA-DASLab GSQ-RCO builds pass Tier 1 and 2 in all three runs (22, 22, 22). The stock IQ1_M scored 0, 0, 0 at the same setting in the thinking sweep.

| Check | Result |
|---|---|
| Tier 1 gate | Pass, 3 of 3 for both builds (IQ3_XXS 31 to 33 s, IQ3_S 33 to 43 s) |
| Tier 2 (22 tasks; champion bar 22/22) | IQ3_XXS high: 22, 22, 22. IQ3_S high: 22, 22, 22 |
| Tier 3 (7 tasks) | Not run; it is the next rung for a promising model |
| Quality | 22/22 in all 6 thinking-on runs; no tool-call loop (longest repeat 1) |
| Time | Tier 2 minutes: IQ3_XXS 17.2, 18.4, 5.8 (median 17.2); IQ3_S 7.6, 16.1, 9.9 (median 9.9); 25 to 27 tok/s for both |
| Memory pressure | Lowest free memory: IQ3_XXS 10%, IQ3_S 8%. Swap growth: IQ3_XXS 82 MB at most, IQ3_S 520 MB at most |

**Against the champion:** bare MiniCPM-V 4.7 IQ2 with thinking on also scores 22, 22, 22, but faster (median 6.8 min) and with more free memory (20%). By quality and then time, IQ3_S high ranks just below it and IQ3_XXS high below that.

## Details

- **Setup:** 24 GB M4, llama.cpp 1.1.1, bare Pi 1.8.0, 65,536-token window, three runs per setting with `--min-free-pct 5`, one benchmark at a time. pill was built from the source the thinking sweep used; its benchmark code matches this release. Each setting is registered under its own name. Thinking is set in the preset through `chat-template-kwargs` (`enable_thinking`, plus `reasoning_effort: high` for the high settings). `max_tokens` is 8192, the same as the sweep's Qwen4 settings.
- **Files:** [ISTA-DASLab/Qwen4-35B-A3B-GSQ-RCO-GGUF](https://huggingface.co/ISTA-DASLab/Qwen4-35B-A3B-GSQ-RCO-GGUF). Each build is a two-part GGUF. Part 1 holds the weights: IQ3_XXS 15.5 GB, IQ3_S 16.6 GB. Part 2 is a shared BF16 n-gram table of 41.0 GB, which is read from disk on demand. The stock bartowski IQ1_M is one 21.8 GB file, 11.5 GB of it a Q4_0 copy of the same table. Each GSQ part 1 carries the same sampling defaults as the stock file (temp 1.0, top-p 0.95, top-k 20), so the high settings differ from the sweep's only in the weights.
- **Safety scans:** gguf-radar on Hugging Face before download returned CLEAN for the whole repository. Full scans after download returned CLEAN for both part 1 files and the n-gram table, and for the stock IQ1_M downloaded again for the thinking-off test.

### Thinking off, and the model card's sampling

These settings were run to separate the weights from the sampling. Thinking off has the 15-minute Tier 2 cap. "Card sampling" means the model card's thinking-off values: temp 0.7, top-p 0.8, top-k 20, min-p 0, presence penalty 1.5. "File sampling" means the GGUF's defaults, with llama-server's min-p of 0.05.

| Setting | Result | Tier 2 scores | Tier 2 minutes | Longest repeated tool call | Lowest free |
|---|---|---|---|---|---|
| GSQ IQ3_XXS, off, file sampling | Fail | 22, 22, 20 | 12.6, 6.1, 4.5 | 1 | 9% |
| GSQ IQ3_XXS, off, card sampling | Fail | 22, 19, 20 | 10.4, 15.0, 2.0 | 6 | 9% |
| Stock IQ1_M, off, card sampling | Fail | 17, 16, 18 | 15.0, 15.0, 15.0 | 70, 25, 174 | 37% |
| Stock IQ1_M, off, file sampling (thinking sweep) | Fail | 21, 16, 17 | 15.0, 15.0, 15.0 | up to 231 | 30% |

- **The weights fix the loops; the card's sampling does not.** The stock IQ1_M looped with both samplings and reached the cap in all six runs. Neither GSQ setting looped.
- **Thinking off is not enough on GSQ.** Its misses are in `bestMove`: taking the win, blocking, the tie-break, the reply to a centre opening, and `cli --best`. With thinking on, all of those checks passed.
- **The card's sampling did no better on GSQ.** It scored 22, 19, 20, against 22, 22, 20 with file sampling. Three runs each cannot separate the two.
- An earlier attempt at the stock IQ1_M with card sampling was stopped by a signal during run 3 and recorded nothing. Run 1 of that attempt scored 16/22. The attempt was discarded and rerun, and the table shows the rerun.

### Against the earlier estimate

- **Memory:** before these runs, I estimated 3 to 8% free memory for IQ3_XXS and 0 to 4% for IQ3_S, from the stock file's 25 to 30%. The lowest measured values were 10% and 8%. Both stayed above the 5% floor and passed the swap limit (4,096 MB).
- **Loops:** the earlier analysis said only the weights or the sampling could plausibly cause the reasoning loops. The runs point to the weights: reasoning fell from 95,400 to 146,828 characters per Tier 2 run on the stock IQ1_M at high to 8,965 to 39,678 on GSQ IQ3_XXS.

### Speed, drafter and the multi-token-prediction head

- **Bare runs.** Both passing builds ran with no draft model: neither registration declares one, and none of the 20 llama-server instances that served them carried a draft or speculative-decoding argument.
- **Decode speed** (Tier 1, median of three): IQ3_XXS high 26.3 tok/s (26.55, 26.30, 25.95), IQ3_S high 25.3 tok/s (25.11, 25.43, 25.34). Prompt speed is not recorded as a rate.
- **MTP head.** The official Qwen4-35B-A3B card lists one built-in multi-token-prediction layer, and the GSQ-RCO files carry it. No separate drafter (DFlash, EAGLE3 or DSpark) exists for Qwen4 as far as a search found. llama.cpp 1.1.1 lists `draft-mtp` and has Qwen4 MTP code. The GSQ-RCO card reports 42 to 76% of drafted tokens accepted and 0.9 to 1.5x speed on an H200 with greedy decoding, from three prompts. Speed on this Mac with `--spec-type draft-mtp` is not measured; the files here predate the maker's 7 December patch of the MTP layer. A 1.0 to 1.3x gain is an estimate only.
- **Stock IQ1_M.** Its file was removed from this machine after the sweep; repeating those runs needs a fresh download.

### What pill would need for this build

`pill pull` refuses split GGUFs, so these files were downloaded by hand with Hugging Face's sha256 checked and registered locally. Part 2 sits beside part 1 under the name `…-00002-of-00002.gguf` (a link to the shared table), and llama.cpp loads it automatically. For a catalog entry, pill would need:

- `pill pull` to download every part and check each part's sha256.
- The scan gate to cover every part, not only the model file and the drafter. Today, an unscanned part 2 would load without any check.
- `pill ls` to list part 2 as part of its model, not as a separate unscanned model.
- `pill rm` to delete every part, but keep a part that another registration still uses. The two builds here share one 41 GB table.

### Caveats

- Not tried: `--lazy-mode on`, the smaller Q8_0 n-gram table (21.8 GB), `--reasoning on` instead of `chat-template-kwargs`, effort low or xhigh on GSQ, and the 12.9 GB IQ2_S build.
- Tier 2 times vary widely between runs: 5.8 to 18.4 minutes for IQ3_XXS at high. With three runs, the medians are a rough ranking.
- The 8% free memory with IQ3_S leaves little margin while other apps are open.

## Five-run Tier 2 for IQ3_S under the current gate, 15 December 2026

**Verdict:** IQ3_S at effort high passes the current gate with 5 of 5 runs, so it goes into `pill catalog` as `qwen4-iq3s`.

| Run | Tier 1 | Tier 2 | Tier 2 minutes | Lowest free memory | Swap growth | Decode (tok/s) |
|---|---|---|---|---|---|---|
| 1 | Pass, 41 s | 22/22 | 13.8 | 8% | 629 MB | 27.1 |
| 2 | Pass, 33 s | 22/22 | 13.7 | 8% | 0 MB | 26.8 |
| 3 | Pass, 34 s | 22/22 | 27.7 | 8% | 386 MB | 26.8 |
| 4 | Pass, 34 s | 22/22 | 7.8 | 8% | 0 MB | 25.3 |
| 5 | Pass, 34 s | 22/22 | 8.6 | 8% | 641 MB | 27.1 |

- **Setup:** 24 GB M4, llama.cpp 1.1.1, bare Pi 1.10.0, pill built from source (the split-GGUF support and `--one-run`), `pill bench run qwen4-iq3s --one-run --min-free-pct 5` repeated five times, one cold start each, thinking on at effort high, 65,536-token window, 30-minute Tier 2 cap. Nothing else was benchmarked at the same time.
- **File:** pulled through the new catalog entry. Part 1 is the current Hugging Face file, which carries the maker's 7 December MTP-layer update; part 2 is the shared BF16 n-gram table. gguf-radar 0.1.9 scanned both parts CLEAN on Hugging Face before the download and in full after it.
- **Reasoning:** 18,000 to 59,000 characters per Tier 2 run, as the registration declares. Run 3 took 27.7 minutes, inside the cap.
- **Tier 3:** the five-run scores in `tier3-qwen4-repeat.md` were taken on the file from before the MTP-layer update. llama.cpp loads that layer only with the MTP options, which this setup does not use, so those scores carry over.
- **A discarded attempt:** an earlier series used pill's default 10% floor and overlapped a test suite on the same Mac; its one run failed the 10% floor at 8% with 7.6 GB of swap growth. It was discarded and the series above started fresh.

## Sources

Each setting's run folder is in pill's benchmark folder, named after its registration: `qwen4-gsq-iq3xxs-high-64k`, `qwen4-gsq-iq3s-high-64k`, `qwen4-gsq-iq3xxs-off-64k`, `qwen4-gsq-iq3xxs-off-cardsampling-64k` and `qwen4-35b-a3b-iq1-m-off-cardsampling-64k`. The stock IQ1_M thinking settings are in `thinking-sweep.md`.
