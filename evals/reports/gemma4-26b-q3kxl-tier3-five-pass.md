# Gemma 4 26B-A4B, UD-Q3_K_XL, 64k context, thinking on (registered), Tier 3 over five passes

## TLDR

**Verdict:** Not the default. Its seven-task median mean is 80.9 against 84.9 for MiniCPM-V 4.7 IQ2 (the champion, medians of six runs). It leads on Go, Kanban and the Mars brief, and trails on cleaning and tax.

| Check | Result |
|---|---|
| Tier 1 gate | Pass in the five-run Tier 2 retrial (28–51 s per run) |
| Tier 2 (22 tasks; champion bar 22/22) | 22, 22, 22, 22, 22 (five-run retrial, 13–14 December) |
| Tier 3 (7 tasks) | Five passes, one run per task per pass: medians 94, 61, 41, 92, 92, 96, 92 |
| Quality | Median mean 80.9 over five passes; 76.1 across all 35 task-runs |
| Time | 12 of 35 task-runs hit their cap (30 minutes for Go and cleaning, 40 for the others) |
| Memory pressure | Swap growth 0.4 GB in the Tier 2 retrial; lowest free memory per Tier 3 run is not summarised here |

**Against the champion:** ahead on Go (94 against 88), Kanban (92 against 90) and Mars (96 against 95); level on insight (41 against 40) and nursery (92 against 93); behind on cleaning (61 against 90.5) and tax (92 against 98).

## Details

- **Setup:** pill registration `gemma4-26b-q3kxl-64k`, Pi agent `pi:gemma4-26b-q3kxl-64k:medium`, thinking on as registered, 64k window, 24 GB M4, bare Pi with no extensions or skills.
- **Runs:** five passes, one command per task-run, run one at a time through the machine's heavy-run line. Passes 1 and 2 ran overnight on 18 and 19 December; passes 3 to 5 ran on 19 December after the captain asked for the work to carry on while he was away, and the last task-run finished at 21:05 CET. The other load was the always-on pill router and, at times, other tasks' Unity and Unreal editors. Free-memory floor 5%.
- **Per task (five passes, sorted):**

| Task | Scores | Median | Passes at cap |
|---|---|---|---|
| `go-notes` | 67, 72, 94, 94, 100 | 94 | 3 (30-minute cap) |
| `py-clean` | 0, 23, 61, 90, 96 | 61 | 3 (30-minute cap) |
| `py-insight` | 28, 40, 41, 49, 62 | 41 | 3 (40-minute cap) |
| `web-kanban` | 84, 86, 92, 92, 92 | 92 | 0 |
| `web-landing-nursery` | 90, 91, 92, 94, 96 | 92 | 0 |
| `web-landing-mars` | 81, 91, 96, 96, 96 | 96 | 1 (40-minute cap) |
| `web-landing-tax` | 3, 92, 92, 94, 98 | 92 | 2 (40-minute cap) |

- **Caveats:** a run that hits its cap is scored by the verifier at the cap, as the 15 December run was, and those scores count. Twelve of 35 task-runs hit a cap, so the cleaning, insight and tax medians are sensitive to the cap. The per-run causes of the lowest scores (0 and 3) are not checked here.
- **Not tested here:** the other quantisation (UD-IQ4_XS) and any other context length.

## Sources

- Five-run Tier 2 retrial: [tier2-five-run-retrial.md](tier2-five-run-retrial.md).
- One-run Tier 3 record from 15 December: [gemma4-26b-q3kxl-tier3.md](gemma4-26b-q3kxl-tier3.md). The five-pass medians replace its single run in the catalog.
