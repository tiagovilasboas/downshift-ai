<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Waste and proof roadmap: show where context goes, on every harness

Owner direction, 2026-12-27. Downshift by Tiago Vilas Boas\
https://github.com/tiagovilasboas/downshift-ai

From "compacts and routes" to "saves, shows where context was wasted, and
proves what happened". The four-week adoption direction in
[true north](../true-north.md) still stands: the owner asked for this work as an
exception, so it starts with read-outs of data Downshift already keeps, and the
discoverability tasks belong to [#506](https://github.com/tiagovilasboas/downshift-ai/issues/506).

## Rules for every task

- **Every harness.** Behaviour lives in shared layers and is tested there
  ([layering](../contrib/layering.md)). A harness that cannot honor a feature
  still gets it computed, and the [harness matrix](../reference/harness-matrix.md) says so.
- **Alert, never block.** No diagnosis stops the agent or denies a tool call.
- **Label every figure**: measured, estimated or study evidence. No money, no
  composite "context quality" score, no fixed token constant shown as a saving.
- **No text kept.** Counts, sizes, hashes and codes only.

## Discovery

What exists was read in the code on 2026-12-27.

| Capability | Already here | Missing |
|---|---|---|
| Waste diagnosis | Repeated-failure warning in wrapped runs (`internal/execwrap/antiloop.go`), context-size note, uncut-output step | Repeated successful output, session growth |
| Actionable report | At most five ranked Next steps, and what changed after one was followed | Steps about repetition; a per-session "what happened" |
| Checkpoints | Capsule of stored outputs after a compaction, automatic on Claude Code, `downshift capsule` elsewhere | Any handling before a compaction; decisions and constraints |
| Repeated reads | Pointer for an unchanged file read again within an hour | A count of changed-file re-reads; any diff |
| Proof | Compressor bench, command-output head-to-head, `downshift eval` | A task-level comparison with tokens the provider reported |

[Token Optimizer](https://github.com/alexgreensh/token-optimizer) was studied
for ideas. Its licence is PolyForm Noncommercial with a small-business
permission, so no code, text or asset of it may enter this repository.

| Taken as an idea | Left out, and why |
|---|---|
| Repetition alerts that never block | Denying a read to serve a diff or an outline: its issues [#101](https://github.com/alexgreensh/token-optimizer/issues/101), [#295](https://github.com/alexgreensh/token-optimizer/issues/295) and [#361](https://github.com/alexgreensh/token-optimizer/issues/361) report stale reads and an edit loop |
| Measured and estimated figures kept apart | A graded quality score: the weights are a choice, and a grade reads as accuracy |
| Observing re-reads before acting on them | Fixed tokens per finding: not evidence |

One maintainer's exec log (2026-12-23 to 2026-12-27, 19,838 rows) set the order:
no identical failure repeated, while 8 outputs came back unchanged 18 more times
within an hour (135.8 KiB). A first version counted 207 copies; most were fixed
receipts of MCP tools, so those are left out. One machine, mostly Claude Code:
direction, not a general result.

## Tasks

Points are story points. Each task is one PR that passes `make check` alone.

| ID | Task | Pts | Needs | Done when |
|---|---|---|---|---|
| W1 | Next step `repeated-output`: the same stored output back in one session, failures called out. **Built with this page.** | 3 | — | The same rows give the same step for every registered harness |
| W2 | Repeated-failure warning on the post-run path. **Not built: it could never fire.** Claude Code is the only harness with that path and calls it for commands that passed: 0 failures in 17,115 post-run rows of one log. Failed runs go through the wrapper, which already warns. Reopen if a harness reports failed shell runs to a hook, with the payload recorded first | 0 | A recorded failure payload | — |
| W3 | "What happened" in `downshift session`: runs, failures seen, repeats, largest output and its retrieve id | 3 | W1 | Works from the exec log alone; no line when a harness sends no session id |
| R1 | A test that fails when a Next step has no basis, or an estimate reads as measured | 2 | — | The test covers every step id |
| C1 | Spike: which harness exposes an event before compaction, with the payload recorded | 2 | — | One matrix row with evidence or "not found" per harness |
| C2 | Opt-in checkpoint of constraints and next steps the agent itself writes down | 5 | C1, owner decision on storing text | Off by default; bounded size; survives a compaction in a real session. Built as the [session note](../guides/session-note.md); still open: a check in a live compaction, and automatic delivery on Codex, Kiro and OpenCode |
| F1 | Observe only: count re-reads of changed files and the bytes a diff would have saved | 3 | — | A `report` line; nothing the agent sees changes |
| F2 | Decide on diffs for changed files | 2 | F1, 14 days of data | A written go or no-go covering compaction, edits and a new session |
| B1 | Protocol for Downshift, RTK, Token Optimizer and no tool on the same tasks | 2 | Token Optimizer licence checked for this use | Accepted tasks, provider tokens, time, information lost and recovered are defined before any run |
| B2 | Run B1 and publish wins and losses | 5 | B1, owner budget | Raw results and intervals under `docs/evidence/` |
| S1 | README question, plugin manifests and `llms.txt` say what people search for | 2 | — | Docs guards pass; no new figure |
| S2 | Comparison page for RTK, Token Optimizer and Downshift, in English and Portuguese (site repository) | 3 | Head-to-head rerun on the current release | In the sitemap; says it measures command output only |
| S3 | Search Console indexing, repository topics, directory submissions | 1 | Owner | Site pages appear for the brand query |

### Second study (2026-12-27)

Documentation, release notes and issue titles only; no source file was opened.
D1 is a defect the study pointed to, reproduced here before it was fixed. The
others are candidates in order of value, not commitments.

| ID | Task | Pts | Done when |
|---|---|---|---|
| D1 | "Already read in this session" starts over after a compaction or `/clear`. **Built.** | 2 | A read after the event arrives whole, for the Read tool, shell reads and MCP documents |
| D2 | Report what a pause costs: resumes after the prompt cache expired and the tokens written again. No keep-alive pings | 3 | Figures reconcile with provider usage in fixtures; harnesses without the data say so |
| D3 | A Next step for fixed context: the `context-budget` categories over budget | 3 | The same facts give the same step for every harness |
| D4 | One note after three failures of the same command with different output, never a block | 2 | Counted on existing logs first; dropped if it fires during normal test-and-fix work |
| D5 | A user list of commands the compactor leaves alone | 2 | A listed command passes byte for byte |
| D6 | `retrieve --search` over the session's stored outputs | 2 | Read-back counts show it is used |

Not taken: keep-alive pings (they spend quota), blocked or outlined reads,
quality grades, and prompts for shorter answers (no measured saving).

Order: W1 and S1, then R1, W3 and S2, then C1, F1 and B1. C2, F2 and B2 wait for
the decision in their row. R1, C1, F1 and B1 can run at the same time; at most
three PRs stay open.

## Surface inventory (W1)

| Surface | In/out | Note |
|---------|--------|------|
| Routing | out | no change to model choice |
| Shell | in | reads the exec log; writes nothing |
| Telemetry | out | no new event field |
| Accounting | in | one Next step and its followed metric, bytes only, outside `Saved` |
| Adapters | out | no adapter change |
| Quality | in | tests over every registered harness |
