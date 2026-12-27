<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Session note: what must survive a compaction

When a conversation gets long, the harness replaces it with a summary. Details
can get lost there: "do not touch folder X", "the login test is still pending".
The session note is one short text the agent saves on purpose and gets back
afterwards.

**Off by default**, because it stores text on your machine. Turn it on in
`context-optimization.json`, in the state directory (`~/.downshift/`):

```json
{ "session_note": true }
```

`DOWNSHIFT_SESSION_NOTE=1` does the same for one shell; `0` turns it off and
wins over the file.

## How it works

1. At session start, on Claude Code and Kiro (the harnesses with a session-start hook), Downshift adds a few
   sentences telling the agent the note exists. On the others, tell the agent yourself, for example in its instructions file.
2. The agent saves it: `downshift note 'Do not touch folder X. Next: test the login.'`
   A new save replaces the old one. Use `downshift note -` to read it from stdin.
3. After a compaction, Claude Code hands it back by itself. On the other harnesses, run
   `downshift note` or `downshift capsule` ([matrix](../reference/harness-matrix.md#session-note)).
   Grok Build (formerly Cursor) and Antigravity export no session id to the shell, so there the shell hook adds `--session` to a plain
   `downshift note` or `downshift capsule`. It does so from their documented hook format, not yet checked live.
   The command stays as typed when it is joined to another one or expands a variable, or while the compactor is
   off (`DOWNSHIFT_EXEC=0`): pass `--session=<id>` yourself then.

The session comes from the harness's environment variable, or from `--session=<id>`.
Without one the command stops: it never guesses a session.

## What is stored

- One file per session under `~/.downshift/session-notes/`, named by the session's hash, readable only by you.
- Only the text passed to the command, up to 2000 bytes. A longer note is refused, not cut. Prompts, transcripts
  and the harness's own summary are never read or stored for it.
- Lines that look like a credential are withheld by the same rules as [stored output](ccr.md#privacy).
  The rules match known shapes, so do not put secrets in a note.
- It expires 72 hours after the last save. `downshift note --clear` deletes it at once, even while the feature is off.
- What `downshift note` and `downshift capsule` print is never copied into the [output store](ccr.md). Reading the
  file itself (`cat`, a Read tool) is ordinary output and can be stored for 24 hours.
- Expired notes are deleted by Downshift's hooks. `downshift uninstall` deletes all of them, since no hook
  is left to expire them; uninstalling one harness (`downshift uninstall codex`) keeps them for the others.
- It never enters telemetry and nothing sends it anywhere. When it is handed back, the harness sends it to your model
  provider with the rest of the context.

## Limits

- The agent decides whether to save. A constraint it never wrote down is not recovered.
- Subagents share the session's id, so one can replace the main agent's note.
- The note comes back quoted and marked as a record, not as a new instruction. That lowers the risk of an old or
  planted sentence being obeyed; it does not remove it.
- It costs context: the sentences at each session start, and the note after each compaction. Both are counted as
  added context in `downshift report`.
- Its effect on how well an agent keeps to constraints has not been measured.
