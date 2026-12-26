#!/bin/sh
# CI step (AGENTS.md "Model reports and PR summaries" rule): committed reports and
# eval tooling carry no tracker keys, approval or scheduling notes, or personal paths.
# Usage: check-report-hygiene.sh [<git rev>]   (in a pill checkout; default HEAD)
rev=${1:-HEAD}
pat='captain|PILL-[0-9]+|(SCR|INF)-[0-9]+|/Users/[a-z]|owner.s request|task evidence|first mate|crewmate'
hits=$(git grep -nIiE "$pat" "$rev" -- 'evals/reports/*.md' 'evals/*.py' 'evals/*/*.py' 'evals/README.md' ':!*test_*.py')
status=$?
# git grep exits 1 for "no match" and above 1 for a real failure, which must not read as clean.
[ "$status" -gt 1 ] && { echo "error: git grep failed (exit $status)"; exit 2; }
[ -z "$hits" ] && exit 0
printf '%s\n' "$hits" | cut -c1-160 | head -12
echo "help: reports keep to the model, the machine load and the performance; drop the note or say it in neutral terms"
exit 1
