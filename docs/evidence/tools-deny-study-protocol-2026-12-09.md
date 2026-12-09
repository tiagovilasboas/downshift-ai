<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Tools-deny study protocol: tokens with and without unused tool definitions (2026-12-09)

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Status: **pre-registered.** This file is merged before the first run. Any change after the first run is recorded in a
dated note at the end, never by editing the rules above it.

## 1. Question

When a Claude Code project denies built-in tools its coding work does not use, does a session spend fewer tokens at the
same acceptance?

[fixed-context-probe-2026-12-09.md](fixed-context-probe-2026-12-09.md) measured the fixed context alone: 33.2k tokens per
turn with 29 tools, and 14.3k tokens with 20 tools denied. No task was run. This study runs tasks.

## 2. What is compared

Both arms use the same Downshift wiring as `compact-on` in compaction study v2: hooks on, compactor defaults.

- **default** (`tools-default`): no deny list.
- **deny** (`tools-deny`): project settings `permissions.deny` names these 20 built-in tools:
  `Artifact ArtifactComments ArtifactData CronCreate CronDelete CronList DesignSync EnterWorktree ExitWorktree ListAgents
  NotebookEdit PublishPlugin PushNotification RemoteTrigger ReportFindings ScheduleWakeup SendMessage ShareOnboardingGuide
  Workflow WebSearch`.

The setup is the same in both arms:

- Downshift `0.31.5`, recorded per run.
- Session model `claude-sonnet-5-5`, fixed.
- Default policy, plain task prompt.
- Each run gets its own scratch copy and state dir.
- The user's Downshift plugin is off.
- The runner is `downshift-labs` `tools/harness-runs`, with the arms added in downshift-labs #20.

## 3. Tasks

These are the two tasks from compaction study v2 whose hidden acceptance check passed in that study:

- `agent-type-telemetry` (L): 14 of 15 runs accepted in each arm of v2.
- `execwrap-file-read-cut` (M): 15 of 15 accepted in each arm of v2.

`cli-since-days-window` is left out because its acceptance failed in all 30 runs of v2.

These are ordinary coding tasks: read code, edit it and run the tests. They were not chosen for heavy output.

## 4. Size and budget

- 2 tasks × 2 arms × 20 runs = 80 runs, with the arms interleaved run by run.
- Budget: 8M billable tokens. If the batch reaches it, it stops and the partial result is published as such.

## 5. Metric and analysis

- **Billable tokens** = input + output + cache write, over every model, from the session's final usage record.
- **Cache reads** come from the same record.
- Statistic, for each metric, on all runs:

  $$\text{savings} = 1 - \frac{\sum_{\text{task}} \overline{T}_{\text{deny},\text{task}}}{\sum_{\text{task}} \overline{T}_{\text{default},\text{task}}}$$

  It is computed with a stratified bootstrap: runs are resampled with replacement within each task × arm cell, with
  10,000 resamples, seed 20261029, and a 95% percentile interval. Runs are not paired.
- **Primary:** cache-read savings. This is where the probe says the effect is, because the fixed context is re-read on
  every turn.
- **Co-primary:** billable-token savings.
- **Reported alongside, with no gate:** per-task savings, first-turn context, turns, tool calls by name, wall time, and
  any call to a denied tool.

## 6. Decision rule

**PASS** when all of these hold:

1. Zero harness crashes, hook errors or hook timeouts in either arm.
2. Acceptance in the deny arm is at least acceptance in the default arm − 0.10.
3. The lower bound of the 95% interval of cache-read savings is above zero.
4. The upper bound of the 95% interval of billable-token savings is above zero (deny does not raise billable tokens).

**FAIL** when 1, 2 or 3 fails.

A PASS supports this claim: on these two tasks, with Claude Code 2.1.x and Sonnet 5.5, denying the 20 tools lowered
cache reads at the same acceptance. The billable line is reported as measured. It says nothing about work that needs
the denied tools.

The result is published whatever it is, in `docs/evidence/tools-deny-study-<date>.md`.

## 7. Privacy

Run records keep counts, token totals and verdicts. Prompts, command output and file paths stay in the lab workspace.
