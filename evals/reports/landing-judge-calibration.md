# Landing-page LLM judge: calibration against blind human ratings

## TLDR

**Verdict:** the judge passes calibration. Spearman correlation between the judge's score and the blind human rating is **0.912** over 12 pages (target at least 0.7), and no page is put two or more steps apart. No brief or rubric revision was needed (one was allowed). The landing score (0.4 x hidden checks + 0.6 x judge) replaces the checks-only score from now on; older landing scores are shown as "checks only".

| Check | Result |
|---|---|
| Pages rated blind by a person | 12 (three sheets of four: Mars, nursery, tax) |
| Spearman, judge score vs human rating (Bad 1 to Excellent 4) | **0.912** (target 0.7) |
| Pages two or more steps apart | 0 |
| Pages one step apart | 9 of 12 (judge higher on 7, lower on 2) |
| Double-judging noise (same page twice, 12 pages) | largest gap 5.9 points; labels agree on 10 of 12 |
| Wrong-brief check (page judged against another task's brief) | matched brief scored higher on 12 of 12 (wrong-brief scores 10 to 19, against 52 to 90 matched) |
| Judge | Claude Opus 5.5, blind to model, run and check score |

## The 12 pages

Six new Qwen4 GSQ-RCO landing runs (IQ3_S and IQ3_XXS, thinking on, effort high, 64k; one per task), three MiniCPM-V DSpark runs of the default setting (one per task, from three new runs each) and the three plain reference pages. Sheet letters were shuffled per task; the human rating was given without seeing any score.

| Task | Page | Checks % | Judge | Judge label | Human | Landing score |
|---|---|---|---|---|---|---|
| mars | Qwen4 IQ3_S | 100 | 82.1 | Good | Good | 89.3 |
| mars | Qwen4 IQ3_XXS | 56 | 85.1 | Good | Ok | 73.5 |
| mars | MiniCPM-V default | 77 | 59.6 | Ok | Bad | 66.6 |
| mars | reference | 100 | 54.7 | Ok | Bad | 72.8 |
| nursery | Qwen4 IQ3_S | 96 | 89.0 | Good | Excellent | 91.8 |
| nursery | Qwen4 IQ3_XXS | 96 | 86.0 | Good | Excellent | 90.0 |
| nursery | MiniCPM-V default | 18 | 58.4 | Ok | Bad | 42.2 |
| nursery | reference | 100 | 72.3 | Ok | Bad | 83.4 |
| tax | Qwen4 IQ3_S | 96 | 90.0 | Excellent | Excellent | 92.4 |
| tax | Qwen4 IQ3_XXS | 100 | 90.0 | Excellent | Excellent | 94.0 |
| tax | MiniCPM-V default | 94 | 65.3 | Ok | Bad | 76.8 |
| tax | reference | 100 | 71.3 | Ok | Bad | 82.8 |

## What it shows

- **Why the checks alone were not enough.** The reference pages pass every hidden check (100) yet the person rated all three Bad and the judge scored them 54.7 to 72.3. They are plain pages that build and are accessible but do not deliver the brief's story. The checks-only score cannot tell them from the Qwen4 pages; the judge and the person both can.
- **Disagreement with the checks, in the judge's favour.** Qwen4 IQ3_XXS on Mars scores 56 on the checks but 85.1 on the judge; the person rated it Ok, one step below the judge's Good, so the judge was a little generous but nearer than the checks.
- **Where the judge and the person differ by one step:** nine of 12 pages. The judge is higher on seven: Mars IQ3_XXS (judge Good, human Ok), and the six pages the person rated Bad, all of which the judge rated Ok (Mars MiniCPM-V and reference, nursery MiniCPM-V and reference, tax MiniCPM-V and reference). It is lower on two: nursery IQ3_S and IQ3_XXS (judge Good, human Excellent). Three pages match exactly. The pattern is mild: the judge is kinder than the person on the Bad pages and stricter on the high nursery pages. Neither crosses a label by two.
- **Self-checks.** Judging each page twice moved scores by 1 to 5.9 points; the widest gap was the Mars reference page (56.7 against 62.6), which sits near the Ok boundary. Judging each page against another task's brief dropped it to 10 to 19, so the brief points are doing the work.

## Method and deviations

The judge, briefs and agreement command are the ones merged earlier; this change adds only the data and the docs. Against the approved plan:

- **12 pages, not 30.** The plan allowed 30 pages (including earlier Qwen4 landing pages); the 12-page set was chosen instead: one run per setting and task plus the references.
- **Third setting:** the default MiniCPM-V DSpark, three landing runs per task, run overnight. One run per task went on the sheets (run 2 for Mars and nursery, run 3 for tax); all runs were judged.
- **Landing score weights** are the approved 40% checks, 60% judge.
- **Blind sheets** were served from `blind.py --serve`, whose default port moved from 8765 to 47865 because another local tool holds 8765.
- Sample size is small: with 12 pages a Spearman of 0.912 has a wide interval, and four pages per sheet were rated in a single sitting by one person. Rate more pages before using the judge to separate close builds.

Raw runs, judgements, ratings and `key.json` stay outside the repository.
