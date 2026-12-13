# Changelog

All notable changes to pill are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/) (0.x while the interface settles).

## [Unreleased]

### Added

- `pill pull` now downloads split GGUFs (a model in several parts), and `pill catalog` offers Qwen4-35B-A3B GSQ-RCO IQ3_XXS with its built-in MTP head (`qwen4-xxs-mtp`: `--spec-type draft-mtp`, three draft tokens, effort high, 64k). Every part is downloaded, checked against Hugging Face's sha256 and scanned by gguf-radar (on Hugging Face before the download, in full after). `pill ls` shows the parts as one model with their total size, and `pill rm` removes every part except one another registration still uses: the IQ3_XXS and IQ3_S builds share one 41 GB n-gram table, stored once. The record is not a pass: MTP decodes 1.03x faster than the bare setting on the same file measured the same night, and Tier 2 scored 22, 20, 22. See `evals/reports/qwen4-iq3-xxs-mtp.md`.
- `pill catalog` now shows bare MiniCPM-V 4.7 (`minicpm-base`) as failing: its newest record is the 6 December thinking sweep, which scored 17, 22, 22 on Tier 2 with thinking off, and its Tier 3 scores carry over. MiniCPM with the DSpark drafter (`minicpm`) stays the passing default, although the same sweep scored it 17, 22, 22: the maintainer kept it because it is lighter and faster than the Qwen4 setups and its results are good overall. See `evals/reports/thinking-sweep.md`.
- Qwen4-35B-A3B GSQ-RCO IQ3_S and IQ3_XXS at effort high now have three Tier 3 runs per task (64k): means 92.4 and 89.8 over the seven tasks, against 84.9 for the default. IQ3_S keeps a small lead that rests on `py-insight` (IQ3_XXS timed out twice there), the landing-tax 56 repeated for IQ3_S (a page that used `id` where the spec needs `data-testid`), and the lowest free memory was 8% and 14%. Report only: the split GGUFs are not in `pill catalog`. See `evals/reports/tier3-qwen4-repeat.md`.
- `pill catalog` shows Tier 3 scores (one run per task, 64k) for three thinking settings that passed Tier 1 and 2: gpt-oss-20b at effort low and medium, and bare MiniCPM-V 4.7 with thinking on. The Pi-adapted Qwen3.8 27B with thinking off scored 82.0 mean over 165 minutes (report only: its row would not fit the catalog's 90-character width). Qwen4-35B-A3B GSQ-RCO IQ3_S and IQ3_XXS at effort high scored 91.1 and 85.6 mean (91 and 109 minutes) against 84.9 (75 minutes) for the default, with thinking on; they are not in the catalog because `pill pull` cannot fetch split GGUFs yet. See `evals/reports/tier3-thinking-settings.md`.
- `pill catalog` records 21 thinking settings of seven models on the 24 GB M4 (llama.cpp 1.1.1, 64k, three runs each, Tier 1 and 2): four pass (gpt-oss-20b at effort low and medium, bare MiniCPM-V 4.7 with thinking on, the Pi-adapted Qwen3.8 27B with thinking off); MiniCPM with the DSpark drafter, the default's setup, scored 17, 22, 22 with thinking off and 22, 22, 17 with it on, so neither passes; the abliterated Qwen4's only fitting quant (mradermacher i1-IQ1_M, scanned CLEAN) ships without a chat template or end-of-sequence id and returns empty Tier 1 replies, so it says nothing about the weights; thinking off is confirmed to reason 0 characters; Qwen4 loops with reasoning on at every effort, K2-Horizon and Xing4.0 fail Tier 1. See `evals/reports/thinking-sweep.md`.
- `pill catalog` records MiniCPM5-15B-A2.5B Q4_K_M (thinking off and on) and Devstral Small 2 24B UD-Q3_K_XL on the 24 GB M4 (llama.cpp 1.1.1, 64k, three runs each, Tier 1 and 2); none passes, so Tier 3 was not run. MiniCPM5 passes Tier 1 in 17-22 s but scores 20, 20 and 5 of 22 with thinking off and 22, 21 and 20 with it on; Devstral now passes Tier 1 (137-146 s) but reaches 22, 20 and 3 of 22 at the 15-minute cap at 5 tok/s. See `evals/reports/minicpm5-devstral2.md`.
- `pill catalog` records MiniCPM5-15B-A2.5B Q8_0 on the 24 GB M4 (llama.cpp 1.1.1, 64k, three runs each, Tier 1 and 2). With thinking on it passes Tier 2 at 22 of 22 in all three runs (7.9, 26.4 and 23.2 min, 25 tok/s, lowest free memory 7%); with thinking off it scores 19, 16 and 15 and hits the 15-minute cap each time. See `evals/reports/minicpm5-devstral2.md`; Tier 3 is in `evals/reports/tier3-minicpm5-q8.md`.
- `pill catalog` shows Tier 3 scores (one run per task, 64k) for MiniCPM5-15B-A2.5B Q8_0 with thinking on: 74.3 mean over the seven tasks in 229.9 minutes, against 84.9 in 74.7 minutes for the default. Five of seven runs hit the time cap, and `py-insight` scored 6 (no predictions or report written). Lowest free memory 6%. See `evals/reports/tier3-minicpm5-q8.md`.
- `pill catalog` records ZAYA1.5-8B-Diffusion Q8_0 (Zyphra, 9.5 GB, scanned CLEAN) on the 24 GB M4 (llama.cpp 1.1.1, 64k, three runs each, Tier 1 and 2); it fails with thinking off (22, 21, 19 of 22, all at the 15-minute cap) and on (22, 18, 22, at 36-39 tok/s), so Tier 3 was not run. No drafter works: the model's diffusion draft heads have no GGUF and Gemma-3-270M is rejected at load. See `evals/reports/zaya15-8b-diffusion.md`.

### Changed

- `pill bench run` now makes five cold-start runs by default (was one), and a model passes when Tier 2 passes in at least 80% of its runs (4 of 5) instead of every run. Tier 1 and the free-memory floor must still hold in every run, and with fewer than five runs (`--runs`) 80% still means every run. One stray Tier 2 miss no longer fails a model that passes most of the time: of 59 three-run sessions in the catalog, 20 passed 2 of 3. `--personal` and `--prompt-variant` runs default to five too; `pill sync --bench` still makes one run. The output adds `runs_passed`.
- A registered split GGUF is now blocked until every part has a gguf-radar verdict, not only its first file. A model added by hand before this release (the Qwen4 GSQ-RCO builds, say) shows as blocked (unscanned) in `pill ls` until `pill scan <name>` has scanned its other parts.
- `pill bench run` no longer fails Tier 1 with HTTP 500 for a model whose preset sets a reasoning effort next to a thinking switch (Qwen4 at low, high or xhigh). Tier 1's two direct requests, which ask for thinking off, now switch the effort off too for models that can switch thinking off; the later tiers keep the effort the preset sets.

### Fixed

- pill is built with Go 1.27.5, which fixes four standard library vulnerabilities present in Go 1.27.4: excessive CPU use in `net/http`'s IDNA handling (GO-2026-7051) and its HTTP/2 reverse proxy (GO-2026-7052), an HTTPS proxy's HTTP/2 connection pooled under the target's address (GO-2026-7049), and excessive memory use from `encoding/json` decoding errors (GO-2026-7038). The router, Hugging Face and catalog downloads use `net/http`.

## [0.8.0] - 2026-12-06

### Added

- `pill bench run` says why a Tier 2 run left nothing to score. When `engine.mjs` is missing, the reason comes from Pi's transcript and is added to the printed reason and to `result.json` (`tier2_empty_reason`): files written outside the workspace (with the count), a tool call that never completed, or no tool call made (and whether the reply stopped at the output limit). The score stays 0/22.
- `pill bench run` records how much the model reasoned in each Tier 2 run (`tier2_reasoning_chars` in `result.json` and in the printed result, the lowest of the runs) and warns when that contradicts the registration: a model registered with thinking off that reasoned anyway, or one registered with thinking on that did not. The warning is information only and never changes the verdict.
- `pill bench run` now handles models that cannot switch thinking off. Mark one `always_thinks = true` in `models.toml` (or on its catalog family) and Tier 1's agent-sized request lets it generate up to its own `max_tokens` instead of 64, so reasoning no longer eats the whole reply (gpt-oss at reasoning effort medium or high). Other models keep 64, which still exposes thinking that leaks. An empty reply now says when the model spent its tokens on reasoning.
- `pill catalog` records two models that failed on the 24 GB M4 (llama.cpp 1.1.0, 64k, three runs each), so Tier 3 was not run. gpt-oss-20b MXFP4 at reasoning effort low passed Tier 1 in 21-33 s but scored 22/22, 21/22 and 14/22 on Tier 2, stopping after 1-2 minutes. Xing4.0-29B-A4B IQ3_XXS (the maker's own file; Venastine-Research's does not load) miscopied the code in Pi's tool check in 2 of 3 runs and scored 0/22 at the Tier 2 cap in the third. See `evals/reports/tried-and-rejected.md`.
- `pill catalog` records four more failed setups on the 24 GB M4 (llama.cpp 1.1.0, 64k), so Tier 3 was not run. gpt-oss-20b with the EAGLE3 drafter at reasoning effort low passed Tier 1 but scored 18/22, 22/22 and 17/22 on Tier 2, no faster than without the drafter (20-26 tok/s). At reasoning effort medium or high it returned an empty Tier 1 reply in all 12 runs, as its 64-token reply went to reasoning. K2-Horizon-MoVA-36B-A4B Q2_K does not fit in GPU memory at 64k (0/22 at the Tier 2 cap, 0.12 tok/s); with a 4-bit cache it reaches 22.9 tok/s but wrote its Tier 1 tool call inside its thinking block. The DFlash drafter for gpt-oss-20b does not load on this build. See `evals/reports/tried-and-rejected.md`.

### Changed

- `pill bench run` keeps the Mac from going to sleep on idle while it runs (a `caffeinate` child that ends with pill), and its time limits and recorded times, Tier 1's request included, now count on the clock. Before, a sleeping Mac stopped the model and pill's timers together: a stuck Tier 2 run could outlive its cap by hours and be recorded as a few minutes long. A run the Mac still slept through for more than a minute (a closed lid) now ends with `interrupted: the Mac slept for …` and records nothing, so run it again.
- `pill bench run` builds Tier 2 in a short folder that is the same for every run (`~/.pill/ws/t2`), emptied before each run; what the model built is moved to the run's `tier2-workspace` folder afterwards, as before. Pi shows the model its working folder, and a model that copied the long timestamped path into its write calls got one character wrong, built a complete program in a sibling folder and scored 0/22.
- Thinking now follows the model's registration. `pill pi` and `pill bench run` start Pi with thinking on for a model registered as thinking (`reasoning = true` in `models.toml` or on its catalog family) and with thinking off for any other. Before, pill always passed `--thinking off`, and for a thinking model Pi then switched reasoning off on every request, so such a model was benchmarked and used silenced. Your own `--thinking` still wins, as does a level written in Pi's `--model <name>:<level>` shorthand, and `pill pi --model pill/<name>` follows that model's registration. Gemma 4 26B is registered as thinking in the catalog, so `pill pi` now opens it with thinking on: pass `--thinking off` for the old behaviour.
- Pi's entry for a thinking model now carries the output budget the benchmark gives it (32,768 tokens, or half the context window when that is smaller) in place of the registered `max_tokens`, so Pi runs the model the way it was measured. Models with thinking off keep their registered budget. pill updates its own `pill` provider in Pi's `models.json` on the next command, with the usual backup.
- `pill bench run` treats a model with thinking on differently in Tier 2: it gets a 32k output budget (half its context at most) and a 30-minute cap, where a model with thinking off keeps its 8,192-token budget and 15-minute cap. `--tier2-max-minutes` still overrides the cap, and the default is now the cap for each model's thinking mode.
- The pitch video on the landing page now opens with a 30-second pitch slide instead of "No subscription, no problem": it shows where pill helps (on a plane, on sensitive code), what you get (works offline once a model is downloaded, your code stays on your Mac, it runs on the chip you already have), that every model is benchmarked and scanned, and that pill is free and open source. The next slide no longer repeats that everything stays on your computer, and the poster shows the pitch slide. The video is 3 min 15 s (was 3 min 1 s).
- The README now opens with what you get before how it works: "Your coding agent, offline and private", then three benefits (works offline once a model is downloaded, your code stays on your Mac, runs on the chip you already have) and one line of proof.
- The landing page now opens with what you get: the headline reads "Your coding agent, offline and private." above the "You get tokens" lines, the line below says pill runs a coding agent on your own Mac, offline, private, on the chip you already have, and a row of three tiles (Works offline, Code stays on your Mac, Uses your own chip) sits between the top section and the pitch video. The page and sharing descriptions, and the sharing image, lead with the same benefit instead of "No subscription".

### Fixed

- pill no longer rewrites the installed LaunchAgent back to the `llama-server` on PATH when the plist points at a different build that still exists. A build chosen with `pill service install` under `PILL_LLAMA_SERVER` now stays in use until it is removed, then pill falls back to PATH as before. An explicit `PILL_LLAMA_SERVER` still wins.
- `pill pi --model=<name>` and `pill pi --thinking=<level>` no longer stop pill from adding its own `--model pill/<default>` and `--thinking`. Pi reads both only as two words (`--model <name>`), so the `=` form chose nothing and Pi was left without pill's default model.

## [0.7.0] - 2026-12-03

### Added

- Safe by default: pill scans every GGUF with [gguf-radar](https://github.com/Root0ne/gguf-radar). `pill pull` scans on Hugging Face before downloading (a flagged file is never downloaded) and in full afterwards (a flagged file it just downloaded is deleted), drafters included. A `MALICIOUS` file is blocked with no override; a `SUSPICIOUS` one until a person reads the findings and allows it with `--allow-suspicious`. `pill pull` refuses without gguf-radar and names `pipx install gguf-radar`; if a scan cannot finish, the file stays blocked until `pill scan` succeeds. `results.json` records each file's verdict, gguf-radar version and sha256; a blocked or unscanned file stays out of `models.ini` and Pi's provider, `pill`/`pill pi` and every benchmark scan it first and refuse it if it is still blocked, and `pill ls` shows `blocked (reason)`. The message prints the findings, how to report the model to Hugging Face and a report to paste (TOON for agents).
- `pill scan [model] [--allow-suspicious] [--rescan]` runs the full scan on a model's files, or on every GGUF in the models directory, for files pill did not just download: they are blocked, never deleted. A blocked file is scanned again when gguf-radar updates. `pill doctor` shows gguf-radar's version and where it was found, and which models are blocked.
- Upgrading: every GGUF already in your models directory is blocked until gguf-radar has scanned it. `pill`, `pill add`, `pill sync` and `pill bench run` scan a model's files the first time you use it (a full scan takes 6 to 90 seconds per file), or run `pill scan` once for all of them. A router started by an older pill can still load any file in the folder: run `pill stop --all` and `pill serve` once.
- README "Safe by default" section and a landing page section describing it.
- The pitch video on the landing page has a narrated "Safe by default" slide after the Pi slide (3 min 1 s, up from 2 min 35 s) covering both scans, that malicious and suspicious files are blocked and the person is pointed to Hugging Face, and that clean means safe to run based on the latest safety checks, and step 4 of the install slide now reads `pill bench run <model>` with a note that the first run downloads the model.
- `pill catalog` records Qwen3.8 27B UD-IQ3_XXS with harness-hub's Pi-adapted LoRA at 64k with a 4-bit cache on the 24 GB M4 (llama.cpp 1.1.0), in two arms. With z-lab's DFlash2 drafter (`qwen3.8-pi-df2`) it passed in 3 of 3 runs: Tier 1 148-160 s, Tier 2 22/22 at the 15-minute cap each time, 24 tok/s on pill's decode check (about 10 across agent replies), lowest free memory 8%, swap up as much as 3.4 GB. Its one Tier 3 run per task, in the report but not in the catalog table: Go 100, cleaning 100, insight 0 (at its cap), Kanban 100, nursery 100, Mars 96, tax 97. With the MTP head (`qwen3.8-pi-mtp`) it failed: one Tier 2 run wrote a plan for 15 minutes without calling a tool (0/22) and another never finished Tier 1's tool turn. MiniCPM stays the default. See `evals/reports/qwen38-27b-pi-adapted.md`.
- `pill bench run <name> --prompt-variant no-tests` runs the bare benchmark with "Write no tests and do not use TDD; check your work once, then stop." appended to Pi's system prompt for the Tier 2 build. Like `--personal` it is informational: no pass or fail, nothing added to `results.json`, results kept in `~/.pill/variants/results.json`, so a variant can never count as the baseline. The Tier 3 runner has the same switch, `evals/run.py run <task> --agent pi:<model> --variant no-tests`.
- `pill catalog` records Kintsugi-27B (CaryPalmer's 2.47-bit repack of Qwen3.8 27B) on the 24 GB M4 as `kintsugi-27b`: stock llama.cpp cannot load it, so it ran on the model's own MLX kit. Tier 1 passed in 186-189 s, but only 1 of 3 Tier 2 runs passed (22/22 at the cap with a tool-call loop, 20/22, 22/22 in 14.1 min) at 10 tok/s with 24% free memory and no swap, so Tier 3 was not run. See `evals/reports/tried-and-rejected.md`.
- `pill catalog` records Qwen3.8 27B UD-IQ3_XXS with the DFlash2 drafter, a 4-bit conversation cache (q4_0 keys and values) and a 64k window on the 24 GB M4 (llama.cpp 1.1.0, Tier 2 cap 60 minutes): 30 tok/s, lowest free memory 13%, Tier 2 22/22 in the two runs that reached it but both at the cap and one looping, Tier 3 cleaning 100 and insight 0. Not adopted. See `evals/reports/tried-and-rejected.md`.
- `pill catalog` records Tier 3 for Qwen3.8 27B UD-IQ3_XXS with z-lab's DFlash2 drafter on the 24 GB M4 (one run per task): Go 100, Kanban 100, Mars 100, tax 96, nursery 56, cleaning 0 (context overflow at 32k) and insight 0 (output limit). Not a new champion; MiniCPM-V 4.7 IQ2 stays the default. See `evals/reports/qwen38-27b.md`.
- `pill catalog` records Qwen3.8 27B UD-IQ3_XXS with z-lab's DFlash2 drafter on the 24 GB M4 (llama.cpp 1.0.0, 5% free-memory floor): Tier 2 scored 22/22 in 3 of 3 runs (two at the 15-minute cap), decode 29 tok/s against 14.8 with the MTP head, lowest free memory 8%, swap up 1.4 GB. The installed pill 0.6.0 printed failed for the capped runs; the repository gate passes them. See `evals/reports/tried-and-rejected.md`.
- `pill catalog` records Qwen3.6 Tier 3 results for the plain model (Go 66, cleaning 0, insight 0, Kanban 98, nursery 91, Mars 3, tax 56) and two runs with the DFlash drafter (Go 74, cleaning 0, insight 0, Kanban 89, nursery 96, Mars 72, tax 94), and Qwen3.8 27B with its MTP head on the 24 GB M4: UD-IQ3_XXS scored 22/22 and UD-IQ4_XS 21/22 on Tier 2 only at the 15-minute cap (14 tok/s against 6 to 7 without), so neither passed and Tier 3 was not run.
- `pill catalog` records Ternary Bonsai 2.5 27B Q2_0 on the 24 GB M4 (llama.cpp 1.0.0, 32k, thinking off, Tier 1 limit 300 s): plain, Tier 1 144 s and Tier 2 20/22 at the cap at 9 tok/s; with its MTP head, Tier 1 160 s and Tier 2 22/22 at the cap at 11 tok/s, but Tier 3 cleaning and insight scored 0. Not adopted. See `evals/reports/ternary-bonsai-2-5-27b.md`.
- `pill catalog` records Qwen3.6 35B-A3B UD-IQ2_M with and without ggml-org's DFlash drafter, and MiniCPM-V 4.7 with that drafter, on the 24 GB M4 (llama.cpp 1.0.0, 5% free-memory floor): none passed Tier 2 in 3 of 3 runs. Qwen3.6 with the drafter decodes at 50 tok/s (29 without) and scored Tier 3 Go 40, cleaning 0, insight 0, Kanban 86, nursery 94, Mars 93, tax 85 in one run per task.
- `pill catalog` records an Inkling 2 Mini retest on the 24 GB M4 with Unsloth's llama.cpp build (b12588-mix), 32k context and thinking off: UD-IQ4_XS failed Tier 1 on memory (4% free), UD-Q3_K_XL passed Tier 1 in 83 s but scored 20/22 on Tier 2 at the 15-minute cap, and UD-Q3_K_XL with the model's DSpark MTP drafter (16 tok/s against 12) failed Tier 1 on memory (8% free). Prompt processing rose from 10.8 to about 112 tok/s. See `evals/reports/tried-and-rejected.md`.
- `pill catalog` records Thinking Machines' Inkling 2 Mini (UD-IQ4_XS, mainline llama.cpp b12606) on the 24 GB M4 as `inkling-2-mini`: it failed Tier 1 in all three runs (the 6,815-token request took 630-700 s against 300 s, prompt processing 10.8 tok/s), so Tier 2 and 3 were not run. See `evals/reports/tried-and-rejected.md`.
- `pill catalog` records RadixArk DaisyRose-27B (a Qwen3.8 27B fine-tune) on the 16 GB M2 Pro as `daisyrose-27b` and `daisyrose-27b-mtp`: IQ2_XS and IQ2_XXS passed Tier 1 in 116-121 s but scored 21/22 and 20/22 on Tier 2 at the 15-minute cap; IQ2_S and IQ2_XXS with the model's own MTP head (16 tok/s against 9) failed Tier 1 on memory (8% and 7% free). See `evals/reports/daisyrose-27b.md`.
- `pill bench run <name> --personal` and `pill bench summary --personal` run Tier 1 and 2 with a copy of your own Pi setup (skills, `AGENTS.md`, extensions, online; session history and Hindsight left out) and show the result beside the bare run. It is informational: no pass or fail, Tier 1 reports the Pi tool check and its extra seconds, and results go only to `~/.pill/personal/results.json`, so it never changes whether a model passes or whether Pi lists it.
- `pill catalog` records two more 24 GB M4 results: Gemma 4 26B-A4B UD-Q4_K_S failed Tier 1 on memory (6% free) and Qwen3.6 35B-A3B UD-Q3_K_S passed Tier 1 but Tier 2 scored 22, 22 and 20 of 22 with one run at the cap. Neither replaces MiniCPM. See `evals/reports/bigger-models.md`.
- `pill catalog` records Nemotron 3.5 Lightning 30B-A3B Q4_0 (ggml-org) on the 24 GB M4 as `nemotron3.5-30b`: it failed Tier 1 on memory in all three runs (3 to 4% free against the 10% floor), so Tier 2 was not run. See `evals/reports/tried-and-rejected.md`.
- `pill catalog` lists Nous Research Arete-27B on the 24 GB M4: `arete-27b` (IQ4_XS, Tier 2 22/22 in all three runs but Tier 1 129-144 s) and `arete-27b-mtp` (IQ3_XXS with the base model's MTP head, Tier 2 21, 22 and 20 of 22). Neither passes the default gate; MiniCPM stays the default. See `evals/reports/arete-27b.md`.
- `pill catalog` records Qwen3.8 27B with harness-hub's Pi-adapted LoRA on UD-IQ3_XXS as `qwen3.8-27b-pi`: Tier 2 scored 22/22 in all three runs with fewer tool calls than the base model, but Tier 1 took 138-146 s and one Tier 2 run hit the 30-minute cap (it passes under the new gate, see Changed). MiniCPM stays the default. See `evals/reports/qwen38-27b-pi-adapted.md`.
- `pill catalog` records SenseNova-Loop-9B Q4_K_M (official GGUF) as a no-go, `sensenova-loop-9b`: it needs SenseNova's own llama.cpp fork (stock llama.cpp cannot load it) and, run that way on the 24 GB M4, failed Tier 1 at 86 s against 60 s (about 6 tokens/s). A relaxed rerun passed Tier 1 and scored 19/22 on Tier 2 at the cap. Not worth re-testing unless the engine gets faster. See `evals/reports/tried-and-rejected.md`.

### Changed

- The router no longer starts with `--models-dir`, so it can load only the models in `models.ini`: with the folder option llama-server also served every GGUF in the models directory by file name, scanned or not. `pill service install` rewrites the LaunchAgent to match.
- `minicpm` now runs MiniCPM-V 4.7 IQ2 with openbmb's DSpark drafter, 7 tokens ahead, at 64k with thinking off. `pill pull minicpm` downloads the 0.4 GB drafter beside the weights, `pill add minicpm` serves the two together, `pill rm` deletes the drafter with the last model that uses it, and a model whose drafter is missing is reported as missing. On the 24 GB M4, pill's speed check read 67.5 to 71.0 tok/s in four of five runs (34.6 in one), against 20.4 to 27.7 tok/s without the drafter in the same batch. Its catalog record is the overnight batch's: Tier 2 22/22 in all five runs, four of five gate passes (one run dipped to 4% free memory). MiniCPM alone stays available as `minicpm-base`, under its old name `minicpm-v4-7-adiq2xsiq2xxs-64k`. See `evals/reports/llama-cpp-overnight-batch.md`.
- Models outside the catalog now default to a 64k context window (was 32k): `pill add` without `--ctx`. Pass `--ctx` to keep another size.
- pill writes a per-model compaction rule into Pi's `settings.json` (`compaction.modelOverrides["pill/<model>"].reserveTokens`, a fifth of the window), so Pi starts compacting at 80% of each pill model's window. Only `pill/` entries are touched, with a `settings.json.bak` backup and an atomic write; benchmark runs get the same rule in their throwaway Pi folder.
- The benchmark gate is less strict about speed so slow but accurate models are not thrown away: Tier 1 now allows 300 s (it was 60 s), and a Tier 2 run that scores full marks but is stopped by the time cap passes (a tool-call loop still fails). `pill catalog` reads the same rule, so four 24 GB M4 results now pass: Qwen3.8 27B with the Pi-adapted LoRA (`qwen3.8-27b-pi`, Tier 1 142-157 s, Tier 2 22/22 at the 30-minute cap, Tier 3 medians Go 90, cleaning 96, insight 0, Kanban 100, nursery 94, Mars 96, tax 96), Muse 30B with DFlash, Muse 30B and Gemma 4 26B IQ3_S. Speed stays visible in the seconds, minutes and tokens-per-second columns, and passes are listed fastest first; MiniCPM stays the default. The separate `relaxed` verdict is gone.
- The pill skill and README state the benchmark ladder for a new model: Tier 1 and 2 first, Tier 3 only if it passes, the personal Tier 3 only if it performs well there.
- `pill catalog` shows the default MiniCPM model's Tier 1 and Tier 2 times again (`pass (36s)`, `22/22 3.6m`), taken from its 29 October 2026 benchmark run.

### Fixed

- `pill bench run <name> --personal` leaves the Hindsight skills out of its copy of your Pi folder, as it already left out the Hindsight add-on, so a personal run cannot use your Hindsight memory service through them.
- A model that failed its benchmark and then had its settings or file changed no longer shows as `unverified` while Pi hides it, and `pill` no longer launches Pi on it. `pill ls` now shows it, and a model whose benchmark never finished, as `candidate`: not offered to Pi until `pill add <name> --unverified` or a passing benchmark. Existing `results.json` files are migrated on first read.
- pill is built with Go 1.27.4, which fixes a `net/http` vulnerability (GO-2026-6859) present in the Go 1.27.3 standard library that the router, Hugging Face and catalog downloads use.
- The router log `~/.pill/logs/server.log` no longer grows without limit. Whenever pill starts or checks the router (`pill serve`, `pill`, `pill bench run`, `pill add`, `pill rm`, `pill sync`, `pill service install`), a log over 64 MiB has its newest 16 MiB kept in `server.log.1` and is emptied in place, which also works while a router (detached or the launchd service) keeps running. An existing oversized log is trimmed the first time.
- When a llama.cpp upgrade removes the build the running router was started from, `pill doctor` now fails its `router` check and names the removed file, and `pill`, `pill serve`, `pill bench run`, `pill add`, `pill sync` and `pill rm` stop with the same message, instead of every model load timing out (which made `pill bench run` mark the model failed). The fix it gives is `pill stop --all`, then `pill serve`.

## [0.6.0] - 2026-11-06

### Changed

- `pill catalog` is one table with one row per model and short IDs. The columns are `id`, `quant`, `ctx`, `tier_1`, `tier_2` (x/22), `tier_3` (Go|cleaning|insight|Kanban|(nursery,Mars,tax)), `tok_s` and `free_mem`; the default is marked `*` to the left of its ID. Rows stay under 90 characters. The reasons, notes, run counts, swap, the separate download table and the `recommendations` and `tried_on_this_mac` blocks are gone, and the agent format adds a `source` field with the Hugging Face reference. A model measured on this Mac now shows its result even when its memory minimum says it is too small, so a failed run no longer appears as `too-small` in one place and `failed` in another.
- Catalog models have short IDs (`minicpm` for MiniCPM-V 4.7). `pill pull`, `pill add`, `pill bench run`, `pill default` and `pill rm` accept the ID, `id:quant` for a model with two files (`gemma4-26b:q3kxl`), and the old long names as before. The ID-to-source mapping lives in `catalog.toml`.
- `pill catalog` shows the measured Tier 1 time and Tier 2 time again, inside the existing columns (`pass (48s)`, `22/22 4.9m`), and marks a model's verdict after the ID: `✓` when it passed, `✗` only on a row whose Tier 1 reads `fail`, and nothing on a run that passed Tier 1 but failed another limit (such as swap growth), so it no longer reads as a pass. The agent format adds a `verdict` field, which says `FAIL` for every failed run. Tables print one space between columns, which keeps rows under 90 characters.
- `pill catalog` prints the human table by default, also when piped. The agent format is now `--format agent` (`--format toon` still works) and is accepted by every command. Callers that parsed the piped TOON of `pill catalog` must pass `--format agent`; the pill skill now says so.
- `pill catalog` reads as a report for people: it opens with `Chip` and `Memory` (`24GB RAM`) instead of `chip` and `ram_gb`, marks the default with `*` to the left of its ID, and shows Tier 1 as `pass (29s)`. On a terminal those facts, the column headings and the verdict marks (`✓` green, `✗` red) are in colour; piped output and `NO_COLOR` stay plain. The agent format keeps its field names.
- `pill catalog` has no relaxed verdict. A run that passed only with looser limits than pill's is a fail: Tier 1 reads `fail (111s)`, the mark is `✗` and the agent `verdict` is `FAIL`.

## [0.5.0] - 2026-11-06

### Added

- Homebrew source builds can include their source commit in `pill version`.
- `pill catalog` rows (recommendations and the "tried on this Mac" block) now carry `memory` (lowest free memory and swap growth) and `tier3` (score per task) when the measurement has them, and `-` when it does not. The "tried on this Mac" block also always lists a failed catalog model (such as the default MiniCPM-V 4.7, which fails Tier 1 on a 16 GB M2 Pro) even when it ranks below the closest five.
- Catalog measurements for a 16 GB Apple M2 Pro (Tier 1 and 2, llama.cpp build 11960, 2026-11-04): 12 runs including the default MiniCPM-V 4.7, which fails Tier 1 on memory there. `pill catalog` on that Mac now lists the closest tried models. See `evals/reports/m2-pro-16gb-2026-11-04.md`.
- `pill catalog` shows a `tried_on_this_mac` block when fewer than three models pass on this Mac. It lists the closest failed or relaxed runs on your exact chip and memory (up to five), with Tier 1 time, Tier 2 score and time, tokens per second and the reason, so a 16 GB Mac sees the best it can get. Catalog measurements now also record Tier 1 seconds, Tier 2 score and minutes, lowest free memory, swap growth, the failure reason and Tier 3 scores. Results from the benchmark reports are backfilled, including models that are not offered for download. A run that pushes more than 4 GB to swap no longer counts as a recommendation, and recommendation rows carry a `note`.
- `pill catalog` is per device. It detects this Mac's chip and memory and shows up to three models that passed both standard benchmark tiers on that exact chip and memory, with strength tags, tier results, tokens per second and when they were measured. It shows an empty list, not a guess, when no result exists for the device, and `unverified` when detection fails. The `recommended` column is now `yes`, `unmeasured`, `relaxed`, `failed`, `too-small` or `unverified`.
- The catalog lists MiniCPM-V 4.7 (`pill pull minicpm-v4-7`), the tested champion on a 24 GB M4. The catalog holds only references to model files, never weights.
- README: "Use the models from another agent" explains pointing any OpenAI-compatible tool at `http://127.0.0.1:11435/v1` after `pill serve` (any API key works, no authentication, local only).
- Shell completion offers model names. `pill add`, `pill pull` and `pill bench run` complete catalog and registered names (`add` also local GGUF files); `pill rm` and `pill default` complete registered names. Load it with `source <(pill completion zsh)`.

### Fixed

- `pill catalog` no longer recommends a model below its stated memory minimum (a 16 GB Mac used to be offered the 24 GB Gemma variant).
- `pill bench run` refuses to start while another benchmark is running, and `pill` refuses to open Pi while a benchmark runs or the router serves a model other than your default, so a second model can no longer be loaded under a running benchmark. A benchmark ended by a hangup, interrupt or termination now stops its Pi agent and everything the agent started, and the next benchmark ends an agent left behind by one that was killed with SIGKILL.
- A scratch `PILL_HOME` now ignores a LaunchAgent installed for another pill home and starts a detached router. It cannot replace or remove that LaunchAgent through `pill serve` or `pill service`.
- `tok_per_s` in `pill bench run` and `bench summary` measures real decoding speed. It used to come from the agent-sized request, whose reply is only a few tokens, so the figure was mostly start-up overhead (5 tok/s for a model that decodes at 28). Tier 1 now times a 128-token generation on the warm model; results recorded before this change keep the old figure.

## [0.4.1] - 2026-10-08

### Changed

- The logo is one ASCII row, `(pi|ll)`: the word as a capsule, left half blue, right half on a red block. It sits on its own line above the output.

### Fixed

- The Tier 2 verifier ignores property order. A correct `newGame` returning `{turn, board, winner}` used to fail the shape and mutation checks and lose its model. The verifier still rejects a `legalMoves` array with a missing element.
- `pill bench run` exits 1 on any failed result, including when you decline to demote a model that passed before, so `bench run ... && ...` stops. `bench summary` puts only passing runs in the top group.
- Every change to the model list runs under a cross-process lock, including the regeneration of `models.ini` and Pi's provider. A benchmark that finishes while you `add`, `rm` or `pull` no longer overwrites your change. It records no verdict for a model removed or changed in the meantime. `pill rm` of an unknown name writes nothing.
- pill tracks each downloaded file by repository and remote path, not by name alone:
  - Two repositories with the same file name no longer share or overwrite one file, even when pulled at the same moment.
  - Explicit file references follow the same rule, and a quantisation never picks up another repository's file.
  - A name that exists in several folders of one repository needs its folder: `owner/repo/sub/model.gguf`.
  - A registered model keeps its Hugging Face source, so `pill sync` works on another machine.
  - A catalog model referenced by repository resolves to the same entry before and after download.
- `pill sync` registers every declared model whose file is present, such as two context sizes sharing one GGUF, and keeps existing benchmark verdicts.
- A context size that is not a multiple of 1024 gets its own exact name, so `8192` and `9000tok` no longer collide on `8k`. Those names resolve again. A lowercase `ud-` quantisation matches the catalog.
- `pill default` keeps `config.toml` valid when the file has an indented or quoted `default` key, nested arrays or multi-line strings. It refuses to write a file it cannot read back.
- `pill stop` and `pill bench` never unload models on, or stop, a llama-server that pill did not start. `pill stop --all` ends the router, or boots the LaunchAgent out, even when `/health` fails or unloading errors. pill reports unload failures and timeouts instead of treating them as success. pill decides ownership of the port from the process, not from `/health`.
- A pid file left by a router on another `PILL_PORT` no longer lets `pill stop` end the wrong router.
- A LaunchAgent router notices changed models, presets, removed models and changed settings (port, paths, idle time). `pill serve` refreshes the installed LaunchAgent for them, unless its router has a model loaded or another process holds the new port. `pill stop --all` on a different `PILL_PORT` leaves the service alone. `pill doctor` warns when the service is out of date.

## [0.4.0] - 2026-10-08

### Added

- `pill service install|uninstall`: an optional launchd LaunchAgent that starts the router at login and restarts it if it dies. `pill serve`, `pill stop --all`, `pill ps` and `pill doctor` understand it (`stop --all` boots the job out, because a plain SIGTERM would be undone by KeepAlive).
- `pill skill install [--dir]`: install the embedded agent skill into Pi's skills directory.
- `pill sync [--bench]`: download the models declared in `models.toml` that are missing on this machine and register them as unverified; `--bench` then benchmarks the unverified ones.
- `pill bench summary` has a `result` column: a run can score 22/22 and still fail the gate (for example by hitting the Tier 2 cap).
- `pill bench run` names a stuck agent: when Tier 2 hits its cap because the model repeated the same tool call over and over, the reason says so.

### Changed

- The Tier 1 prompt is calibrated to about 8K tokens (measured 7.9K on Gemma 4), as designed.

## [0.3.0] - 2026-10-08

### Added

- `pill bench run <name> [--runs N]`: the gate. Tier 1 sends an agent-sized request (about 8K tokens) from a cold start and runs a Pi tool-calling turn; Tier 2 has the model build a small tic-tac-toe engine and CLI from a spec under a 15 minute cap, scored by a hidden 22-check verifier run with Node. A model passes only when every run passes. Memory (free %, swap, pressure, GPU) is sampled every 5 seconds throughout. Thresholds are flags (`--tier1-max-seconds`, `--min-free-pct`, `--tier2-max-minutes`).
- A failed gate exits 1 and removes the model from Pi; a pass removes the `(unverified)` marker. Demoting a previously passed model asks for confirmation on a terminal.
- `pill bench summary [--all]`: ranking of benchmarked models, flagging results from an older llama.cpp build.
- `pill ls` shows a note column; `pill doctor` warns when a benchmark predates the installed llama.cpp.
- Results are written to `~/.pill/benchmark/<timestamp>-<name>/result.json`.

## [0.2.0] - 2026-10-08

### Added

- `pill pull <name>`: download a GGUF from Hugging Face (catalog name, `hf.co/owner/repo:QUANT`, or `owner/repo/file.gguf`) with resume and sha256 verification against Hugging Face's checksum. `HF_TOKEN` is read from the environment and never stored. Pull never registers a model.
- `pill ls`: local models with state (`pulled`, `unverified`, `passed`, `failed`, `missing`), size and default marker.
- `pill rm <name>`: remove an entry from models.toml, models.ini and Pi; delete the GGUF when no other entry uses it. Removing something already gone is a no-op.
- `pill catalog`: built-in models with the variant recommended for this machine's RAM.
- Models outside the catalog work with `--ctx` and generic defaults.

## [0.1.0] - 2026-10-08

### Added

- `pill` / `pill pi`: start the llama.cpp router if needed and open Pi on the default model with thinking off.
- `pill serve`, `pill stop [--all]`, `pill ps`: manage the detached router.
- `pill add <name> --unverified` and `pill default`: register local GGUFs with the router and Pi.
- `pill doctor` and `pill version`.
- Generated `models.ini` for llama-server router mode; the `pill` provider is merged into Pi's `models.json` without touching other providers.
- Built-in catalog with Gemma 4 26B-A4B (UD-IQ4_XS and UD-Q3_K_XL, 64K context).
- Human output on a terminal; TOON output, `help[n]:` next steps and exit codes 0/1/2 otherwise.
