#!/usr/bin/env python3
"""Maintainer helper for moving pill to a newer llama.cpp, one deliberate step at a time.

Not part of pill: the binary never imports, embeds or reads this file. Standard
library only (Python 3.11+). Nothing here bumps on its own and builds are never
removed automatically.

    llama_cpp.py install <version|bNNNNN>   download and verify an official macOS build
    llama_cpp.py try <version> [model]      Tier 1 on a candidate, in a scratch pill home
    llama_cpp.py use <version|path>         point the service at a build (or back at PATH)
    llama_cpp.py list                       installed builds and the one in use

<version> is a stable release such as 1.1.1 (its nightly-tag.txt names the
build: v1.1.1 is b12977) or a build tag such as b12977.
"""

import argparse
import hashlib
import json
import os
import plistlib
import re
import shutil
import socket
import subprocess
import sys
import tarfile
import tempfile
import tomllib
import urllib.request
from pathlib import Path

REPO = "ggml-org/llama.cpp"
ROOT = Path(os.environ.get("PILL_LLAMA_CPP_DIR") or Path.home() / ".pill" / "llama-cpp")
LIVE_HOME = Path.home() / ".pill"
LIVE_CONFIG = Path(os.environ.get("XDG_CONFIG_HOME") or Path.home() / ".config") / "pill"
PLIST = Path.home() / "Library" / "LaunchAgents" / "com.marcellovictorino.pill.plist"
PILL = os.environ.get("PILL_BIN", "pill")
TAG_RE = re.compile(r"^b\d+$")
TRY_TIMEOUT_SECONDS = 3600
# `pill bench run` has no Tier 1 only switch. A Tier 2 cap this small (3 s)
# ends Tier 2 at once, so the scratch result is Tier 1's.
TIER1_ONLY_CAP_MINUTES = "0.05"


class Fail(Exception):
    pass


def request(url: str, accept: str | None = None):
    headers = {"User-Agent": "pill-maintainer-script"}
    if accept:
        headers["Accept"] = accept
    token = os.environ.get("GITHUB_TOKEN")
    if token and url.startswith("https://api.github.com/"):
        headers["Authorization"] = f"Bearer {token}"
    return urllib.request.urlopen(urllib.request.Request(url, headers=headers), timeout=60)


def resolve_tag(ref: str) -> str:
    """A build tag passes through; a stable version maps to its nightly tag."""
    if TAG_RE.match(ref):
        return ref
    version = ref.removeprefix("v")
    if not re.match(r"^\d+\.\d+\.\d+$", version):
        raise Fail(f"{ref!r} is neither a stable version (1.1.1) nor a build tag (b12977)")
    url = f"https://github.com/{REPO}/releases/download/v{version}/nightly-tag.txt"
    try:
        tag = request(url).read().decode().strip()
    except OSError as e:
        raise Fail(f"cannot read nightly-tag.txt for v{version}: {e}") from e
    if not TAG_RE.match(tag):
        raise Fail(f"nightly-tag.txt for v{version} holds {tag!r}, not a build tag")
    return tag


def asset_digest(tag: str, name: str) -> str:
    url = f"https://api.github.com/repos/{REPO}/releases/tags/{tag}"
    try:
        release = json.load(request(url, "application/vnd.github+json"))
    except OSError as e:
        raise Fail(f"cannot read release {tag}: {e}") from e
    for asset in release.get("assets", []):
        if asset["name"] == name:
            digest = asset.get("digest") or ""
            if not digest.startswith("sha256:"):
                raise Fail(f"GitHub gives no sha256 digest for {name}; refusing to install it unchecked")
            return digest.removeprefix("sha256:")
    raise Fail(f"release {tag} has no asset {name}")


def download(url: str, dest: Path) -> str:
    h = hashlib.sha256()
    try:
        with request(url) as resp, dest.open("wb") as out:
            while chunk := resp.read(1 << 20):
                h.update(chunk)
                out.write(chunk)
    except OSError as e:
        raise Fail(f"download of {url} failed: {e}") from e
    return h.hexdigest()


def extract_flat(archive: Path, dest: Path) -> None:
    """Unpack with the tarball's single top folder removed, refusing any entry
    that would land, or link, outside dest."""
    root = dest.resolve()
    with tarfile.open(archive) as tar:
        for m in tar.getmembers():
            parts = Path(m.name).parts[1:]
            if not parts:
                continue
            target = root / Path(*parts)
            if not target.resolve().is_relative_to(root):
                raise Fail(f"archive entry {m.name!r} escapes the build folder")
            if m.issym() and not (target.parent / m.linkname).resolve().is_relative_to(root):
                raise Fail(f"archive link {m.name!r} points outside the build folder")
            if m.islnk() or not (m.isfile() or m.isdir() or m.issym()):
                raise Fail(f"archive entry {m.name!r} is not a plain file, folder or symlink")
            m.name = str(Path(*parts))
            tar.extract(m, root, filter="fully_trusted")


def server_version(binary: Path) -> str:
    out = subprocess.run([str(binary), "--version"], capture_output=True, text=True, timeout=60)
    text = (out.stdout + out.stderr).strip()
    if out.returncode != 0:
        raise Fail(f"{binary} --version exited {out.returncode}: {text}")
    return next((ln for ln in text.splitlines() if ln.startswith("version:")), text.splitlines()[-1])


def build_dir(tag: str) -> Path:
    return ROOT / tag


def server_of(tag: str) -> Path:
    return build_dir(tag) / "llama-server"


def install(ref: str) -> str:
    tag = resolve_tag(ref)
    if server_of(tag).exists():
        print(f"{tag}: already installed at {build_dir(tag)}")
        return tag
    name = f"llama-{tag}-bin-macos-arm64.tar.gz"
    want = asset_digest(tag, name)
    ROOT.mkdir(parents=True, exist_ok=True)
    # Everything this run creates lives in these two paths, so a failed check
    # removes exactly them and nothing installed before.
    staging = ROOT / f".{tag}-staging"
    if staging.exists():
        raise Fail(f"{staging} exists from an interrupted install; remove it and run again")
    work = Path(tempfile.mkdtemp(prefix=f".{tag}-download-", dir=ROOT))
    try:
        archive = work / name
        print(f"{tag}: downloading {name}")
        got = download(f"https://github.com/{REPO}/releases/download/{tag}/{name}", archive)
        if got != want:
            raise Fail(f"sha256 mismatch for {name}: GitHub says {want}, the download is {got}")
        print(f"{tag}: sha256 {got} matches GitHub's digest")
        staging.mkdir()
        extract_flat(archive, staging)
        print(f"{tag}: {server_version(staging / 'llama-server')}")
        staging.rename(build_dir(tag))
    except BaseException:
        shutil.rmtree(staging, ignore_errors=True)
        raise
    finally:
        shutil.rmtree(work, ignore_errors=True)
    print(f"{tag}: installed at {build_dir(tag)}")
    return tag


def default_model() -> str:
    with (LIVE_CONFIG / "config.toml").open("rb") as f:
        name = tomllib.load(f).get("default")
    if not name:
        raise Fail("config.toml has no default model; name one: llama_cpp.py try <version> <model>")
    return name


def live_status() -> dict[str, str]:
    out = subprocess.run([PILL, "ps", "--format", "agent"], capture_output=True, text=True)
    if out.returncode != 0:
        raise Fail(f"pill ps failed: {out.stdout.strip() or out.stderr.strip()}")
    return dict(ln.split(": ", 1) for ln in out.stdout.splitlines() if ": " in ln)


def latest_result(results_file: Path, model: str) -> dict | None:
    try:
        latest = json.loads(results_file.read_text())["models"][model]["latest"]
        run = latest["runs"][0]
    except (OSError, KeyError, IndexError, ValueError):
        return None
    return {
        "build": latest.get("env", {}).get("llama_cpp", "unknown"),
        "tier1_pass": run.get("tier1_pass"),
        "tier1_seconds": run.get("tier1_seconds"),
        "tok_s": run.get("gen_tok_per_sec"),
        "min_free_pct": run.get("min_free_pct"),
        "swap_growth_mb": run.get("swap_growth_mb"),
    }


def loaded_model() -> str | None:
    # `pill ps` prints "loaded: none" when the router holds nothing; that text is not a model.
    loaded = live_status().get("loaded")
    return None if loaded in (None, "", "none") else loaded


def spare_port() -> int:
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def seed_scratch_home(scratch: Path) -> None:
    """Copy only what a benchmark reads. results.json is rebuilt from the scan
    verdicts, so the live results file is neither read back nor written."""
    cfg = scratch / "config"
    cfg.mkdir(parents=True)
    text = (LIVE_CONFIG / "config.toml").read_text()
    if "models_dir" not in tomllib.loads(text):
        # The default models folder sits under the pill home; point the scratch
        # home at the real one rather than copying gigabytes.
        text += f'\nmodels_dir = "{LIVE_HOME / "models"}"\n'
    (cfg / "config.toml").write_text(text)
    shutil.copy(LIVE_CONFIG / "models.toml", cfg / "models.toml")
    live = json.loads((LIVE_HOME / "results.json").read_text())
    seed = {"version": live.get("version", 2), "models": {}, "files": live.get("files", {}), "scans": live.get("scans", {})}
    (scratch / "results.json").write_text(json.dumps(seed, indent=2))


def fmt(v, unit="", digits=1) -> str:
    return "-" if v is None else f"{v:.{digits}f}{unit}"


def print_comparison(model: str, tag: str, before: dict | None, after: dict | None) -> None:
    def col(r: dict | None) -> list[str]:
        if not r:
            return ["no result"] * 6
        return [r["build"], "pass" if r["tier1_pass"] else "FAIL", fmt(r["tier1_seconds"], " s"),
                fmt(r["tok_s"]), fmt(r["min_free_pct"], "%", 0), fmt(r["swap_growth_mb"], " MB", 0)]

    labels = ["llama.cpp build", "tier 1", "tier 1 seconds", "tokens per second", "minimum free memory", "swap growth"]
    print(f"\n{model}: Tier 1 on {tag} beside the latest result on the build in use")
    print(f"{'':22}{'in use':40}candidate")
    for label, a, b in zip(labels, col(before), col(after)):
        print(f"{label:22}{a:40}{b}")


def pill_stop() -> None:
    out = subprocess.run([PILL, "stop", "--format", "agent"], capture_output=True, text=True)
    if out.returncode != 0:
        raise Fail(f"pill stop failed, so a live model may still be loaded: {out.stdout.strip() or out.stderr.strip()}")
    loaded = loaded_model()
    if loaded:
        raise Fail(f"the router still has {loaded} loaded; the candidate's readings would be distorted")


def try_build(ref: str, model: str | None, tier2: bool) -> None:
    tag = install(ref)
    model = model or default_model()
    before = latest_result(LIVE_HOME / "results.json", model)
    # One GPU, shared memory: a model left loaded by the live router would
    # distort the candidate's free-memory and swap readings.
    pill_stop()
    scratch = Path(tempfile.mkdtemp(prefix="pill-try-"))
    try:
        seed_scratch_home(scratch)
        env = dict(os.environ,
                   PILL_HOME=str(scratch),
                   PILL_PORT=str(spare_port()),
                   PI_CODING_AGENT_DIR=str(scratch / "pi-agent"),
                   PILL_LLAMA_SERVER=str(server_of(tag)))
        cmd = [PILL, "bench", "run", model, "--format", "agent"]
        if not tier2:
            cmd += ["--tier2-max-minutes", TIER1_ONLY_CAP_MINUTES]
        print(f"running {'Tier 1 and 2' if tier2 else 'Tier 1'} on {model} with {tag}")
        try:
            run = subprocess.run(cmd, env=env, timeout=TRY_TIMEOUT_SECONDS)
        finally:
            subprocess.run([PILL, "stop", "--all", "--format", "agent"], env=env, capture_output=True)
        after = latest_result(scratch / "results.json", model)
        print_comparison(model, tag, before, after)
        if not after:
            raise Fail(f"pill bench run exited {run.returncode} with no result")
    finally:
        shutil.rmtree(scratch, ignore_errors=True)
    print(f"\nto adopt it: llama_cpp.py use {ref}")


def service_binary() -> Path | None:
    try:
        args = plistlib.loads(PLIST.read_bytes()).get("ProgramArguments") or []
    except (OSError, plistlib.InvalidFileException):
        return None
    return Path(args[0]) if args else None


def use(target: str) -> None:
    link = ROOT / "current"
    env = dict(os.environ)
    new_target = None
    if target == "path":
        env.pop("PILL_LLAMA_SERVER", None)
    else:
        tag = resolve_tag(target)
        if not server_of(tag).exists():
            raise Fail(f"{tag} is not installed; run: llama_cpp.py install {target}")
        env["PILL_LLAMA_SERVER"] = str(server_of(tag))
        new_target = build_dir(tag)
    if link.exists() and not link.is_symlink():
        raise Fail(f"{link} is not a symlink; not touching it")
    loaded = loaded_model()
    if loaded:
        raise Fail(f"the router has {loaded} loaded; free it (pill stop) and run this again")
    done = subprocess.run([PILL, "service", "install", "--format", "agent"], env=env, capture_output=True, text=True)
    if done.returncode != 0:
        raise Fail(f"pill service install failed: {done.stdout.strip() or done.stderr.strip()}")
    # Repoint only after the service took the change, so `current` never names
    # a build the service is not running.
    link.unlink(missing_ok=True)
    if new_target:
        link.symlink_to(new_target, target_is_directory=True)
    print(done.stdout.strip())
    print(f"service binary: {service_binary() or 'unknown (plist unreadable)'}")


def list_builds() -> None:
    in_use = service_binary()
    link = ROOT / "current"
    tags = sorted((p.name for p in ROOT.glob("b*") if TAG_RE.match(p.name) and server_of(p.name).exists()),
                  key=lambda t: int(t[1:])) if ROOT.exists() else []
    print(f"service binary: {in_use or 'not installed'}")
    print(f"current link:   {link.resolve() if link.is_symlink() else 'not set'}")
    print("installed builds:")
    for tag in tags:
        print(f"  {tag}{' (in use)' if in_use and in_use.resolve() == server_of(tag).resolve() else ''}")
    if not tags:
        print("  none")


def main(argv: list[str]) -> int:
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(dest="cmd", required=True)
    sub.add_parser("install", help="download and verify a build").add_argument("version")
    t = sub.add_parser("try", help="Tier 1 on a candidate in a scratch pill home")
    t.add_argument("version")
    t.add_argument("model", nargs="?")
    t.add_argument("--tier2", action="store_true", help="run Tier 2 in full as well")
    sub.add_parser("use", help="point the service at a build, or 'path' for Homebrew's").add_argument("target")
    sub.add_parser("list", help="installed builds and the one in use")
    args = p.parse_args(argv)
    try:
        match args.cmd:
            case "install":
                install(args.version)
            case "try":
                try_build(args.version, args.model, args.tier2)
            case "use":
                use(args.target)
            case "list":
                list_builds()
    except (Fail, subprocess.TimeoutExpired) as e:
        print(f"error: {e}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
