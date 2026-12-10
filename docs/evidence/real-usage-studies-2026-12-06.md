<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Real usage, one operator: five studies on the last 30 days to 2026-12-06

What this page answers: the summary page [real-usage-2026-12-06.md](real-usage-2026-12-06.md) gives totals. This page
tests them. It asks five questions of the same 30 days: how much the compactor cut once test traffic is set apart,
whether compacted views keep failure lines and exit codes, how long cut bytes would have stayed in context, whether
compaction caused rework, and what routing did to subagents. Each study was reviewed, and only the claims that held
after review are here.

One operator, observational, no control arm. Aggregates only. Tokens, bytes and quota units only, no money
figures. Downshift never picks a model: the orchestrator chooses, Downshift applies that choice within the user's
policy and measures it.

Two fixes followed these studies and were fixed in a follow-up: one for the balanced cut defect found in Study 2, and
one from a review of MCP result compaction. This page describes the behavior as measured, before those fixes.

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

## Summary

- **Compaction, hook-routed agent work:** on Claude Code runs the post-run hook cut, the compactor offered the model
  50.5% fewer bytes (95% CI 48.7–54.6%). That is 16.1% of all hook-routed output (10.3 of 64.0 MB). These are offered
  bytes: `downshift doctor` confirmed the replacement for 115 of the latest 200 rows (17 mismatch, 68 unverified).
  The 37% headline of the summary page is not a clean figure: two-thirds of its net cut is 100 curl/wget runs that look
  like compactor development or bench traffic.
- **Read-back:** when the raw output was kept and could be read back, the agent retrieved 4.0% of the cut bytes
  (95% CI 1.1–8.3%). This is a lower bound on need. MCP tool results stand out: 49% of their cut bytes were read back.
- **Residency:** a compacted Bash result stayed in context for a median of 61 later API turns in main sessions and 27
  in subagents. Against what Claude Code really does with large output, the bytes Downshift cut would have been
  re-read as **at most about 0.6%** of main-session input-side tokens and **at most about 2.3%** in subagents. An
  independent replication with its own matching and a different counterfactual found 0.37% (95% CI 0.18–0.72%) and
  1.47% (0.51–3.08%). Both say the same thing: under 1% of main-session input, about 1.5–2.3% in subagents.
- **Fidelity:** the exit code survived `downshift compact` in 10 of 10 synthetic cases. The study found one real
  defect: on `go test -v ./...` over several packages, the balanced cut can drop a failing test's assertion line, so the
  next test's assertion reads as if it were the first one's. The raw output stays in CCR.
- **Routing:** Downshift rewrote 183 of 746 main-thread spawns (24.5%), and all 183 ran on their target tier. With the
  controlled-study day (2026-11-16) removed: 157 of 682 decisions (23.0%), 120 to mid and 37 to small. If the
  session model had spent the same tokens (the controlled study did not confirm this), subagent work used about 30%
  fewer quota units than on the session model. Downshift rewrites account for about 10 points of that; the rest is the
  orchestrator's own choice.

## Definitions used for every figure

- **Window:** 2026-11-06T00:00Z to 2026-12-06T00:00Z, 30 full UTC days, so the study-day runs are excluded.
- **Hook-routed:** exec events whose entry is the Claude Code post-run hook (`post_tool_use`) or `hook`. In the window
  that is 64.0 MB of command output seen, of which 2,715 compacted runs saw 20.4 MB.
- **Net cut:** raw bytes minus the bytes the model was offered, minus the bytes the agent later read back with
  `downshift retrieve`. Net is therefore slightly below the gross cut: hook-routed gross is about 10.9 MB of 62.5 MB
  (17.5%) to 2026-12-05 and 54.2% on the 2,677 runs it compacted, against net 10.3 MB (16.1%) and 50.5% here.
- **All logged runs:** 233.8 MB seen and 86.8 MB cut gross (37.1%) from 2026-11-06 to 2026-12-05, every entry type.
- **Direct runs are not all tests.** Runs with entry `direct` and no session id carry most of the cut: 3,576 runs,
  164.5 MB seen, 74.1 MB cut, and two days hold 67.1 MB of that (2026-12-01, large-fetch compaction development; and
  2026-12-04, a head-to-head bench day). curl and wget alone are 56.7 MB (65%) of the total cut. Direct runs on other
  days include ordinary agent traffic (801 from a Codex harness, 1,008 from the Claude Desktop client), which is real
  use and is not set apart.

## Data and window

| Item | Value |
|---|---|
| Window | 2026-11-06 to 2026-12-06 (UTC). Study 1 stops at 2026-12-06T00:00Z; the others run to the morning of 2026-12-06 |
| Operator | One: the maintainer, on one machine |
| Harnesses | Study 1 reads all harnesses in the Downshift logs. Studies 2 to 5 use Claude Code only, the one harness with usage transcripts on this machine |
| Sources, read only | `~/.downshift` (exec events, retrievals, skips, events, CCR store) and `~/.claude/projects` transcripts |
| Compactor events | 30,535 exec events; 3,791 compacted runs; 228.58 MB of output seen |
| Claude Code transcripts | 108 main sessions, 21,381 main API turns; 24,306 subagent API turns; 765 main-thread spawns in the window, 746 of them with a subagent transcript and a known applied model |
| Tokens | Cut bytes are converted with bytes / 4 (an estimate). Denominators from `message.usage` are real tokens |
| Intervals | 95% percentile bootstrap, resampling by session. Classes or groups with fewer than 5 sessions get no interval |

The compactor itself changed many times in the window: CCR on by default from 2026-11-06, the balanced cut from
2026-11-10, and more than 20 compaction PRs on 2026-12-01 and 2026-12-02 alone. Every rate below is an average over a
moving implementation.

One session (the one that ran these studies) is inside the window. Where it matters, the study reports a figure
without it.

## Study 1: how much did the compactor cut, once test traffic is set apart?

**Question.** Over 30 days, how many bytes did each command class send through the compactor, how much was cut after
read-backs, and what output is still not captured?

**Method.** Net cut = raw − emitted − bytes read back, floored at 0 per run. This is the same rule as
`execwrap.Event.NetSavedBytes`. Retrievals are matched to runs the way `ApplyRetrievalEntries` does it. CCR marker and
notice bytes are inside `emitted_bytes`, and no run emitted more than its raw size.

**Result.**

| Scope | Runs | Raw MB | Net MB | Net % of compacted raw (95% CI) | Net % of all output seen |
|---|--:|--:|--:|--:|--:|
| Hook-routed only (post-run hook and hook), **offered to the model** | 2,715 | 20.39 | 10.31 | 50.5 (48.7–54.6) | 16.1 |
| Without curl/wget | 3,691 | 40.96 | 27.57 | 67.3 (55.8–79.4) | 26.5 |
| Everything (the `downshift stats` scope, uncleaned) | 3,791 | 97.94 | 84.30 | 86.1 (55.8–93.8) | 36.9 |

Why the uncleaned scope is not the headline:

- curl and wget give 56.7 of the 84.3 MB net cut (67%). 95 of their 100 runs fall within two hours on 2026-12-01.
- All 100 are direct `downshift compact` calls with no session. Raw sizes repeat exactly (for example 11 runs each at
  86,474, 84,138 and 93,708 bytes), and the timing lines up with the curl/wget compaction and head-to-head bench work.
  They look like compactor development or bench traffic, not agent work.
- The same burst holds all 17 `too_large` passthrough runs (40.6 MB), so it also inflates the bytes seen.
- 532 further compacted direct rows have harness "unknown" and no session (5.54 MB gross). They are likely tests or
  scripts writing to the real state directory. They are not removed from the "without curl/wget" row.
- 44 rows are byte-identical copies of another row in the same second (about 2.7 MB gross, 3% of gross). They are not
  removed either.

The hook-routed row avoids all of this, so it is the primary figure. It is still an upper bound: post-run rows are
logged before the harness decides whether to use the replaced output. On the latest 200 Claude Code rows,
`downshift doctor` reports 115 honored, 17 mismatch and 68 unverified.

**Read-back.**

| Scope | Retrieved bytes / gross cut (95% CI) | Runs read back (95% CI) |
|---|--:|--:|
| Raw kept in CCR (could be read back) | 3.96% (1.1–8.3) | 3.0% (1.4–6.2) |
| Hook-routed only | 7.85% (2.1–16.9) | 2.6% (0.9–8.3) |
| MCP tool results | 48.9% (30.9–69.4) | 21.8% (7.8–40.6) |

The "about 1%" on the summary page divides by all cut bytes, and 60.9 MB of those came from runs whose raw output was
never kept, so they could not be read back. The CCR-kept rate is the fair one. It counts only `downshift retrieve`
calls; a re-run or a direct file read leaves no record, so it is a lower bound on how often the cut content was needed.

MCP tool results took 726 of the 956 KB read back, about three-quarters. That makes MCP results the class where
cutting most often removed content the agent then asked for.

**Output still not captured.** 130.6 MB of the output seen was not cut. Most of it sits in a few large runs: 370
uncut runs over 16 KB hold 88.1 MB, and 35 runs over 1 MB hold 73.1 MB. Among shapes the compactor does not recognise,
`git show` stands out (199 runs, 6.5 MB, 149 over 16 KB). The 35,202 pre-run skips (69% for shell metacharacters)
record no bytes, so their volume is not measured.

**Limitations.** No counterfactual: nothing here says whether the agent would have trimmed the output itself. Direct
calls are clustered by UTC day, which is an assumption. Tokens are bytes / 4.

**Reproduce.** Study script `s1_volume.py`; it only reads `~/.downshift`, and `S1_END` moves the window end.

## Study 2: do compacted views keep failure lines and exit codes?

**Question.** When the compactor cuts output, does the view the agent sees keep the failure lines and the real exit
code?

**Method.** Stored CCR originals were paired with the view the agent saw in Claude Code transcripts, then replayed
through the current compactor (HEAD 8586fd75, v0.30.0) with the repo's own packages, writing nothing. A STRICT
detector counts tool-specific failure lines (`--- FAIL`, `error TS…`, `make: ***`, Python tracebacks and so on). A line
counts as lost when no form of it appears in the view. A separate live check ran `downshift compact` on synthetic
fixtures.

**What the stored pairs can and cannot test.** In Claude Code the post-run hook fires only for Bash calls that
succeed (PostToolUse; PostToolUseFailure is registered only for Agent and Task). So the stored pairs never include a
failed run, at any sample size. Failure-path evidence comes only from the live fixtures and the wrapped
`downshift compact` path. CCR prunes after about a day, so the pairs are a 23.5-hour snapshot, not 30 days.

**Result, stored pairs (267 successful Bash runs, 7 sessions).**

| Detector | Runs with failure lines | Lines | Kept exactly | Long lines cut by design | Lost |
|---|--:|--:|--:|--:|--:|
| STRICT | 6 | 15 | 12 | 3 | 0 (all from 1 session: rate not estimable) |
| Broad failure words, non-content runs | 56 of 115 | 225 | 174 | 23 | 28 (in 10 runs) |

The 28 broad-word lines are on exit-0 runs and stay in CCR. They are consistent with the byte-budget cut for
unclassified output, whose budget is min(2 KB, 5% of the text) in `internal/compressor/balance_bytes.go`.
`docs/guides/ccr.md` describes it only as "2 KB", which is a documentation gap. The attribution of each line to that
cut was inferred, not traced.

The loss metric checks whether a line is present anywhere in the view. It cannot see a line that is present but under
the wrong context, which is exactly the defect below.

On the paired runs, the view averaged 0.43 of raw bytes (857,561 of 1,984,621 B).

**Result, live check (current binary, synthetic fixtures).**

| Case | Exit raw → wrapped | Compacted | STRICT lines | Lost |
|---|---|---|--:|--:|
| go test -v ./... (2 failing tests, 2 packages) | 1 → 1 | yes | 6 | 1 (defect) |
| go test -v (panic) | 1 → 1 | yes | 4 | 0 |
| go test -v (pass) | 0 → 0 | yes | 0 | n/a |
| git diff --no-index | 1 → 1 | yes | 0 | n/a |
| go test ./..., go build, make, git status | 1, 1, 2, 128 → same | no or barely | 5, 2, 1, 1 | 0 |
| go vet, ls (missing path) | 1 → 1 | no | 0 (detector gap) | n/a |

The exit code survived in 10 of 10 cases (codes 0, 1, 2, 128). Only 4 of the 10 cases were really compacted; go build lost 19 bytes and the rest passed through whole.

**Defect.** For `go test -v ./...` with two failing tests in one package of a multi-package module, the balanced log
cut drops the first test's assertion line ("sum mismatch: got 2 want 3"). The view then shows `--- FAIL: TestBadSum`
followed by the second test's assertion, so the failure reads as the wrong one. Cause: `go test -v` prints a test's
log line before its `--- FAIL` line, and `balanceLog` keeps a line with a failure word plus the 3 lines after it. The
installed 0.29.7 and HEAD both do it. `DOWNSHIFT_BALANCED=0` avoids it, and the raw output stays in CCR. Exposure: at
most 60 compacted go-test runs with a non-zero exit in 30 days (55 direct, 5 hook); how many were `-v` over several
packages is unknown.

**Limitations.** One machine, synthetic fixtures, a one-day CCR snapshot, and the study's own detectors. Stored raw
has secret lines withheld, so some replay inputs differ from the original.

**Reproduce.** Study scripts `s2_fidelity.py`, `live_exit.py` and `exposure.py`, with a replay harness built through
`go build -overlay` so nothing is written to the repo. The CCR listing changes as entries are pruned, so a rerun will
not match exactly.

## Study 3: how long would cut bytes have stayed in context?

**Question.** A Bash result stays in the conversation until a compact, a clear or the end of the session. How many
later API turns would have re-read the bytes Downshift cut, and what share of real input-side tokens is that?

**Method.** For each compacted Bash result in a Claude Code transcript (500 main, 1,485 subagent), count the unique
later API turns before the next boundary. Tokens avoided = cut tokens (bytes / 4) × later turns. The counterfactual is
what Claude Code really did in the window: output up to about 30 KB goes into context whole; larger output is saved to
a file and shown as a preview of about 2 KB. So for large outputs the cut can be negative. The denominator is real
input-side tokens from `usage` (input + cache write + cache read), not avoided + actual.

**Result.**

| Measure | Main | Subagent |
|---|--:|--:|
| Results matched | 500 | 1,485 |
| Later turns, median | 61 | 27 |
| Share of input-side tokens, at most (95% CI) | about 0.62% (0.24–1.02) | about 2.31% (0.82–3.69) |
| Leave one session out | 0.40–1.00% (for the 30 KB-capped variant) | not computed |
| Top session's share of the numerator | 62% | 50% |

Output read back after a `downshift retrieve` re-enters context and stays there too. Subtracting it lowers both figures
by roughly 6% (main) and 4% (subagent) of their value. The reviewer counted 272 retrievals in transcripts (107 main,
165 subagent), about 125k tokens at bytes / 4.

For outputs above about 30 KB (12 main, 23 subagent), Downshift's compacted output was often larger than Claude Code's
own 2 KB preview, so for those items compaction added context.

**Interval.** Session bootstrap. The subagent interval rests on 24 parent sessions, 17 with any compaction, so it is
approximate.

**Limitations.** Every share is an upper bound: without compaction the context fills faster and auto-compact fires
earlier. 1,985 of 3,451 Claude Code compaction events were matched to transcripts; the rest may never have reached the
context. The workload is heavy on subagents and on cat, sed and grep reads.

**Reproduce.** Study scripts `residency.py` and `summarize.py`; they only read `~/.downshift` and `~/.claude`.

**Independent replication.** A second analysis, run without access to this study's scripts or numbers, matched 254
compacted results in main conversations and 615 in subagents (marker text in the transcripts, joined to exec events by
emitted length and time), deduplicated API calls across transcript copies, and stopped each result at the next compact
boundary or `/clear`. Its counterfactual is Claude Code's documented Bash output limit (`BASH_MAX_OUTPUT_LENGTH`, default
30,000 characters, https://code.claude.com/docs/en/env-vars, read 2026-12-06), applied as bytes. With this analysis'
own session excluded (it alone would dominate the total):

| Scope | Share of input-side tokens | 95% CI (session bootstrap) | Leave one session out |
|---|--:|--:|--:|
| Main | 0.37% | 0.18–0.72% | 0.29–0.49% |
| Subagents | 1.47% | 0.51–3.08% | 0.96–1.86% |
| All | 0.75% | 0.33–1.49% | 0.52–0.95% |

Without the 30,000-character limit (an upper bound) the figures are 0.39%, 1.91% and 0.92%. Read-backs are not netted.
The two analyses use different counterfactuals and agree on the order of magnitude, not on the decimal.

> **Note (2026-12-10).** The 30,000-character counterfactual above is itself an upper bound: above that
> threshold Claude Code does not show the model 30,000 characters but a file path and a ~2,000-character preview
> (https://code.claude.com/docs/en/tools-reference.md#output-limits, read 2026-12-10; observed median ~2.2 KB on
> 205 persisted results). `downshift report` now measures savings against that preview
> ([accounting.md](../reference/accounting.md#the-token-account)). The study is left as run.

## Study 4: does compaction cause rework?

**Question.** After a compacted shell output, does the agent more often, within its next 3 tool calls, call
`downshift retrieve`, run the same command class again, or inspect a log or the same file with a shell command?

**Method.** Each Bash call in a Claude Code transcript is one unit. Compacted calls are compared with uncompacted
calls of the same command classes, reweighted to the compacted mix by class and size. Passed runs only: a failed run is
almost never compacted (1 of 1,935), so failed runs cannot be compared.

**Result (passed runs, 1,935 compacted in 53 sessions; 29,754 uncompacted in 88 sessions).**

| Outcome within 3 calls | Difference, class+size matched (95% CI) | Without the study session |
|---|--:|--:|
| `downshift retrieve` | +1.0 pp (−0.9, +1.9) | 0.7% vs 0.7%: 0.0 pp (−1.3, +1.7) |
| Same command class again | −0.8 pp (−6.9, +2.4) | −2.7 pp (−8.8, +1.9) |
| Shell inspection of a log or the same target | +8.7 pp (+5.0, +10.0) | +7.3 pp (+4.3, +10.2) |
| Any inspection, Read and Grep tools included | +5.2 pp (−2.4, +8.8) | not computed |
| Any of retrieve, re-run, shell inspection | +3.8 pp (−3.4, +7.0) | +0.2 pp (−5.6, +4.8) |

Also matched by session, the shell-inspection gap is +7.5 pp (+3.7, +10.8). Exact repeats of the same command were 0
after compaction.

Read-back by own id: 13 of 1,935 compacted outputs (0.67%) in transcripts, and 94 of about 2,780 stored outputs
(3.4%) across all logged runs. No compacted output outside the Downshift repo was retrieved.

**Reading.** Retrieve and re-runs show no excess. Shell inspection of the same file is higher after compaction, and it
is the only candidate signal of information loss. It also fits normal paging through a large file (a `cat` or `sed`
read followed by another `sed -n` on the same file), and once Read and Grep tool calls count too the gap is not
significant.

**Interval.** One session, the one that ran these studies, holds 55% of the compacted outputs; the top 2 hold 74%.
The percentile intervals are approximate for that reason.

**Limitations.** Uncompacted sizes are measured after Claude Code's own truncation: about 147 large outputs that the
harness saved to a file sit in the control with preview-sized byte counts, which biases the size matching. 59 of
1,934 compacted rows fall in size strata with no control. Command classes are coarse, the 3-call window is arbitrary,
and parallel calls in the same message count as "next". There is no ground truth that information was missed.

**Reproduce.** Study script `study.py` (s4); it reads `~/.downshift` and `~/.claude/projects` and takes about 5 minutes.

## Study 5: what did routing do to subagents?

**Question.** In real Claude Code use, which spawns did Downshift move, did the move take effect, what did it do to
quota units, and is there any sign of more rework after a move down?

**Method.** Each main-thread `Agent` spawn is joined to its Downshift decision through the same hash the hook
computes, and to its subagent transcript for the applied model and real token usage. Quota units use the list-rate
ratios in `internal/telemetry/readout/quota_units.go` (mid = 1). The rework proxy looks 15 minutes after the subagent
ends for a similar re-spawn, an escalation, or the orchestrator editing a file the subagent edited.

**Result, what Downshift did (746 spawns with a known applied model, 24 sessions).**

| Rewrite | Reason | Spawns |
|---|---|--:|
| frontier → mid | agent `default_tier` | 131 |
| frontier → small | agent `default_tier` | 35 |
| mid → small | agent `default_tier` | 11 |
| mid → small | `routing.by_class` | 3 |
| frontier → small | `routing.by_class` | 1 |
| frontier → small | `[tier=small]` hint | 2 |

183 rewrites (24.5%); all 183 ran on their target tier. No project floor or policy rule fired. `by_class` moved 4
joined main-thread spawns. 34 further class rewrites on 2026-11-16 carry no tool-use hash (one session, Explore
agents, binary 0.17.1) and are excluded; they were probably the controlled routing study.

**Sensitivity check, controlled-study day removed.** 2026-11-16 also ran the controlled routing and compaction studies
(6 Claude Code sessions, 121 routing decisions, 63 rewrites). Recounted from the routing decision log with that whole day
removed: 157 rewrites in 682 decisions (23.0%), 120 of them to mid and 37 to small. The quota estimate below moves from
about 30.9% to 29.9%, and the share from Downshift rewrites from 10.6 to 10.2 points; weighting cache reads at 0.1 of an
input token instead of the protocol's per-class ratio gives 31.4% and 11.0 points. The conclusion does not change.

**Result, quota units.** Assuming the session model would have spent the same tokens:

| Measure | Value |
|---|--:|
| Subagent quota units, as run vs on the session model | about 30% fewer (95% CI 25–37) |
| Same, with the long-prompt small card applied per call | about 29.4% fewer |
| Share from Downshift rewrites, against the requested tier | about 10 points (5–18) |
| Share of the difference that is cache-read tokens | about 95% |

The rest of the 30% is the orchestrator choosing mid on frontier sessions itself. Spawns moved to small did not use
fewer tokens: mean billable 146k (105k–195k) against 128k (109k–144k) for unchanged mid spawns. Any quota difference
comes from the lower-weight tier, not from fewer tokens.

**Result, rework.** The proxy found 1 rework event in 52 spawns moved to small (1.9%; upper bound about 7%). Most of
those spawns are researcher agents, and for researcher agents rework was 0 in every tier group. So the data cannot
compare quality across tiers on like tasks.

**Limitations.** The equal-tokens assumption is weakest for cache reads, which drive the figure, because the prompt
cache does not carry over between models. The groups differ by kind of task. The figures are close to, not the same as,
the summary page (681 spawns and 180 rewrites there, because it reads Downshift events rather than transcripts).

**Reproduce.** Study script `study.py` (s5), fixed seed 20261206; it reads `~/.downshift/events.jsonl` and
`~/.claude/projects`.

## What we could not show

- **Failure-path fidelity on real runs.** Claude Code's post-run hook never sees a failed Bash call, and the 166
  compacted non-zero runs in the logs cannot be linked to a stored original. Only synthetic fixtures test it.
- **A cut-rate figure free of test traffic.** Rows with no session and an unknown harness were not fully removed; the
  hook-routed figure stands in for it.
- **That the model used the offered bytes.** Doctor verifies the replacement for only part of the rows.
- **That cut content was not needed.** Retrieve counts only `downshift retrieve`; re-runs and direct reads are not
  logged.
- **Quality on a lower tier.** The rework proxy has no power to compare tiers on like tasks.
- **Savings.** Nothing here is a controlled comparison. Every token and quota figure is an estimate or an upper bound.

## How this relates to the controlled studies

- [Compaction study, 2026-11-16](compaction-token-study-2026-11-16.md): 48 controlled Claude Code runs found
  **+0.9% billable-token savings, 95% interval [−2.9%, +4.4%]**: no measurable saving per session. The residency figures
  here (at most about 0.6% of main input-side tokens; 0.37% in the replication) are consistent with that null: the cut is real, but it is small
  next to the rest of the context.
- [Routing study, 2026-11-16](routing-quota-study-2026-11-16.md) and the
  [post-O8 mechanical study](post-o8-mechanical-study-2026-11-16.md): routing moved spawns to small and kept acceptance,
  but the quota-unit saving (+8.9%, [−6.7%, +22.3%]) did not clear zero, and the mechanical study saw no token drop.
  The 30% here rests on an equal-tokens assumption those studies did not confirm.

The real-usage studies show what happened and where the volume is. They do not replace the controlled studies as
evidence of a saving.

## Privacy

Only aggregates are published: counts, byte totals, token totals and rates. No prompts, task text, command text,
file paths, tool-use ids or session ids. Session ids were hashed for clustering and are not shown. The study scripts
and their raw outputs stay on the maintainer's machine. Command classes come from an allowlist; anything else is
"other".
