#!/bin/sh
# CI step (pull requests only): a change that touches what users see must add a line to CHANGELOG.md.
# Usage: check-changelog.sh <base> <head>   (in a pill checkout with history)
# Escape hatch: a commit trailer "Changelog: none - <reason>" in the range.
base=$1; head=$2
# Three dots diff from the merge base, so a branch behind its base is not credited with the base's newer changes.
files=$(git diff --name-only "$base...$head") || { echo "error: cannot diff $base...$head (is the history fetched?)"; exit 2; }
visible=$(printf '%s\n' "$files" | grep -E '^(cmd/|internal/|skills/|site/|main\.go$|README\.md$)' | grep -vE '(_test\.go$|/testdata/|\.architecture\.json$)')
[ -z "$visible" ] && exit 0
printf '%s\n' "$files" | grep -qx 'CHANGELOG.md' && exit 0
git log --format=%B "$base..$head" | grep -qiE '^Changelog: none' && exit 0
echo "error: user-visible files changed without a CHANGELOG.md line under ## [Unreleased]:"
printf '%s\n' "$visible" | sed 's/^/  /' | head -8
echo "help: add a line under ## [Unreleased], or a 'Changelog: none - <reason>' commit trailer"
exit 1
