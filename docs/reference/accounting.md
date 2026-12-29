# Accounting

> **Status: in development.** It works, but its interface may change between releases.

Downshift's accounting layer measures tokens. It counts the tokens that ran below
the session model and the tokens that compaction kept out of the context
window, per harness, never summed across harnesses. It reports tokens only and never converts them to money.

## The token account

```text
Routing tokens   = Σ billable tokens (input + output + cache write) of the spawns of one harness
                   that ran on a lower tier than the session model; cache read apart
Compactor tokens = Σ net saved bytes / r                       # estimate: one r for every harness
net saved bytes  = counted cut − read back charged − added − over default   # per run; may be negative
counted cut      = 0 if not honored or unverified, else cut
cut              = max(baseline − seen bytes, 0)
over default     = max(seen bytes − baseline, 0), 0 when the cut is not counted
seen bytes       = emitted bytes, or the harness overflow when a shell run emitted over the inline limit
baseline         = raw bytes                 if raw ≤ inline limit (or no limit is known)
                   overflow bytes            otherwise (the harness's preview or excerpt)
read back charged = max(read back − (raw cut − cut), 0)   # raw cut = max(raw − emitted, 0)
(no sum of the two, and no sum across harnesses)
```

- **Baseline: what the harness would have shown.** With no Downshift a harness
  does not show the model a large output whole. Each harness declares its
  default limit per kind of output and per success or failure
  (`HarnessCapabilities.OutputCaps`, read at the edge and carried on each row as
  plain numbers, `execwrap.Event.Limit`): Claude Code shows a successful Bash
  result whole up to 30,000 characters, else a file path and a 2,000-character
  preview, and a failed one up to 10,000. Characters are read as bytes. Values
  and sources per harness: [harness-matrix.md](harness-matrix.md#default-output-limits).
  It applies to rows a harness's shell tool would have delivered: pre-run
  rewrite and post-run shell rows, and direct runs (`downshift compact` typed
  inside a harness's shell tool). A row whose harness declares no limits at all (not named, or named with none sourced: Grok Build (formerly Cursor), Kiro, KiroCrew, Antigravity) gets the strictest limit any harness declares for the same kind of output (shell, Read, search, MCP), the smallest saving it could have made: a harness with no sourced limit is never credited more than the most conservative known one would have shown. A harness that declares some limits keeps them, and a kind it leaves out stays unadjusted. Direct runs with the same harness, session and hashed shell call ID (Codex exports `CODEX_TOOL_CALL_ID`) form a burst. Without an ID the logged second is a heuristic. The harness caps the call's whole output once, so the burst is measured as one output under the strictest limit among its rows, and each row gets its share of that baseline and of what the model saw, in proportion to its own raw and emitted bytes (`execwrap.BurstShare`). Without call IDs, separate shell calls in the same second can still be grouped when they share a session tag or both lack one. Post-run Read, search and MCP
  rows get their harness's limit for that kind where one is declared; on
  Claude Code none is, because its post-run hook gets those results after
  Claude Code's own limits. Added context and retrieve rows are measured
  against their raw output. What Downshift prints through the shell tool meets
  the same limit (`Event.SeenBytes`): an emitted output over the inline limit
  is seen as the harness's overflow, so a large passthrough is neither a cut
  nor extra context. The
  limit is applied when the log is read, so old rows are corrected too; a user
  who raised `BASH_MAX_OUTPUT_LENGTH` or `bashOutputMaxChars` is still measured
  against the default, and the text says "harness default".
- **One formula.** `Event.CutBytes` is the one gross cut; `NetSavedBytes`,
  not-honored and unverified bytes, the per-harness, per-family, period, ledger
  and token figures all derive from it.
- **Read-back.** Bytes read back first cover the part of the raw cut the
  harness's limit hid anyway (the harness keeps that overflow for the model to
  read too): `retrieved_past_cap_bytes`, not charged. Every other byte read
  back entered the context because of Downshift and is charged in full, also
  past the run's own cut and on a run whose cut counts zero (emitted more than
  the baseline, not honored, unverified): raw 10,000 shown inline, emitted
  9,000 and the whole 10,000 read back is 19,000 paid where the harness alone
  shows 10,000, a net of −9,000. `retrieved_past_cut_bytes` says how much of
  the charged read-back went past the runs' own counted cuts: an "of which",
  already inside the subtraction and never subtracted again. One exception:
  a Read the agent makes of lines a Read cut omitted (`internal/postrun`
  read_cutback.go) is charged only up to the bytes that cut omitted. The
  first re-read of the omitted lines is the cost of the cut; reading the
  same lines again is the agent's own habit, which it has without
  Downshift too. A re-read through the shell (`sed -n`, `cat`) is not
  matched to the cut and not charged. So
  `gross_cut_bytes = saved_bytes + (retrieved_bytes − retrieved_past_cap_bytes)
  + added_bytes + over_baseline_bytes + not_honored_bytes + unverified_bytes`,
  and the report prints that sum term by term ("Net: gross cut … − read back …
  − added context … − over the harness default … − not found … − unverified …
  = net …").
- **Over the default.** A run whose output, as the model saw it, was larger
  than what the harness would have shown by default put context in beyond that
  default. The excess (`over_baseline_bytes`, on `over_baseline_runs` runs) is
  subtracted from the net (`Event.OverBaselineBytes`); a run whose cut was not
  counted adds none.
- **Known limit: re-runs through the shell.** A model that runs a cut command
  again with another filter (`| tail`, `| grep`) to see what the cut left out
  is not charged to the first run: the log holds no command identity to tie
  the two together. Measured on the author's Claude Code sessions (30 days to
  2026-12-10): 147 of 8,016 cut results were followed within five calls by
  the same command with another filter, 271 KB in all, at most 1.6% of that
  window's net and partly ordinary refinement. One operator, one harness.
- **Shown apart, never hidden.** The Compactor figures carry the uncapped net
  (`uncapped_saved_bytes`), the raw cut (`raw_cut_bytes`), the baseline
  (`baseline_bytes`), the runs above the inline limit (`capped_runs`), and the
  read back the limit absorbed (`retrieved_past_cap_bytes`). `gross_cut_bytes` is the capped cut. Cut shares
  (`cut_pct`, `net_saved_pct`, "N% of what the harnesses show by default cut") are of the baseline, not of
  the raw output.

- **Billable tokens** are a child's input, output and cache write tokens. Cache read is a
  separate field and is never inside billable or below.
- A spawn counts as below when its model ranks lower than the session model
  (`parent_model`); with no usable session model the requested model is the
  labelled fallback, kept in separate fields. Its whole token count counts; the account does not subtract
  what the baseline model would have used.
- Routing tokens come from each child's usage record. Compactor tokens are an
  estimate from the bytes of command output.
- **The ratio r** is calibrated on the user's own session logs: the median
  bytes of tool output per input token over clean tool-result steps (see
  `token ratio` in [cli.md](cli.md#downshift-doctor)), cached in
  `token-calibration.json`. Every surface only reads the cache; `downshift
  doctor` and `downshift stats --recalibrate` measure it, never a hook. With
  no valid calibration (under 30 steps, a ratio outside 1.5-6, or no Claude
  Code log) r is 4. Byte figures do not change.
- **One r, not per harness.** A measurement needs, per API turn, the input
  tokens the harness's model was billed and the bytes of tool output added
  since the turn before. Only Claude Code's session log carries both (the
  `claude-jsonl` reader, the one entry of `HarnessCapabilities.ContextLogFormat`
  with a step reader); no other harness's log Downshift reads has per-turn
  token counts. So there is no data to calibrate a ratio per harness, and none
  is invented: the one r, measured on Claude Code steps (`source:
  claude-jsonl`), is applied to every harness's bytes. For a harness whose
  model uses another tokenizer (Codex, for example) that is a further
  approximation, and its token figures stay labelled estimates.
- **When and from what.** The cache stores when r was measured (`at`), the
  usable steps (`steps`), the session logs that gave steps (`sessions`), the
  days read (`window_days`, 30) and the log format (`source`); `sessions` and
  `window_days` are absent in a cache measured before they were stored.
  Doctor measures again after 7 days (`MaxAge`); a surface never does.
- **Stale.** Past 30 days (`StaleAfter`, the measurement window) not one step
  of the sample falls in the days a new measurement would read, so r
  describes another period of the user's work (models, tokenizers and the mix
  of output change). It is still used, since it was measured on this user's
  own steps and the fallback was not, but it is labelled stale.
- Every token label names r and its age: `calibrated: 2.3 bytes/token on 621
  of your steps, measured 2 days ago`, `..., stale: measured 45 days ago`, or
  `estimate: saved bytes / 4, not calibrated`. The JSON ledger (`report
  --json`, `stats --export`) and `session --panel` carry `token_ratio`:
  `{bytes_per_token, calibrated, steps, sessions, window_days, source,
  measured_at, age_days, freshness}`, where `source` is the log format or
  `assumed` and `freshness` is `fresh` or `stale`. The sample and age fields
  are set only on a calibrated r; the fallback carries none.

## What the account does not measure

- **Money.** No figure is a price or a cost. Catalog prices are an internal
  routing signal (see [Price book](#price-book)).
- **Extra turns.** A lower-tier child can take more turns than the requested model
  would. The account counts its tokens as moved and does not model that difference.
- **Quality and capability trade-offs.** That is a policy question, not accounting.
- **Quota and overage.**

Routing tokens therefore mean tokens that ran below the session model, not tokens avoided
against it. Of those, the tokens whose spawn a Downshift rewrite moved are counted apart
(`rewritten_spawns`, `rewritten_billable`; the line `of which by a Downshift rewrite`): a
spawn that already ran lower, by the caller's or the session's choice, is in the first figure
and not in the second.

- **The context sensor.** `context-compactions.jsonl` (`internal/sensor`) records what a cut
  could save on Claude Code and Kiro tool output. Nothing is cut there, so its bytes are
  potential: every summary row carries `basis: "potential"`, and they never join the totals.
  `internal/archtest` forbids `accounting` and `execwrap` from importing the sensor, and
  `TestSensorLogNeverReachesAccountingTotals` checks that a sensor record leaves `Compute`
  unchanged. The exec ledger is the only source of cut bytes.

## Downshift's own context (estimated)

The ledger has two estimated sides, both cache reads and both kept out of every
measured total. `tool_deny_estimated` is what denied built-in tools avoided;
`own_context_estimated` (`accounting.EstimateOwnContext`) is what Downshift's own
definitions cost by sitting in the main sessions' context. It takes the same single
`fixedcontext.Collect` read as the tool-deny estimate and sums, over the main
sessions of the window that carried them, the median length of the parts the adapter
classified as `KindOwnTools` (for Claude Code the `mcp__downshift__*` and plugin
`plugin_downshift_*` tool definitions loaded in full) times their turns, over the
calibrated chars-per-token ratio. A truncated read sets `truncated` (a lower bound);
no turns, or no own definition in any log, prints nothing; no ratio keeps characters.
The once-per-session size of the same definitions is netted in the headline as
`added_fixed_context` (above); this estimate is their per-turn re-read, in cache reads.
What it cannot see: MCP server instructions (inside the system prompt, not separable),
installed skills and the agents mod, and tools the harness defers (they cost nothing
until used). The line says so; no size is guessed. When both sides have a token figure
the report adds one net phrase, an estimate of estimates over different turns.

## Scopes

`accounting.Compute` takes one scope for every surface: `ScopeDays` (last N days),
`ScopeSession` (one hashed session id) or `ScopeAll`. The result carries the routing
tokens (`Routing`, a per-harness `telemetry.RoutingView`), the compactor totals and `TokensSavedEstimate`, the compactor tokens alone (routing tokens ran below the session model and were spent).

## Worker tokens

`Ledger.Workers` (JSON `workers`, under `token_ledger` in `stats --export` and
`numbers.ledger` in `report --json`) lists what the MCP delegate workers spent per CLI
(`claude`, `codex`): `workers`, `input`, `output`, `cache_read`, `cache_write`,
`total`. It comes from the `worker_ended` events over the ledger window, and
`downshift stats --detail` prints it as `Workers (additional to routed spawns): ...`. These tokens are
**additional to** the routing tokens, not included: those count routed-spawn usage
events, and worker events are skipped, so nothing is counted twice. The key is absent
when no worker ended in the window; a session scope has none (worker events carry no
session). It only measures: the worker token budget stays opt-in and off.

## Per-harness aggregation

Exec events carry `harness` and `entry` (hook or direct). `accounting.AggregateByHarness`
groups the compactor totals by harness. Telemetry events carry the harness too.

The report's `compaction_detail` counts runs with the same test as the totals
(`execwrap.Event.NotARun`): per harness (and for the `direct` block), `commands` equals
the sum of `families[].commands` and the headline Compactor (or Direct) `commands`. Its
`families[].avoided_tokens` is gross: the cut against what the harness would have shown
(`execwrap.Event.CutBytes`), before read-back, added context and not-honored or
unverified cuts, so it is never negative and does not add up to the net headline; the
labels say "gross". Until this release it summed the net while its label said gross.
Refused and `retrieve` rows ran no program, so they are not commands: they are counted
apart in `not_runs` by code, and `not_compacted` no longer lists them. Added-context rows
are netted in the totals and appear in neither.

### Exec log `p` (program) field

Shell rows (the wrapper and the post-run hook) carry `p`: the program the command ran,
never an argument, path or environment assignment. It is the lowercase basename of the
first word (either path separator, `.exe` dropped), at most 32 characters of
`[a-z0-9._+-]`, and absent when the word holds anything else. Leading `VAR=val` words are
skipped, wrappers (`sudo`, `env`, `xargs`, `time`, `nice`, `timeout`, `nohup`, `command`, `exec`, `stdbuf`, `ionice`) hand over to the next word after their flag values, a user script (script extension, or a relative or non-system path) is recorded as `script`, and a
pipeline is named by its first command. Read, search and MCP rows carry none, and so do
rows written before the field. The uncut-output Next step splits the no-compressor
bucket by program ("of that, 1.7 MiB in 186 runs had no compressor: curl (417.4 KiB),
echo (278.7 KiB), mkdir (249.9 KiB)"): it reads `prog`, then `head`, and `p` only when neither
knows the program, because `p` is the first word and names `cd` in `cd x && sed ...`. A row
none of them names counts as "unknown program".

### Exec log `entry` codes

| `entry` | Written by |
|---|---|
| `hook` | the pre-run hook wrapped the command (`--session=` set by the adapter) |
| `direct` | `downshift compact` run by the agent or the user, outside any hook |
| `post_tool_use` | the post-run hook (`postrun.Entry`): the command ran unwrapped and its output was compacted afterwards. The row also carries `inner`/`kind` (compound commands) or `head`/`line_bucket` (no family), codes only |
| `context_compress` | `downshift context compress safe` cut its stdin to stdout. Its stderr summary counts as added bytes. It has no session, so it counts as a direct run (in the headline, and in its direct "of which") and files under `no_harness_env` |
| `mcp_tool` | A successful `collect` or `diff` cut of external worker text. Includes dropped tail bytes when reported by the worker. The client supplies the harness and, when available, the session. Internal information-tool trimming and rejected envelopes receive no credit. |
| absent | written before the field existed |

Text Downshift adds is a cost against the savings. Each source writes one exec row with
`passthrough: added` and `added_bytes` (bytes and labels only, never the text), and the
headline subtracts it like read-back: net = gross cut - read back - added context - over
the harness default - not found - unverified. The net
may be negative and is not clamped. Report shows `added_bytes` / `added_tokens` and
`gross_cut_bytes` in the Compactor figures. Entries: `added_advice` (PreToolUse advice
note), `added_nudge` (main-work nudge), `added_session_start` (SessionStart line, with
the hashed session when the payload names one), `added_route` (routing text of a spawn hook answer,
below) and `added_shell_advise`. The last one is not written
to the exec log: on a harness that cannot rewrite in place (Cursor, KiroCrew), the blocked
first call writes one skip row (`exec-skips.jsonl`, reason `advised`, `bytes` what reached
the model: Cursor's `agent_message`, or KiroCrew's whole stderr with the wrapper prefix)
and accounting reads that row as added context once. It carries the hashed session when the
payload names one. Repeat-read and dedup pointers are already net in the cut
they replace and are not counted again.

`downshift compact` itself writes a few lines the model reads as tool output and no
program printed: the refusal of a command that is not allowlisted, "command not found",
the usage line, the timed-out note and the anti-loop warning. Their bytes go on the row
of that run (or refusal) as `added_bytes`, under the kind `added_compactor_note` in
`added_by_kind`, so they are netted once and a refused row stays out of the run counts.
Rows written before this field carry none (on the author's log, 239 refused rows logged
the note as 0 bytes); they are not back-filled.

### What hook answers put in the model's context

The shared hook runner (`runHookAdapter`) passes every write to the harness through a tap
(`cmd/downshift/hook_wire_tap.go`). Once the answer and every stderr line are out, it
measures the bytes in the channels that harness relays to the model, declared as data in
`HarnessCapabilities.HookContextCaps`: `HookModelFields` (keys of the stdout JSON answer,
any depth, decoded length) and `HookStderrOnBlock` (all of stderr on exit 2). It logs one
added row with the harness and the hashed session: under the source the answer names
(`added_advice`, `added_nudge`), else `added_route`; a shell advise goes to its skip row
instead, so it is counted once. Bytes only, never the text; a failed write changes no
answer. Adapters only build the answer. A channel not declared counts nothing.

| harness | runner / event | wire channel | Downshift text | reaches the model | logged |
|---|---|---|---|---|---|
| claude-code | PreToolUse | stdout `hookSpecificOutput.additionalContext` | advice note (complex task on small, pinned above the agent default) | yes (probe, 2.1.316) | `added_advice` (before and now) |
| claude-code | PreToolUse | stdout `systemMessage` | `downshift: <summary>` on a rewrite | no: shown to the user (hooks reference) | no |
| claude-code | PreToolUse | stderr, exit 0 | correlation note, `honor=` line, `spawn` line, session-unknown warning | no: verbose view only | no |
| claude-code | PreToolUse | stderr, exit 2 | none: the Claude Code wire never blocks | yes (hooks reference) | declared, never emitted |
| claude-code | PostToolUse | stdout `additionalContext` | main-work nudge | yes | `added_nudge` |
| claude-code | PostToolUse, SubagentStop | stdout `systemMessage` | child-end line | no: user only | no |
| claude-code | PostToolUse | stdout `updatedToolOutput`, `updatedMCPToolOutput` | the compacted result, marker included | yes | `emitted_bytes` of the `post_tool_use` row, not added |
| claude-code | SessionStart | stdout context | session-start line | yes | `added_session_start` |
| cursor | preToolUse | stdout `agent_message` | `downshift: <summary>` on a rewrite | documented as sent to the agent; unverified live | was not; now `added_route` |
| cursor | beforeShellExecution | stdout `agent_message` | shell advise | documented; unverified live | `added_shell_advise` (skip row) |
| cursor | preToolUse | stderr, exit 0 | runner lines | unknown | no |
| codex | PreToolUse | stdout `permissionDecisionReason` | none: never set | not assessed | n/a |
| codex | PreToolUse | stderr, exit 0 | runner lines | unknown | no |
| kiro | PreToolUse | stdout | `{}` only (observation) | n/a | n/a |
| kiro | PreToolUse | stderr, exit 0 | runner lines | unknown (Kiro IDE) | no |
| kirocrew | preToolUse, spawn block | stderr, exit 2 | `downshift: correlation_id=… <note>`, `Respawn this subagent with model=… (tier …)`, small-tier hint, `honor=` and `spawn` lines | yes (KiroCrew contract: stderr to the LLM) | was not; now `added_route`, every stderr byte |
| kirocrew | preToolUse, shell advise | stderr, exit 2 | `downshift: correlation_id=… ` + advise | yes | was the advise only; now the whole stderr (about 60 bytes more) |
| kirocrew | preToolUse | stderr, exit 0 | runner lines | no (exit 0 output is not shown) | no |
| antigravity | hook | stdout `decision`, `overwrite` | machine fields only | no text | n/a |
| antigravity | hook | stderr, exit 0 | runner lines | unknown | no |
| opencode | route | stdout `reasonCode`, `action`, `model` | machine codes the plugin applies | unknown: the plugin is not in this repository; no prose | no |
| any | MCP tools | tool result | `providers`, `status`, … | yes | `added_mcp` |
| any | MCP server | instructions and tool definitions, at the first `tools/list` | instructions, tool schemas | yes, once per session | `added_fixed_context` |
| claude-code, codex, opencode, kiro, antigravity, kirocrew | SessionStart, or the first hook event of a session | instructions file | the steering block setup installed | yes, once per session | `added_fixed_context` |
| claude-code (`ListsSkillDescriptions`) | SessionStart, or the first hook event of a session | skill, agent and command listing | name and description of each skill, agent and command Downshift installed | yes, once per session | `added_fixed_context`, `part: listing` |
| claude-code (`SubagentLoadsSteering`, `SubagentLoadsMCPInstructions`) | PreToolUse of each subagent spawn the runner lets through (paused too, blocked not) | instructions file and MCP server instructions, loaded again by the child | the steering block setup installed, plus the instructions size the MCP server stamped for the session | yes, once per spawn | `added_fixed_context`, `scope: spawn` |
| any | `downshift compact` | stdout | marker `[downshift retrieve <id>]` or `[downshift compact: N to M bytes; …]`, spool line, notes | yes (tool output) | inside the row's `emitted_bytes` |
| any | `downshift compact` | stderr | refusal (`refused: not allowlisted. Allowed: …`, up to about 300 bytes), not found, timed out, anti-loop warning | yes (tool output) | `added_compactor_note` (`Result.NoteBytes`, carried as `added_bytes` on the run's row); rows written before it carry none |

Unknown is not counted: a channel enters `HookContextCaps` only from the harness's own
documentation or a probe. The last row is the compactor's own notes (`internal/execwrap`).

`added_mcp` is the text every Downshift MCP tool result puts in the model's context
(`providers`, `status`, `plan`, `collect`, ... one row per call, bytes only: no tool
name, argument, text or path). The MCP edge wraps the tools (`tools.WithAdded`) and `cmd`
writes the row, so `internal/mcp` imports no ledger. The harness comes from the client's
`clientInfo.name` (initialize handshake, or per-request metadata), matched against
`HarnessCapabilities.MCPClientNames`: `claude-code` and `codex-mcp-client` today; any other
client keeps `harness: unknown`. The session comes only from the variable that harness
declares in `MCPSessionEnv`, read from the server's own environment and hashed with
`telemetry.HashSessionID`: Claude Code sets `CLAUDE_CODE_SESSION_ID` for its MCP servers
(the id its hooks send as `session_id`). No other harness is known to give an MCP server
its session, so their rows carry none, and a session scope leaves them out. Because
its entry is not an exec cut, it lands on the headline side (never in the direct bucket)
and is subtracted from the all-time, window and harness totals, and from a session scope
when the row carries the session.
A successful `retrieve` goes through the retrieval log alone
(`RecordRetrievalMeta`). Its error messages still cost added context.
For a worker cut, `added_mcp` charges only the part of the final envelope outside
the emitted bytes already counted in `mcp_tool`, including JSON escaping.
For example, a 20,000-byte report cut to 16,045 bytes and sent in a 16,271-byte
envelope costs 226 additional bytes, for a net saving of 3,729 bytes. The report names the kinds: `Added context: N bytes (added_advice
A, added_mcp B)` and `added_by_kind` in the JSON Compactor figures.

`added_fixed_context` is the fixed context Downshift puts in a session, counted once per
session, the same unit as a cut (bytes that entered the context once, not once per turn
the harness re-read them from its cache). Two sources write it: Downshift's MCP server,
at its first successful `tools/list`, with the bytes of
its instructions plus the JSON of every tool definition it sent
(`transport.FixedBytes`), or of its instructions and tool names only when the harness
defers tool schemas (`MCPDefersToolSchemas`: claude-code, and codex, seen from 0.178 on); and the hooks, with the bytes of the steering block setup
installed in the harness's instructions file (`setup.InstalledSteeringBytes`: for Claude
Code the agent-trigger block in `~/.claude/CLAUDE.md`, markers included), when it is
there. The steering row is written by one shared function (`logInstalledSteeringOnce`)
that the SessionStart hook and the shared hook runner both call, so it is logged at most
once per harness and session: on the first SessionStart or hook event that carries a
session id. A SessionStart that fires again on resume or fork adds nothing: a resume
continues the same context, whose fixed context is already counted, and a fork carries
a new session id, which gets its own once-per-session row. Rows written before this
change repeat once per firing.
After `/clear` or a compaction the harness rebuilds the model's context, so the steering
block, the listing and the MCP server's instructions enter it again. On a harness that
declares `HookContextCaps.ReloadsContextOnClear` (claude-code today: SessionStart fires
again with source `clear` or `compact`, per the hooks guide), that SessionStart charges
them once more (`logFixedContextReload`): one `added_fixed_context` row each, with
`scope: clear` or `scope: compact` (the listing row keeps `part: listing`). Claude Code
re-sends the MCP instructions after a rebuild (owner transcripts, 2.1.328: an
`mcp_instructions_delta` follows 424 of 427 compactions). A compaction keeps the session
id (verified in the same transcripts), so its MCP row uses the session's own stamp only.
`/clear` starts a new id (verified in the 2.1.328 binary) while the MCP server keeps the
id it started with, so a clear's MCP row falls back to the harness's newest stamp when
the new id has none (inferred to be the cleared session's; a compaction after a `/clear`
charges no MCP bytes). The same call claims the session's once-per-session marker: with
a new id, its first ordinary hook charges nothing for the same rebuild. Other harnesses compute nothing extra and stay once per session. The MCP
tool definitions are not charged again (the stamp holds the instructions only), and the
missing-cost estimate counts these rows as covering their session, so a new id after
`/clear` is not reported as owed. The dedupe is an empty marker per
(harness, session) under `fixed-context-seen/` in the state directory, named by a digest
(no id, name or path), pruned after 30 days; a later event costs one stat. An event
with no session id logs no steering row, since it could not be deduplicated. It covers
every harness with steering whose hook payload carries a session id: claude-code,
codex, kiro, antigravity and kirocrew; for opencode a spawn names the child session,
so each child session gets its own row. Cursor installs no steering. The two sources
do not overlap: the MCP row is the server's own instructions and tool schemas, the
steering row is the block in the instructions file. Rows carry the harness and session
the writer can know, like `added_mcp`. A reconnect with the same known harness
and session reuses a separate MCP marker in `fixed-context-seen/`. A client
without a session identifier is charged once per connection.
A subagent starts with a fresh context that loads the instructions file again, but on
Claude Code it shares the parent's session id, so the once-per-session row never covers
it. The shared hook runner therefore charges one more `added_fixed_context` row per
subagent spawn it lets through (`logSpawnSteering`: paused spawns too, a blocked one
starts no child), with the same steering bytes and `scope: spawn`, so it can be told
apart from the session row; a batch charges one row per entry. Only harnesses whose
`HarnessCapabilities.SubagentLoadsSteering` is set are charged: claude-code today. For
codex, kiro, kirocrew and antigravity whether a child reloads the file is unknown, so
nothing is charged; opencode children already get their own session row; cursor
installs no steering. It runs on the pre-spawn event only (post-tool and child-end
events run other commands), costs two small file reads and one append per spawn, and
fails open. The same row also carries the MCP server's instructions when the harness sets
`HarnessCapabilities.SubagentLoadsMCPInstructions` (claude-code today: a subagent's context
holds the "MCP Server Instructions" block again). Their size depends on the worker mode the
server resolved in its own environment and directory, which the hook cannot know, so the
server writes it: at its first `tools/list` it stamps the instructions' byte count (no
text, no path) in `mcp-instructions/<harness>.<session digest>` under the state directory,
pruned after 14 days, and the hook reads the stamp of its own session. No stamp (no MCP
server in that session, a harness without `MCPSessionEnv`, or a session id the server never
saw, as after `/clear`) charges no MCP bytes. Tool definitions are never charged per spawn:
a harness may defer them.
The listing of Downshift's own skills, agents and commands is netted too. A harness
that declares `HookContextCaps.ListsSkillDescriptions` (claude-code today: skill
descriptions are in context every session, and the Agent tool lists each subagent's
description) gets a sibling `added_fixed_context` row with `part: listing`, under the
same once-per-session marker as the steering row. `setup.InstalledListingBytes` sizes
it from disk: the frontmatter `name` and `description` of each skill and agent file
setup wrote (it carries the ownership marker, so a user's own skill is never counted)
and, when the `downshift@downshift` plugin is enabled, of every skill, agent and command
in its user install, with the `downshift:` prefix the listing shows. On a default
Claude Code install measured from the repository's files that is about 0.9 KB for the
five skills setup writes, or about 2.9 KB through the plugin (eight skills, fifteen
agents, one command). Still not netted: a skill or command body, which loads only when
it is used; the listing in a subagent, which a Claude Code child does not get (it
inherits no skills and has no Agent tool), so nothing is charged per spawn; the listing
on codex, cursor, opencode, kiro, kirocrew and antigravity, whose up-front listing is
not verified; and any truncation the harness applies to long descriptions. The agents
mod (`downshift-agents`) carries no skill, agent or command: it draws in the interface,
not in the model's context.
The per-turn re-read stays apart, as cache reads, in the own-context estimate below.

`report` also checks every compacted `post_tool_use` row against the harness's own
transcripts (`postrun.HonorVerdicts`, the same join `doctor` uses, one read per harness
through the port's `ReadToolResults`). A hook or `doctor` read is bounded (8 MiB per file,
64 MiB, 3 s); `report` passes wider `ReadOptions`: every transcript modified inside the
window, streamed with no size cap, a 30 s deadline. Files left unread are counted on
stderr with the reason, and their rows stay unverified. The Compactor figures carry
`honor: {honored, not_found, unverified}` per harness (a mismatch counts as not found; a
harness with no transcript reader, or a row outside the read's coverage, is unverified).
A row is honored when a result naming its kept id (or, with no kept id, the result of its
tool call) has the emitted length, one byte less, or a decorated length: Claude Code
numbers the lines of a Read result and appends system reminders. A decorated result is at
most 1,024 bytes longer than the emitted size and less than half the cut longer, where the
cut is what the harness would have shown uncut (the row's baseline after the harness's own
cap, else the raw size) minus the emitted size. Transcripts give lengths only, so this is a
size window; the half-cut bound means a result that was not replaced (about the uncut size)
is never closer to the emitted size, however close the two are. A row with no uncut size,
or one whose emitted output is not below its baseline, is honored only at the exact lengths. A
row is not found only when the transcript of its own session was read (the reader returns
the sessions it covered); a row whose session transcript is gone, such as a throwaway A/B
workspace, is unverified. On Claude Code the common real case is an output above its
~30 KB limit: Claude Code saves the original to a file and shows the model a ~2 KB
preview, so the PostToolUse replacement is not used.
The cut of a not-found row reached the model uncut, so it is not saved: it is subtracted
(`not_honored_bytes`) like read-back. Net = gross cut - read back - added context - over the
harness default - unverified - not
honored. Only `report` and `export` run the check, because it reads transcripts (about 6 s). A read
that sees no transcript at all (no directory, an unreadable one, no file; a symlinked root
is resolved first) is not a check: that harness's post-run rows keep no verdict, so they
count as saved and read "not checked", one stderr line names the harness and the reason,
and `data_quality.transcripts_unread` lists it. Before 2026-12-10 such a read marked every
row `no_transcript` and subtracted it. It
leaves its verdicts in `honor-cache.json` under the state directory: one entry per
post-run row, keyed by a hash of the row (timestamp, harness, session, tool use, kept id,
bytes), holding a one-letter verdict and the time checked, never a path or prompt, written
atomically and pruned to the rows still in the log. A final verdict (honored, not found)
is sticky: a later check never replaces it, neither one that could not read the transcript
(unverified, no transcript) nor another final one (a later read of a rotated or compacted
transcript sees less than the first), and the report itself uses the cached final verdict
over its fresh one (`accounting.KeepFinalVerdicts`). The cost: a classifier fix does not
reach rows already cached; delete `honor-cache.json` to check every row again. The file also
records each harness's last full read (when, the window, a hash of the transcript directories). For
24 hours after it, a report over the same or a shorter window reads only the transcripts changed since,
and older rows keep their cached verdict (`accounting.IncrementalHonor`). `stats`, `session` and the session panel
(and `--brief`) read it back with no transcript read
(`accounting.ApplyCachedHonor`), so over the same window they show the report's net. They
say how far the check reaches, in the same words everywhere: "Post-run cuts checked against
the transcripts (<when>)" when every cut in the window has a verdict (<when> is the oldest
check), "partly checked (<when>): N of M have a verdict" when some do, and "Not yet checked:
this net is provisional and higher than report's, post-run cuts count as saved until `downshift report` verifies them" when none does
(the gross figure). A row logged after the last report has no verdict, so it counts as
saved and the state reads "partly checked" until `report` or `export` runs again. The JSON carries the
same as `data_quality.honor_check` (`state`: `checked`, `partial`, `not_checked` or `none`;
`post_run_cuts`, `checked`, `checked_at`, `note`); the panel also keeps `honor_checked` and
`honor_hint`, `--brief` carries `tokens_saved_scope` and `data_quality`, and `export`
(schema 5) carries `data_quality` (`window`, `honor_state`, `post_run_cuts`,
`post_run_checked`, `checked_at`, `skipped_lines`, `failed_files`).

### Partial reads

The exec log reader keeps going past what it cannot use: a line longer than 1 MiB is
skipped (the old reader stopped at 64 KiB and lost every later row and file), a malformed
line is skipped, and a log file that cannot be read does not stop the newer generations
or the live log. `execwrap.ReadEventsStats` returns the counts (`skipped_lines`,
`failed_files`). Every surface that prints totals adds one line when either is above zero
("Partial totals: N log line(s) skipped, M log file(s) unreadable; the figures may be
incomplete.") and puts the counts in `data_quality.log_read` (`report --json`,
`stats --export`, `session --json`, the panel, `export`). `report` prints the line on
stderr. The event log (`events.jsonl`) is read by `telemetry` and is not covered by these
counts.

### Writer version

Each row `downshift` appends carries `w`, the Downshift version that wrote it (omitted for a
dev build). Hooks and the MCP server can run an older binary than the one printing a report,
and then newer cost rows (`added_mcp`, `added_fixed_context`, ...) are never written. Among
the hook-written rows (`hook`, `post_tool_use`, `added_*`) of the last 24 hours, the report
takes the newest writer version. When it is older than the reporting binary, or no such row
carries a version while the binary has one, a data-quality note says so and tells the user to
run `downshift update` and start a new session. `data_quality.hook_writers` holds the newest
version per entry class. Nothing fires without recent rows, on a match, or for a dev build.

### Missing-cost estimate

A note that a cost has no row does not change the measured net, and the net is never
lowered by a guess. When `added_never_logged` is not empty or the hook rows come from an
older or unversioned binary, the surfaces also print an estimate of Downshift's own fixed
context that is missing ("Estimated: the measured net may be ~X lower once Downshift's own
context is logged here (steering, skill and agent listing, MCP instructions: not yet
logged); an estimate, not subtracted from the measured net.") and put it in
`data_quality.missing_cost_upper_bytes` and `missing_cost_parts` (`MissingCostUpper`; the
JSON keys keep their names). Per hooked session in scope, a part is covered only by that
session's own `added_fixed_context` row of that part; a row of another session, with no
session, or with `scope: spawn` covers nothing. Each uncovered session is charged the
installed steering bytes, the listing bytes (harnesses that set `ListsSkillDescriptions`)
and the largest stamped MCP instructions size. Spawns add steering if the harness sets
`SubagentLoadsSteering` and the MCP instructions size if it sets
`SubagentLoadsMCPInstructions`, minus the `scope: spawn` bytes already logged, floored at
zero. MCP tool definitions are not stamped, and a harness whose MCP rows carry no session
(Codex) gets no MCP part, so it is an estimate, not an upper bound. The "MCP results"
check fires when the log has no `added_mcp` row but telemetry shows plan or delegate calls
in scope. The cmd edge reads the sizes and counts, only when a check fires; accounting
reads no home or setup.

The estimate also holds an "MCP results" part (`mcpResultsOwed`) when Downshift's MCP
server answered in scope (an `mcp_tool` row, or plan and delegate calls in telemetry) and
the log holds no `added_mcp` row at all, for example because the servers still run a
binary that predates that row (`downshift doctor` names them in its `mcp servers` row).
Its bytes are only what the log measured: the emitted bytes of the `mcp_tool` rows in
scope. The plan and delegate calls carry no byte count and the other tools (`providers`,
`apply`, `status`) record nothing, so those results are named, not sized: `Unsized` in
the code, `data_quality.missing_cost_unsized` in JSON, and a "Not in that figure" clause in
the note. No number is invented, and none of it is subtracted from the measured net.

### The window label

A scope with no day limit (`--days=0`) covers the retained log: the rotated generations
(up to three of 10 MiB) and the live file, not everything ever logged. Its label is
"retained log, since <oldest row date>" (`Scope.Since`, set by `Compute`), never "all time".
The telemetry routing tables say "retained log" without a date.

### Why a row is under the `unknown` harness

`report` adds `unknown_reasons` (JSON) and "Why the harness is unknown" (text,
Markdown) to the `unknown` harness's compaction detail. Codes, derived from
`entry` and never stored as text:

| Code | Meaning |
|---|---|
| `no_harness_env` | `entry` is `direct`, `context_compress` or `mcp_tool`: the cut ran outside any hook |
| `post_tool_use` | `entry` is `post_tool_use`: the post-run hook found no harness |
| `hook_no_harness` | `entry` is `hook`, yet no harness was identified |
| `legacy_row` | no `entry`: written before the field existed |
| `skip_row` | a hook skip row (records a reason, no entry) |

## Price book

The catalog (`internal/catalog/catalog.json`) keeps model prices as an internal
routing signal. `catalog.PriceBook.PriceFor(model)` returns a price and a quality:

| Quality | Meaning |
|---------|---------|
| `exact` | All four price fields present |
| `upper_bound` | Partial data; cache prices assumed zero or max |
| `inferred` | Slug mapped to a family member (e.g., HAIKU → claude-haiku-5-5) |
| `unpriced` | No resolvable id |

No accounting output shows a price or a quality value.
The old price formula (`Saved`, package `internal/accounting/formula`) was removed; no code computes a dollar figure.

## API

```go
// One scope: routing and compactor tokens, plus the text that surfaces print.
n := accounting.Compute(events, execEvents, accounting.Scope{Kind: accounting.ScopeDays, Days: 7})
// n.TokensSavedEstimate == n.Compactor.Tokens

// Routing tokens from telemetry usage events.
routing := telemetry.RoutingTokens(events) // routing.ByHarness, no total

// Compactor totals per harness from exec events.
summary := accounting.AggregateByHarness(execEvents)
```

## Caveats to print

When publishing a token figure, include:

1. **Compactor caveat:** "Compactor tokens are an estimate: bytes saved divided by the bytes per token calibrated on your sessions, or by four when not calibrated."
2. **Routing caveat:** "Routing tokens are tokens that ran below the session model. They count the whole child, without modelling its extra turns."
3. **Scope caveat:** "Tokens only, no money. Excludes quota, overage and quality trade-offs."

## Evidence

| Spike | Finding |
|-------|---------|
| S0: Formula validation | GO with +15% bias caveat (measured the price formula, now retired from reporting) |
| S1: Compaction persistence | D2 confirmed (v1 pricing) |
| S2: Price coverage | 100% battery coverage |

See `docs/design/accounting.md` for the full specification.
