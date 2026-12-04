# Qwen3.8 27B pi-adapted LoRA on UD-IQ3_XXS (10.9 GB), 32k context, thinking off

## TLDR

**Verdict:** A slow pass under the gate of 300 s for Tier 1 and full marks at the Tier 2 cap (never the default), and the best Tier 3 profile of any local model tested here. With the base
model's MTP head added, one Tier 3 run beat MiniCPM's six-run median on 5 of 7 tasks (Go 100, cleaning 100, insight
53, Kanban 95, Mars 100). Tier 1 still takes 143–157 s against the 60 s default, whatever the batch size, context or
MTP setting, and Tier 3 tasks take 1.2 to 5.5 times as long as MiniCPM's. MiniCPM stays the default.

**Bare runs (19-20 Nov, three runs each, no personal setup):** Tier 2 scored 22/22 in all three runs, each stopped at the 30-minute cap, with Tier 1 at 142-157 s, 6.5 tok/s, at least 15% free memory and swap up 0 to 0.55 GB. Tier 3 medians: Go 90, cleaning 96, insight 0 (all three runs hit the task's 40-minute cap), Kanban 100, nursery 94, Mars 96, tax 96. The Tier 3 MTP setting of these runs is not recorded.

| Check | Result |
|---|---|
| Tier 1 gate | Fail at the default 60 s: 146, 138 and 146 s, 3 of 3 runs passed only the relaxed 300 s limit |
| Tier 2 (22 tasks; champion bar 22/22) | 22, 22, 22 (relaxed 30-minute cap, no MTP) |
| Tier 3 (7 tasks, with MTP) | One run: Go 100, cleaning 100, insight 53 (timeout), Kanban 95, nursery 54, Mars 100, tax 96 |
| Quality | Ahead of MiniCPM's median on 5 of 7 tasks, behind on nursery (54 vs 93) and tax (96 vs 98); single run |
| Time | Tier 3 15–34 min per task, insight at its 40-min cap; decode 12.4–13.6 tok/s with MTP, 6.5 without |
| Memory pressure | Tier 3 minimum free memory 12–16%; swap up 0.87 GB on cleaning, 0.16 GB on Go, 0 elsewhere |

**Against the champion:** MiniCPM-V 4.7 IQ2 passes the default gate on this machine (Tier 1 under 60 s, 22/22 in about
5 minutes, about 28 tok/s) and its Tier 3 medians are Go 88, cleaning 90.5, insight 40, Kanban 90, nursery 93, Mars 95,
tax 98 in 3.5–22 minutes per task.

**64k with a 4-bit cache (2–4 December, three runs per arm):** with z-lab's DFlash2 drafter the setup passes 3 of 3 runs
(Tier 1 148–160 s, Tier 2 22/22 at the 15-minute cap each time, lowest free memory 8%, swap up at most 3.4 GB). Its three
Tier 3 runs have medians of Go 100, cleaning 100, insight 0 (every run timed out), Kanban 98, nursery 100, Mars 100 and
tax 97: ahead of MiniCPM's medians on 5 of 7, behind on insight and by one point on tax, and 9.5 to 25.4 minutes per task on average. DFlash2 reaches 24 tok/s on pill's short decode check
but about 10.6 across agent replies (40% of drafts accepted). With the MTP head instead the setup fails: one Tier 2 run
wrote a plan for 15 minutes without calling a tool (0/22) and one never finished Tier 1's tool turn. MiniCPM stays the
default. See [the 64k section](#64k-with-a-4-bit-cache-dflash2-drafter-against-the-mtp-head).

## Details

- **Model:** [harness-hub/Qwen3.8-27B-pi-adapted](https://huggingface.co/harness-hub/Qwen3.8-27B-pi-adapted), a LoRA
  (r 32, alpha 64, all attention and MLP projections) trained with reinforcement learning to drive the Pi coding agent,
  released 16 November 2026. Its card reports Terminal-Bench 2.1 39.5% to 55.8% and 55–62% fewer tool calls under Pi.
  The F16 GGUF adapter (`Qwen3.8-27B-pi-lora-F16.gguf`, 319 MB, from `harness-hub/Qwen3.8-27B-pi-adapted-GGUF`) is
  loaded at runtime on a GGUF of the base model; there is no merged GGUF.
- **Setup:** Pi 1.5.2, thinking off (as the adapter was trained), 32k context, no MTP, llama.cpp build 12359, pill 0.6.0,
  24 GB M4. Unsloth `Qwen3.8-27B-UD-IQ3_XXS.gguf` as the base, with the adapter in the model's preset:

  ```toml
  [model.preset]
    chat-template-kwargs = '{"enable_thinking":false}'
    lora = "~/.pill/adapters/Qwen3.8-27B-pi-lora-F16.gguf"   # full path in models.toml
  ```

  The same greedy request gave a different answer with the adapter's scale set to 0, so the adapter was active.
- **Why IQ3_XXS:** UD-IQ4_XS (14.3 GB) plus the adapter loaded, but left 10–11% free and pushed swap from 0.7 to 6.2 GB
  while other apps were open, so it was not benchmarked. The card notes that lower-bit bases drift further from the
  trained behaviour; the results above are therefore a lower bound for the adapter.
- **Runs:** 18 November 2026, three cold runs at the relaxed gate (300 s, 30 min, memory floor 7%). Run 2 reached 22/22
  but was still working at the 30-minute cap (39 tool calls). No run repeated a tool call in a loop. The Tier 1 answer
  (informational) was right in run 1, a bare `2` in run 2 and unfinished in run 3.
- **Against the base model:** the base UD-IQ3_XXS without the adapter scored 22, 22 and 20 (two at the cap) on 25 October;
  the base UD-IQ4_XS and Dynamic 3.1 quants never scored 22/22 in every run and used 52–97 tool calls. Tier 1 is the
  same, as expected: the adapter does not change the dense model's prompt processing.
- **Caveats:** three Tier 2 runs, one setup; the base comparisons ran on other days and builds.

## Speed probe: batch size, context and MTP

Tier 1 is one 7,364-token request from a cold start. Each setup below was measured once cold and once warm (cache
bypassed with a unique prefix), then on decode: 128 forced tokens and a 300-token Go answer. 19 November 2026,
build 12359, 24 GB M4, nothing else loaded.

| Setup (all with the adapter) | Cold s | Warm s | Prompt tok/s | Decode tok/s | Drafts accepted | Min free |
|---|---|---|---|---|---|---|
| ubatch 512 (default), 32k | 146.7 | 140.5 | 53 | 6.5 | – | 18% |
| ubatch 1024, 32k | 143.2 | 149.2 | 52 | 6.5 | – | not recorded |
| ubatch 2048, 32k | 156.8 | 146.0 | 51 | 6.5 | – | not recorded |
| MTP head, ubatch 512, 32k | 152.2 | 145.4 | 51 | 13.6 (count), 12.4 (code) | 94/97, 214/253 | 14% |
| ubatch 2048, 16k | 146.6 | 154.9 | 51 | 6.5 | – | 26% |

- **Batch size and context do not help Tier 1.** Prompt processing stays at 51–53 tok/s from ubatch 512 to 2048, and
  cold and warm times match, so the cost is compute on the dense 27B, not loading or batching. A 16k context only
  frees memory (26% free against 18%).
- **MTP helps the agent work, not Tier 1.** Unsloth's `mtp-Qwen3.8-27B-Q4_0.gguf` head (1.4 GB) loads beside the LoRA
  and doubles decoding, with 85% of drafts accepted on code: the adapter does not throw the head off. It costs about
  4 percentage points of free memory. Tier 3 ran with it.

## Tier 3

One run per task, 19 November 2026, `--agent pi:<this setup with MTP>`, MTP head, ubatch 512, 32k, thinking off. The
same depth as the base model's Tier 3 run (also with MTP), so the two columns compare directly.

| Task | This setup | Minutes | Base Qwen3.8 27B (MTP) | MiniCPM median (6 runs) | MiniCPM minutes |
|---|---|---|---|---|---|
| `go-notes` | 100 | 25.6 | 100 | 88 | 21.8 |
| `py-clean` | 100 | 23.7 | 80 | 90.5 | 17.4 |
| `py-insight` (automated) | 53 (timeout) | 40.0 | 0 | 40 | 13.7 |
| `py-insight` (Opus judge) | 0 (no report) | – | 0 (no report) | 17 mean | – |
| `web-kanban` | 95 | 16.2 | 71 | 90 | 3.5 |
| `web-landing-nursery` | 54 | 33.5 | 100 | 93 | 6.1 |
| `web-landing-mars` | 100 | 15.2 | 100 | 95 | 6.3 |
| `web-landing-tax` | 96 | 23.2 | 93 | 98 | 5.9 |

- **No loops:** 4 to 29 tool calls per task, and no call repeated more than three times. Only insight hit its cap.
- **Insight:** the model trained a churn model (holdout AUC 0.746, just under full marks at 0.75) and drew four charts,
  but saved them in `out/` instead of `out/charts/` and ran out of time before writing `report.md`.
- **Nursery:** the page builds, reads well and has a working enrolment form (see below), but it left out the six
  section markers the hidden checks look for and drew no teacher cards. With the markers missing, four checks were
  skipped and scored 0. The low score is about following the spec, not the page's look.

| Task | Screenshot |
|---|---|
| Kanban | ![Pi-adapted Qwen3.8 27B kanban](img/web-kanban/pi_qwen38-pi-iq3xxs-mtp-32k.webp) |
| Nursery | ![Pi-adapted Qwen3.8 27B nursery](img/web-landing-nursery/pi_qwen38-pi-iq3xxs-mtp-32k.webp) |
| Mars | ![Pi-adapted Qwen3.8 27B Mars](img/web-landing-mars/pi_qwen38-pi-iq3xxs-mtp-32k.webp) |
| Tax | ![Pi-adapted Qwen3.8 27B tax](img/web-landing-tax/pi_qwen38-pi-iq3xxs-mtp-32k.webp) |

## 64k with a 4-bit cache: DFlash2 drafter against the MTP head

2 December 2026, 24 GB M4, llama.cpp 1.1.0 (build 12774), Pi 1.7.0, pill built from the repository. Both arms use the
same base and adapter at a 64k window with thinking off and a 4-bit conversation cache (`cache-type-k` and
`cache-type-v` q4_0; q8_0 left about 5% free on the base model at 64k). Gate: Tier 1 300 s, Tier 2 cap 15 minutes,
free memory floor 5%, three cold runs each. The adapter, both drafters and the base were scanned with gguf-radar 0.1.7
first: all four were clean.

- **Arm A:** z-lab's DFlash2 Q4_K_M drafter (`spec-type = "draft-dflash"`, `spec-draft-n-max = 7`). llama-server
  accepts the drafter and the LoRA together; its `/lora-adapters` endpoint listed the adapter at scale 1.0.
- **Arm B:** Unsloth's MTP head (`mtp-Qwen3.8-27B-Q4_0.gguf`, `spec-type = "draft-mtp"`), as in the 32k run above.

| Check | Arm A: DFlash2 | Arm B: MTP head |
|---|---|---|
| Gate | Pass: 3 of 3 runs | Fail: 1 of 3 runs passed |
| Tier 1 (limit 300 s) | 155, 148, 160 s | 166, 162, 162 s; run 3 failed the Pi tool turn |
| Tier 2 | 22/22 at the 15-minute cap in all three runs | 22/22 in 5.7 min; 0/22 at the cap; not reached |
| Decode, pill's 128-token check | 22.8 to 25.1 tok/s | 11.6 to 12.6 tok/s |
| Decode across agent replies | 10.6 tok/s (median reply 11.6) | 9.6 tok/s (median reply 10.7) |
| Drafts accepted | 40% | 74% |
| Lowest free memory | 8% | 11% |
| Swap growth | 3354 MB in run 1, about 830 MB in runs 2 and 3 | 24, 349 and 0 MB |
| Tool calls in Tier 2 | 26, 14 and 20, none repeated more than four times | 5 in run 1 |

- **Arm B failed by writing instead of acting.** In run 2 the model spent the whole 15 minutes on one 22,500-character
  planning reply and never called a tool, so no `engine.mjs` existed for the verifier. In run 3, asked to read one file
  in Tier 1's Pi turn, it wrote "Let me read the file" 134 times until the 600 s limit. Neither is a repeated tool call;
  the 32k MTP run above did not show it, and the cause is not known.
- **DFlash2 is twice as fast on pill's check but not on agent work.** On replies of 1,000 tokens or more its
  acceptance ranged from 28 to 76% and its speed from 7 to 19 tok/s, so across real agent work both arms decode at
  about 10 tok/s, against 12.4 to 13.6 tok/s for the 32k MTP probe.
- A Unity batch job from another project ran at the same time as arm B and part of arm A's Tier 3, which may have
  slowed both a little.

### Tier 3 for arm A, three runs

Run 1 was on 2 to 3 December 2026. Runs 2 and 3 followed on 3 to 4 December, with the same seven tasks, one run per task, one task at a time, and `--agent pi:<arm A> --ctx 65536`. Arm B did not pass, so it was not run. Medians are over the three runs; MiniCPM's are over its six recorded runs. Scores are hidden-check scores out of 100.

| Task | Run 1 | Run 2 | Run 3 | Median (range) | Mean minutes | 32k with MTP (one run) | MiniCPM median (6 runs) |
|---|---|---|---|---|---|---|---|
| `go-notes` | 100 | 100 | 100 | 100 (100–100) | 23.5 | 100 | 88 |
| `py-clean` | 100 | 100 | 100 | 100 (100–100) | 20.4 | 100 | 90.5 |
| `py-insight` (automated) | 0 (cap) | 0 (cap) | 48 (cap) | 0 (0–48) | 40.0 | 53 (cap) | 40 |
| `web-kanban` | 100 | 98 | 98 | 98 (98–100) | 9.5 | 95 | 90 |
| `web-landing-nursery` | 100 | 100 | 100 (cap) | 100 (100–100) | 25.4 | 54 | 93 |
| `web-landing-mars` | 96 | 100 | 100 | 100 (96–100) | 20.4 | 100 | 95 |
| `web-landing-tax` | 97 | 100 | 96 | 97 (96–100) | 15.9 | 96 | 98 |

- **Caps:** four of the 21 runs hit the 40-minute cap. Insight hit it in all three runs, and nursery in run 3, where it still scored 100. Insight's run 1 had no loop (25 tool calls, none repeated more than twice) and had written no predictions, charts or report at its cap; run 2 wrote no valid charts or report, and run 3 reached a holdout AUC of 0.72 but wrote no report.
- **Lost points:** Mars run 1 failed one colour-contrast check (96) and tax run 1 skipped a heading level (97). Kanban run 2 had three colour-contrast violations in its accessibility check and run 3 had one (both 98); tax run 3 had four (96). Nursery passed every hidden check in its repeat runs; at 32k it scored 54 for missing section markers.
- **Memory:** the lowest free memory in each of the 14 new runs was 10 or 11%, above the 5% floor. Swap grew by up to 7.8 GB in one run (go-notes, run 2); the 4 GB swap limit applies to the gate, and Tier 3 has no gate. Run 1 grew swap by at most 1.1 GB.
- **Speed:** against the 32k MTP run, the 64k arm's mean is faster on five of the six tasks other than insight, all but Mars.

The screenshots below are run 1 of each task.

| Task | Screenshot |
|---|---|
| Kanban | ![Pi-adapted Qwen3.8 27B with DFlash2 kanban](img/web-kanban/pi_qwen38-pi-iq3xxs-dflash2-q4kv-64k.webp) |
| Nursery | ![Pi-adapted Qwen3.8 27B with DFlash2 nursery](img/web-landing-nursery/pi_qwen38-pi-iq3xxs-dflash2-q4kv-64k.webp) |
| Mars | ![Pi-adapted Qwen3.8 27B with DFlash2 Mars](img/web-landing-mars/pi_qwen38-pi-iq3xxs-dflash2-q4kv-64k.webp) |
| Tax | ![Pi-adapted Qwen3.8 27B with DFlash2 tax](img/web-landing-tax/pi_qwen38-pi-iq3xxs-dflash2-q4kv-64k.webp) |

## What would justify more work

- **A longer insight cap.** All three 64k insight runs hit the 40-minute cap, so its median of 0 may measure time rather than analysis; a longer cap would show which.
- **A higher-precision base** on a machine with more memory, closer to the BF16 weights the adapter was trained on.
- **A pill change that relaxes Tier 1** for slow, high-quality models; no Qwen3.8 27B quant reaches 60 s here.

## Sources

Raw runs are in `~/.pill/benchmark/` (`20261118T111247Z-qwen3-8-27b-pi-adapted-iq3xxs-32k`,
`20261202T210304Z-qwen38-pi-iq3xxs-dflash2-q4kv-64k` and `20261202T220440Z-qwen38-pi-iq3xxs-mtp-q4kv-64k`, not
committed). Row:
[`tried-and-rejected.md`](tried-and-rejected.md). Base model results: [the Qwen3.8 27B report](qwen38-27b.md).
