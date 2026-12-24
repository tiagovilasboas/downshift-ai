#!/usr/bin/env bash
# Fails when Dependabot is configured again, or when a commit credits it as author,
# committer or co-author (GitHub would list it as a contributor after the merge).
# Range: GITHUB_BASE_SHA..GITHUB_HEAD_SHA on a pull request or merge queue, else HEAD alone.
set -euo pipefail

fail=0
for f in .github/dependabot.yml .github/dependabot.yaml; do
  if [ -e "$f" ]; then
    echo "::error file=$f::Dependabot is off in this repository on purpose; delete $f"
    fail=1
  fi
done

head="${GITHUB_HEAD_SHA:-HEAD}"
if [ -n "${GITHUB_BASE_SHA:-}" ]; then range=("$GITHUB_BASE_SHA..$head"); else range=(-1 "$head"); fi
commits="$(git log --format='%h%x09%an <%ae>%x09%cn <%ce>%x09%(trailers:key=Co-authored-by,valueonly,separator=%x2C)' "${range[@]}")"
credited="$(printf '%s\n' "$commits" | grep -iF 'dependabot[bot]' | cut -f1 | paste -sd' ' - || true)"
if [ -n "$credited" ]; then
  echo "::error::commits credit dependabot[bot]; redo them under your own name: $credited"
  fail=1
fi
exit "$fail"
