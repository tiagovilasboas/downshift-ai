<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Compaction study v2: tokens with and without the compactor (2026-12-09)

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Protocol: [compaction-token-study-v2-protocol-2026-12-09.md](compaction-token-study-v2-protocol-2026-12-09.md),
merged before the first run (#407). No rule was changed after the first run.

## Result: PASS

On these three output-heavy tasks, at v0.31.5, compaction lowered billable tokens by **4.9%**, 95% interval
**[1.6%, 8.3%]**, at the same acceptance (29 of 45 in each arm).

| Gate (protocol §6) | Result | Holds |
|---|---|---|
| 1. No harness crash, hook error or hook timeout | 90 of 90 runs ended `success`, exit 0, no timeout; no hook error in any stream | yes |
| 2. Acceptance on ≥ acceptance off − 0.10 | on 29/45 = off 29/45 | yes |
| 3. At least half of on-arm runs compacted | 45 of 45 | yes |
| 4. Lower bound of the 95% interval above zero | +1.6% | yes |

## Batch

- Batch `compaction-v2-20261209`, 90 runs: 3 tasks × 2 arms × 15. Runs between 20:34 and 23:25 UTC.
- Every run: `downshift 0.31.5 (commit bebb554)`, session model `claude-sonnet-5-5`.
- Billable tokens of the whole batch: 6.29M, under the 10M budget.

## Billable tokens per task

Billable = input + output + cache write, all models, from each session's final usage record. Savings = 1 − on/off.
Stratified bootstrap, 10,000 resamples, seed 20261029.

| Task | Off: mean (CV) | On: mean (CV) | Savings, 95% interval | Accepted off / on |
|---|---|---|---|---|
| agent-type-telemetry | 71,809 (9.1%) | 70,137 (7.5%) | +2.3% [−3.5%, +8.2%] | 14 / 14 |
| cli-since-days-window | 78,506 (10.8%) | 68,889 (7.5%) | +12.3% [+6.3%, +17.9%] | 0 / 0 |
| execwrap-file-read-cut | 64,574 (7.4%) | 65,240 (7.7%) | −1.0% [−6.6%, +4.4%] | 15 / 15 |
| **All (primary)** | | | **+4.9% [+1.6%, +8.3%]** | 29 / 29 |
| Accepted runs only (secondary) | | | +0.8% [−3.3%, +4.9%] | 29 / 29 |

Cache reads, reported apart: 1,373,280 per run off, 1,340,231 on. Wall time: 272 s off, 279 s on.

## Bytes the compactor removed per on-run, by source

| Task | post-run | balanced | Bash rewrite | file read |
|---|---|---|---|---|
| agent-type-telemetry | 6,055 | 0 | 250 | 0 |
| cli-since-days-window | 6,113 | 88,360 | 1,134 | 0 |
| execwrap-file-read-cut | 4,845 | 3,192 | 172 | 0 |

The off arm compacted nothing (0 of 45).

## What this supports and what it does not

- It supports one claim: on these three output-heavy tasks, at v0.31.5, with Claude Code and Sonnet 5.5, compaction
  lowered billable tokens at the same acceptance.
- Most of the effect is one task. `cli-since-days-window` saved 12.3%, and its balanced compaction removed about
  88 KB per run. The other two tasks are within noise. Without that task the result would not pass: +0.7% [−3.2%, +4.7%]. This
  is an exploratory cut, not a protocol line.
- That task's hidden acceptance check failed in all 30 runs, in both arms
  (`TestDiscoverDaysAndMutualExclusion`). The protocol counts all runs, so it stays in the primary statistic. But the
  12.3% was measured on sessions that did not finish the task. The accepted-only line, +0.8% [−3.3%, +4.9%], does not
  show a saving.
- The tasks were chosen because they produce compactable output. The protocol says so up front. This is not an
  estimate for typical work, other harnesses or other models.
- The large file-read cut (#403) never fired here (0 bytes): the agents read files with the Read tool, not `cat`.

Compared with the first study (+0.9%, [−2.9%, +4.4%]), the compactor now finds output to cut. Whether that becomes a
saving depends on whether the session produces large command output, as the test-heavy task did.

## Privacy

Published: counts, token totals, byte counts and verdicts. Prompts, command output and file paths stay in the lab
workspace.
