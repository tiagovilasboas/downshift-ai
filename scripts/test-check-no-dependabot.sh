#!/usr/bin/env bash
# Regression test for scripts/check-no-dependabot.sh (run in CI, no Go needed).
set -euo pipefail
script="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/check-no-dependabot.sh"
repo="$(mktemp -d)"
trap 'rm -rf "$repo"' EXIT
cd "$repo"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null
unset GITHUB_BASE_SHA GITHUB_HEAD_SHA
git init -q .
git config user.name Human
git config user.email human@example.com
bot='dependabot[bot] <49699333+dependabot[bot]@users.noreply.github.com>'

fail=0
check() { # name, expected exit code
  local got=0
  bash "$script" >/dev/null 2>&1 || got=$?
  if [ "$got" != "$2" ]; then echo "FAIL $1: exit $got, want $2"; fail=1; else echo "ok   $1"; fi
}

git commit -q --allow-empty -m 'docs: explain why dependabot[bot] is off'
base="$(git rev-parse HEAD)"
check 'a subject that only mentions it passes' 0

git commit -q --allow-empty --author="$bot" -m 'bump x'
check 'bot author fails' 1
git commit -q --allow-empty -m 'fix: y'
check 'a push checks HEAD alone' 0
GITHUB_BASE_SHA="$base" check 'a pull request checks its whole range' 1

git reset -q --hard "$base"
git commit -q --allow-empty -m 'bump z' -m "Co-authored-by: $bot"
check 'bot co-author fails' 1

git reset -q --hard "$base"
mkdir .github
touch .github/dependabot.yml
check 'config file fails' 1

exit "$fail"
