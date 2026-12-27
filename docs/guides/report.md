<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# `downshift report`: routed spawns

`downshift stats` estimates savings against a counterfactual baseline. `downshift report`
measures what routed spawns used. Every spawn is routed, so the report states what the routed
spawns did per completed task and where they were redone.

```bash
downshift report              # last 30 days: summary, next steps, savings per harness
downshift report --full       # every section below
downshift report --days=7
downshift report --json       # same numbers, machine-readable
downshift report --text       # plain columns for a terminal (add --full for every section)
```

Reading the log is all it does. Nothing is written, and nothing in it is a prompt, a task or a
path: counts, rates and token counts. No output (text, JSON or Markdown) prints a dollar figure or a cross-harness total.

The default output is short on purpose. The sections described below (rework per verdict, outcomes by agent,
completion, the per-family breakdown, quota) are in `--full` and in `--json`; on a terminal, `downshift report` opens a
screen with tabs instead.

Billable tokens per completed task need to see a child end. The full report has a "Completion measurable, by
harness" section: a harness is measurable once it declares an end event and at least one end record
(a usage record, or a `child_ended` that is not a launch) is in the window. Harnesses whose end
event is unverified or unknown say so instead of printing zeros. See
[harness-matrix.md](../reference/harness-matrix.md#child-end-n5-2026-10-13).

## Which spawns count

Every spawn is routed. The one way to leave spawns unrouted is the per-session pause
(`downshift session --pause`, or `/downshift:status --pause`), an explicit command you give. A
paused spawn is classified and logged with `outcome: baseline`, and the report counts it as excluded.
Log lines written by older versions with `outcome: baseline` (their control group or no-route
switch) still load and are excluded the same way. The report prints how many it left out.

## What is counted

For each spawn the report joins the routing decision, the usage record with tokens and how the child
ended (the same events `stats` reads).

- **Routed spawns**: every spawn the router was allowed to decide on, including those it left
  unchanged. Counting by intent keeps the result honest: holds and guardrails count.
- **Completed task**: a child that ended `completed` and has a usage record with tokens. Launched,
  stopped, unknown and children without tokens are not counted.
- **Rework**: a respawn in the same session within 10 minutes after a child ended in error or
  was interrupted (the same rule as `session` and `stats`). The failed child counts as reworked.
- **Billable tokens per completed task** = the input, output and cache write tokens of the same
  tasks over the number of completed tasks. Cache reads are left out: they follow the size of the
  context a child rereads, not the tier it ran on, and in real sessions they are most of the total,
  so counting them hides the difference a tier makes. A failed attempt that a completed task redid
  is counted with that task. Failed work that never got a successful redo is not added to anyone.
- **Rework rate** = reworked spawns divided by spawns with an observed end (completed, error or
  interrupted).
- **Outcomes by agent**: one row per agent with the tier its tasks ran on (small, mid, frontier) and how
  they ended. One of Downshift's own agents is listed by its name (`coder`, `reviewer`); a built-in
  type by its type; any other agent is `custom`, since its name is never stored. The same names key
  `by_agent_type` and the `agent_type` of `outcome_matrix` in `--json`. Observational: agents get
  different work, so one row does not compare with another.

## What the text report prints

The first line of the text and markdown report is the **headline**: `Net saved, last 7 days: 4.4M tokens (17.9 MiB) · 92% of post-run cuts (by runs) verified against the transcript · own context not yet logged: ~3.1 MiB (estimate, not subtracted)`. The token figure is the Compactor's net (`numbers.compactor.tokens`); the verified share is honored / (honored + unverified + not found) post-run cuts, counted by runs; the last clause is the missing-cost estimate, never subtracted. The share and estimate clauses are left out when they do not apply, and a window with no Compactor run prints no headline. `--json` carries the same figures as `headline`: `window`, `net_tokens`, `net_bytes`, `verified_share` and `verified_basis` (`runs`; absent when the check did not run), `unverified_bytes`, `not_found_bytes`, `missing_cost_estimate_bytes`.

The markdown report (what `downshift report` prints when its output is piped or read by a tool; on a terminal the tabbed screen opens and is unchanged) opens, under its title, with a short **Summary** (8 to 12 bullets, one fact each) so the first screen answers how the window went: Compactor tokens saved and output cut across harnesses, the top three command families by tokens avoided, the share of subagent tokens that ran on a lighter model per observed harness and the tokens Downshift moved, the quota estimate, and premium preserved, completed of ended and rework per observed harness. It reuses figures the report already computes. A figure with no data is left out (an unobserved one reads `unobserved`, never 0), Compactor tokens and lighter-model tokens stay on separate lines and are never added, and a window with nothing in it prints no Summary. The sections below are unchanged.

The report opens with **COMPACTION SAVINGS PER HARNESS**, per harness and never summed (the only place the Compactor tokens are printed). Each harness row carries: tokens saved, share of output cut (of what the harness would have shown by default, see below), runs and compacted, hook against direct calls, bytes read back with `retrieve`, spawns by model change, effort change and held, and the share of subagent tokens on a cheaper model (`summary_by_harness` in `--json`) (the Compactor runs on every harness and OS with no model-rewrite channel, so it leads). After it, when the window has more than one harness, the text report shows the **current harness** (the harness of the latest event in the window): the full routed table and its routing tokens. **Other harnesses** follow, one block each, in name order, with the same table and routing rows. A window with a single harness keeps the original report, with no extra headings. `--json` keeps the window-wide counts and adds `current_harness`, `by_harness` (current first) and `compaction_by_harness` (the leading section's per-harness rows; the same Compactor figure is not repeated in `tokens_by_harness`).

**Measured against the harness default.** Every saved figure (headline, per harness, per family, periods, ledger, panel, stats) is measured against what the harness would have shown the model with no Downshift: the whole output up to its default inline limit, else its preview or excerpt (Claude Code Bash: whole up to 30,000 B, else a 2,000 B preview; failed runs 10,000 B). Each Compactor line names the limit in one phrase, for example `saved is measured against the harness default (output whole up to 30,000 B, else 2,000 B shown)`, adds the figure against the whole raw output when it differs, and counts the runs whose summary was longer than that default, whose excess is subtracted from the net. Direct runs in a harness with a known limit are measured the same way. Values per harness: [harness-matrix.md](../reference/harness-matrix.md#default-output-limits). In `--json`, `compaction_by_harness` rows carry `compactor_baseline_bytes`, `compactor_raw_cut_bytes`, `compactor_uncapped_saved_bytes`, `compactor_capped_runs`, `compactor_over_baseline_runs`, `compactor_over_baseline_bytes` and `compactor_baseline` (the phrase); `numbers.compactor` carries the same figures without the prefix ([accounting.md](../reference/accounting.md#the-token-account)).

The routed table shows tokens only. It has one `routed` row:

| Column | Meaning |
|--------|---------|
| `spawns` | Routed decisions in the window. |
| `ended` | Spawns with an observed end: completed, error or interrupted. |
| `completed` | Completed tasks. |
| `billable/completed` | Billable tokens per completed task (see above). `-` when there is no completed task. |
| `rework` | Rework rate. |

A window with no
routed spawn prints `No routed spawn in this window.`

Under the table, **rework by routing verdict** gives one row per verdict (`kept`, `profile`, `rule`,
`hint_down`, `class`, `class_up`, `default`, `agent_default`, `guard_floor`, `held_unknown`, `refused_config`,
`held_after_failure`, `not_recorded`) with its spawns, ended spawns, completed tasks and rework rate.
Each row names the policy key that turns that verdict off, or says that no key does. The report flags
no verdict: you read the rework rate and decide. It never changes the policy. Keys are listed in
[cli.md](../reference/cli.md#downshift-report).

When decisions in the window carry a permission mode, the text report also prints
`Decisions by permission mode`, with a count per recorded label. Claude Code supplies this field;
the count is descriptive and does not change routing.

**Routing tokens** have their own section in the markdown report, right after the Compactor one
(`Routing: tokens on a lighter model, per harness`): one table row per harness with the subagent tokens, the
part on a lighter model (and its share), and the part a Downshift rewrite moved (`-` when none, `unobserved`
when the harness has no rankable spawn). Notes under the table cover the requested-model fallback, unobserved
spawns and cache read. The text report (`--text`) and `stats` print the per-harness block below (`Routing tokens, by harness`).
They are for plans with no per-token bill (Claude Code Pro, Max, Team; Cursor plans). Each harness block lists, below-session first:

- `ran below the session model`: billable tokens (input, output, cache write) that ran on a lower tier
  than the session model, as `N of M billable (X of Y spawns)`. The session model is the one the parent session ran on
  when it spawned; whoever chose the lower tier (the orchestrator, the agent definition or a Downshift
  rewrite) counts. This is not a count of Downshift decisions: most of it can be spawns that already ran lower.
- `of which by a Downshift rewrite`: the part of the line above whose decision was an applied model rewrite
  (outcome `rewrite_emitted`, no guardrail correction, model changed, not refuted by a `resolved` record), as
  `N spawns (X tokens)`. In `--json`: `rewritten_spawns`, `rewritten_billable`.
- `below the requested model`: only for spawns with no usable session model. A different baseline, labelled
  as such, and never added to the line above.
- `unobserved`: spawns neither baseline could rank. A harness with no data reads `unobserved`, never 0.
- `cache read`: cache-read tokens, apart from billable.

Below the session model is not fewer tokens: the report has no baseline to say whether routing used
fewer, so read billable tokens per completed task and rework next to it. The text report has no
cross-harness total line and no total of the Compactor tokens; the Compactor figure is the leading
section. The quota follows under `QUOTA USED PER HARNESS`.
(Before this change the report ended with `Tokens saved (estimate): N`, summed across harnesses, and printed an
`Effect:` line and a `TOKENS PER HARNESS` table with the routing and Compactor columns again.)

`downshift stats` and every live view (session tree, panel, statusline, watch) show tokens only.

The report states no saving and flags no verdict. It describes the routed spawns of the window; a
small window is small, so read the counts next to every rate.

## Next steps

Right after the Summary (`NEXT STEPS` in `--text`, `next_steps` in `--json`) the report lists at most five actions
this machine's data points to, each with the command when one is verified and the gain with its unit
and basis: `measured here` (counted in your logs), `estimated here` (your logs and the calibrated characters-per-token
ratio) or `study evidence` (a published result, not your saving). Each step has a `kind` (`next_steps[].kind` in
`--json`): `tokens` (a token figure from your logs), `quota` (moves work to a cheaper tier, not fewer tokens) or
`unmeasured` (a count, a size or a study; no token saving measured). Token steps come first, largest first; the rest
follow under the line "Not measured here, or quota rather than tokens:".
Nothing is invented: a step whose data is missing is left out, and when nothing
applies one line says so. The tool and MCP steps read the harness's session logs once per log: each log's facts
(tool and MCP server names, counts and sizes; a hash of its path, never the path) are kept in
`fixed-context-cache.json` under the state directory, keyed by mtime and size and dropped 90 days after the log last
changed, so a report reads only new or changed logs (10 s budget) and gives the same steps run after run. A line says
how many logs were read now and how many came from the cache, with the oldest cached read (`next_steps_facts` in
`--json`). When new logs were left unread for time and too few remain to judge, a note says the list may be
incomplete (`next_steps_partial`).

| Step | Data | Gain shown |
|---|---|---|
| Deny unused built-in tools (`downshift tools deny-unused --scope user --dry-run`) | the doctor unused-tools evidence: the newest 100 sessions of 30 days, tools not yet denied | cache-read tokens per turn, estimated; not billable tokens ([study](../evidence/tools-deny-study-2026-12-09.md)) |
| An MCP server loaded in full and never called | the same read; the largest server carried in at least 10 sessions with zero calls | cache-read tokens per turn, estimated; you disable or defer it in the harness, Downshift does not |
| Commands left unwrapped in a pipe, chain or redirect | skips whose command named an allowlisted family | calls, measured; token saving not measured (run alone, the command is wrapped, but running it apart can take more turns; calls made in Claude Code's auto mode are left out, because nothing is wrapped there; on Claude Code the post-run hook still cuts large outputs) |
| Main-session work on a frontier model | the main-session mechanical work log | calls, measured; token saving not measured: delegating with a `[tier=small]` prompt moves the work to a cheaper tier (quota), not fewer tokens, and each spawn has its own token cost |
| Child effort | the effort each child's end record reports, by the tier of the model it ran on | study evidence only: 8.2% [3.1%, 12.8%] fewer billable tokens at `low` vs `medium` session effort on a mid-tier model, two tasks ([study](../evidence/effort-study-2026-12-10.md)); the saving on small-tier children is not measured; shown when small-tier children ran at `medium` or higher. Downshift never lowers effort: you or the orchestrator choose it (per-call effort or the agent definition's) |
| Output that reached the model uncut | per harness, runs left whole (output shape not recognised, too large, no reason recorded; short runs, failed runs and results kept whole for an agent that cannot read a cut back excluded), summed by command family with the bytes the model saw (typed direct runs are left out; "other" is not counted as a family: runs that no compressor covers, shown apart; those of up to 4 KiB are left out, and so are file reads of up to 16 KiB, the largest size kept whole on purpose, because the row does not say how many files were read; a read after an `echo` counts under `echo`, from 4 KiB; `wc` and `agent-desktop` output seen only after the run is left out too, because their compressors work before the run); shown from 1 MiB; kind `unmeasured` (`downshift learning suggestions` lists candidates) | bytes and runs, measured; the size of what passed, not a promised saving |
| The same output again | per harness, stored outputs that came back byte for byte in the same session, each copy within an hour of the one before: from 3 copies, or 2 when the command failed (after that a repeated failure is no longer cut, so it may store nothing). Typed direct runs, rows with no session and MCP tools (many answer with a fixed receipt) are left out. Only stored outputs can be matched, so it is a floor; a session can include its subagents, whose context is their own. Shown from 5 extra copies, or from one repeated failure; kind `unmeasured` | bytes of the extra copies, measured; not a promised saving |

`downshift session` prints the same block under the tree without the tool, output and effort steps: they need
the transcript read or the whole event log, and `session` reads only the log's tail to stay fast. They stay in `report`. Which harness gets which step: [harness-matrix](../reference/harness-matrix.md#next-steps-report-session-2026-12-10).

A count-only step (shell chains, main-session work) needs at least 20 calls to be shown.

### Steps you followed

When `report` shows a step it records, in `next-steps-followed.json` under the state directory, the step id, the
harness, the step's own metric over the 7 days before and the time (numbers only; an MCP server is kept as a hash,
never its name). Whether a step still applies is judged on a fixed 7-day window ending now, whatever `--days` says
(the tool and MCP steps keep the doctor's evidence: the newest sessions of the last 30 days). While it still
applies, each later report (window of 7 days or more, every log read in full) refreshes that metric to the 7 days
just ended, so the "before" is the week just before it stopped applying. A report that finds the step no longer
applies marks it followed only when those 7 days had at least the fewest units below (a quiet week is not a
change); otherwise the step stays pending, and leaves once its "before" is more than 14 days old. A followed step
is measured on the same metric over an equal 7-day window from then (still filling until it is full). The block (`STEPS YOU FOLLOWED` in `--text`, `## Steps you followed` in markdown,
`followed_steps` in `--json`; never in `session`) lists each one: the step, when it was shown and stopped applying,
and before → after per unit, so a quieter week is not read as a saving:

| Step | Metric, per unit | Fewest units each side | Kind |
|---|---|---|---|
| Deny unused built-in tools | built-in tool definitions per main session (resent every turn): cache-read tokens per turn, estimated with the calibrated ratio (characters when none) | 5 sessions | `tokens` |
| Unused or rarely used MCP server | that server's definitions per main session, the same way | 5 sessions | `tokens` |
| Commands in pipes and chains | unwrapped per 100 allowlisted commands the hook saw | 20 commands | `unmeasured` |
| Uncut output | bytes the model saw uncut per run | 20 runs | `unmeasured` |
| The same output again | bytes of repeated output the model saw per stored run | 20 stored runs | `unmeasured` |
| Main-session work | frontier read/search/shell calls per main session | 5 sessions | `quota` |
| Child effort | % of small-tier child runs at `medium` or higher | 10 child runs | `unmeasured` |

Under the fewest units the line says `too little data`. Two steps of the same harness and area (pipes, uncut
output and repeated output; main-session work and child effort) that stopped applying in overlapping periods read `not attributable`:
either could explain the change. A step that applies again is no longer listed; a followed step leaves the file 90
days after it stopped applying. "Stopped applying" is when a report first saw it, not when you changed something;
the 7-day "before" can already hold part of the change, which understates a drop rather than inflating it. It is a
before/after comparison with no control for other changes (a new Downshift release, a different workload).

## Checked and partial figures

`report` is the one command that checks post-run cuts against the harness transcripts, and
it caches the verdicts so `stats`, `session`, the session panel and `export` show the same
net afterwards and say "checked <when>". Before the first report they show the gross figure
and say "Not yet checked". With `--days=0` the window is the retained log (rotated
generations), labelled "retained log, since <date>", not all time. When log lines were
skipped or a file could not be read, the report prints "Partial totals: ..." on stderr and
`--json` carries `data_quality` (`honor_check`, `log_read`). When a harness's transcripts could not be read at all
(no transcript directory, an unreadable one, or no transcript file; a symlinked `~/.claude/projects` is followed), the
report says so on stderr, lists the harness in `data_quality.transcripts_unread`, leaves its post-run cuts unchecked
(state `not_checked`, gross figure) and caches no verdict for them. Details:
[accounting](../reference/accounting.md).

## Compaction detail

The default output is markdown: the same sections as `--text`, as headings and tables a harness
chat renders. Under the Compactor figures, each harness gets its own block:

- **By family**: per command family (`go-test`, `git-diff`, `npm-test`...), the commands, how many
  were compacted, the output tokens they printed and the tokens the Compactor kept out of the
  context. Largest output first; the first 8 families are shown, `--json` carries all of them.
  Tokens are bytes divided by the bytes-per-token ratio calibrated on your own sessions (the
  fixed 4 only when there is no calibration yet; the caption says which). The avoided column is
  gross: it does not subtract what `retrieve` read back or unproven post-run cuts, so it can
  exceed the net figure in the Summary. Direct runs (`downshift compact` by hand) are their own
  `direct` block, not part of a harness; the Summary headline includes them and says how much
  came from them.
- **Not compacted**: why a wrapped command's output went through whole: the output shape was not
  recognized, the output was already short, the command failed (its output is kept whole), or the
  reason was not recorded.
- **Ran no program**: rows that are not commands, so the block's command count and its families
  leave them out, exactly as the Summary's Compactor and direct counts do: a command refused
  because it is not allowlisted, and a `retrieve` of kept output (`not_runs` in `--json`). The
  harness's commands equal the sum of its families.
- **Left unwrapped by the hook**: why a shell call never reached the Compactor: a pipe, list, quote
  or redirect, a command too long, already wrapped, a family that is not allowlisted, a deny or ask
  rule, the Compactor off, a binary given by absolute path, or auto mode, where Claude Code
  reviewed the call first and the output is left to the post-run cut.

These counts point at the next compressor to write (a large family that is rarely compacted) and at
command shapes the hook cannot wrap. `--text` prints the same block as `COMPACTION DETAIL PER
HARNESS`, and `--json` as `compaction_detail`. Skip rows hold no session, so a session scope has no
skip counts. Counts and reason codes only: no command text, argument or path.

**Changed-file re-reads (observed only).** A harness block carries one more line when a file read
tool read a file that changed since the same session (and agent) read it in the past hour. Nothing
is cut or sent differently for it. The count and the bytes those reads delivered are **measured**.
The diff figure is **estimated**: the size of a unified diff, with 3 lines of context, from the
previous text of the same offset and limit (the copy CCR already holds) to the new one, never more
than the bytes read; it errs high, so the possible saving errs low. The diff is unknown, and counted
as such, when that text is not there: another line range, a previous read that was delivered cut, a
copy that was redacted or dropped, or more than 256 KiB or 16,383 lines. Not seen at all, so the
count is a floor: reads under 512 bytes, a range whose lines are unchanged, a touched file with
nothing to compare, shell reads (`cat`), a harness whose post-run hook cannot replace a read result
([harness-matrix](../reference/harness-matrix.md)), and any read while CCR or balanced compaction is
off. `--json` carries `compaction_detail.harnesses[].changed_rereads`; the exec row keeps two sizes
(`reread_bytes`, `reread_diff_bytes`), no path, name or content.

## Efficiency

"More work done. Less premium intelligence consumed." The Efficiency section follows the Compactor
section (`EFFICIENCY PER HARNESS` in `--text`, `efficiency` in `--json`). It is built from the
routing, usage and end records already in the log: no new collection, no money, and one block per
harness, never summed across harnesses. The Compactor tokens are printed once, in the leading
section, and are not repeated here.

- **Premium preserved**: of the completed tasks (a child that ended completed with a usage record,
  the same definition as the routed table), the share that ran on a non-frontier tier, as `75% (3 of
  4 completed tasks ran below frontier)`. It says the work finished without a frontier model. It is
  not a token saving and not a cost saving: a lower tier is not fewer tokens, and the tokens still
  ran.
- **Tier the task ran on**: the model that actually ran, not the classifier's recommendation. A
  usage record names it and wins; with none, it is the applied model of the decision (the final
  model of an applied rewrite, the requested model of an allow, a hold, or a rewrite the harness
  reported as not honored). A resumed child takes its highest tier. A rewrite the harness never
  confirmed is assumed honored, as in the routing tokens. A model the catalog does not rank is
  `unknown`.
- **Unknown tier**: completed tasks of unknown tier are left out of the ratio and counted
  (`; 2 with unknown tier left out`). With no completed task of known tier the figure reads
  `unobserved`, never 0%.
- **Spawns by tier**: all routed spawns of the window by the tier they ran on, small, mid, frontier
  and unknown, as counts and shares of the harness's routed spawns.
- **Completed and rework**: the routed table's own figures (`completed` of `ended`, and the
  rework rate: failed spawns that were redone, over ended), taken from the same report code, not
  recomputed. In `--json` the efficiency block gives `rework_ratio` as a 0-1 fraction, while
  `premium_preserved_pct` and the tier `pct` shares are 0-100.

Read the shares next to the counts: a small window is small.

## Downshift's own context

Right after the tool-deny line, `downshift report` (text and markdown) prints the cost
side: `Downshift's own context (estimated)`, the cache-read tokens its MCP tool
definitions put in the main sessions' context over the turns they covered, and, when
both sides have a token figure, one net phrase (avoided by deny minus own cost; an
estimate of estimates). Skills, MCP instructions and mod agents are not measured, and
the line says so. It is cache reads, not billable tokens, and is in no total. `--json`
carries it as `own_context_estimated` (`per_turn_chars`, `per_turn_tokens`,
`cache_read_tokens`, `turns`, `sessions`, `truncated`). `downshift doctor` shows the same
share in the `fixed context` row; to set Downshift up without the MCP server, use
`downshift setup --no-mcp`. Method: [accounting.md](../reference/accounting.md#downshifts-own-context-estimated).

## The JSON report

`--json` includes counts and rates, plus token figures: `tokens` by class (`input`, `output`,
`cache_read`, `cache_write`,
`total`, `records`) for the routed spawns, `billable_tokens_per_completed_task`, `tokens_per_completed_task`
(cache reads included, for reference), `routing_tokens` (per harness; the same rows as
[stats-export.md](../reference/stats-export.md#routing-tokens), replacing `effect` and `tokens_saved`) and the completion status per
harness. When permission-mode data exists, it also includes the optional `decisions_by_permission_mode`
map. Only built-in Claude Code mode names are stored (`default`, `acceptEdits`, `bypassPermissions`,
`plan`, `auto`, `dontAsk`); an unrecognized value is recorded as `other`, and a missing value is omitted.
This count is informational and does not affect routing. The report has no dollar key. `excluded_unrouted` counts the paused spawns and the old `baseline` lines left out. `rework_by_verdict` carries the verdict rows, each with `reworked_correlation_ids`: the `correlation_id` of every decision of that verdict that was followed by rework. `downshift stats --export` has no dollar key either (schema 4; see
[stats-export.md](../reference/stats-export.md)).

## Limits

- The report counts tokens and prices none of them. No dollar figure is printed, and no invoice is implied.
- Tasks differ in size and nothing here is randomly assigned, so the report shows what routed
  spawns used, not what they would have used on the requested model. Read the rework rate and the
  counts, not only the per-task figure.
- A harness that does not report usage or child ends contributes spawns but no completed tasks.
- Rework needs a session id; spawns without one are never linked.
- An end without a tool-call id links by session only to an applied rewrite, so an unchanged
  routed spawn on such a harness has no end.
- Before 2026-10-19 a Grok Build (formerly Cursor) spawn could also be logged as a claude-code decision (Cursor runs
  the Claude Code hooks); those copies never end, so they inflate the routed spawn count of
  older windows. Current versions leave the copy to the cursor hook and record nothing.

See [stats-export.md](../reference/stats-export.md) for the counters `stats --export` adds around this.
