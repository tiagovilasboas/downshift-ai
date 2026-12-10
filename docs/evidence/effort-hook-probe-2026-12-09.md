<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Effort hook probe: a settings hook can set a subagent's effort (2026-12-09)

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

## Question

Can a plain settings `PreToolUse` hook change the reasoning effort of a Claude Code subagent by rewriting the Agent
tool input?

Downshift has assumed it cannot since 2026-10-31: `ClaudeCodeCaps.CanApplyEffort` is false, and the limits registry
says the Agent tool input has no per-call effort field.

## Setup

- Claude Code `2.1.328`, session model `claude-sonnet-5-5`, session effort `medium`.
- A throwaway project with its own `.claude/settings.json`: one `PreToolUse` hook on the Agent tool and one
  `SubagentStop` hook. Each appends its stdin payload to a dump file.
- Settings limited to the project (`--setting-sources project,local`), with the Downshift plugin off.
- Four runs of `claude -p`, each spawning one subagent that replies with one word.

## Result

| Run | The model sent | The hook returned in `updatedInput` | Effort the child ran at |
| --- | --- | --- | --- |
| 1 | `effort: "high"` | nothing (dump only) | `high` |
| 2 | `effort: "high"` | `effort: "low"` | **`low`** |
| 3 | `effort: "high"` | `reasoning_effort: "low"`, `effort` left at `high` | `high` |
| 4 | no effort key | `effort: "low"` added | **`low`** |

The child's effort is read from the `SubagentStop` payload (`effort.level`). In runs 1 to 3 it also matched the child
request's `output_config.effort` and the `effort` key of the child's `meta.json`.

What this establishes, on this version:

1. The Agent tool input has a per-call `effort` field, and the model sets it. The input keys in run 1 were
   `description`, `prompt`, `subagent_type`, `effort` and `run_in_background`.
2. A settings hook changes the child's effort by returning the whole original `tool_input` in `updatedInput` with
   only `effort` changed. Sibling fields are preserved.
3. The hook can also add `effort` when the model sent none.
4. `updatedInput.reasoning_effort` is ignored. That part of the old assumption holds.

The shape that worked:

```json
{"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "allow",
  "updatedInput": {"description": "…", "prompt": "…", "subagent_type": "…", "effort": "low"}}}
```

Where to observe the effort afterwards:

- `SubagentStop` stdin: `effort.level` (an object, not a string).
- The child transcript: a top-level string `effort` on its lines.
- The `PreToolUse` payload also has a top-level `effort.level`. That one is the **parent's** effort, not the child's.
- The parent transcript keeps the model's original value, not the rewritten one.

## Limits

- Update 2026-12-10, later the same day: first row from everyday use on a 0.32.0 binary. One small-tier child spawned with a per-call `low` reported `low` at SubagentStop, in a session whose other children asked for and reported `medium`. One run, one machine.
- Update 2026-12-10: not yet confirmed in everyday use. A 30-day log read that day held no decision row from a 0.32.0 binary, the first that writes `updatedInput.effort` on the settings hook. In that log 69 of 69 small-tier children ran at `medium`, the session's effort: earlier binaries recorded a planned `low` on the decision row but never sent it.

- One version, one model, one operator, one run per case.
- Only `low` was written. `xhigh` and `max` were not tried.
- The children wrote 4 output tokens each and no thinking tokens, so this probe says nothing about how many tokens
  an effort level saves. The [effort study](effort-study-protocol-2026-12-09.md) measures that at session level.

## What it means for Downshift

Downshift can apply effort on Claude Code without engine mods, through `updatedInput.effort`. Today the adapter writes
`reasoning_effort`, and only on the mod entry, so nothing is applied on a plain install.
