#!/bin/sh
# Decides whether a failed workflow run should be re-run because GitHub had no runner for it.
# Usage: no-runner-rerun.sh REPO RUN_ID RUN_ATTEMPT
# Prints "rerun" or "skip: <reason>" and exits 0; with RERUN=1 it also runs
# `gh run rerun --failed` on a "rerun" decision.
# Rule: attempt 1 only; at least one job cancelled with an empty runner_name and no steps
# (never started); no other job failed. A real failure is left to a person.
set -eu
repo=$1 run_id=$2 attempt=$3

if [ "$attempt" != 1 ]; then
  echo "skip: attempt $attempt is not the first"
  exit 0
fi

jobs=$(gh api "repos/$repo/actions/runs/$run_id/attempts/1/jobs" --paginate)
no_runner=$(printf '%s' "$jobs" | jq '[.jobs[] | select(.conclusion=="cancelled" and (.runner_name // "")=="" and ((.steps // [])|length)==0)] | length')
failed=$(printf '%s' "$jobs" | jq '[.jobs[] | select(.conclusion=="failure" or .conclusion=="timed_out")] | length')

if [ "$no_runner" -eq 0 ]; then
  echo "skip: no job was cancelled for lack of a runner"
  exit 0
fi
if [ "$failed" -gt 0 ]; then
  echo "skip: $failed job(s) failed for real"
  exit 0
fi
echo "rerun"
if [ "${RERUN:-}" = 1 ]; then
  gh run rerun "$run_id" --repo "$repo" --failed
fi
