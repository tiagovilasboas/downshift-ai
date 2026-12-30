# Contributing to Downshift

Thank you for your interest in contributing to Downshift! This guide explains how
to add new compressors, run tests, and submit changes.

## Development Setup

```bash
# Clone
git clone https://github.com/tiagovilasboas/downshift-ai.git
cd downshift-ai

# Build
go build -o downshift ./cmd/downshift

# Gate before declaring a change done (see Before you push below)
make check

# Run tests
go test ./...

# Run with verbose output
go test -v ./...

# Run specific package tests
go test -v ./internal/compressor/...
```

### Requirements

- Go 1.27+
- Git
- Make (optional, for convenience commands)

### Before you push

`make check` is the gate before you declare a change done. It is incremental: gofmt,
`go vet` for the host, Windows and Linux (which type-checks test files for those OSes
without running them) and `go test` run at once, on the packages changed since `origin/main`
(committed, staged, unstaged and untracked) and their dependents, through the Go test cache.
It uses the same selection as CI (`scripts/ci-test-packages.sh`), prints the packages it chose
and why, and falls back to `./...` when a change cannot be narrowed (`go.mod`, `scripts/`,
`.github/`, root files). On failure it prints only the failing tests and the command to rerun
that package. A tree identical to the last green run returns at once (stamp kept in the OS
cache directory, never in the repo). CI runs the authoritative full selection. Run `go test`
alone and you miss the Windows check: in the last 80 CI runs, 11 of 12 failures were the
Windows job, from test files that call helpers defined behind `//go:build !windows`.

- `make check-full`: the whole repository (`cmd/devcheck`: gofmt and the three vets at once,
  then `go test -count=1 ./...`); slow, run it on request.
- `make check-fast`: the full-repo static checks without the test run, for quick loops.
- `make hooks`: install the [lefthook](https://github.com/evilmartians/lefthook) git hooks once
  (`make hooks-uninstall` removes them). The hooks check only what a change touches;
  `make check-full` runs everything.
  - Pre-commit, on staged Go files: gofmt (fixes and re-stages), then `go vet`, staticcheck
    and the tests of the staged packages (`make vet-staged`, `make staticcheck-staged`,
    `make test-staged`).
  - Pre-push: `make check` (gofmt, `go vet` for host, Windows and Linux, and the tests,
    all at once, through the Go test cache) and `make test-mods`. `make check` records the
    last green tree, so a push right after a green `make check` takes about a second
    instead of re-running the gate. The Go packages are those changed since
    `origin/main` plus their dependents, chosen by `scripts/ci-test-packages.sh`, the same
    script CI uses. Markdown and `docs/` select `internal/docscheck` only; TypeScript under
    `mods/` selects the `mods` package, and `make test-mods` runs `claude plugin test` (skipped
    without the `claude` CLI); `examples/` selects nothing. `go.mod`, `go.sum`, `scripts/`,
    `.github/` and root files other than markdown select `./...`.
  - Hook test runs set `DOWNSHIFT_TEST_TIMEOUT_SCALE=4`, which stretches the deadlines tests
    give child processes (`testenv.Scaled`), and run at most 4 test binaries at once
    (`DOWNSHIFT_HOOK_TEST_P`), so several worktrees can push at the same time.
  - Skip once with `LEFTHOOK=0 git push`.
- Windows: the hooks call `make` and bash, so they need Make (for example from Git Bash or
  chocolatey). Without it, run `make check-fast` by hand.

---

## Adding a New Compressor

A compressor turns the output of one tool into a shorter text. Two packages take part:

- `internal/execwrap` decides **which commands** may be wrapped (a `Family`) and which
  output formats each family accepts.
- `internal/compressor` recognises **the output** (a `Format`) and shortens it.

`ctest` is a small, complete example: read `internal/compressor/ctest.go` and
`internal/compressor/ctest_test.go` next to these steps, which use a fictional `mytool`.

### Step 1: Allow the command

In `internal/execwrap`:

1. Declare the family next to similar tools, for example in `policy_tooling_families.go`:
   `FamilyMytool Family = "mytool"`.
2. Return it from the routing function of that group, for example `buildSystemFamily` in
   `policy_tooling_build.go`. If the tool has subcommands, accept only the ones that read, build
   or test, never the program name alone.
3. Refuse the flags that write files, run scripts, load plugins, publish, use credentials or keep
   running: add them to `refusedFlags` in `policy_refusals.go`. It matches exact names (`-o`,
   `--output`, `--output=x`), not a glued value (`-ox`), so handle that form if the tool accepts it.
4. Map the family to its format in `expected_format.go`:
   `FamilyMytool: {compressor.FormatMytool},`.

### Step 2: Recognise and shorten the output

Add `FormatMytool Format = "mytool"` to `internal/compressor/types.go`, then create
`internal/compressor/mytool.go`. A compressor is a plain function that returns the output,
whether it was shortened, and a reason:

```go
// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

var (
	reMytoolPass = lazyre.New(`(?m)^(\d+) checks passed in (\d+(?:\.\d+)?s)$`)
	reMytoolFail = lazyre.New(`(?m)^(?:not ok \d+|\d+ checks? failed)`)
	reMytoolOK   = lazyre.New(`(?m)^ok \d+ - `)
	// reMytoolLine matches every line a clean run may print.
	reMytoolLine = lazyre.New(`^(?:|Running \d+ checks|ok \d+ - [\w./-]+|\d+ checks passed in \d+(?:\.\d+)?s)$`)
)

func isMytool(input []byte) bool {
	return reMytoolPass.Match(input) || reMytoolFail.Match(input)
}

// compressMytool shortens a complete passing run to one line. Anything else
// comes back unchanged.
func compressMytool(input []byte) ([]byte, bool, string) {
	if reMytoolFail.Match(input) || linesHaveDangerWord(input, reMytoolPass) {
		return input, false, "mytool_failure_or_danger_preserved"
	}
	for _, line := range bytes.Split(input, []byte("\n")) {
		if !reMytoolLine.Match(line) {
			return input, false, "mytool_unrecognized_line_preserved"
		}
	}
	// One summary, and it counts every line above it: two runs in one output or
	// a run with missing lines stay whole.
	m := reMytoolPass.FindAllSubmatch(input, -1)
	if len(m) != 1 || string(m[0][1]) != strconv.Itoa(len(reMytoolOK.FindAll(input, -1))) {
		return input, false, "mytool_counts_disagree_preserved"
	}
	if !bytes.HasSuffix(bytes.TrimRight(input, "\n"), m[0][0]) {
		return input, false, "mytool_summary_not_last_preserved"
	}
	out := fmt.Sprintf("Mytool: PASS (%s passed in %s)\n", m[0][1], m[0][2])
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out), true, "compressed mytool summary"
}
```

### Step 3: Register the format

1. In `detectFormat` (`internal/compressor/detect.go`), return the format and whether the
   output is a failure: `if isMytool(input) { return FormatMytool, reMytoolFail.Match(input) }`.
   The first match wins, so place it where it cannot claim another tool's output.
2. In `applyFormatCompression` (`internal/compressor/apply.go`), add the case that calls
   `compressMytool`.

A non-zero exit normally never reaches your function: `CompressExit` keeps that output as it is.

### Step 4: Add fixtures and tests

1. Save real output in `internal/compressor/testdata/corpus/`: at least one clean run and one
   failing run. Remove private paths, names, hosts, emails, credentials in URLs and tokens first.
2. List both in `internal/compressor/testdata/corpus/MANIFEST`. `clean` must get shorter;
   `preserve` must come back byte for byte. The conformance suite reads this file:

   ```
   clean     mytool      mytool_pass_clean.txt
   preserve  mytool      mytool_fail.txt
   ```

3. For a test runner or build tool, add the format to `runnerFormats` in
   `runner_failure_guard_test.go`, so its failing fixture cannot be removed. Add the family's
   formats to `expectedFormatLists` in `detect_expected_corpus_test.go` too.
4. Add an entry to `invariants` in `lossless_invariant_checks_test.go`: it states what the short
   form must keep, such as `runnerInvariant` for the number of passed tests.
5. Write `internal/compressor/mytool_test.go`: call
   `CompressExit(input, ModeSafe, 0)` and check `Applied`, `Format` and the exact `Output`; then
   check that a failure, an unknown line, truncated output and two runs in one output stay unchanged.
6. In `internal/execwrap`, add accepted and refused commands to `policy_refusals_test.go` and a
   row to `run_wired_test.go`.

### Step 5: Update the docs and the benchmark

1. Add a row to `docs/reference/supported-tools.md` and to the command table in
   `docs/reference/harness-matrix.md`.
2. Run `make bench-baseline` and `make bench`, commit the files they rewrite, and state the
   reason for the new baseline row in the PR and in `CHANGELOG.md`.
3. Run `go test ./internal/docscheck`: it names every page that quotes the old benchmark figures.
   Update them.
4. Run `make check`.

---

## Compressor Design Guidelines

### DO

- **Preserve exit codes** — Never change the exit code meaning
- **Keep failure details** — Errors, stack traces, file:line references
- **Be conservative** — When in doubt, don't compact
- **Test edge cases** — Empty output, partial output, unicode
- **Measure reduction** — Add to corpus and run `make bench`

### DON'T

- **Remove error context** — The agent needs to debug failures
- **Compact already-compact output** — Check length first
- **Assume output format** — Tools change between versions
- **Use LLM for compaction** — Must be deterministic

### Output Format Convention

A clean run becomes one line that names the tool, the result and its figures:

```
CTest: PASS (12 passed in 0.34s)
```

---

## Running the Test Suite

```bash
# All tests
go test ./...

# With race detector
go test -race ./...

# With coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Specific package
go test -v ./internal/compressor/...

# Measure the corpus and rewrite docs/reference/bench.md
make bench
```

---

## Architecture Overview

```
cmd/downshift/          # CLI entry point and hook runner
internal/
├── adapters/           # One package per harness: parse the payload, emit the response
├── classify/           # Task complexity classification (deterministic)
├── compressor/         # Output formats and how each one is shortened
├── core/               # Shared types; core.Route decides the model of a spawn
├── execwrap/           # Which commands are wrapped, and running them
├── routing/            # Routing decision and its guards
└── telemetry/          # Local event log and reports
```

Import rules, data flows and known gaps: [architecture.md](docs/design/architecture.md).

---

## Good first contributions

Looking for a focused first PR? Two high-impact ways to help right now:

1. **Share a 1-week external pilot (`downshift export --days=7`)** — [Beta exit Pillar 2](docs/reference/beta-exit.md#pillar-2--multi-user-evidence) needs independent operators running Downshift for a week and pasting the prompt-free summary into the `stats-export` or `pilot-report` issue template ([operator guide](docs/guides/operator.md)).
2. **Add a clean command family to the Compactor** — Follow the 5-step guide above (command policy + format + fixture pair in `internal/compressor/testdata/corpus/` + unit tests + row in [supported-tools.md](docs/reference/supported-tools.md)). Use the [devcontainer setup](.devcontainer/devcontainer.json) or run `make hooks && make check`.

---

## Pull Request Process

1. **Fork and branch** — Create a feature branch from `main`
2. **Make changes** — Follow the guidelines above
3. **Test locally** — Run `go test ./...` and ensure all pass
4. **Update docs** — Add to supported-tools.md if adding a compressor
5. **Submit PR** — Use a clear title: `feat(compressor): add mytool support`

### Commit Message Format

```
type(scope): description

feat(compressor): add pytest verbose mode support
fix(gateway): handle empty hook response
docs(readme): clarify installation steps
test(classify): add edge case for empty prompts
```

### PR Checklist

- [ ] Gate passes locally (`make check`)
- [ ] New compressor has test fixtures
- [ ] Documentation updated
- [ ] No breaking changes (or clearly marked)

---

## Getting Help

For independent product feedback and optional quote permissions, see the [user feedback guide](docs/guides/user-feedback.md).

- **Issues**: [GitHub Issues](https://github.com/tiagovilasboas/downshift-ai/issues)
- **Discussions**: [GitHub Discussions](https://github.com/tiagovilasboas/downshift-ai/discussions)

---

## License

By contributing, you agree that your contributions will be licensed under the
Apache 2.0 License.
