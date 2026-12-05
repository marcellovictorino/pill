# Contributing

Issues (bug reports, model results, ideas) are welcome. Pull requests are not accepted; please open an issue instead.

When reporting a problem, include the output of `pill doctor`. For model results, include `pill bench summary`.

## Maintainers: trying a newer llama.cpp

`scripts/llama_cpp.py` (Python 3.11+, standard library only) moves pill to a newer llama.cpp on purpose, never automatically. The `pill` binary does not use it. `<version>` is a stable release (`1.1.1`, which names build `b12977` in its `nightly-tag.txt`) or a build tag.

```bash
scripts/llama_cpp.py install 1.1.1   # official macOS arm64 tarball, sha256 checked against GitHub's digest, unpacked to ~/.pill/llama-cpp/b12977/
scripts/llama_cpp.py try 1.1.1       # Tier 1 on the default model with that build, beside its latest result (--tier2 for Tier 2 too)
scripts/llama_cpp.py use 1.1.1       # reinstall the service on it, and repoint ~/.pill/llama-cpp/current
scripts/llama_cpp.py use path        # back to the llama-server on PATH (Homebrew's)
scripts/llama_cpp.py list            # installed builds and the one the service runs
```

`try` unloads the live router's model, then benchmarks in a scratch pill home on a spare port with its own Pi folder, so the live router, `results.json` and Pi's settings stay untouched. `use` refuses while a model is loaded. Builds are never removed for you. Run `python3 -m unittest scripts/test_llama_cpp.py` after editing the script.
