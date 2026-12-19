# Qwen3.6 35B-A3B UD-IQ2_M with the DFlash drafter, 64k: fresh five-run Tier 2 series under the 5% floor

## TLDR

**Verdict:** Failed the 80% rule. Three of five runs scored 22/22, and two scored 21/22, so the series passes only three of the four runs it needed. Tier 3 is not run for this model.

| Check | Result |
|---|---|
| Tier 1 gate | Pass in all five runs (27.6–39.9 s); the informational chat answer check missed in runs 1, 2 and 5 |
| Tier 2 (22 tasks) | 22, 22, 22, 21, 21 |
| Tier 3 (7 tasks) | Not run: the series did not pass the 80% rule |
| Time | Runs 1 and 3 hit the 15-minute cap at 22/22; run 2 took 486 s; runs 4 and 5 took 822 s and 709 s |
| Memory pressure | Lowest free memory 10–14% against the 5% floor; swap growth at most 669 MB |

## Details

- **Setup:** pill registration `qwen3-6-35b-a3b-ud-iq2-m-dflash-64k` (`reasoning` false), DFlash drafter, 64k window, 24 GB M4, pill 0.9.0 at commit 527da57 (the 5% floor), the pill router running alongside.
- **Runs:** one command per run, five commands, run one at a time through the heavy-run line on 19 December between 09:40 and 11:01 CET. The series is a fresh one under the 5% floor; an earlier series at the 10% floor stopped after its first run, which failed Tier 1 on memory (8% free).
- **Caveats:**
  - Pill logs a warning in every run that the model is registered with thinking off but reasoned in Tier 2 (15,109 to 42,649 characters). The score is unaffected, but the registration may need a look.
  - Run 5's command log reads "21/22 in 15.0 min", but its result file records 709 s. The series verdict does not depend on it; the cause is not resolved.
- **Compared with the earlier three-run record (23 November):** that record had 21/22 in its first run and 22/22 in the next two, and it also failed the gate.

## Sources

- The five-run series record, kept as evidence outside the repository (result file and per-run Tier 1 and Tier 2 outputs).
- Earlier results: [tried-and-rejected.md](tried-and-rejected.md).
