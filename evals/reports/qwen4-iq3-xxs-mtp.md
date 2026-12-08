# Qwen4-35B-A3B GSQ-RCO IQ3_XXS with built-in MTP drafting, thinking high, 64k

## TLDR

**Verdict:** Worth keeping as an option, not a clear win. MTP drafting decodes 1.23x faster (31.0 against 25.3 tokens/s) and Tier 2 stays 22/22, but Tier 2 wall-clock time did not improve.

| Check | Result |
|---|---|
| Tier 1 gate | pass, 3 of 3 (33 to 36 s) |
| Tier 2 (22 tasks; champion bar 22/22) | 22, 22, 22 |
| Tier 3 (7 tasks) | not run: the speedup is small and Tier 2 time did not move |
| Quality | 22/22 on 3 of 3 runs, same as without MTP |
| Time | Tier 2 24.3, 13.3 and 5.4 min (mean 14.3); the same file without MTP took 17.2, 18.4 and 5.8 min (mean 13.8) |
| Memory pressure | minimum 8% free; swap growth 78 MB |

**Against the champion:** not compared. This is a speed setting for the Qwen4 IQ3_XXS file, whose Tier 2 is already 22/22.

## Details

- **Setup:** llama.cpp 1.1.1 (build 12977), `--spec-type draft-mtp --spec-draft-n-max 3`, thinking on at effort high, 64k, 24 GB Apple Silicon Mac. The file is the December 6 IQ3_XXS with the Hub's MTP patch applied (new SHA-256 6c9edd5e…, gguf-radar CLEAN). Without the patch the old MTP head is stale.
- **Decode A/B:** three timed 1,024-token coding requests per setting after a warm-up, same server flags. No speculation: 24.8, 25.1, 26.0 tokens/s. MTP: 29.5, 34.1, 29.4 tokens/s. Of 3,385 drafted tokens, 1,939 were accepted (57%). Tier 1's own decode figure is too short (a few dozen tokens) to measure this.
- **Why Tier 2 time did not drop:** it follows how long the model reasons (47k and 53k reasoning characters on the slower MTP runs against 15k on the fastest), not only decode speed.
- **Caveats:** one machine, three decode samples, default sampling. A larger `--spec-draft-n-max` was not tried. The patched file is a separate 15.5 GB copy, so keeping MTP means patching the local file or storing a second copy.
