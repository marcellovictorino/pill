#!/bin/sh
# Proposed CI step: a change that touches what users see must add a line to CHANGELOG.md.
# Usage: check_changelog.sh <base> <head>   (in a pill checkout)
# Escape hatch: a commit trailer "Changelog: none - <reason>" in the range.
base=$1; head=$2
files=$(git diff --name-only "$base" "$head")
visible=$(printf '%s\n' "$files" | grep -E '^(cmd/|internal/|skills/|site/|main\.go$|README\.md$)' | grep -vE '(_test\.go$|/testdata/|\.architecture\.json$)')
[ -z "$visible" ] && exit 0
printf '%s\n' "$files" | grep -qx 'CHANGELOG.md' && exit 0
git log --format=%B "$base..$head" | grep -qiE '^Changelog: none' && exit 0
echo "error: user-visible files changed without a CHANGELOG.md line under ## [Unreleased]:"
printf '%s\n' "$visible" | sed 's/^/  /' | head -8
echo "help: add a line under ## [Unreleased], or a 'Changelog: none - <reason>' commit trailer"
exit 1
