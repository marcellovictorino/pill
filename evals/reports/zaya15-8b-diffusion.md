# ZAYA1.5-8B-Diffusion Q8_0 (autoregressive in llama.cpp), 64k

## TLDR

**Verdict:** Not a good model on this gate, for both thinking settings. Tier 1 passes in 10 to 21 s, but no setting passed Tier 2 in all three runs: thinking off scored 22, 21, 19 and thinking on scored 22, 18, 22. Five more thinking-on runs passed Tier 2 in 2 of 5, under the 80% rule (4 of 5), and 13 of all 14 Tier 2 runs only stopped at the time cap. Tier 3 with thinking on averaged 29 (see the update below). No drafter or MTP is usable: the model's own diffusion draft heads have no GGUF, and the one shared-tokenizer candidate (Gemma-3-270M) is rejected by llama.cpp at load.

| Check | Result |
|---|---|
| Tier 1 gate | Thinking off: 3 of 3 (10 to 11 s). Thinking on: 3 of 3 (11 to 16 s), then 5 of 5 (21 s). Limit 300 s |
| Tier 2 (22 tasks; champion bar 22/22) | Off: 22, 21, 19 (all three at the 15-min cap). On: 22, 18, 22 (22/22 runs at the 30-min cap; the 18 stopped at 10.4 min with no `cli.mjs`); five more: 21, 22, 22, 21, 18, all at the cap (2 of 5) |
| Tier 3 (7 tasks) | Thinking on, three runs per task: mean 29 (Qwen4-35B-A3B GSQ-RCO IQ3_S 92, default 85); 19 of 21 runs at the cap |
| Quality | 22/22 in 7 of 14 runs (6 of them with thinking on), but only at the cap |
| Time | 32 to 39 tok/s on pill's speed check. Tier 2 reached the cap in 13 of 14 runs, even at 22/22 |
| Memory pressure | Lowest free 18%, swap growth 0 MB in every run |

**Against the champion:** MiniCPM-V 4.7 IQ2 with the DSpark drafter (default) decodes at a similar speed (34.6 tok/s on its recorded run). ZAYA can build the task (22/22 in 7 of 14 runs) but rarely stops on its own, so it cannot hold the gate's time cap.

**Recommended next step:** keep the current default and do not spend more nights on this file; the five-run and Tier 3 update confirms it. Re-test once llama.cpp supports the model's self-speculative diffusion decoding (the vendor's card says up to 2.1x on a single request), and run a bare Tier 2 with thinking on at that point. A smaller quant would not help: the misses are logic slips and runs that never end, not memory.

## Details

- **Setup:** pill 0.8.0, llama.cpp 1.1.1 (commit 1579b02, 4 Dec; Zaya1 support merged upstream on 18 Nov), Pi 1.9.0, bare Pi, 24 GB M4, 65,536-token window, q8_0 cache, cold start per run, gate Tier 1 300 s, Tier 2 15 min (30 min with thinking on), free-memory floor 5%. Sampling from the model card: temp 0.6, top-p 0.95. Run on 11 to 12 Dec overnight, one model at a time, nothing else loading a model (82% free at the start).
- **File:** Zyphra's own `Zaya1.5-8B-Diffusion-Q8_0.gguf` (9.5 GB, sha256 d61d605d…3fcff, matching Hugging Face's published value), gguf-radar CLEAN (remote scan before download, full scan after). Chosen as the largest published quant that fits 24 GB with 64k context; BF16 (17.8 GB) does not fit. Q4_K_M, Q5_K_M and Q6_K were not tested.
- **Model:** 8.84B parameters, 1.29B active (top-1 of 16 experts, 40 layers), 131k context, Apache 2.0. It is a self-speculative diffusion model, but the GGUF runs it autoregressively, so none of the vendor's speed-up applies here.
- **Thinking switch works:** reasoning characters were 0 in every thinking-off run and 62,660 to 147,958 per thinking-on run.
- **Per run (Tier 2 score, minutes):**

| Setting | Run 1 | Run 2 | Run 3 |
|---|---|---|---|
| Thinking off (15-min cap) | 22 (15.0) | 21 (15.0; `bestMove blocks` returned 5, wanted 2) | 19 (15.0; `bestMove` returned -1 three ways) |
| Thinking on (30-min cap) | 22 (30.0) | 18 (10.4; `cli.mjs` missing) | 22 (30.0) |
| Thinking on, drafter arm (see below) | 20 (30.0; diagonal win and draw detection wrong) | 22 (30.0) | 22 (30.0) |

- **Drafter and MTP:** there is no MTP head. The model's draft heads (`draft-heads.safetensors`, a "dspark_markov" head, 1.3 GB) exist only as safetensors for vLLM; Zyphra's GGUF card says diffusion decoding is not supported in its llama.cpp. As a stand-in, Gemma-3-270M-it Q8_0 (ggml-org, 0.3 GB, gguf-radar CLEAN) was registered with `draft-simple`, 4 tokens ahead, because ZAYA's tokenizer is Gemma-based. llama.cpp refused the pair at load (`draft model vocab type must match target model`: Gemma is a SentencePiece vocabulary, ZAYA's is BPE) and then served the target alone. That arm therefore measured the same setup as plain thinking on a second time (36 to 39 tok/s, the same as without a drafter), which is why its three runs are listed as extra evidence for the thinking-on row, not as a drafter result. No speed A/B was possible.
- **Why Tier 2 failed:** with thinking on, four of six runs reached 22/22 and five of six ran to the cap; with thinking off all three ran to the cap and two lost points on `bestMove`. Not examined: transcripts for why the agent does not finish after passing its own tests.
- **Caveats:** one quant, one machine, three runs per setting (eight with thinking on, after the update below). The model's own agentic evals (61.1% SWE-bench Verified) were run with thinking forced on in vLLM and the vendor's harness, not this one. A newer llama.cpp with diffusion decoding could change both speed and the number of tokens per run.

## Update: five Tier 2 runs and Tier 3 with thinking on, 12-13 Dec

The thinking-on registration ran Tier 2 five more times and Tier 3 three times per task, to measure a pass rate rather than a single verdict. Same file, llama.cpp 1.1.1, Pi 1.9.0, bare Pi, 64k window, Tier 2 cap 30 minutes, free-memory floor 5%, in a scratch pill home.

- **Tier 2:** 21, 22, 22, 21, 18 of 22; every run reached the 30-minute cap, so the two 22s pass and the rest fail. That is 2 of 5 (40%), under the 80% rule (4 of 5); with the six earlier thinking-on runs it is 6 of 11. The misses differ each time: draw detection returned nulls, `bestMove blocks` returned 6 (wanted 2), and `cli.mjs` threw `ReferenceError: moves is not defined`, failing four CLI checks. Tier 1 passed in 5 of 5 (21 s), lowest free memory 18%, swap growth 0, 32 to 38 tok/s.
- **Tier 3**, three runs per task (landing pages on checks only, no judge):

| Task | Mean of three |
|---|---|
| go-notes | 38 |
| py-clean | 23 |
| py-insight | 15 |
| web-kanban | 2 |
| landing Mars | 60 |
| landing nursery | 30 |
| landing tax | 33 |
| **Mean** | **29** |

- Qwen4-35B-A3B GSQ-RCO IQ3_S scored 92 and the default 85 on the same seven tasks. 19 of the 21 ZAYA runs hit the time cap, so running to the cap is its consistent weakness, on both tiers.

## Sources

Raw runs of 11-12 Dec: `~/.pill/benchmark/20261211T221505Z-zaya1-5-8b-diffusion-q8-0-think-64k`, `…T232659Z-…-off-64k`, `20261212T001305Z-…-think-gemma270m-64k` (not committed). The 12-13 Dec runs were not kept; the figures above are their record. Model: Zyphra/ZAYA1.5-8B-Diffusion and its GGUF repo on Hugging Face. Upstream support: ggml-org/llama.cpp pull request 32071.
