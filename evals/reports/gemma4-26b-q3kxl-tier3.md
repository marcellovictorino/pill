# Gemma 4 26B-A4B, UD-Q3_K_XL, 64k context, thinking on (registered)

**Setup:** pill registration `gemma4-26b-q3kxl-64k` (Pi agent `pi:gemma4-26b-q3kxl-64k`, recorded as `:medium`, thinking on as registered), llama.cpp 1.1.1, bare Pi, 64k window, 24 GB M4.
**Runs:** one run per task, one command per run, started at 00:31 on 15 December 2026 with no other benchmark running. The only other load was the always-on pill router. Free-memory floor 5%.

## TLDR

**Verdict:** Not a good Tier 3 model against the default. Its seven-task mean is 76.6 against MiniCPM-V 4.7 IQ2's 84.9 (six-run medians), pulled down by one task: py-clean scored 23 after hitting the 30-minute cap with three of its output files never written. It matches or beats the default on Go, Kanban and nursery, and takes 155 minutes for all seven tasks.

| Check | Result |
|---|---|
| Tier 1 gate | Pass, 28–51 s per run (five-run Tier 2 retrial) |
| Tier 2 (22 tasks; champion bar 22/22) | 22, 22, 22, 22, 22 (five-run retrial) |
| Tier 3 (7 tasks) | One run per task: 94, 23, 47, 92, 94, 95, 91 |
| Quality | Mean 76.6 (one run per task), against 84.9 for MiniCPM-V 4.7 IQ2 |
| Time | 154.6 minutes for all seven tasks; py-clean and web-kanban hit their caps |
| Memory pressure | Lowest free 11%; swap growth 0 MB in every run |

**Against the champion:** ahead on go (94 against 88), insight (47 against 40), Kanban (92 against 90) and nursery (95 against 93); behind on cleaning (23 against 90.5), Mars (94 against 95) and tax (91 against 98).

## Details

| Task | Score | Minutes | Lowest free | Note |
|---|---|---|---|---|
| `go-notes` | 94 | 23.7 | 11% | |
| `py-clean` | 23 | 30.0 | 13% | Stopped at the 30-minute cap. `clean_customers` had 3,756 rows for 3,679 unique customers and 99.2% normalised segments; `monthly_revenue.csv`, `customer_360.parquet` and `data_quality.md` were never written |
| `py-insight` | 47 | 27.6 | 13% | Holdout AUC 0.674 (no points at 0.65, full at 0.75); the written insights missed the seasonality, paid-social churn and price-increase hints |
| `web-kanban` | 92 | 40.0 | 13% | Stopped at the 40-minute cap, with a score from the verifier. Failed the 390 px layout checks (page scrolls to 2,497 px wide) and had colour-contrast violations in axe |
| `web-landing-mars` | 94 | 11.3 | 14% | |
| `web-landing-nursery` | 95 | 9.2 | 14% | |
| `web-landing-tax` | 91 | 12.8 | 14% | |

## Strong points

- Go 94, Kanban 92 and nursery 95 are at or above MiniCPM's medians, in one run each.
- Insight 47 is above the default's 40, though both are far below Qwen4 IQ3_S's 91.
- Memory is comfortable: lowest free 11% (floor 5%) and no swap growth.

## Weak points

- Cleaning: a data-pipeline task that ran to the cap without writing its outputs. This one task costs about 9 points of the mean.
- Time: 155 minutes against about 75 for the default and 92 for Qwen4 IQ3_S; two tasks reached their caps.
- Kanban does not work at 390 px.

## Recommended use

- Good fit: landing pages and Go changes, where it matched the default in one run each.
- Poor fit: multi-file data cleaning and open-ended analysis. It stays well behind Qwen4 IQ3_S (mean 91.9) and the default.
- **Next step:** the personal Tier 3 (`--personal`) is not the next rung. The ladder asks for the personal run only when Tier 3 performs well against the catalog, and a mean of 76.6 does not. If this model is still wanted, repeat py-clean and web-kanban twice first to see whether 23 and the Kanban cap are typical.

## Caveats

- One run per task, so each score is indicative. The champion's medians come from six runs per task.
- Judge and blind ratings: not run. The Opus judge spends plan allowance and the blind sheets need a human rater.
- Personal Tier 3: not run, for the reason above.
- The runner's `pill stop` unloaded a Qwen4 model that the router had loaded idle before the batch.

## Sources

[Five-run Tier 2 retrial](tier2-five-run-retrial.md), [summary.md](summary.md). Raw runs (not committed): `evals/results/20261215T003138-go-notes-…` through `20261215T031948-web-landing-tax-…`, agent `pi:gemma4-26b-q3kxl-64k:medium`.
