<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Tools-deny study: tokens with and without unused tool definitions (2026-12-09)

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Protocol: [tools-deny-study-protocol-2026-12-09.md](tools-deny-study-protocol-2026-12-09.md), merged before the first
run (#411). No rule was changed after the first run.

## Result: PASS

On these two coding tasks, with Claude Code and Sonnet 5.5 at v0.31.5, denying 20 unused built-in tools lowered
**cache reads by 32.8%**, 95% interval **[25.8%, 39.3%]**, at the same acceptance (40 of 40 in each arm).
Billable tokens did not move: **+0.2%**, 95% interval [−2.9%, +3.2%].

| Gate (protocol §6) | Result | Holds |
|---|---|---|
| 1. No harness crash, hook error or hook timeout | 80 of 80 runs ended without error, no timeout; no hook error in any stream | yes |
| 2. Acceptance deny ≥ acceptance default − 0.10 | deny 40/40 = default 40/40 | yes |
| 3. Lower bound of the 95% interval of cache-read savings above zero | +25.8% | yes |
| 4. Upper bound of the 95% interval of billable savings above zero | +3.2% | yes |

## Batch

- Batch `tools-deny-20261209`, 80 runs: 2 tasks × 2 arms × 20, arms interleaved. Runs between 23:51 and 02:31 UTC.
- Every run: `downshift 0.31.5 (commit bebb554)`, session model `claude-sonnet-5-5`.
- Billable tokens of the whole batch: 5.35M, under the 8M budget.

## Per task

Savings = 1 − deny/default. Stratified bootstrap, 10,000 resamples, seed 20261029. CV = coefficient of variation.

| Task | Cache reads default → deny (CV) | Cache-read savings | Billable default → deny (CV) | Billable savings | Accepted |
|---|---|---|---|---|---|
| agent-type-telemetry | 1,038,917 (21%) → 741,214 (16%) | +28.7% [+20.3%, +36.3%] | 69,222 (7%) → 68,822 (5%) | +0.6% [−3.1%, +4.0%] | 20 / 20 |
| execwrap-file-read-cut | 1,436,419 (23%) → 920,997 (29%) | +35.9% [+25.2%, +45.4%] | 64,604 (8%) → 64,784 (9%) | −0.3% [−5.4%, +4.7%] | 20 / 20 |
| **All (primary)** | | **+32.8% [+25.8%, +39.3%]** | | **+0.2% [−2.9%, +3.2%]** | 40 / 40 |

Reported with no gate:

- First-turn context (input + cache read + cache write of the first main-session reply): 41.9k tokens default,
  23.3k deny.
- Turns: 35.6 → 35.8 and 19.8 → 18.0. Wall time: 88 s → 84 s and 426 s → 431 s.
- Calls to a denied tool: 0 in either arm.
- Quota units (public rate ratio, `quota.py`), which weight cache reads: −32.6% [25.5%, 39.0%].

## What this supports and what it does not

- It supports one claim: on these two tasks, with Claude Code 2.1.x and Sonnet 5.5, denying the 20 tools cut cache
  reads by about a third at the same acceptance. The fixed context is re-read on every turn, and the first turn shows
  it: 41.9k → 23.3k tokens.
- It does not lower billable tokens. The tool definitions sit in the cached prefix, so they are written once and then
  read. Where a plan counts cache reads (quota, rate limits, context size) the cut is real; where only input, output
  and cache writes count, it is zero.
- It says nothing about work that needs a denied tool. Neither task called one.
- Five runs (3 deny, 2 default) started with the account's claude.ai connectors loaded as extra tools (100+ tools at
  start). They are kept, as the protocol runs all runs; they are spread across both arms.
- `downshift tools deny-unused` (#415) proposes only tools unused in the user's own sessions, so its list differs from
  the 20 here; on the author's machine it proposes 6 or 7.

## Privacy

Run records keep counts, token totals and verdicts. Prompts, command output and file paths stay in the lab workspace.
