# Meta Muse Glimmer 1.5 30B, UD-Q4_K_XL, 64k, thinking levels compared

## TLDR

**Verdict:** Low is the setting to use. All four reasoning efforts pass Tier 1 and 2, but low finishes six of seven Tier 3 tasks inside their time caps; medium and high finish only web-kanban (two to three times slower) and xhigh none, so those three run out of time on 19 of 21 tasks.

| Check | low | medium | high | xhigh |
|---|---|---|---|---|
| Tier 1 gate (limit 300 s) | 5 of 5: 141 to 164 s | 5 of 5: 159 to 196 s | 5 of 5: 179 to 200 s | 5 of 5: 159 to 219 s |
| Tier 2 (22 tasks) | 22/22 in 5 runs | 22/22 in 5 runs | 22/22 in 5 runs | 22/22 in 5 runs |
| Tier 2 minutes per run | 5.5 to 6.8 | 10.1 to 15.9 | 16.9 to 21.7 | 19.0 to 26.7 |
| Tier 3 tasks scoring above 90 (of 7) | 6 | 1 | 1 | 0 |
| Tier 3 tasks cut off by the time cap | 1 | 6 | 6 | 7 |
| Memory pressure (Tier 1 and 2) | lowest free 8%; swap growth up to 266 MB | lowest free 8%; up to 1490 MB | lowest free 8%; up to 686 MB | lowest free 9%; up to 20 MB |

Low's Tier 1 and 2 runs used llama.cpp 1.1.1; the other three levels and every Tier 3 run used build 13368 (1.2.0), so low's Tier 2 minutes are not strictly comparable.

## Details

- **Setup:** pill 0.9.0, bare Pi 1.10.0, 24 GB M4, 64k context, no drafter, `reasoning_effort` set through `chat-template-kwargs`; temperature 1.0, top-p 0.95, top-k 64, 16384 output tokens. Only the effort differs between the four registrations. Tier 1 and 2: `pill bench run <name> --one-run`, five cold-start runs each. Tier 3: `python3 evals/run.py run <task> --agent pi:<name> --runs 1 --ctx 65536`, one run per task and level, one local model at a time.
- **Tier 3 scores (percent; minutes, `T` = time cap hit; caps 30 min for Go and cleaning, 40 for the rest):**

| Task | low | medium | high | xhigh |
|---|---|---|---|---|
| go-notes | 100 (19.8) | 90 (T) | 5 (T) | 90 (T) |
| py-clean | 100 (23.4) | 0 (T) | 0 (T) | 0 (T) |
| py-insight | 0 (T) | 0 (T) | 0 (T) | 0 (T) |
| web-kanban | 100 (13.0) | 100 (27.7) | 100 (37.8) | 2 (T) |
| web-landing-mars | 96 (32.1) | 23 (T) | 23 (T) | 23 (T) |
| web-landing-nursery | 96 (26.2) | 23 (T) | 23 (T) | 23 (T) |
| web-landing-tax | 100 (27.1) | 23 (T) | 23 (T) | 23 (T) |

- **Reading it:** the 23 on a landing page is the checks a page that was not finished still passes. More reasoning bought no score on any task: where medium or high finished (web-kanban) they matched low and took two to three times as long. The medium go-notes 90 and xhigh 90 came from a run cut off at the cap.
- **Caveats:** one Tier 3 run per task and level, so a single cut-off run can swing a cell (high go-notes 5 against 90 for medium and xhigh looks like noise). Landing scores are the hidden checks only; the blind human rating was not run. The Tier 3 caps are fixed, so higher efforts might score if given more time, at a cost that already fails the "fast enough" bar. py-insight scored 0 at every level, low included, so it does not separate them. Low's Tier 1 and 2 were measured on llama.cpp 1.1.1, the others on 1.2.0.
- **Not compared:** the champion's Tier 3 numbers are not repeated here; see [`minicpm-v-4-7-35b-a3b-dspark.md`](minicpm-v-4-7-35b-a3b-dspark.md).

## Sources

Raw run folders stay in pill's benchmark folder and in the local, uncommitted `evals/results`: the medium, high and xhigh series dated 24 December 2026 and Tier 3 runs of 25 December 2026. Single-level report: [`muse-glimmer-1-5-30b.md`](muse-glimmer-1-5-30b.md).
