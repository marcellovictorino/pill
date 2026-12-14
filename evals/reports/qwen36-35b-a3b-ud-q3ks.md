# Qwen3.6 35B-A3B, UD-Q3_K_S (15.4 GB), 32k context, thinking off (registered)

**Setup:** pill registration `qwen3-6-35b-a3b-q3ks-32k` (Pi agent `pi:qwen3-6-35b-a3b-q3ks-32k`), llama.cpp 1.1.1 (build 12977), thinking off as registered, 32k window, 15.4 GB file, 24 GB M4.
**Runs:** one run per task, run on 14 December 2026, one model at a time. Lowest free memory was 12% across the seven runs (floor 5%), swap grew 0 MB, and the only other load was the captain's always-on pill router.

## TLDR

**Verdict:** Not a good Tier 3 model against the default. Its seven-task mean is 67.9 against MiniCPM-V 4.7 IQ2's 84.9 (six-run medians). It beats MiniCPM on two landing pages and falls behind on five tasks. Two of its low scores (insight 0, Kanban 20) come from the model stopping on its output limit, not from a finished answer the verifier marked wrong.

| Check | Result |
|---|---|
| Tier 1 gate | Pass, 24–32 s per run (five-run Tier 2 retrial, same build) |
| Tier 2 (22 tasks; champion bar 22/22) | 22, 22, 22, 22, 22 (five-run retrial) |
| Tier 3 (7 tasks) | One run per task: 82, 89, 0, 20, 96, 96, 92 |
| Quality | Mean 67.9 (one run per task), against 84.9 for MiniCPM-V 4.7 IQ2 |
| Time | 99.6 minutes for all seven tasks; py-clean hit its 30-minute cap |
| Memory pressure | Lowest free 12%; swap growth 0 MB |

**Against the champion:** ahead on nursery (96 against 93) and Mars (96 against 95); behind on go (82 against 88), cleaning (89 against 90.5), insight (0 against 40), Kanban (20 against 90) and tax (92 against 98).

## Details

- **Thinking:** registered off. In the five-run Tier 2 retrial it reasoned for about 21,000 characters anyway, and pill warned about it. The Tier 3 runs used the registration as it stands.
- **Runs:** one per task. Stopped at a cap: py-clean (30 minutes, score 89 counted by the verifier).

| Task | Score | Minutes | Note |
|---|---|---|---|
| `go-notes` | 82 | 12.6 | |
| `py-clean` | 89 | 30.0 | Stopped at the 30-minute cap; the verifier scored the output |
| `py-insight` | 0 | 9.1 | Stopped on the output limit after 27 turns; no predictions file and no report written |
| `web-kanban` | 20 | 6.1 | Stopped on the output limit after 11 shell calls; the board never rendered within the verifier's 3-second wait, so most checks failed. The build check passed |
| `web-landing-mars` | 96 | 11.2 | |
| `web-landing-nursery` | 96 | 17.7 | |
| `web-landing-tax` | 92 | 12.9 | |

## Strong points

- Landing pages: nursery 96 and Mars 96 are above MiniCPM's medians (93 and 95), in one run each.
- Tax 92 is close to MiniCPM's 98, and go 82 is close to its 88.

## Weak points

- Insight 0: two output-limit stops in the record, the second at 27 turns (see Details).
- Kanban 20: the board did not render within the verifier's wait, and the agent stopped on the output limit.

## Recommended use

- Good fit: none on this evidence. Its landing pages were the only tasks at or above the champion, and one run per task is too few to recommend them.
- Poor fit: insight-style analysis, and single-page apps where the output limit can cut the work short.

## Caveats

- One run per task, so each score is indicative. The champion's medians come from six runs per task.
- Judge and blind ratings: not run. The Opus judge spends plan allowance and the blind sheets need a human rater.
- Personal Tier 3: not run. The model did not perform well enough to justify it.
- The thinking registration does not match what the model did in Tier 2 (see Details).
