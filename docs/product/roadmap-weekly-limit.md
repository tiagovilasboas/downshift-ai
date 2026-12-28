<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Weekly limit roadmap: act on the part of a session that spends the limit

Owner direction, 2026-12-28. Downshift by Tiago Vilas Boas\
https://github.com/tiagovilasboas/downshift-ai

Downshift shortens command output better than the other tools it was compared
with, and that still does not make a subscription limit last longer: command
output is a small part of what a long session sends. This page lists what acts
on the large part, smallest work first. It follows the rules of the
[waste and proof roadmap](roadmap-waste-and-proof.md): every harness, alert
and never block, every figure labelled, no text kept, no money.

## Discovery

**One maintainer's Claude Code transcripts, 30 days to 2026-12-28** (3,171
files, 13.98B tokens, aggregates only). One machine: direction, not a general
result. "Units" weigh tokens by public list-price ratios, as a stand-in for a
limit formula the provider does not publish; they are estimates.

| Finding | Figure | Kind |
|---|---|---|
| Cache reads (the conversation read again on each request) | 96.6% of tokens; 41% to 60% of units | measured; units estimated |
| Cache writes | 27% to 40% of units | estimated |
| Frontier models | 82% of units | estimated |
| Main-session requests after turn 50 | 65% of units | estimated |
| Two sessions of about 10,000 requests each | 55% of units | estimated |
| Main-session context per request | median 237k tokens; 368k before a compaction, 75k after | measured |
| Context above 150k, summed over requests | 42% of main-session context | measured; an upper bound, not a saving |
| First request of a session | median 40k tokens | measured |
| Requests that wrote most of their context again | 1.5% of requests, 12% of units: after a compaction 5.5%, idle over 60 minutes 2.5%, model changed 1.8% | estimated |
| Subagents that ran on a frontier model | 607 of 1,473 spawns, 21% of units | estimated |
| Command output (Bash results) | 13% of the bytes carried in context, before any cut | approximate |

**What the provider says** (Claude Code and help-center pages, read
2026-12-28): history read again draws usage; `/clear` between tasks is named
the most effective lever, then a cheaper model and lower effort; subagents
count toward the same limits; the weight of each token type in the limit is
not published. Until 2027-01-03 a promotion changes how usage counts, so limit
percentages read before that date do not compare with later ones.

**What Downshift already has and does not use for this:**

| Already here | Gap |
|---|---|
| The status line gives the 5-hour and weekly limit percentages, and `internal/quota` parses them | Only the latest reading is kept (`quota.json`), and only routing reads it. Nothing shows what a session or a turn took from the week |
| A context-size note (`internal/contextpeak`, 200k) | It reaches the main session only when it spawns a subagent, and it advises delegation, not a compaction or a new session |
| `downshift setup` writes Claude Code settings with a dry run and an undo | It leaves `autoCompactWindow` out on purpose, so a session on a 1M model compacts near 400k |
| `tools deny-unused` removes built-in tools nobody called | Unused MCP servers and skills are only reported |
| `report` counts main-session work on a frontier model | Subagents that inherit a frontier model are not counted |

## What other tools do

Docs and source of two tools, read 2026-12-28 (RTK v1.4.0, Token Optimizer
commit 201e8ab). Read, not run; behaviour described in our own words, no code
or text copied.

| Behaviour | Tool | Here |
|---|---|---|
| Cut command output | both | Have it, and also search, file, web and MCP results |
| Optional proxy that shortens every tool result above a size floor | RTK | Claude Code results are already cut when they arrive. It does not wait for a result to age, so it adds no separate way to shrink old history |
| Save a checkpoint before a compaction, then add back what the summary left out | Token Optimizer | A list of stored outputs comes back after a compaction. L12 takes the idea to a new session |
| Advise compacting or restarting from 300k tokens | Token Optimizer | L2 and L3 |
| Warn when a large session sat idle past the cache lifetime | Token Optimizer | Not taken for now |
| Extra calls that keep the cache warm | Token Optimizer | Not taken: each call draws the limit too |

No controlled measurement of a limit lasting longer was found for either.

## Tasks

Points are story points. L1 to L3 are the small tasks that reach the large
part; they go first, as one batch.

| ID | Task | Pts | Needs | Done when |
|---|---|---|---|---|
| L1 | Limit ledger: keep each limit reading (window, percentage, time, session) and show in `report` what the week lost and to which sessions | 3 | — | Fixtures reconcile; a harness that gives no reading says so; no estimate reads as measured |
| L2 | `setup` offers an earlier compaction window where the harness has the setting (Claude Code `autoCompactWindow`), only when unset, shown in the dry run, undone by `--undo` | 2 | Owner decision on the value | The setting is harness data, not a branch; other harnesses get the advice computed and the matrix says so |
| L3 | The context note also arrives on a user prompt, at a threshold from the policy, and says what the next request reads again and that a compaction or a new session ends it | 2 | — | Same facts give the same note on every harness that can deliver one; at most one note per threshold crossed |
| L4 | The agent definitions Downshift ships set a compaction window for the subagent, where the harness reads one | 1 | L2 | Present in the shipped definitions; matrix row |
| L5 | Next step `long-session`: the share of the period spent after turn N and in the largest sessions | 3 | — | Built from the transcripts `report` already reads; the same rows give the same step |
| L6 | [D2](roadmap-waste-and-proof.md) widened: besides a pause, count the context written again after a model change and after a compaction | 3 | — | Figures reconcile with provider usage in fixtures |
| L7 | Spike: does turning an MCP server or a skill off remove its listing from the first request? Record the first-request size before and after | 2 | — | One line per mechanism with the measurement, or "not found" |
| L8 | `tools deny-unused` also offers unused MCP servers and skills, with the same diff, question and backup | 3 | L7 | Nothing protected is offered; a new session shows the smaller first request |
| L9 | Decide on `opusplan` in the Complete profile: count model-change rewrites in sessions that use it | 2 | L6 | A written go or no-go |
| L10 | `report` counts subagents that inherited a frontier model with no explicit choice, and names the policy profile that sets a default tier | 2 | — | A count and a Next step; no spawn is moved by it |
| L11 | Controlled study of L2 and L3 on long tasks, measured in limit percentage (L1) and accepted tasks | 5 | L1 to L3, owner budget, after 2027-01-03 | Protocol frozen before the first run; results and intervals under `docs/evidence/` |
| L12 | Continue in a new session: at a long-session threshold the note offers a restart; on yes the agent itself writes the goal, decisions, files changed and next step for the new session | 3 | L3 | Downshift keeps no conversation text and never blocks; the first request of the continued session is measured against the last one of the old |

Order: L1, L2 and L3 together; then L12; then L5, L6 and L7 at the same time;
then L4, L8, L9 and L10; L11 last. At most three PRs stay open.

Not taken: running a compaction or `/clear` from a hook (no harness offers
it), keep-alive requests (they spend the limit), changing the main session's
model (the user's choice), and any promise of days gained before L11.

## Surface inventory

| Surface | In/out | Note |
|---------|--------|------|
| Routing | out | No spawn is moved; L10 only counts. Doubt stays allow |
| Shell | out | No change to the compactor |
| Telemetry | in | L1 adds limit readings: window, percentage, time, session id. No text |
| Accounting | in | New `report` lines in the token account. Units by list-price ratio are labelled estimates and are not money |
| Adapters | in | L2, L3, L4 and L12 add capability data: the compaction-window setting and which event can deliver a note |
| Quality | in | L11, and tests over every registered harness for L1, L3, L5 and L12 |
