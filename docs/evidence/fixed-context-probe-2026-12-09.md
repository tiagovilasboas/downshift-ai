<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Fixed context probe: what a Claude Code session carries on every turn (2026-12-09)

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Status: **measurement, not a study.** There are no arms with tasks and no acceptance. It sizes where a session's tokens
go, so the next study targets the largest share.

## Why

In the 45 `compact-off` runs of [compaction study v2](compaction-token-study-v2-2026-12-09.md):

- The first turn's context was 41,908 tokens (median; range 40,714 to 47,735).
- That context was read from cache on each of about 32 turns, for about 1.31M cache-read tokens per run.
- Billable tokens per run were 37 input, 13,072 output and 58,519 cache write.
- Tool output was about 49 KB per run. Read was 52% of it, Bash 20% and Grep 20%.
- Reads were already small: median 3.4 KB and 90th percentile 7.8 KB. Only 25 of about 300 reads were over 8 KB.
- 166 of 301 reads asked for a line range, and one read in the batch repeated an earlier one byte for byte.

Command-output compaction acts only on the tool-output share. The fixed context is larger, and it is re-read on every
turn.

## Probe

- `claude -p "Reply with the single word OK."` with `--output-format stream-json --verbose --model claude-sonnet-5-5
  --setting-sources project,local`, Claude Code 2.1.328, in an empty git repository.
- The metric is the first assistant turn's input + cache-write + cache-read tokens.
- Each configuration ran at least twice. Repeats agreed within 5 tokens.

| Configuration | Tools in the session | First-turn context (tokens) |
|---|---|---|
| Default | 29 | 33,240–33,245 |
| A copy of this repository's `CLAUDE.md` and `AGENTS.md` | 29 | 33,256–33,261 |
| `--tools "Bash,Edit,Read,Grep,Glob,Write"` | 6 | 8,429–8,434 |
| Project `permissions.deny` naming the 20 built-in tools below | 9 | 14,344–14,345 |

The 20 denied tools:

```
Artifact ArtifactComments ArtifactData CronCreate CronDelete CronList DesignSync EnterWorktree ExitWorktree
ListAgents NotebookEdit PublishPlugin PushNotification RemoteTrigger ReportFindings ScheduleWakeup SendMessage
ShareOnboardingGuide Workflow WebSearch
```

In one extra run with the same deny list, the account's claude.ai connectors loaded as deferred MCP tools. That run's
context was 20,425 tokens.

## What it shows

- Tool definitions are about three quarters of the default fixed context: 33.2k tokens with 29 tools, 8.4k with 6.
- A tool named in `permissions.deny` leaves the model's context. Denying the 20 tools above took the first turn from
  33.2k to 14.3k tokens. That is 18.9k fewer per turn, about 600k fewer cache reads over a 32-turn session.
- In this probe the project's `CLAUDE.md` and `AGENTS.md` added almost nothing (about 15 tokens). This was not
  investigated further.

## What it does not show

- No task was run with fewer tools. Whether a session completes the same work with the 20 tools denied, and how many
  billable tokens it saves, is the next study's question.
- The 20 tools were picked by hand. Across the 90 study-v2 runs, 19 of them were never called and `ScheduleWakeup` was
  called once. The tools called were Edit (1,288), Bash (900), Read (596), Grep (337), Write (171), Monitor (28),
  Glob (7), ToolSearch (6), TaskStop (1) and ScheduleWakeup (1). Another user's work may need some of the denied tools.
- One Claude Code version, one model, one account. The tool list changes with version, plan and connectors.
