<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Compaction study v2 protocol: tokens with and without the compactor (2026-12-09)

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Status: **pre-registered.** This file is merged before the first run. Any change after the first run is recorded in a
dated note at the end, never by editing the rules above it.

## 1. Question

Does Downshift's output compaction lower the billable tokens of a Claude Code session on tasks whose work produces
compactable output, at the same acceptance?

The first study ([compaction-token-study-2026-11-16.md](compaction-token-study-2026-11-16.md)) found +0.9%, 95%
interval [−2.9%, +4.4%]: the compactor removed about 1% of the command output it saw, so it had almost nothing to save.
Since then the post-run hook cuts compound Bash lines and tool output, CCR and balanced compaction are on by default,
and large file reads are cut once CCR stored them (#403). This study asks the same question at v0.31.5 on tasks where
that output exists.

## 2. What is compared

Arms, both with the same Downshift hook wiring (PreToolUse and PostToolUse, including the `Read|Grep|Glob` and
`WebFetch|mcp__.*` matchers) so the hooks' own overhead is equal:

- **off** (`compact-off`): `DOWNSHIFT_EXEC=0`, `DOWNSHIFT_CCR=0`, `DOWNSHIFT_BALANCED=0`. Nothing is compacted.
- **on** (`compact-on`): the defaults.

Downshift `0.31.5` (`bebb554`), recorded per run. Session model `claude-sonnet-5-5`, fixed, in both arms. Default
policy (`{"version":1}`); routing is not measured. Plain task prompt, no delegate nudge. Each run has its own scratch
copy and state dir; the user's Downshift plugin is off.

## 3. Tasks

Three frozen natural tasks on the Downshift repository, each with a hidden acceptance test that fails at the base
commit and passes at the fix commit (`validate.py`, 2026-12-09). They were chosen from a probe of 8 `compact-on` runs
(batch `compaction-v2-probe`, outside this study) by the share of billable tokens the compactor removed:

| Id | Task | Probe: bytes removed / billable, per run |
|---|---|---|
| K1 | `agent-type-telemetry` | 5.5%, 6.7% |
| K2 | `cli-since-days-window` | 1.9%, 4.3% |
| K3 | `execwrap-file-read-cut` | 0.7%, 3.3% |

`catalog-json-edit` was probed (0.3%, 0.4%) and left out. The selection favours output-heavy work on purpose, so a PASS
says nothing about tasks that produce little output; the first study covers those.

Acceptance is each task's hidden check, run by the runner on the final work tree after the session ends, with full
output. The compactor never touches the acceptance check.

## 4. Run configuration

- k = 15 repetitions per task per arm: 90 runs. Run order shuffled across arms.
- Sample size: per-cell coefficient of variation of billable tokens was 4.6–9.5% in the first study. With CV = 10%,
  15 runs per cell give 80% power to detect a 5% saving at a 95% one-sided bound.
- Token budget for the batch: 10M billable tokens. If the batch reaches it, it stops and the partial result is
  published as partial.
- Runner: the private lab harness (`tools/harness-runs`, after downshift-labs#18, which classifies each cut by source:
  Bash rewrite, balanced, file read, post-run). Before the batch, one dry run per arm asserts the generated hook
  settings and environment.

## 5. Metric and analysis

- Billable tokens = input + output + cache write, all models, parent and children, from the session's final usage
  record. Cache reads are reported apart.
- Primary statistic, on all runs (failed ones included; accepted-only is a secondary line):

  $$\text{savings} = 1 - \frac{\sum_{\text{task}} \overline{T}_{\text{on},\text{task}}}{\sum_{\text{task}} \overline{T}_{\text{off},\text{task}}}$$

  with a stratified bootstrap: runs resampled with replacement within each task × arm cell, 10,000 resamples, seed
  20261029, 95% percentile interval. Runs are not paired.
- Reported alongside, no gate: per-task savings, cache reads, bytes removed by source, CCR retrievals, Bash calls and
  wall time per run.

**Attribution.** An on-arm run counts as compacted when the compactor cut at least one output.

## 6. Decision rule

**PASS** when all hold:

1. Zero harness crashes, hook errors or hook timeouts in either arm.
2. Acceptance on ≥ acceptance off − 0.10.
3. At least half of the on-arm runs are compacted.
4. The lower bound of the 95% interval of billable-token savings is above zero.

**FAIL** when 1 or 2 fails, or when 4 fails with 3 holding. **INCONCLUSIVE** when 3 fails.

The result is published whatever it is, in `docs/evidence/compaction-token-study-v2-<date>.md`. A PASS supports one
claim: on these three output-heavy tasks, at v0.31.5, compaction lowered billable tokens at the same acceptance. It
says nothing about other harnesses, other tasks or real use.

## 7. Privacy

Run records keep counts, token totals, byte counts and verdicts. Command output, prompts and file paths stay in the lab
workspace and are not published. CCR stores live in each run's isolated state dir and are deleted with the scratch
copy.

## Related documentation

- [compaction-token-study-protocol-2026-11-16.md](compaction-token-study-protocol-2026-11-16.md)
- [compaction-token-study-2026-11-16.md](compaction-token-study-2026-11-16.md)
- [ccr.md](../guides/ccr.md)
