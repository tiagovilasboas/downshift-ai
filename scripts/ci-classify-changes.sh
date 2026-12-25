#!/usr/bin/env bash
# Prints shell-assignable flags: docs_only, docs_md_only, go, python,
# os_sensitive, bun, node, compressor (0 or 1), os_matrix, and race_shards (JSON arrays).
# Go is the default; see needs_go. os_sensitive gates the cross-OS test job.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# CI_CHANGED_FILES (newline separated) overrides the git lookup; used by
# scripts/test-ci-classify-changes.sh.
if [ -n "${CI_CHANGED_FILES+x}" ]; then
  changed="$CI_CHANGED_FILES"
else
  changed="$("$REPO_ROOT/scripts/ci-changed-files.sh")"
fi

# Allowlist: the only paths that provably need no Go tests are images under
# docs/ that still exist (a deleted image can break a link that
# internal/docscheck verifies). Every other path, including markdown (read by
# docscheck), JSON embedded in the binary and .goreleaser.yml, runs Go.
needs_go() {
  case "$1" in
    docs/*.png | docs/*.jpg | docs/*.jpeg | docs/*.gif | docs/*.webp | docs/*.svg)
      [ -e "$REPO_ROOT/$1" ] && return 1
      ;;
  esac
  return 0
}

# Paths safe to verify with internal/docscheck alone on PRs (never main/tags):
# root markdown, docs/*.md (except docs/reference/harness-matrix.md, read by
# internal/execwrap), or existing images under docs/.
is_docs_md_safe() {
  case "$1" in
    docs/reference/harness-matrix.md) return 1 ;;
    docs/*.md) return 0 ;;
    docs/*.png | docs/*.jpg | docs/*.jpeg | docs/*.gif | docs/*.webp | docs/*.svg)
      [ -e "$REPO_ROOT/$1" ] && return 0
      return 1
      ;;
    */*) return 1 ;;
    *.md) return 0 ;;
  esac
  return 1
}

# Paths whose behaviour differs by OS (paths, HOME, setup writer, exec wrapper,
# hooks wiring) or whose change must be proven on Windows and macOS.
needs_os() {
  case "$1" in
    internal/paths/* | internal/execwrap/* | internal/contextopt/* | internal/hookctx/* | internal/workers/* | internal/evalrun/* | internal/discovery/* | internal/adapters/* | internal/setup/* | cmd/downshift/* | scripts/kirocrew-* | hooks/hooks.json | .github/workflows/*)
      return 0
      ;;
  esac
  return 1
}

# Paths whose behaviour differs specifically on macOS (or whose PR change
# should run on macos-latest despite tighter runner concurrency).
needs_os_macos() {
  case "$1" in
    internal/paths/* | internal/execwrap/* | internal/setup/* | hooks/* | .github/workflows/*)
      return 0
      ;;
  esac
  return 1
}

go=0
python=0
os_sensitive=0
os_macos=0
bun=0
node=0
compressor=0
compressor_race=0
core=0
all_docs_md=1
seen=0

while IFS= read -r f; do
  [ -z "$f" ] && continue
  seen=1
  if needs_go "$f"; then
    go=1
  fi
  if ! is_docs_md_safe "$f"; then
    all_docs_md=0
  fi
  if needs_os "$f"; then
    os_sensitive=1
  fi
  if needs_os_macos "$f"; then
    os_macos=1
  fi
  case "$f" in
    tests/ds04_observer_contract/*)
      python=1
      ;;
  esac
  case "$f" in
    hooks/* | mods/* | internal/panel/* | Makefile | .github/workflows/*)
      bun=1
      ;;
  esac
  case "$f" in
    extensions/cursor-quota-bridge/* | .github/workflows/*)
      node=1
      ;;
  esac
  case "$f" in
    internal/compressor/* | go.mod | go.sum | .github/workflows/*)
      compressor=1
      compressor_race=1
      ;;
    internal/execwrap/* | internal/lazyre/* | internal/paths/* | internal/telemetry/*)
      compressor_race=1
      ;;
  esac
  case "$f" in
    internal/core/*)
      core=1
      ;;
  esac
done <<<"$changed"

# An empty diff cannot be proven safe.
if [ "$seen" -eq 0 ]; then
  go=1
  python=1
  os_sensitive=1
  os_macos=1
  bun=1
  node=1
  compressor=1
  compressor_race=1
  core=1
  all_docs_md=0
fi

# Tags always run Go smoke path.
if [[ "${GITHUB_REF:-}" == refs/tags/* ]]; then
  go=1
fi

# main and tags are always checked in full on every OS, whatever the diff touched.
if [[ "${GITHUB_REF:-}" == refs/heads/main ]] || [[ "${GITHUB_REF:-}" == refs/tags/* ]]; then
  os_sensitive=1
  os_macos=1
  bun=1
  node=1
  compressor=1
  compressor_race=1
  all_docs_md=0
fi

# docs_only means "nothing needing Go or Node tests changed".
if [ "$go" -eq 1 ]; then docs_only=0; else docs_only=1; fi

# docs_md_only means "PR diff only touches safe markdown/docs (run docscheck only)".
if [ "$go" -eq 1 ] && [ "$seen" -eq 1 ] && [ "$all_docs_md" -eq 1 ]; then
  docs_md_only=1
else
  docs_md_only=0
fi

# Dynamic race shards: avoid spawning empty race (core) or race (compressor)
# runners when those packages (and compressor's local deps) did not change.
race_shards="["
sep=""
if [[ "${GITHUB_REF:-}" != refs/tags/* ]] && [ "$core" -eq 1 ]; then
  race_shards="${race_shards}${sep}\"core\""
  sep=","
fi
race_shards="${race_shards}${sep}\"cmd\""
sep=","
if [ "$compressor_race" -eq 1 ]; then
  race_shards="${race_shards}${sep}\"compressor\""
fi
race_shards="${race_shards},\"rest\"]"

# Dynamic OS matrix: macOS runners have tighter concurrency, so PRs only add
# macos-latest when paths affecting macOS change (tags/main/empty run both).
if [ "$os_macos" -eq 1 ]; then
  os_matrix='["windows-latest","macos-latest"]'
else
  os_matrix='["windows-latest"]'
fi

echo "docs_only=$docs_only"
echo "docs_md_only=$docs_md_only"
echo "go=$go"
echo "python=$python"
echo "os_sensitive=$os_sensitive"
echo "os_matrix=$os_matrix"
echo "bun=$bun"
echo "node=$node"
echo "compressor=$compressor"
echo "race_shards=$race_shards"
