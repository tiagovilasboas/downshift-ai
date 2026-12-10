<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Effort study protocol: tokens at low and at medium session effort (2026-12-09)

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Status: **pre-registered.** This file is merged before the first run. Any change after the first run is recorded in a
dated note at the end, never by editing the rules above it.

## 1. Question

Does a Claude Code session at `low` effort spend fewer tokens than the same session at `medium`, the model's default,
at the same acceptance?

In the 45 `compact-on` runs of [compaction study v2](compaction-token-study-v2-2026-12-09.md), a run wrote 12,314
output tokens on average over 32 turns. Output is the most expensive token class, and no Downshift study has measured
the effect of effort on it.

## 2. What is compared

Both arms use the same Downshift wiring as `compact-on` in compaction study v2: hooks on, compactor defaults.

- **medium** (`effort-medium`): `claude --effort medium`.
- **low** (`effort-low`): `claude --effort low`.

The setup is the same in both arms:

- Downshift `0.31.5`, recorded per run.
- Session model `claude-sonnet-5-5`, fixed.
- Default policy, plain task prompt.
- Each run gets its own scratch copy and state dir.
- The user's Downshift plugin is off.
- The runner is `downshift-labs` `tools/harness-runs`, with the effort arms.

## 3. Tasks

The two tasks of the [tools-deny study](tools-deny-study-protocol-2026-12-09.md), whose hidden acceptance checks passed
in compaction study v2:

- `agent-type-telemetry` (L).
- `execwrap-file-read-cut` (M).

## 4. Size and budget

- 2 tasks × 2 arms × 20 runs = 80 runs, with the arms interleaved run by run.
- Budget: 8M billable tokens. If the batch reaches it, it stops and the partial result is published as such.
- The batch starts only after the tools-deny batch has finished, so the two do not share the rate limit.

## 5. Metric and analysis

- **Billable tokens** = input + output + cache write, over every model, from the session's final usage record.
- **Output tokens** and **cache reads** come from the same record.
- Statistic, for each metric, on all runs:

  $$\text{savings} = 1 - \frac{\sum_{\text{task}} \overline{T}_{\text{low},\text{task}}}{\sum_{\text{task}} \overline{T}_{\text{medium},\text{task}}}$$

  It is computed with a stratified bootstrap: runs are resampled with replacement within each task × arm cell, with
  10,000 resamples, seed 20261029, and a 95% percentile interval. Runs are not paired.
- **Primary:** billable-token savings.
- **Reported alongside, with no gate:** output-token savings, cache-read savings, per-task savings, turns, tool calls
  and wall time.

## 6. Decision rule

**PASS** when all of these hold:

1. Zero harness crashes, hook errors or hook timeouts in either arm.
2. Acceptance at low is at least acceptance at medium − 0.10.
3. The lower bound of the 95% interval of billable-token savings is above zero.

**FAIL** when 1 or 2 fails, or when the upper bound of that interval is below zero (low spends more).
**INCONCLUSIVE** when the interval includes zero.

A PASS supports this claim: on these two tasks, with Claude Code 2.1.x and Sonnet 5.5, low effort lowered billable
tokens at the same acceptance. It says nothing about harder tasks, other models, or effort set per subagent.

The result is published whatever it is, in `docs/evidence/effort-study-<date>.md`.

## 7. Privacy

Run records keep counts, token totals and verdicts. Prompts, command output and file paths stay in the lab workspace.
