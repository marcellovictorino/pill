#!/bin/sh
# Opens one issue when llama.cpp publishes a stable release newer than the
# version pill is tested with (.github/llama-cpp-version). It never edits that
# file or installs anything: a bump stays a person's decision after testing.
# DRY_RUN=1 prints the issue instead of opening it.
set -eu

upstream=ggml-org/llama.cpp
version_file=${LLAMA_CPP_VERSION_FILE:-.github/llama-cpp-version}
semver='^[0-9]+\.[0-9]+\.[0-9]+$'

current=$(tr -d '[:space:]' < "$version_file")
current=${current#v}
if ! printf '%s\n' "$current" | grep -Eq "$semver"; then
  printf '%s holds "%s", not a version like 1.1.1\n' "$version_file" "$current" >&2
  exit 1
fi

# releases/latest skips the nightly bNNNNN builds, which upstream marks as pre-releases.
release=$(gh api "repos/$upstream/releases/latest" --jq '[.tag_name, .html_url, .published_at[0:10]] | @tsv')
tag=$(printf '%s\n' "$release" | cut -f1)
url=$(printf '%s\n' "$release" | cut -f2)
date=$(printf '%s\n' "$release" | cut -f3)
latest=${tag#v}
if ! printf '%s\n' "$latest" | grep -Eq "$semver"; then
  printf 'Latest %s release tag "%s" is not a version like v1.1.1\n' "$upstream" "$tag" >&2
  exit 1
fi

# sort -V orders 1.1.10 after 1.1.9, where a plain string comparison would not.
newest=$(printf '%s\n%s\n' "$current" "$latest" | sort -V | tail -n 1)
if [ "$latest" = "$current" ] || [ "$newest" != "$latest" ]; then
  printf 'Up to date: pill is tested with llama.cpp %s; the latest release is %s.\n' "$current" "$latest"
  exit 0
fi

title="llama.cpp $latest is out"
existing=$(gh issue list --state all --search "\"$title\" in:title" --json number,title \
  --jq "map(select(.title == \"$title\")) | first | .number // empty")
if [ -n "$existing" ]; then
  printf 'Issue #%s already reports llama.cpp %s.\n' "$existing" "$latest"
  exit 0
fi

# Each stable release names the nightly build it was cut from; that build carries the binaries.
nightly=$(curl -fsSL "https://github.com/$upstream/releases/download/$tag/nightly-tag.txt" | tr -d '[:space:]' || true)
asset="llama-$nightly-bin-macos-arm64.tar.gz"
digest=
if [ -n "$nightly" ]; then
  digest=$(gh api "repos/$upstream/releases/tags/$nightly" \
    --jq ".assets[] | select(.name == \"$asset\") | .digest | ltrimstr(\"sha256:\")" || true)
fi
brew=$(curl -fsSL https://formulae.brew.sh/api/formula/llama.cpp.json | jq -r '.versions.stable' || true)

# Keep upstream's grouped release notes and links; keywords are a guide, not a relevance guarantee.
notes=$(gh api "repos/$upstream/releases/tags/$tag" --jq '.body // ""')
highlights=$(printf '%s\n' "$notes" | awk '
  { sub(/\r$/, "") }
  /^#+ / { section = $0; shown = 0; next }
  /^- / {
    line = tolower($0)
    heading = tolower(section)
    if (heading !~ /ui changes/ && (heading ~ /new models|server changes/ || line ~ /router|models?\/unload|models?-memory|moe|expert|speculat|dspark|dflash|draft|kv.cache|kv |memory|buffer/)) {
      if (!shown && section != "") { print ""; sub(/^#+ /, "", section); print "### " section; print ""; shown = 1 }
      print
    }
  }
')
if [ -z "$highlights" ]; then
  highlights="No matching release notes found. Review the [full release notes]($url)."
fi

if [ -n "$digest" ]; then
  build="[\`$asset\`](https://github.com/$upstream/releases/tag/$nightly), sha256 \`$digest\`"
else
  build="not found; see the [release page]($url)"
fi

body=$(cat <<BODY
llama.cpp [$tag]($url) was released on $date. pill is tested with $current (\`.github/llama-cpp-version\`). Nothing has been upgraded: this issue only reports the release.

| | |
|---|---|
| macOS arm64 build | $build |
| Homebrew \`llama.cpp\` | ${brew:-unknown} |

## Relevant release notes

Selected by topic; review the [full release notes]($url) for anything missed.

$highlights

## How to test it

Benchmarks are heavy: run them while the Mac is otherwise idle.

1. Download the macOS arm64 build above into a folder of its own, check \`shasum -a 256\` against the sha256 above, and unpack it.
2. Stop the router and run Tier 1 and 2 on the default model with the new build:
   \`\`\`bash
   pill stop --all
   PILL_LLAMA_SERVER=<folder>/llama-server pill bench run <default model>
   \`\`\`
3. Compare with \`pill bench summary --all\`, which lists each result with the llama.cpp build it ran on.
4. Go back to your usual build: \`pill stop --all\`, then run pill as before, without that \`PILL_LLAMA_SERVER\`.

## Then decide

- Bump: if the results hold up, set \`.github/llama-cpp-version\` to $latest in a pull request that links this issue.
- Skip: otherwise close this issue with the reason. The check opens a new issue only for a later release.
BODY
)

if [ "${DRY_RUN:-}" = 1 ]; then
  printf 'Would open issue: %s\n\n%s\n' "$title" "$body"
  exit 0
fi
gh issue create --title "$title" --body "$body"
