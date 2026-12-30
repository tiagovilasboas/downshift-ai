---
name: verify
description: Use when a change to Downshift's Go code, hooks or adapters is about to be committed, handed off or opened as a PR. Not for docs-only or test-only changes.
---

# Verify a Downshift change

A green test suite is not evidence that the change works. Build it, use it, try to break it, and report what appeared. Never touch the installed binary or `~/.downshift`.

## 1. Gate and build

```bash
make check
```

```bash
go build -o <tmpdir>/downshift ./cmd/downshift
```

## 2. Use the change

Run what the change is about through that binary, as a harness or a user would: pipe a hook payload, or run the command. Use `env -i` with `HOME` and `DOWNSHIFT_STATE_DIR` inside a temp dir. A unit test of the function is not this step. Behaviour around compaction needs `downshift claude-code-session-start`; `downshift claude-code` records nothing for it.

## 3. Try to break it

```bash
python3 .claude/skills/verify/hostile.py <tmpdir>/downshift
```

It attacks all six hooks (broken, oversize and stalled input, a repeated call) and fails on a hang, panic, rewrite of broken input or task text on disk.

Then attack the change itself, which the script does not know: the same action twice, its kill switch (environment variable, and `context-optimization.json` in the state dir), a missing or corrupt file it reads, a path with spaces, a shell metacharacter in a command it rewrites.

## 4. Report

Every line, even when the answer is "none":

- **Ran:** commands and the environment each used
- **Saw:** output that proves the behaviour, not "it passed"
- **Broke:** what failed. Fix the root cause, then rerun from step 1
- **Hostile:** the script's last line
- **Not tested:** live harnesses, other operating systems, anything faked

---

Three-step shape after Boris Cherny's `verify` skill and the MIT one in github.com/devfullcycle/skills; text written for this repository.
Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
