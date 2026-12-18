# MiniCPM-V 4.7 35B-A3B IQ2 with DSpark (64k)

## TLDR

**Verdict:** This records the existing default's Tier 3 profile; it does not reassess adoption. The five-run mean of task medians is 82.7/100; landing pages score 93–97, while open-ended analysis scores 52. Eight of 35 runs score below 70, including all five `py-insight` runs.

| Check | Result |
|---|---|
| Tier 1 gate | Pass, 5 of 5 in the 28 November DSpark batch |
| Tier 2 (22 tasks; champion bar 22/22) | 22/22 in all five runs; 4 of 5 gate passes because one run fell to 4% free memory |
| Tier 3 (7 tasks) | Five runs per task; scores and ranges below |
| Quality | Mean 82.7 across seven task medians (35 runs) |
| Catalog headline | 81; it equally weights Go, Python, Kanban and the grouped landing pages |
| Time | The five-run mean times sum to 80.7 minutes across the seven tasks; Tier 2 median 252 s in the earlier gate batch |
| Memory pressure | Tier 3 minimum free memory 12%; swap growth max 11 MiB; pressure peaked at level 2 |

**Against the champion:** Qwen4 IQ3_S scored a 91.9 Tier 3 mean in five runs; its median full series took 92 minutes. MiniCPM scored 82.7; its five-run task means sum to 80.7 minutes, with lower memory use.

## Details

- **Setup:** The 18 December 2026 runs used `pi:minicpm-v-4-7-35b-a3b-ad-iq2-xs-iq2-xxs-dspark-off-64k:off` with no personal extensions, skills or context. AtomicChat MiniCPM-V 4.7 35B-A3B, AD-IQ2_XS/IQ2_XXS (11.3 GB), used the OpenBMB DSpark Q8_0 drafter (about 0.4 GB) proposing up to seven tokens. Pi ran with thinking off and a 64k context on a 24 GB Apple M4 through pill and llama.cpp 1.1.1.
- **Runs:** Five baseline runs per task, 35 total. Two `go-notes` and two `py-clean` runs reached the 30-minute cap. The second `py-clean` run wrote none of its expected outputs. No run fell below the Tier 3 free-memory floor of 5%.
- **Quality by task:**

| Task | Scores | Median | Range | Timeouts | Mean minutes |
|---|---|---:|---|---:|---:|
| `go-notes` | 94, 76, 79, 94, 80 | 80 | 76–94 | 2 | 24.7 |
| `py-clean` | 82, 0, 77, 72, 94 | 77 | 0–94 | 2 | 17.6 |
| `py-insight` (automated) | 66, 52, 58, 52, 52 | 52 | 52–66 | 0 | 15.8 |
| `web-kanban` | 78, 84, 90, 40, 90 | 84 | 40–90 | 0 | 4.8 |
| `web-landing-nursery` | 93, 31, 95, 94, 92 | 93 | 31–95 | 0 | 6.2 |
| `web-landing-mars` | 96, 94, 100, 90, 100 | 96 | 90–100 | 0 | 5.1 |
| `web-landing-tax` | 97, 92, 98, 100, 90 | 97 | 90–100 | 0 | 6.5 |

- **Open-ended analysis:** The automated `py-insight` scores are 52–66. Holdout AUC ranged from 0.6534 to 0.7017, below the 0.75 full-credit target. This batch has no Opus judge score; the judge is separate from the automated verifier.
- **Variability:** Eight runs scored below 70. All five `py-insight` runs did so; three of the other 30 runs scored below 70 (`py-clean` 0, Kanban 40 and nursery 31).
- **Caveats:** The five-run Tier 1/2 gate was not repeated in this batch. The earlier DSpark gate batch recorded four of five passes because one run crossed the memory floor. No human blind ratings or vision tasks were included in this Tier 3 batch.

## Sources

- [Tier 3 task guide](../README.md)
- [Model comparison](summary.md)
- [Earlier DSpark Tier 1/2 results](llama-cpp-overnight-batch.md)
- The 35 raw Tier 3 result folders are local, ignored by Git, and were not committed.
