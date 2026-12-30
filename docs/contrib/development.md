# Development Setup

Guide for contributing to Downshift.

## Prerequisites

- Go 1.27+
- Make

## Clone and Build

```bash
git clone https://github.com/tiagovilasboas/downshift-ai.git
cd downshift
make build
```

## Run Tests

```bash
make test          # All tests
make test-race     # With race detector
make test-cover    # With coverage
```

## Project Structure

```
cmd/downshift/     CLI entry point
internal/
  adapt/           Adaptive tier memory
  catalog/         Model catalog
  classify/        Task classifier
  compressor/      Output compaction
  core/            Routing engine
  telemetry/       Local observability
  ...
docs/              Documentation
```

## Before declaring a change done

From the repo root. `make check` is the gate for what you changed (gofmt, vet
host/windows/linux, tests of changed packages and dependents), not `go test` alone (Windows
vet catches `!windows`-only helpers). `make check-full` runs all; CI is authoritative.
`make hooks` once per clone runs these gates on commit and push (`LEFTHOOK=0` skips one).

Adapter smoke (requires `downshift` on PATH):

```bash
./examples/run-all.sh
```

Classifier or signal changes need a table-driven test in `classifier_edge_test.go` (or
adjacent `*_test.go`). See [CONTRIBUTING.md](../../CONTRIBUTING.md).

## OS-agnostic code

Do not write OS-specific paths or assumptions. Downshift ships on Windows, Linux and macOS.

- Build paths with `filepath.Join` / `filepath.FromSlash` (store `/`-separated, convert
  per-OS), resolve HOME with `os.UserHomeDir()` (never `os.Getenv("HOME")`), and put any
  OS-specific behavior behind a build tag (`_windows.go` / `_unix.go`), as `detach_*.go`,
  `procgroup_*.go` and `internal/paths/owned_*.go` already do.
- A `/bin/sh` wrapper is POSIX-only: a harness install that must run on Windows needs a
  `.cmd`/`.ps1` sibling or a no-wrapper path.
- Setup must not auto-write a symlinked target (e.g. `~/.kiro/steering` → a versioned
  repo); `EvalSymlinks` resolves it and behaves differently on Windows.

If you touched paths, HOME, symlinks, setup, wrappers or the exec layer, confirm it is
OS-agnostic: no `/`-hardcoded path, no `$HOME`, no POSIX-only wrapper on a Windows path.
The `test-os` CI job runs the OS-sensitive packages on `windows-latest` and `macos-latest`;
it must be green, not just the Linux `test` job.

## Invariant details

- Doubt stays allow: `core.Route` asks the decider `cmd` installs
  (`internal/routing/decide`), and `internal/routing/guard` holds an unconfident or
  unknown-tier move (R7) and any target above the requested tier (R8). Only the project
  floor and opt-in `raise_complex` move up.
- Hooks fail open: 1 MiB cap (16 MiB for the post-run hook where a harness can replace tool
  output), 2 s read, panic → unchanged spawn. The harness's own hook timeout is the deadline.
- `go test ./internal/archtest` enforces the import, layer and file-size invariants; the
  rest live in package tests.

## Code Style

```bash
make fmt           # Format code
make lint          # Run linters
make vet           # Go vet
```

## Adding a Feature

1. Create a branch: `git checkout -b feat/my-feature`
2. Write tests first
3. Implement the feature
4. Run `make test`
5. Submit PR

## See Also

- [Adding Compressors](compressors.md)
- [Architecture Overview](../design/architecture.md)
