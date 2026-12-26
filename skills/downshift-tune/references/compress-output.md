# Compress tool output

Long test, build and log output spends tokens twice: when it is read, and again whenever
the history is re-read. Two layers exist. The native one needs nothing
else installed, so start there.

## Native: `downshift compact` (any harness)

```bash
downshift compact -- go test ./...
```

It cuts the output of an allowlisted command to its PASS/FAIL summary and keeps the real
exit code. It is a plain shell command: it needs no hook and works in a harness Downshift
has no adapter for. The full output stays readable with `downshift retrieve <id>`.

What happens without typing it depends on the harness:

- **Claude Code:** the hooks rewrite allowlisted commands before the run and replace long
  tool results after it. Both are on by default.
- **Others:** `docs/reference/harness-matrix.md` says which ones rewrite a command. No other
  harness lets Downshift replace a finished tool's output today, so there the agent types
  `downshift compact --` itself; say so instead of promising a reduction.

`downshift context metrics` shows the bytes saved (bytes, not tokens). The older pipe,
`downshift context compress`, is experimental: use it only for output already in a pipe.

## Headroom (default companion, optional, request path)

A local proxy that compresses tool results before the API and keeps the originals.
Downshift detects it and records it (`downshift context enable headroom`), never installs
or wraps it. The user runs `headroom wrap claude` or `headroom wrap codex` themselves;
Cursor is manual. Privacy: `HEADROOM_BEACON=off` or `DO_NOT_TRACK=1`. Details and the per-harness
table: `docs/guides/companions.md`. Token-reduction numbers come from the companion's own
report, not from `downshift stats`.
