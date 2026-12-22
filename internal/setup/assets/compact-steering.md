# Downshift compactor

Downshift by Tiago Vilas Boas (https://github.com/tiagovilasboas/downshift-ai)

When a command is not auto-rewritten by a shell hook, wrap allowlisted single commands:

```
downshift compactor -- <command> [args...]
```

Outputs >16 KB are truncated to actionable lines while keeping the real exit code. Run the printed `downshift retrieve` command (with `--session=...` if shown) for cut lines; `original not kept` means rerun. Set `DOWNSHIFT_BALANCED=0` for full output.

Allowlisted families: go test, go build, git status, git diff, npm test, jest, vitest, pytest, phpunit, cargo test, make, tsc, golangci-lint run, playwright test, gh pr, gh run, ls, find, grep -r x, agent-desktop snapshot

Other commands exit 126 (run plainly). Single command only: no pipes, `&&`, `;`, redirects, or subshells. Always read the exit code.
