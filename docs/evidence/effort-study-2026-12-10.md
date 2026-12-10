<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Effort study: tokens at low and at medium session effort (2026-12-10)

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Protocol: [effort-study-protocol-2026-12-09.md](effort-study-protocol-2026-12-09.md), merged before the first run
(#412). No rule was changed after the first run.

## Result: PASS

On these two coding tasks, with Claude Code and Sonnet 5.5 at v0.31.5, `low` effort lowered billable tokens by
**8.2%**, 95% interval **[3.1%, 12.8%]**, against `medium`, at the same acceptance (40 of 40 in each arm).

| Gate (protocol §6) | Result | Holds |
|---|---|---|
| 1. No harness crash, hook error or hook timeout | 80 of 80 runs ended without error, no timeout | yes |
| 2. Acceptance low ≥ acceptance medium − 0.10 | low 40/40 = medium 40/40 | yes |
| 3. Lower bound of the 95% interval of billable savings above zero | +3.1% | yes |

## Batch

- Batch `effort-20261210`, 80 runs: 2 tasks × 2 arms × 20, arms interleaved. Runs between 02:34 and 05:00 UTC.
- Every run: `downshift 0.31.5 (commit bebb554)`, session model `claude-sonnet-5-5`. Each run records the effort it
  was started with: 40 `low`, 40 `medium`.
- Billable tokens of the whole batch: 5.26M, under the 8M budget.

## Per task

Savings = 1 − low/medium. Stratified bootstrap, 10,000 resamples, seed 20261029. CV = coefficient of variation.

| Task | Billable medium → low (CV) | Billable savings | Output medium → low (CV) | Output savings | Accepted |
|---|---|---|---|---|---|
| agent-type-telemetry | 72,379 (9%) → 63,975 (5%) | +11.6% [+7.7%, +15.4%] | 13,636 (18%) → 10,694 (17%) | +21.6% [+12.8%, +29.3%] | 20 / 20 |
| execwrap-file-read-cut | 64,784 (14%) → 61,922 (18%) | +4.4% [−5.6%, +13.0%] | 10,257 (24%) → 9,624 (19%) | +6.2% [−6.6%, +17.9%] | 20 / 20 |
| **All (primary)** | | **+8.2% [+3.1%, +12.8%]** | | **+15.0% [+7.6%, +21.7%]** | 40 / 40 |

Reported with no gate:

- Accepted runs only: the same +8.2% [+3.1%, +12.8%], since every run was accepted.
- Cache reads: +8.0% [−4.6%, +19.2%] over both tasks; +25.5% on `agent-type-telemetry`, −7.1% on
  `execwrap-file-read-cut`, neither the second nor the total excludes zero.
- Turns: 35.6 → 33.8 and 23.4 → 23.6. Wall time: 96 s → 77 s and 399 s → 428 s.

## What this supports and what it does not

- It supports one claim: on these two tasks, with Claude Code 2.1.x and Sonnet 5.5, `low` session effort lowered
  billable tokens at the same acceptance. Most of the cut is output: −15.0%.
- One task carries most of it. `agent-type-telemetry` saved 11.6% and the interval excludes zero;
  `execwrap-file-read-cut` saved 4.4% inside noise.
- Both tasks were accepted in every run of both arms, so these tasks do not show where `low` starts to cost quality.
  It says nothing about harder tasks, other models, or effort set per subagent.
- Downshift does not lower a requested effort on Claude Code: the orchestrator or the user chooses it
  ([harness-matrix](../reference/harness-matrix.md)). This study is evidence for that choice, not a default change.

## Privacy

Run records keep counts, token totals and verdicts. Prompts, command output and file paths stay in the lab workspace.
