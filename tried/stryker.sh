#!/usr/bin/env bash
# stryker.sh: the mutation tests of a web package, with the Stryker it brings along. What
# a run found is kept for 90 days, so a package too large for one night goes on the next.
#   stryker.sh fetch <folder> <to>  gets the newest results that were kept for the package
#                                   in this folder: kept.json, a report of all it tried,
#                                   and `state`, the nights they took and "done" or "more"
#   stryker.sh run <kept> <seconds> goes on with them, started in the package, and says
#                                   in <kept>/state how far it came
set -euo pipefail

fetch() {
  local name id
  name=stryker-${1//\//+}
  # A request from a fork can leave a file under any name. Only what ran on dev counts.
  id=$(gh api "repos/{owner}/{repo}/actions/artifacts?name=$name&per_page=100" --jq '[.artifacts[]
    | select((.expired | not) and .workflow_run.head_branch == "dev" and .workflow_run.head_repository_id == .workflow_run.repository_id)]
    | max_by(.created_at).id // empty')
  [ -n "$id" ] || return 0
  mkdir -p "$2"
  gh api "repos/{owner}/{repo}/actions/artifacts/$id/zip" >"$2/zip"
  unzip -qo "$2/zip" -d "$2"
  rm "$2/zip"
}

answered() { jq '[.files[].mutants[] | select(.status != "Pending")] | length' "$1/kept.json" 2>/dev/null || echo 0; }

run() {
  local kept=$1 nights=0 before after stryker clock code=0
  mkdir -p "$kept"
  [ ! -f "$kept/state" ] || read -r nights _ <"$kept/state"
  before=$(answered "$kept")
  rm -rf reports/mutation
  # Without GITHUB_ACTIONS, because vitest would write a line at each test that fails, and
  # here one has to fail for every change. Below the runner's priority, or GitHub loses it.
  # The option of node: https://github.com/nodejs/node, "Zone Allocation failed" in JSON.stringify.
  set -m
  GITHUB_ACTIONS=false nice -n 10 node --no-json-stringify-fast-path node_modules/@stryker-mutator/core/bin/stryker.js run \
    --incremental --incrementalFile "$kept/kept.json" --reporters json,progress-append-only --maxTestRunnerReuse 200 &
  stryker=$!
  # Not timeout(1): with -s INT and -k the one of Ubuntu 26.04 kills at once.
  # The interrupt goes to Stryker alone, which saves what it has and ends its helpers.
  (sleep "$2" && kill -INT "$stryker" && sleep 300 && kill -KILL -- "-$stryker") 2>/dev/null &
  clock=$!
  set +m
  wait "$stryker" || code=$?
  kill -- "-$clock" 2>/dev/null || true
  # Stryker ends with 1 below the score a package asks for, so its report says that it is through.
  if [ -f reports/mutation/mutation.json ]; then
    echo "$((nights + 1)) done" >"$kept/state"
    return
  fi
  after=$(answered "$kept")
  echo "$before changes were answered before, $after are now (exit code $code)"
  [ "$after" -gt "$before" ] || {
    echo '::error::Stryker came to no answer in this night, see above'; exit 1
  }
  echo "$((nights + 1)) more" >"$kept/state"
}

"$@"
