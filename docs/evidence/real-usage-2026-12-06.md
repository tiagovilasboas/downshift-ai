<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Real usage, one operator: the last 30 days to 2026-12-06

> **Correction, 2026-12-06.** The first version of this page led with a 37% cut and about 21M tokens as a usage claim.
> That figure is not clean: about two thirds of the net cut came from 100 `curl` and `wget` runs on a single day that
> look like compactor development or bench traffic, not everyday work. Two days (2026-12-01 and 2026-12-04, large-fetch development and a head-to-head bench) carry about 77% of the total cut; curl and wget alone are about 65%. The totals below are kept only as "all logged
> runs, including development and bench traffic". The clean figures, from five follow-up studies on the same 30 days,
> are in [real-usage-studies-2026-12-06.md](real-usage-studies-2026-12-06.md): on hook-routed Claude Code agent runs
> the compactor offered the model 50.5% fewer bytes on the runs it cut (95% CI 48.7-54.6%), 16.1% of all hook-routed
> command output (10.3 of 64.0 MB). These are net of read-back, over 2026-11-06 to 2026-12-06 00:00Z; the gross hook-routed
> cut is 17.5% (10.9 of 62.5 MB, to 2026-12-05). The agent read back 4.0% of the cut bytes (95% CI 1.1-8.3%).

What this page answers: over 30 days of real work, how much command output did the compactor cut, how much of it did the
agent ask to read back, and how much of the subagent work ran on a cheaper model than the session?
Source: `downshift stats --days=30 --detail` and `downshift report --days=30 --text`, run on 2026-12-06 on the
maintainer's machine, Downshift 0.29.7. Aggregates only: no prompts, task text, paths or session ids. Tokens only, no
money figures.

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

## The compactor (all logged runs, including development and bench traffic)

These totals are not a usage claim; see the correction above.

| Measure | Last 30 days |
|---|--:|
| Compacted runs | 3,869 |
| Command output seen | 215.8 MB |
| Net cut | 80.6 MB (37% of all logged output) |
| Tokens cut (estimate: saved bytes / 4) | about 21.1M, of which about two thirds is the one-day curl/wget traffic |
| Read back with `downshift retrieve` | 1.0 MB |

Across all logged runs the agent read back 1.0 MB of the 80.6 MB that was cut, about 1% (1.2% before rounding); the
hook-routed agent runs in the studies page read back 4.0%. Most of what the compactor removed was not read back. With CCR on, every cut except `curl`, `wget`, `glab`, `ps` and `env` output keeps the original in CCR, so a read-back is possible until the copy expires.

### Concentration in HTTP fetches

From `downshift report --days=30 --json` and `downshift report --history --by=day` (run on 2026-12-06), `claude-code`
recorded 28,925 commands in `compaction_detail` (51.88M raw output tokens, 19.98M avoided tokens, 38.5%). Most of that
volume came from a small number of HTTP fetch runs:

| Subset (`claude-code`) | Commands | Raw output tokens | Avoided tokens | Cut rate |
|---|--:|--:|--:|--:|
| `curl` | 94 | 20.55M | 9.62M | 46.8% |
| `wget` | 50 | 10.57M | 4.57M | 43.2% |
| All HTTP fetches (`curl` + `wget`) | 144 (0.50%) | 31.12M (60.0%) | 14.18M (71.0%) | 45.6% |
| Remaining commands (excluding `curl` and `wget`) | 28,781 | 20.76M | 5.79M | 27.9% |

In the daily history (`downshift report --history --by=day`), two days accounted for about 80% of the 30-day compactor
total: 2026-12-01 (13.6M tokens saved) and 2026-12-04 (3.5M tokens saved), when large-fetch compaction and head-to-head
fetch benchmarks were built and run. Typical non-benchmark engineering days saved roughly 200k–500k tokens/day.

## Routing in Claude Code

| Measure | Last 30 days |
|---|--:|
| Subagent decisions (all harnesses) | 762 |
| Claude Code spawns observed against a session model | 681 |
| Ran below the session model | 500 of 681 spawns |
| Billable tokens below the session model | 59.3M of 95.4M (62%) |
| Of which by a Downshift rewrite | 180 spawns (20.2M tokens), including controlled-study runs on 2026-11-16; see the correction above |
| Quota estimate, mid-tier units | 1,213.1M of 3,885.8M, 31.2% lower than on the session model |

Billable means input + output + cache write; cache read (2,042.8M tokens, 96.4% cache hit) is counted apart. The quota
estimate weighs tokens by tier: small 0.05 (cache read 0.1), mid 1, frontier 2, Claude API list rates 2026-11-16. It
assumes the same tokens on either model, so it prices where the work ran and does not measure the rework or extra turns a
cheaper model can cause.

The 500 spawns that ran below the session model include those where the orchestrator itself chose a cheaper model. Only
180 of them, 20.2M tokens, were moved by a Downshift rewrite.

## What this does not show

- One operator: the author, on his own machine and projects.
- Self-selected use: the author installed Downshift and works in the way that suits it.
- Maintainer dogfooding skew: working on Downshift itself includes running large-output fixtures and benchmark commands,
  which skews aggregate HTTP fetch volume upward.
- Estimated tokens: the compactor figure is bytes / 4, not a tokenizer count and not an invoice.
- No counterfactual: it does not say what the agent would have done without the compactor, for example whether it would
  have trimmed the output itself.
- Not a controlled study: no control arm, no randomisation, no acceptance check per task.
- No session-level billable saving. Tokens cut from command output are not the same as billable tokens saved in a
  session, and the quota estimate for routing assumes the same tokens.

## How this relates to the controlled study

The [compaction study of 2026-11-16](compaction-token-study-2026-11-16.md) found no session-level drop in billable
tokens. In its 4 tasks the agent already trimmed output with `tail` and `grep`, so the compactor had about 1% left to cut.
Real use looks different: here the compactor cut 37% of 215.8 MB, so long outputs do reach the agent in everyday work.
The two results do not contradict each other. The study measured sessions where little output was left to cut; this page
measures how much output there was to cut over a month of unconstrained work. Neither shows a billable saving per session.

## Reproduce on your machine

`downshift stats --days=30`
