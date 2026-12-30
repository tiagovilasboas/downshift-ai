# Harness x plan x rewrite-honored matrix

> **Support tiers:** Claude Code Supported; Codex, OpenCode, KiroCrew and Kiro IDE Beta; Grok Build (formerly Cursor), Antigravity and the Claude Desktop surfaces Experimental. Criteria and evidence: [Support tiers](#support-tiers).
>
> **Name:** the Cursor editor has been called Grok Build since 2026-11-30. This page keeps `cursor`, the id Downshift uses for it. The `grok` rows are the separate Grok Build terminal tool.

Downshift by Tiago Vilas Boas
https://github.com/tiagovilasboas/downshift-ai

## Support tiers

The tier is the support claim: the README table follows it. It answers one
question, "has a Downshift hook been seen working in a real session of this
harness?", and a harness keeps the lower tier until the evidence for the higher
one exists. The status words in the next section keep the finer verification
stage behind it.

- **Supported:** `doctor` verified the hook in a real session. Its `last hook event`
  check read decisions recorded by the hook in real sessions, and its `rewrite honored`
  check saw a later record of the same session confirm the routed model (or the
  harness reported the child model).
- **Beta:** the hook ran in a real session at least once and the run is written up in
  `docs/evidence` (or a linked write-up), but `doctor` has not verified it: the effect
  is inferred, partial or observed only through a bridge, or the hook needs a harness
  step (flag, trust) that `doctor` cannot confirm from the event log.
- **Experimental:** the hook's effect is unconfirmed on the real harness (emitted but
  possibly discarded on some plans), seen once on one build, documented but not
  live-verified, or the surface has no hook. No production claim.

| harness | tier | evidence | what moves it up |
|---|---|---|---|
| claude-code | Supported | Rewrite observed honored on a real child (2026-10-06, model reported by the API in the child transcript); `doctor` reported `seen: 12 of 14 rewrites` from real sessions (2026-10-29, above). | n/a |
| codex | Beta | Rewrite emitted on a real spawn, honor inferred from the next spawn (2026-10-02). On the maintainer's machine the shell hook now runs in real sessions: 290 command runs recorded through it, and `doctor` reads a recent Codex `last hook event` (2026-12-27; on 2026-11-10 it found none). No model rewrite has been seen applied yet, so the tier stays Beta. Codex needs `[features] hooks = true` on older releases and skips a new hook until it is trusted with `/hooks`. `doctor` now reads both flags and names that fix. The shell-rewrite wire matches the Codex hooks engine (`internal/adapters/codex/wire_conformance_test.go`). | A real session where `doctor` shows `rewrite honored` seen for Codex |
| opencode | Beta | Routing and child usage observed live on OpenCode 2.2.5 and 2.4.3 through the bridge plugin (status row below). | The same observation read by `doctor` from the event log on a current OpenCode release |
| kirocrew | Beta | Policy block and retry observed on Kiro CLI 2.29.0 (2026-10-10); no in-place rewrite by design. | `doctor` reading a block decision from a real session |
| kiro | Beta | A live probe hook captured the `invoke_sub_agent` payload in Kiro IDE (REA); observation-only, no rewrite. | `doctor` reading a recorded Kiro decision from a real session |
| cursor | Experimental | Rewrite emitted on a real spawn; the executor model is absent from the transcript and the rewrite is discarded on Free and legacy Pro. | Executor honor observed on a paid plan |
| antigravity | Experimental | One observed child on desktop 2.21.1; model rewrite unverified on 2.38; the `run_command` shell rewrite is documented, not live-verified. | A second observation and a `doctor`-read event on a current build |
| claude-desktop-chat, claude-desktop-cowork | Experimental | No hook reaches these surfaces (status rows below). | n/a without a hook channel |
| grok | not tiered | Config only: no hook runs. | n/a |

**Post-run honor join key.** A compacted post-run row is checked against the transcript by its kept CCR id, or, when it kept none (lossless cuts), by a hashed copy of the harness's tool-call id (`tool_use` on the exec row). Only Claude Code supplies the call id (`tool_use_id`); other harnesses leave it empty, so their id-less rows stay unverified and are counted in `unverified_no_key`.

## Status per harness

Each harness carries exactly one of four status words (owner decision 2026-10-17; Beta added 2026-10-18); the table below it keeps the per-plan facts.

- **Completed:** rewrite observed honored on a real child, usage and child end recorded, plugin and session policy.
- **Functional:** the hook emits the rewrite on a real spawn and passes the shared conformance suite; observation is partial (honored is inferred, no child usage).
- **Beta:** first-class integration, live-verified through its bridge plugin; the paths still unverified live are named in its row (owner decision 2026-10-18, wording updated after the OpenCode checks).
- **Experimental (proof of concept):** policy mode, one observed child on one build, or a rewrite emitted whose application is unconfirmed or silently discarded on some plans (owner decision 2026-11-07, Cursor); shipped, but no production claim.

`cmd/downshift/conformance_test.go` drives the same 8 routing scenarios against every registered hook, so each harness below, whatever its status, computes every feature (layering rule); the status says how much has been verified on the real harness, not how much code it runs.

| harness | status | why | evidence |
|---|---|---|---|
| claude-code | Completed | Rewrite observed honored (2026-10-06, API-reported child model); usage tokens read from the child transcript at `SubagentStop`; child end recorded; plugin and session policy ship. Failure payload is still GAP-CHILD-FAILURE (see "Child end" below). | [rewrite honored](../evidence/claude-code-rewrite-honored-2026-10-06.md), [billing audit](../evidence/billing-gap-audit.md), [routing A/B](../evidence/subagent-routing-ab-2026-10-15.md), reconciliation |
| codex | Functional | Rewrite emitted on a real spawn; honored is inferred from the next spawn, not observed; child end parser unverified, no usage source. | [codex rewrite](../evidence/codex-rewrite-honored-2026-10-02.md) |
| kiro | Functional | MCP advisory mode with automatic model discovery from KiroCrew (same AWS account). Hooks wired via `downshift setup kiro` (including `PostToolUse` via `kiro.HandlePostToolUse` for context sensor, main-session mechanical work, and `invoke_sub_agent` child-end parsing; live PostToolUse capture pending). Observation-only: model decisions recorded for telemetry but not rewritten in place (Kiro IDE does NOT support `updatedInput`). | REA evidence, [setup guide](../guides/kiro-ide.md) |
| kirocrew | Functional | MCP advisory mode with hooks wired for policy enforcement. Block and retry observed on Kiro CLI 2.29.0; no in-place rewrite. Child end via postToolUse. | native hook (maintainer evidence, not public) |
| opencode | Beta | Integration through a bridge plugin that `downshift setup` installs at `~/.config/opencode/plugins/downshift/` (`index.ts` plus `models.ts`, `shell_sessions.ts`, `shell_trust.ts` and `wire.ts`). This reopens the plugin surface removed with the mods on 2026-10-29, at the owner's request for full OpenCode support. Live-verified on OpenCode 2.2.5 and again on 2.4.3 (2026-12-01): route to a smaller model (a `[tier=small]` hint moved a `big-pickle` child to `deepseek-v4.1-flash-free`), honored model chain, shell rewrite (`go test` and `git status` compacted, logged as `opencode`), child end and per-child token usage. The 2.4.3 check found the plugin refusing every shell rewrite since the Go side started naming the harness (`--harness=`); the plugin now accepts that flag. Not live-verified yet: the retry fallback after a provider failure (a local failing proxy in front of zen breaks zen's free-tier access, so the failure could not be injected). | [adapter tests](../../internal/adapters/opencode/), [conformance](../../cmd/downshift/conformance_test.go) |
| cursor | Experimental | Rewrite emitted on a real spawn; the child executor model is absent from the transcript, so honored is unconfirmed (discarded on Free and legacy Pro); end parser unverified, no usage; native quota collector blocked on Cursor 3.24.9. | [cursor rewrite](../evidence/cursor-rewrite-honored-2026-10-10.md), gap diagnostic (maintainer evidence, not public) |
| antigravity | Experimental | One observed child on desktop 2.21.1 (requested `pro`, executed `flash_lite`); the `overwrite` envelope is documented by the vendor hooks page (shallow-merged into `toolCall.args`), and the `run_command` shell rewrite built on it is documented, not live-verified; no child end recorded; quota mapping unresolved. On App 2.38 (docs read 2026-12-07) the model rewrite is **unverified**: see [documented surface](#antigravity-app-238-documented-surface-2026-12-07). | [executor ack](../evidence/antigravity-executor-ack.md), runtime source (maintainer evidence, not public) |
| grok | Config only | No hook rewrite; reasoning is pinned in `config.toml`. | [install.md](../guides/install.md#grok-cli-config-not-hook) |
| claude-desktop-chat | Experimental | Chat spawns no model-carrying subagent and has no shell tool, so model_rewrite, compaction and mid_session_routing are none; the read-only MCP tools (providers, status, playbook, apply, plan) answer over stdio, while delegate/collect/cancel/diff/send/steer/release fail with ErrNoVerifiedMode when the worker mode is off. Harnesses with an MCP client get the worker tools; harnesses without one see the computed state in `downshift doctor` and `downshift report`. Not a hooked harness: it has no row in the per-plan, child-end or discovery tables. | F2-chat-mcp (maintainer evidence, not public) |
| claude-desktop-cowork | Experimental | The Claude Desktop local agent runs in a Linux arm64 VM that shares only granted folders over virtiofs; host hooks, the plugin, ~/.claude and the macOS binary never reach the guest, so model_rewrite, compaction, token_counts, mid_session_routing and savings_estimation are none and MCP reachability is unverified. Not a hooked harness: it has no row in the per-plan, child-end or discovery tables. | F3-cowork-vm (maintainer evidence, not public) |

Claude Code, 12 of 14 inferred honored (2026-10-29, counts only, no prompts):
one miss was a genuine ignored rewrite, a Haiku rewrite whose linked `resolved`
record, 93 ms later, reported Opus with `rewrite_honored: false`. It matches the
`CLAUDE_CODE_SUBAGENT_MODEL_FORCE` override described in the CHANGELOG (doctor now
fails on it); routing is unchanged. The other had no `resolved`, `child_ended` or
later spawn in its session, so it is unobserved, not refuted. Two more shifts
without a session id are outside the count. `doctor` now reports these apart:
`seen: 12 of 14 rewrites (1 refuted: ...; 1 not observed: ...)`.

"Rewrite honored" means the harness executor applied the hook's model
rewrite to the child subagent, not just that downshift emitted one.
`outcome: "rewrite_emitted"` proves emission only (docs/reference/session-models.md:17).

| harness | plan / build | rewrite honored? | evidence / limit |
|---|---|---|---|
| claude-code | paid: Pro / Max / Teams / API | Yes, 2026-10-06 (two spawns; API-reported model in the child transcript) | `updatedInput.model` must be a family name (`haiku`/`sonnet`/`opus`/`fable`); a full id is rejected and blocks the spawn. The catalog `native_name` supplies it. Write-up: `docs/evidence/claude-code-rewrite-honored-2026-10-06.md`. There is no built-in agent-type table (owner decision O8): the orchestrator chooses the model per subagent, and the `downshift-orchestrator` playbook carries the defaults. Setup does not write `CLAUDE_CODE_SUBAGENT_MODEL_FORCE`, so a per-call model from the orchestrator is honoured. The payload carries no session list; discovery asks the CLI for it, and then an operator floor (`min_tier`, `raise_complex`) can lift a spawn. Without any list (payload, discovery or `session-models.json`) the catalog `session_candidates` below the current model stand in for it (`SessionFromCatalog`, downshift only, never above the current model). Effort (`CanApplyEffort: yes`, 2026-12-09): a settings PreToolUse hook sets the child's effort through `updatedInput.effort`; `updatedInput.reasoning_effort` is ignored ([probe](../evidence/effort-hook-probe-2026-12-09.md), Claude Code 2.1.328, one run per case, only `low` written). Downshift respects the orchestrator: it never raises a requested effort (per-call `effort` or the agent definition's), lowers it only when the target model cannot run it, and writes none when none was requested, so the child inherits the session's. It never picks an effort by tier here (`EffortByTier: no`). The mod entry also gets `reasoning_effort`. SubagentStop's `effort.level` is recorded as the child's final effort. A decision row's `final_reasoning_effort` is the effort the hook left the child on, `unknown` when the adapter wrote none; rows written before 0.32.0 carried the tier's planned effort there, which was never sent to the harness. `CLAUDE_CODE_EFFORT_LEVEL` in the environment overrides any per-call effort. Detailed reconciliation: the maintainer's private research notes. |
| claude-code | nested spawn (a subagent spawning a subagent), Claude Code 2.1.319 | Not applicable: verified 2026-11-07, a subagent has no Agent tool, even when a custom agent declares it | Two live sessions; the hook log holds only the main session's `Agent` call. A subagent's other tool calls reach the hooks with `agent_id` and `agent_type`, which `isSubagentCall` already reads. Other builds and agent teams unverified. the maintainer's private research notes |
| claude-code | workflow agents (spawns from Claude Code Workflow scripts) | No: bypasses PreToolUse (GAP-WORKFLOW-AGENTS, 2026-10-11) | Spawns from Workflow scripts bypass `PreToolUse`; only `SubagentStart` fires, with no task prompt and no model field. `updatedInput` is ignored. Downshift cannot route them; set the model on the workflow `agent({model: ...})` call. Write-up: the maintainer's private research notes. |
| claude-code / anthropic-platform | Managed Agents (Anthropic cloud multiagent orchestration, beta) | Not applicable: distinct hosted API surface | Anthropic Managed Agents (`/v1/agents`, `/v1/sessions`, header `managed-agents-2026-04-01`, `multiagent_20261001`) runs server-side in hosted cloud sandboxes. Local Claude Code `PreToolUse` hooks do not execute on Managed Agents platform threads (subagents, dynamic workflows, advisor). Model routing is declared via `predefined_agents` or session overrides, not local client hooks. |
| claude-code | Free | No: no real subagents | Sandboxed, no egress; subagents need paid (README.md:728) |
| cursor | Free | No: silently discarded | `updated_input.model` ignored, known issue (README.md:734) |
| cursor | Pro legacy (request-based) | No: silently dropped | Task model takes only `"fast"` (README.md:735) |
| cursor | Pro / Ultra usage-based | Unconfirmed | Actual child-model proof remains P1.6. Separately, Cursor 3.24.9 blocks the external native quota collector before transport; see the diagnostic (maintainer evidence, not public). |
| codex | multi_agent_v2 + hooks on | Yes, inferred (2026-10-02) | Inferred, not observed: same-session follow-up: spawn requested `gpt-5.6-terra` after hook emitted Terra (`docs/evidence/codex-rewrite-honored-2026-10-02.md`). Payload >1MB still fail-open. Schema still evolving upstream. |
| kirocrew | Kiro CLI 2.29 native spec hook; MCP `spawn_run` with explicit `task` + `model`, or `spawn_run` with `tasks[]` (each entry `{task, model, reasoning_effort}`) | Policy/block + retry observed 2026-10-10; no in-place rewrite | Persistent `agent.kiro_hooks.preToolUse` + executable wrapper; no `updated_input` channel. Native `use_subagent` without child model is outside coverage. `hooks.json` tool-call hooks are informational and do not enforce blocks. Native evidence: maintainer evidence, not public; [setup and limits](../guides/install.md#kirocrew-policy-mode-through-the-native-kiro-cli-hook). `spawn_run` `tasks[]`: each entry is routed on its own, with one decision and one telemetry row per entry; a block names every entry to respawn and the whole call is blocked (KiroCrew cannot rewrite one entry). Batch rows carry no top-level model, so their telemetry `FromModel` is `unknown`. A top-level `spawn_run` without `tasks` routes as before. `spawn_sub_agents` is **not routed** (passes through unchanged). Shape verified in the KiroCrew 2.29 backend source (`validation.py` `SPAWN_SUB_AGENTS_SCHEMA`, `mcp_tools/spawn.py`), not a captured payload: `agents: [{agent_or_mode, prompt}]` with no per-entry model; the handler forwards only task, agent and context flags, so the child model is set by the named agent. Downshift cannot route it. The postToolUse matcher uses glob `*spawn_run*` to match both the bare tool name and the MCP-qualified `mcp_kirocrew_core_spawn_run`. Table tests: `internal/adapters/kirocrew/batch_test.go`. kiro-cli 3.x spawns through `subagent` (`subAgentName`, `prompt`, `explanation`, no model; evidence): it is **observed**, never blocked. The decision is recorded with reason `observation-only`, as for Kiro IDE (`core.ObserveSpawn`), and setup adds a `subagent` postToolUse matcher for the child end. |
| kiro | Kiro IDE 1.x, `invoke_sub_agent` | No: observation-only (REA 2026-11-10) | `invoke_sub_agent` payload has no `model` field (model decided internally by Kiro IDE). `updatedInput` is NOT supported: Kiro IDE hooks only process `permissionDecision`, not input rewrites. Custom agent `model:` field in `.kiro/agents/*.md` is ignored (issue #6637). No mechanism to define model for hooks/subagents (issue #4180). REA evidence. |
| antigravity | desktop 2.21.1, `invoke_subagent` | Yes, observed 2026-10-09 | One exact child: original `pro`, executed `flash_lite`, native executor/generation model `gemini-3.5-flash-lite`. [Evidence and QA](../evidence/antigravity-executor-ack.md). Manual read-only, build-specific sensor; quota/picker/alias mapping remains unresolved. |
| antigravity | App 2.38 docs, `invoke_subagent` | **Unverified** | The hooks page lists only `Prompt`, `Role`, `TypeName`, `Workspace` per subagent, no `Model`, which is what the adapter writes. No 2.38 run observed. Docs record. |
| opencode | 2.2.5 and 2.4.3 with the bridge plugin, zen models (no published list price) | Yes, observed on OpenCode 2.2.5 and 2.4.3 | Through the bridge plugin that `downshift setup` installs. The retry fallback after a provider failure is not live-verified yet; the bridge validates a retry call like a route call and undoes the route only on attempt 2, the first retry opportunity. A session model id that contains a slash (`openrouter/deepseek/deepseek-v4.1-flash`) is kept whole when matched. The route answer carries the target model; the observation side reports a resolved model only from an arrival-ordered switch chain (`switch_attempt` ok, then `model_selected`, then the first `child_context`) compared against the decision target. Child usage comes from OpenCode's step token report (summed once per assistant message, cache reads kept apart); no cost is recorded because no price is published for zen models. |
| grok | any (single model grok-4.6) | No hook rewrite: config only | PreToolUse is allow/deny; pin `reasoning_effort` in config.toml (README.md:520-531) |

Packaging note: the plugin (`.claude-plugin/`, `hooks/hooks.json`, `agents/`)
loads only on Claude Code. Every other harness gets the same hooks through
`downshift setup` or the manual sections of
[install.md](../guides/install.md); the skills under `skills/` are plain
SKILL.md files any harness can read. `downshift setup` installs five
skills (`downshift-audit`, `downshift-orchestrator`, `downshift-effort`,
`ponytail`, `agent-desktop`) into every harness target that declares
`SkillsDir`: Claude Code (`~/.claude/skills`), Cursor (`~/.cursor/skills`),
OpenCode (`~/.config/opencode/skills`), Codex (`~/.codex/skills`), Kiro IDE /
KiroCrew (`~/.kiro/skills`), and Antigravity (`~/.gemini/config/skills`);
`claude-desktop` has no `SkillsDir`; `web-motion` comes with the plugin or a
manual copy. `ponytail` is installed but starts only when the user asks. Setup skips skills already carried by the
Claude Code plugin when that plugin is active, and `--undo` removes only files
that still carry the ownership phrase. Claude Code also wires a `PostToolUse`
`Skill` matcher for `OutcomeSkillUsed` telemetry (allowlisted names such as
`ponytail`, `downshift-*`, and `superpowers:*`, collapsing others to `other`);
other harnesses receive the installed skill files with no `Skill` hook.

"Inferred" means a later spawn in the same session asked for the model the
hook had written (`rewrite_honored_inferred` in `stats --export`). It is
correlation, not a read of the child's actual model. Only applied rewrites
(outcome `rewrite_emitted`, no guardrail correction) count; allow, blocked
and held events never do.

Per-harness measurement (what is observed, what blocks per-token figures, which catalog prices apply, and catalog anomalies):
[value-per-harness.md](value-per-harness.md).

## Default output limits

Accounting measures a cut against what the harness would have shown the model
of a run's output with no Downshift: the whole output up to the harness's inline
limit, else the preview or excerpt it shows instead
([accounting.md](accounting.md#the-token-account)). The values are the
harness **defaults** (`HarnessCapabilities.OutputCaps`); a user setting that
changes them is not read. Characters are read as bytes. Zero means unknown: the
row is measured against its whole raw output. Read 2026-12-10.

| harness | shell, success | shell, failure | Read / search / MCP | source |
|---|---|---|---|---|
| claude-code | whole up to 30,000 B, else a 2,000 B preview plus a file path (observed median ~2.2 KB) | whole up to 10,000 B, else a 10,000 B head-and-tail excerpt | not adjusted: the post-run hook gets the result after these limits, so its raw output is what the model sees (Read: 25,000 tokens / 256 KB, an error above; Glob 100 files; Grep 250 entries; MCP: 25,000 tokens or 50,000 characters, then a file; measured max raw 79,420 B Read, 56,669 B MCP) | [tools reference, output limits](https://code.claude.com/docs/en/tools-reference.md#output-limits); `BASH_MAX_OUTPUT_LENGTH` (max 150,000) and `bashOutputMaxChars` (up to 128,000) change it |
| codex | 40,000 B (10,000 tokens at Codex's own 4 bytes per token, middle elided) | same | MCP: 48,000 B (12,000 tokens with the 1.2 serialization allowance); no built-in Read or search tool | `codex-rs/core/src/unified_exec/mod.rs`, models.json output policy, `context_manager/history.rs` |
| opencode | 51,200 B head plus a path (the 2,000-line limit is not modelled) | same | 51,200 B each (Read pages at 2,000 lines or 50 KiB; Grep output 50 KiB; MCP under the same generic truncation) | `packages/core/src/tool-output.ts`, `tool/read-filesystem.ts`, `tool/plugin/grep.ts`, `session/runner/step.ts` |
| cursor | unknown | unknown | unknown | undocumented |
| antigravity | unknown | unknown | unknown | undocumented |
| kiro | unknown | unknown | unknown | undocumented |
| kirocrew | unknown | unknown | unknown | undocumented |
| grok | unknown | unknown | unknown | not in `AllHarnessCaps()` |

The shell limit applies to the rows a harness's shell tool would have
delivered: a pre-run rewrite (`entry: hook`), a direct run (`entry: direct`; a
legacy row with no entry is one or the other) and a post-run shell row. A row whose harness declares no limits at all (not named, or named with none sourced: Cursor, Kiro, KiroCrew, Antigravity) gets the strictest limit any harness declares for the same kind of output (shell, Read, search, MCP), the smallest saving it could have made: a harness with no sourced limit is never credited more than the most conservative known one would have shown. A harness that declares some limits keeps them, and a kind it leaves out stays unadjusted. Direct runs with the same harness, session and hashed shell call ID (Codex exports `CODEX_TOOL_CALL_ID`) form a burst. Without an ID the logged second is a heuristic. The harness caps the call's whole output once, so the burst is measured as one output under the strictest limit among its rows, and each row gets its share of that baseline and of what the model saw, in proportion to its own raw and emitted bytes (`execwrap.BurstShare`). Post-run Read,
search and MCP rows get their harness's limit for that kind where one is
declared (Codex MCP, OpenCode). `context_compress`, Downshift's own MCP cuts,
added context and retrieve rows are not adjusted. What Downshift
prints through the shell tool meets the same limit. On Claude Code the PostToolUse hook already receives capped Bash
output (max observed raw 30,195 B over 30,691 rows), so the limit changes the
pre-run rewrite rows, where the wrapper sees the whole output.

## Capability grid (`HarnessCapabilities`)

One row per capability field in `internal/core/capabilities.go`, one column per
harness in `core.AllHarnessCaps()`. A cell is `yes`, `no` or `partial`, with an
optional note after it (`yes (note)`). For switches, `yes` means true; for
declared data (env names, events, maps, caps), `yes` means a value is declared and
`no` means empty, which is "unverified or none", not proof of absence.
`internal/limits/capability_grid_test.go` fails when a cell differs from the code,
so flip the code and this table together. `NativeUsageSource` and
`MainToolCategories` have no row: they only qualify `NativeSessionEnv` and
`MainToolEvent`. Grok is not in `AllHarnessCaps()` and has no column.

| capability | claude-code | cursor | codex | kiro | kirocrew | antigravity | opencode | meaning |
|---|---|---|---|---|---|---|---|---|
| `CanRewriteModel` | yes | yes | yes | no | no | yes | yes | The hook can replace the subagent model. |
| `CanApplyEffort` | yes | no | yes | no | no | no | no | The hook can set reasoning effort. |
| `EffortByTier` | no | no | yes | no | no | no | no | The hook picks the effort from the tier, never above a requested one. Without it, it only lowers a requested effort the target model cannot run, and writes none when none was requested. |
| `RewritePreservesInput` | yes | yes | yes | no | no | yes | no | The rewrite echoes every sibling field of the spawn input. |
| `StrictModelName` | yes | no | no | no | no | yes | no | The harness rejects model names outside its own aliases. |
| `ModelOverrideEnv` | yes | no | no | no | no | no | no | An env var is known to make the harness ignore a rewrite. |
| `ModelForceEnv` | yes | no | no | no | no | no | no | An env var forces one model for every subagent. |
| `ClientEnv` | yes | no | no | no | no | no | no | An env var names the running build, so each build keeps its own model list. |
| `NativeSessionEnv` | no | yes | no | no | no | no | no | Env var naming the native session or usage export. |
| `TranscriptQuota` | no | no | yes | no | no | no | no | Quota can be collected from an explicit transcript. |
| `SingleModelReasoning` | no | no | no | no | no | no | no | One model, only reasoning effort is tunable. |
| `SessionFromCatalog` | yes | no | no | no | no | no | no | Unknown session built from catalog `session_candidates`. |
| `CanShowChildLine` | yes | no | no | no | no | no | no | The hook protocol can show the child-end line. |
| `CanReturnNote` | yes | no | no | no | no | no | no | The PreToolUse answer can carry a note the model reads. |
| `SessionEnv` | yes | no | yes | no | yes | no | no | Env var holding the current session id. |
| `ShellEnv` | yes | no | yes | no | no | no | yes | Env var the harness sets in agent shells. |
| `MCPCaps` | yes | no | yes | no | no | no | no | MCP client name (`MCPClientNames`) and, Claude Code only, session variable (`MCPSessionEnv`) that attribute `added_mcp` rows; Codex only, how to open an MCP screen as a tab of its app (`MCPTab`). |
| `HookContextCaps` | yes (`additionalContext`; stderr on exit 2) | yes (`agent_message`, documented, unverified live) | yes (`additionalContext`; stderr on block; openai/codex source, 2026-12-12) | no | yes (stderr on exit 2) | yes (`ContextNoteEvent`: `PreInvocation`; the spawn answer itself carries nothing) | no | Which parts of a spawn-time hook answer reach the model: stdout JSON keys (`HookModelFields`) and stderr on a block (`HookStderrOnBlock`). The shared runner logs those bytes as added context. A subagent reloading the steering (`SubagentLoadsSteering`) and Downshift's MCP instructions (`SubagentLoadsMCPInstructions`): claude-code only, charged per spawn. Source traces (2026-12-12): a Codex child thread renders AGENTS.md, and an OpenCode child session loads AGENTS.md and each MCP server's instructions; both may already be charged as their own session (an OpenCode spawn names the child session), so neither is charged per spawn, and OpenCode's MCP instructions stay unsized (no MCP session variable known); `ListsSkillDescriptions` (claude-code only: the name and description of every installed skill, agent and command are in context every session, and Downshift's own are charged once per session as `part: listing`); `ReloadsContextOnClear` (claude-code only: SessionStart fires again with source `clear` or `compact` after the context is rebuilt, so the steering, listing and MCP instructions are charged once more; other harnesses compute it as false and stay once per session); `ContextNoteEvent` (antigravity only: the large-context note, see [Large context](#large-context); its bytes are not logged as added context). See [accounting.md](accounting.md#what-hook-answers-put-in-the-models-context). |
| `AgentEnv` | no | no | no | no | no | no | yes | Env vars whose presence means an agent runs the command. |
| `ChildEndEvent` | yes | yes | yes | yes | yes | no | yes | A hook event carries the end of a child spawn. |
| `UsageSource` | yes | no | no | no | no | no | yes | Child token usage is read (payload or transcript). |
| `ReportsChildVerification` | yes | no | no | no | no | no | no | The child-end hook reads the child's own check result (passed, failed, none) from its transcript. Without it a normal end is `accepted_not_measurable` in the report, not `accepted_unchecked`. The end status itself is reported wherever `ChildEndEvent` is set. |
| `HookEntries` | yes | no | no | no | no | no | no | Known spawn-time entry points are listed. |
| `PayloadMarkers` | no | yes | no | no | no | no | no | Payload keys only this harness sends. |
| `CanRewriteShellCommand` | yes | yes | yes | no | no | yes | yes | The hook can rewrite the shell command in place. |
| `RewriteImpliesApproval` | no | no | yes | no | no | no | no | The shell rewrite answer also approves the command, so only one read-only command is rewritten. |
| `UnknownUserRules` | no | yes | yes | yes | no | yes | no | The user's deny/ask rules cannot be read, so only one read-only command is rewritten (a rule on the original text could miss the wrapped form). |
| `ShellDialect` | yes | yes | yes | yes | no | yes | yes | The shell is declared POSIX (`posix`). Only then are the compound (a `tail -N` pipe, a `cd d &&` prefix) and chain (`&&`, `;`) shapes rewritten; a harness with an empty or other dialect keeps them as written, and one plain command is wrapped either way (KiroCrew declares none, so its advise path skips those shapes too). |
| `CanAdviseShellWrap` | no | yes | no | no | yes | no | no | The hook can advise a wrapped shell command (exit 2). |
| `AgentTypeHints` | yes | no | no | no | no | yes | no | Subagent type names map to a tier. |
| `SquadAgentPrefix` | yes | no | no | no | no | no | no | Squad agents arrive with a type prefix. |
| `MainToolEvent` | yes | no | no | yes | no | no | no | An event reports main-session tool calls. |
| `MaxParallel` | no | no | no | no | no | no | no | A parallel subagent cap is known. |
| `WorkerAgent` | yes | no | yes | no | no | no | no | A worker agent CLI runs on this harness. |
| `WorkerReadOnlyVerified` | yes | no | no | no | no | no | no | A read-only worker was verified unable to write. |
| `SessionWideTranscript` | yes (nested spawn, 2026-11-06, Claude Code 2.1.319: transcript_path verified, nested spawn payload unverified) | no | no | no | no | no | no | A hook fired inside a subagent still gets the main session's `transcript_path`, so a nested spawn (a subagent spawning a subagent) cannot read its parent's model from it. With `agent_id` set the baseline is unknown and the spawn is held; no parent model is recorded. Other harnesses: nesting not assessed. See the note below. |
| `ReplacesToolOutput` | yes (shell, search, read and other: Bash, Grep/Glob, Read >32 KiB, WebFetch and mcp__*) | no | no | no | no | no | no | A hook answer can replace a tool's result after the tool ran, before the model reads it. The shared post-run compaction (`internal/postrun`) runs only where this is declared. See [Replace tool output after the run](#replace-tool-output-after-the-run-2026-11-10). |
| `HookTrustCommand` | no | no | yes (`codex`) | no | no | no | no | The harness skips a new or changed hook until the user trusts it. Where set, doctor asks `<command> app-server` `hooks/list` and prints the `hook trust` row; setup offers to record trust ([Hook trust](#hook-trust)). |
| `ContextLogFormat` | yes (`claude-jsonl`, log dir `.claude/projects`) | no | yes (`codex-jsonl`, token calibration only) | no | no | yes (`antigravity-jsonl`, log dir `.gemini/antigravity/brain`: token calibration; the same transcript gives the orchestrator's context size, see [Large context](#large-context)) | no | The session-log reader for token calibration or fixed context. Empty means no readable log; see [Fixed context per turn](#fixed-context-per-turn-contextlogformat-2026-12-08). |
| `ToolDenyKey` | yes (`permissions.deny`) | no | no | no | no | no | no | The settings key that drops a built-in tool from context; with the session log it feeds the doctor row `unused-tools` and `downshift tools deny-unused`. See [Unused built-in tools](#unused-built-in-tools-tooldenykey-2026-12-09). |
| `ToolDenyLocalFile` | yes (`.claude/settings.local.json`, below the project) | no | no | no | no | no | no | The file `downshift tools deny-unused` (scope `local`) appends to. See [Unused built-in tools](#unused-built-in-tools-tooldenykey-2026-12-09). |
| `ToolDenyUserFile` | yes (`.claude/settings.json`, below home) | no | no | no | no | no | no | The file `downshift tools deny-unused --scope user` appends to. See [Unused built-in tools](#unused-built-in-tools-tooldenykey-2026-12-09). |
| `OutputCaps` | yes (shell: success whole up to 30,000 B else a 2,000 B preview; failure 10,000 B) | no | yes (shell: 40,000 B, from 10,000 tokens at Codex's 4 bytes per token; MCP: 48,000 B) | no | no | no | yes (shell, Read, search and MCP: 51,200 B head; the 2,000-line limit is not modelled) | The harness's default limit on what the model receives of a tool's output, per kind; accounting measures a cut against it. See [Default output limits](#default-output-limits). |

**Nested spawns (Claude Code 2.1.319, 2026-11-06).** Verified live: a `PreToolUse` hook fired inside a subagent (a Bash call) carries `agent_id` and `agent_type`, and its `session_id` and `transcript_path` equal the main session's; the subagent's own transcript appears only as `agent_transcript_path` on `SubagentStop`. Verified live: a subagent has no `Agent` tool, even when its definition lists one (two runs), so a nested `Agent` spawn could not be captured and its `PreToolUse` payload is **unverified**; routes that do nest (teammates, workflow agents) are not captured here either (workflow agents never reach `PreToolUse`, see the evidence note of 2026-10-11). The rule follows the documented hook input: a spawn with `agent_id` set and no model named by the call, the agent definition or the environment is held with an unknown baseline, and the main model is not recorded as its `parent_model`; a model the call names, or a parent model the mod reports, still routes as usual. Test: `TestHookE2E_ClaudeCodeNestedSpawn`. Telemetry keys decisions by the main session's hash, so a nested spawn counts under the main session, once. Detailed write-up and reconciliation: the maintainer's private research notes.

## Hook trust

Codex skips a new or changed hook until the user trusts it in `/hooks`. `downshift doctor` asks `codex app-server` (`hooks/list`, read only, 10 s limit, `CODEX_HOME` inherited) and prints `hook trust` for the Downshift hooks wired in `~/.codex/hooks.json`, matched by source file, event, matcher and exact command:

| Row | Meaning |
|---|---|
| `ok` | every wired Downshift hook is trusted (or managed) and enabled |
| `fail` | the model-routing hook is untrusted, modified or disabled, so Codex skips it; run `/hooks`, trust the Downshift hooks, open a new session |
| `warn` | another Downshift hook is skipped, or trust could not be verified (no `codex` on PATH, no `hooks/list`, timeout, hook not listed) |

`downshift setup` also offers to trust them, behind its own question (default no; never with `--yes`, `--dry-run` or a non-terminal stdin), through `config/batchWrite` on `hooks.state` ([install guide](../guides/install.md#trust-the-hook-before-testing)). `setup --undo` leaves those entries. Verified on codex-cli 0.180.0 with a throwaway `CODEX_HOME` (2026-12-23).

The server is not started when no Downshift hook is wired. When `CODEX_HOME` points elsewhere, Codex does not list the hooks in `~/.codex/hooks.json` and the row says `not listed`. Windows behaviour is not verified live.

Codex also encrypts the spawn message, so a `[tier=small]` hint written in it is unreadable by the hook and the event records `TASK_NOT_VISIBLE` (observed 2026-12-23, codex-cli 0.180.0, with trusted hooks; [record](../evidence/t3-code-2026-12-23.md)).

## Decision linkage (current model and post-spawn cost)

Observed on claude-code 2026-10-12: the PreToolUse payload carries
`tool_use_id` and `transcript_path` but no session model.

- **Current model.** A Task call without `model` (agent type empty,
  `general-purpose`, `claude`, and the built-in `Explore` and `Plan`) runs on
  the session model. The adapter reads it from the last assistant message in
  the tail of `transcript_path` (1 MiB, model id only). Any other type is decided
  by its definition (2026-10-19): a built-in that runs on its own model
  (`statusline-setup` on Sonnet, `claude-code-guide` on Haiku) and an agent
  file whose `model:` names one are a known baseline that routing leaves
  alone (`AGENT_PINS_MODEL`); an agent file with no `model:` or `inherit` (project
  `.claude/agents`, user `agents`, or an installed plugin's `agents`, found through
  `installed_plugins.json` for a `plugin:agent` type) inherits like
  `general-purpose`. A type with no definition found stays `unknown`. `Explore`
  also stays `unknown` when the session model is Fable: Claude Code may run it
  on Opus (subscription, Console, gateway) or keep it on the main model (cloud
  providers), and a hook cannot tell which. Until 2026-10-15 `Explore` and
  `Plan` were left out, so every spawn of those types was held as
  `HELD_UNCONFIDENT_UNKNOWN_MID` and never routed. A declared policy profile (e.g.
  `explore` on the small tier, proposed by `downshift policy init` from PR #18)
  matches the agent type case-insensitively (`Explore` matches `explore`) and
  routes the spawn to the small tier (such as Haiku), bounding the orchestrator's
  model choice on every such spawn as explicit user policy, even when the prompt is
  classified as complex. If the caller pins a model above its agent default,
  Downshift leaves it as pinned and emits an advisory note to the orchestrator via
  `additionalContext` (`CanReturnNote: true`).
- **Claude Code Workflows vs Anthropic Managed Agents.** Two separate orchestration surfaces exist across the vendor documentation:
  1. *Claude Code `Workflow` scripts (GAP-WORKFLOW-AGENTS):* Local client scripts spawning subagents via `agent()` bypass `PreToolUse` entirely (only `SubagentStart` fires, without task text or model, and `updatedInput` is ignored; write-up: the maintainer's private research notes). Downshift cannot classify or rewrite them; users must declare `model` directly on the workflow call. Subagents are denied the `Workflow` tool by default built-in tool filtering.
  2. *Anthropic Managed Agents (`multiagent_20261001`, beta):* A distinct hosted server-side API (`/v1/agents`, `/v1/sessions`, header `managed-agents-2026-04-01`) coordinating subagents, dynamic workflows, and mid-turn advisor models (`anthropic.advisor`). Runs entirely server-side in hosted cloud sandboxes. Local Claude Code `PreToolUse` hooks do not execute on Managed Agents platform threads. Model selection on Managed Agents is declared via `predefined_agents`, inline defaults, or session overrides, not local client hooks. Comprehensive reconciliation: the maintainer's private research notes.
- **Claude Code: parallel Agent calls in the first assistant message.** The hook gets the session model from the
  last assistant message in the transcript, and Claude Code only writes a message to the transcript when it has finished streaming.
  When one message carries several Agent calls and no earlier assistant message exists (a headless run whose first action is to
  delegate), the hooks of all but the last call see an empty transcript. Measured in 3 runs of 5 parallel Agent calls: 4 of 5 spawns
  per run had no baseline and were held (`HELD_UNCONFIDENT_UNKNOWN_MID`). The 400 ms wait added for the write race does not help,
  because the message closes only after all its tool-use blocks have streamed, and `SessionStart` does not carry the model in
  `claude -p` either (checked 2026-10-15). Now, for an agent type that inherits the session model, when the transcript has no model
  the adapter falls back to the model the session is configured to use: `ANTHROPIC_MODEL`, then `model` in
  `<cwd>/.claude/settings.local.json`, `<cwd>/.claude/settings.json` and the user `settings.json` (`CLAUDE_CONFIG_DIR` honoured), first
  one that sets it. A full id passes through, `opusplan` is Opus under `permission_mode` `plan` and Sonnet otherwise, `sonnet`, `opus`,
  `haiku` and `fable` map to the catalog's model of that family, and `default` or anything unrecognised stays unknown. The decision
  carries `BASELINE_FROM_SETTINGS`. The result is an inference: the `--model` flag and a mid-session `/model` are not visible to a
  hook, so a session started with `--model` or switched with `/model` can be routed against the wrong baseline. To keep that guess
  from turning into a hidden upshift, a downshift on this baseline is written only to the small tier; a downshift to the mid tier is
  held. A model found in the
  transcript always wins, `Explore` under a Fable setting stays unknown, and agent types that do not inherit get no fallback. The
  native route remains the `agent.spawn` mod event, which hands over `parentModel`.
- **Baseline still unknown on Antigravity; Cursor `inherit` uses the parent when
  present.** A spawn with an explicit model is known. Antigravity's `inherit` has
  no parent model in the payload. Cursor sends no transcript path (58 of 144
  captured Task payloads, 2026-10-09/10). When a Cursor call has no
  `tool_input.model` or it is `inherit`, the parent's `model_id` (then payload
  `model`) is the baseline, and a downshift on it is written only to the small
  tier: a child can run on Composer or a fast variant, so a mid target could be
  an upshift. Without `model_id`, `inherit` logs as `unknown`.
- **Upshift ranking, all harnesses.** Downshift never raises a tier on its own: the only `UPSHIFT` verdict is an operator tier-floor lift.
  Serving it, Downshift ranks the session ids by catalog tier, not list position, never goes below the current model's tier, and lands on
  the least model at the floored tier; when nothing reaches the floored tier it takes the strongest id at or above the current model's tier,
  still never below the floor. The legacy `explicit_upshift` opt-in that once let a lift reach an `explicit_only` model was removed 2026-10-31;
  an `explicit_only` id is never selected in any direction. The rule and its fallback are in [session-models.md](session-models.md).
- **Cost linkage.** Every decision records `tool_use_hash`. PostToolUse
  repeats the id, so `resolved`, `child_ended` and, through the agent id,
  `usage` attach to the exact decision even with parallel spawns, including
  held and allow decisions (no `rewrite_honored` claim for those), and
  paused decisions (`outcome: baseline`): before
  2026-10-19 the linker treated `baseline` as a cost record and skipped it, so
  no baseline spawn had an end record. Lines written before this field
  fall back to the session heuristic.
- **One spawn, two harnesses (all harnesses).** Cursor runs the Claude Code
  hooks in `~/.claude/settings.json` when its third-party configs are on
  ([Cursor docs](https://cursor.com/docs/reference/third-party-hooks)), so one
  Cursor spawn reaches both the cursor hook and the claude-code hook. Each
  harness declares `PayloadMarkers` (top-level keys only it sends; Cursor:
  `cursor_version`, `conversation_id`, `generation_id`, `workspace_roots`), and
  the shared hook, honor, usage and end runners leave a payload carrying
  another harness's marker to that harness's own hook: allowed unchanged,
  nothing recorded, one stderr line. Before 2026-10-19 the copy was routed and
  logged as a claude-code decision with Cursor's `inherit` and lowercase agent
  types: all 79 claude-code decisions labelled `agent_type: custom` in the
  operator's 30-day log were such copies (each within 3 s of a cursor decision;
  all 33 with a tool-call id shared it). Not verified on a live Cursor build:
  that the copy carries at least one marker. It is the native Cursor input, and
  the logged copies match it.
- **Custom agent types on Claude Code.** A real custom type (project or user
  `.claude/agents/<name>.md`, or a plugin agent `plugin:name`) still logs an
  unknown baseline unless the call names a model: the payload carries only the
  type name, and the model its definition pins (or `inherit`) is in a file the
  hook does not read. Reading it is option 2 of
  [subagent-type-signal.md](../design/subagent-type-signal.md), held back
  until it is measured. Built-in pinned types (`claude-code-guide`,
  `statusline-setup`) ship no definition on disk, so they stay `unknown` too.
- **Other harnesses.** cursor and codex expose `tool_use_id` on decisions
  (documented in their hook payloads). Their end hooks (see "Child end" below)
  join on it when the end payload repeats the id.
- **codex current model.** A `spawn_agent` call without `model` runs on the
  parent's current model: 22 of 24 such spawns in the operator's rollouts
  (2026-10-12; the other mismatches were Downshift's own rewrites). The
  adapter reads the last `turn_context.payload.model` from the tail of
  `transcript_path`. `gpt-6.1-sol` is registered for identity and tier and has
  list prices since #190 (2026-10-19), so cost telemetry can price it once a
  token source exists (Codex has none today). `gpt-reserve` is not in the catalog yet, so they
  still log as `unknown` with `requested_model_raw` set.
- **antigravity current model.** `Subagents[].Model` arrives in the payload
  (2026-10-09 run asked for `pro`) but was never exposed to telemetry; it is
  now, for the subagent whose decision is recorded (the last with a prompt).
  The documented top-level `modelName` is not read until a real payload
  confirms it. The App 2.38 hooks page (2026-12-07) lists no `Model` per
  subagent, so the 2026-10-09 payload shape is not assumed for current builds.
- **cursor current model.** In 144 captured Task payloads (2026-10-09/10) the
  top-level `model` was always empty; the subagent `model` was a real id,
  `inherit` (28) or absent (30). With `model_id` on the payload, `inherit` is
  resolved like a missing `tool_input.model` and logged as that parent id. On
  Cursor 3.27.12 (2026-10-24) Task `preToolUse` often omits `model_id`; when
  `transcript_path` is present the adapter reads the Claude-shaped parent JSONL
  (last assistant `message.model`, or the model on the line that carries this
  `tool_use_id`), bounded wait as Claude Code. Without payload model fields or
  a readable transcript, baseline stays `unknown`.
- **Unrecognised models (all harnesses).** When the requested model is
  non-empty but not in the catalog, the shared runner records it in
  `requested_model_raw` if it looks like a model id (64 chars,
  `[A-Za-z0-9._:/-]`), else `invalid`.

## What each harness exposes for session discovery (2026-10-11/12)

Findings from the official docs plus local read-only inspection. Rows say what a
hook or local source can tell Downshift; anything not listed was not found.
`SessionFromCatalog` (HarnessCapabilities) is on only where the payload sends no
session list and every session accepts the catalog `session_candidates` names
(Claude Code family aliases). A list from the payload or discovery wins.

| harness | current model in hook | available models | quota | session-start hook | SessionFromCatalog |
|---|---|---|---|---|---|
| claude-code | `SessionStart.model` (optional); the Agent `tool_input.model` when the parent set it; `PostToolUse.tool_response.resolvedModel` | Listed by the CLI itself (SDK `initialize`), subscriptions included; `availableModels`/`deniedModels` exist only in managed settings; the Models API needs `ANTHROPIC_API_KEY` | statusline `rate_limits.five_hour` / `seven_day` (global, Pro/Max only, after the first response); not per model | `SessionStart` (add context, `CLAUDE_ENV_FILE`) | yes |
| codex | `model` on every payload; effort only if the parent put `reasoning_effort` in `spawn_agent` | `models_cache.json` (offline; `hide` means not shown in the picker, not unusable); app-server `model/list` is experimental | per meter (`codex`, `premium`), never per model | `SessionStart` can only add context | no |
| cursor | `model`, `model_id`, `model_params`; `transcript_path` on `preToolUse` (3.27+); `subagent_model` on `subagentStart` (observe only, no rewrite) | `cursor-agent models` (text, needs login; failed here with "Authentication required"); Cloud `/v1/models` needs an API key | Cursor Models vs Other Models pools, UI/dashboard only; CLI `/usage` is interactive | `sessionStart` (env reaches later hooks; not for cloud agents) | no |
| antigravity | `modelName` (parent) and `conversationId`; the adapter does not read them yet | `agy --output-format json models` (parent picker); no alias-to-model or pool mapping | `agy -p /usage --output-format json` per account, group and window; not tied to an alias | none (Pre/PostToolUse, Pre/PostInvocation, Stop) | no |
| kirocrew | none in the payload; `session_id` maps to `~/.kiro/sessions/cli/<id>.json` (`agent_name`, `model_id`, undocumented) | `kiro-cli chat --list-models --format json` (10 models plus `auto`, with `rate_multiplier`) | no supported non-interactive credit source | `agentSpawn` (renamed `SessionStart` in V3); stdout goes to the agent context; any non-zero exit blocks | no |

Parent model on the decision event: the shared runner writes `parent_model` and
`parent_model_source` on every decision whose adapter exposes the optional
`ParentModelIdentifier` method, also when the call names its own model. Data
only; routing never reads it. Absent when unknown.

| harness | `parent_model` | `parent_model_source` |
|---|---|---|
| claude-code | yes | `mod` (agent.spawn), else `transcript` (assistant line of this call, bounded read) |
| codex | yes | `payload` (`model`), else `transcript` (rollout `turn_context`) |
| cursor | yes | `payload` (`model_id`, `model`), else `transcript` |
| kirocrew, antigravity, opencode, grok | no | the payload carries no parent model the adapter reads |

Consequences: Claude Code is the only harness where the catalog candidates are
safe (restored 2026-10-27 after PR #570 removed the inferred ladder and left
every Claude Code spawn unknown); every other harness needs a real list (hook payload, discovery cache or
the operator file). Quota stays `unknown` everywhere except through the Claude
Code statusline bridge and operator imports. Re-verify per release.

Claude Code quota routing needs the statusline, which the Claude Desktop app does not run; `downshift doctor` warns when there is no snapshot and the desktop app is installed.

## Child end (N5, 2026-10-13)

One shared recorder (`internal/childend`) writes `resolved`, `child_ended` and
`usage` for any harness from a `hookport.ChildEnd`. An adapter only parses its
payload (`ParseChildEnd`); the CLI entry is `downshift end <harness>`, and
`setup` wires it from `HarnessCapabilities.ChildEndEvent`. `downshift report`
and `downshift doctor` print, per harness, whether completion is measurable
(an end event is declared and at least one end record has been seen; a launch is
not an end). Claude Code keeps `claude-code-post-tool-use` and
`claude-code-subagent-stop` as aliases of the same runner.

| harness | `ChildEndEvent` | `UsageSource` | status |
|---|---|---|---|
| claude-code | `SubagentStop` (launch and failure also on `PostToolUse` / `PostToolUseFailure`) | transcript (`agent_transcript_path`) | verified 2026-10-06 (launch payload, SubagentStop transcript); failure payload still GAP-CHILD-FAILURE |
| codex | `PostToolUse` for `spawn_agent` | **none** (`UsageSource: none`): end and status are recorded, cost is not. A parser for the rollout `token_count` exists but stays off until a real payload proves `transcript_path` is the child's rollout | **unverified: needs a real payload.** `tool_response.status` / `model` are assumed names; the `token_count` usage shape is from the Codex rollout format, not from a captured hook. A spawn that reports no status is a launch: it records `launched`, reads no usage and does not make completion measurable. `transcript_path` is the parent rollout, so until a real payload shows a child-scoped rollout the tokens may be the parent thread's. |
| cursor | `subagentStop` | none (no usage field is read) | **verified on 3.27.12 (2026-10-24):** `subagentStop` carries `status`, `session_id`, and `subagent_id` (matches Task `tool_use_id`; no `tool_call_id`). PreToolUse on the same build sends `session_id` and `tool_use_id` but leaves `model`, `model_id`, and `tool_input.model` empty, so routing baseline stays unknown and R9 may hold. No executed child model field is read. |
| antigravity | none | none | no documented subagent-end payload. PostToolUse gets the tool call, `stepIdx` and `error`, not the output (vendor hooks page, 2026-12-07). Nothing recorded. |
| kirocrew | none | none | PostToolUse `tool_response` not confirmed (see the maintainer's private research notes). Nothing recorded. |
| opencode | `child_done` (observation envelope the plugin forwards) | payload (`UsageSource: payload`): the bridge sums `session.step.ended` token counts per child and sends them on `child_done`. Nothing is priced. | Live-verified on OpenCode 2.2.5 and 2.4.3: the envelope, the honored chain, the end record and the usage record all linked to the decision. The honor reader reports a resolved model only from the arrival-ordered switch chain; a batch without it records nothing. |

Where `ChildEndEvent` is empty, `downshift end <harness>` exits 0, records nothing
and says so on stderr.

**Claude Code transcript limits (measured 2026-11-16).** `SubagentStop` can fire
before Claude Code appends the child's last assistant message(s) to
`agent_transcript_path`: 211 of 279 recorded children were short by exactly
their last one or two messages, and the file changed 17 to 90 ms after the hook
had recorded. The hook now re-reads the transcript while it grows and stops once
its size has been unchanged for 250 ms, or after 1 s in total (fail open: the
last good read is recorded; an unreadable or oversized transcript is not waited
on). Output tokens stay a lower bound: a message whose final row (the one with
`stop_reason`) is never written keeps a mid-stream output count (10 of 7,890
messages in 300 transcripts). The Agent tool's `PostToolUse` for a finished
foreground child carries `tool_response.usage` and `totalTokens`, but both
describe the child's last API call only, not its total, so they are not
recorded; the child is priced once, from its transcript.

## Child-end line (U2, 2026-10-13)

`HarnessCapabilities.CanShowChildLine` says whether the hook protocol can show
one line when a subagent ends. Claude Code: true (`systemMessage` on
PostToolUse and SubagentStop), pending a live check. cursor, codex, antigravity,
kirocrew, opencode: false; the line is still computed by `telemetry.ChildEndLine` (by the
shared recorder, for every harness) and no adapter prints it. `DOWNSHIFT_QUIET=1` turns it off. See
[session-models.md](session-models.md#what-downshift-shows-while-it-works).

## Subagent type hint (`AgentTypeHints`)

`HarnessCapabilities.AgentTypeHints` maps a subagent type, exactly as the harness
sends it, to a tier. `core.RouteAgent` uses it only to fill doubt: the text read
must be unconfident, with no risk signal, no NB or semantic lift and no COMPLEX
read, the current model must be known, and the hint is capped at that model's
tier (no upshift). Reason code `AGENT_TYPE_HINT`. Every harness computes it the
same way; the table is data.

| harness | type field read | hints | status |
|---|---|---|---|
| claude-code | `tool_input.subagent_type` | `Explore` small, `Plan` mid | from the built-in types' documented jobs; pinned built-ins carry none |
| cursor | `tool_input.subagent_type` | none | field read, no stable names observed yet (lowercase `explore` seen); add only from evidence |
| codex | `tool_input.agent_type` | none | field read (seen in spawn inputs); no hint names until evidence |
| antigravity | `TypeName` (`typeName`, `subagent_type`) | `research` small, `downshift-economy` small, `downshift-strong` frontier | built-in/custom spawn types mapped when model is inherited (`inherit` or empty) |
| kirocrew, opencode | not read | none | no type field in the adapter payload |

## Agent default tier (`default_tier`)

Each squad agent (`agents/*.md`) declares `default_tier: small|mid|frontier` in its frontmatter; the files are
embedded in the binary (`internal/routing/agenttier`). A `downshift:<agent>` spawn that names **no model** runs on
that tier instead of inheriting the session model (verdict `agent_default`, reason code `AGENT_DEFAULT_TIER`).
It only moves down from the inherited model. A named model, a declared profile or rule, and the project tier floor
win; a `[tier=...]` hint still only moves down and never lands above the default. An unknown agent type, or one
outside the `downshift:` scope, behaves as before. Every harness computes it in the shared decider and records the
reason code; the harness column says who can write it.

The agent type is exposed by the adapter; the tier is resolved in the shared decider (`gatherInput`). The prefix of
the squad's type is data (`HarnessCapabilities.SquadAgentPrefix`).

| harness | agent type read | squad type | named-model fact | applies it | only computes |
|---|---|---|---|---|---|
| claude-code | `subagent_type` | `downshift:<agent>` | Task or payload model, definition pin, subagent env | yes (rewrites `model`) | |
| cursor | `subagent_type` | bare name | `tool_input.model` empty or `inherit` | yes (rewrites `model`) | |
| codex | `agent_type` | bare name | `tool_input.model` empty | yes (rewrites `model`) | |
| antigravity | `TypeName` (`typeName`, `subagent_type`) | bare name | `Model` empty or `inherit` | yes (rewrites `Model`) | |
| kirocrew, opencode | none in the payload | n/a | n/a | | not reached: use the `[tier=small]` hint |

A harness whose protocol cannot write the model still gets the decision and the `AGENT_DEFAULT_TIER` reason code
from the shared decider (tested over `core.AllHarnessCaps()`). A harness that sends no agent type gets the benefit
only through the orchestrator's `[tier=small]` prompt hint and the MCP tools: `providers` and the `playbook` list
name each squad agent's default tier (agent and tier only, no model ids), so the orchestrator of any harness can choose
by it. `routing.agent_default_tier: false` in the policy turns the automatic step off.

### Pinned above the default

When a spawn names a model whose tier is above its agent's default (a `coder` pinned to frontier), Downshift
changes nothing and tells the orchestrator once: "downshift: coder defaults to mid; you pinned frontier. It runs as
pinned." The decider computes it for every harness and records the reason code `ABOVE_AGENT_DEFAULT` (no task
text). The note itself is returned only where `HarnessCapabilities.CanReturnNote` is true: the PreToolUse answer
can carry text the model reads.

| harness | note returned to the orchestrator | reason code |
|---|---|---|
| claude-code | yes (`additionalContext`, probed on 2.1.316) | yes |
| cursor, codex | no (not verified) | yes |
| kirocrew, antigravity, opencode | no | no: the payload carries no agent type |

### Large context

When the orchestrator's context is over `DOWNSHIFT_CONTEXT_PEAK_THRESHOLD` (default 200000 tokens, a heuristic)
at a spawn, the shared hook runner adds a note suggesting delegation, once per session for each threshold step the
context reaches. When a subagent's largest turn read more than the threshold, the child-end line gains a note
suggesting the next such task be split. `DOWNSHIFT_CONTEXT_PEAK_NUDGE=0` turns both off. The size comes from the
adapter (optional `ContextTokens`, `ChildEnd.PeakContextTokens`); the policy is shared.

The note travels on the event each harness can answer with text: the spawn itself, or the event named by
`HookContextCaps.ContextNoteEvent`; on such a harness a spawn does not use up the step. Where neither exists, the spawn
that reaches a new step carries the reason code `CONTEXT_PEAK` on its decision event (no size, text or path), which
`downshift session --why` explains for the latest spawn and `downshift stats --export` counts. A spawn made by a
subagent is skipped: the transcript the hook gets is not its own. A subagent's note comes once, at the stop where its
peak first passes the threshold.

| harness | orchestrator context read from | orchestrator note | reason code | subagent note |
|---|---|---|---|---|
| claude-code | main transcript, after its latest compaction | yes (`additionalContext` on the spawn's PreToolUse answer) | no: the note is shown | yes, in the child-end `systemMessage` (shown to the developer) |
| antigravity | `transcriptPath`, latest `PLANNER_RESPONSE` | yes (`PreInvocation` `injectSteps[].systemMessage.systemMessage`, before the next model call; no spawn needed) | no: the note is shown | none: no child-end hook is known |
| codex | the rollout in `transcript_path`, latest `last_token_usage.input_tokens` | none (`CanReturnNote` is false: not probed) | yes | none: the child's rollout is not proven to be the one its end hook names |
| cursor, kiro, kirocrew, opencode | not read: the payload gives no context size or transcript Downshift can read | none | no | none |

The agent panel (`downshift panel`) shows each agent's peak context where the roster reads it: Codex from the child
rollout's `token_count` events (largest `last_token_usage.input_tokens`, cached tokens already included), and Antigravity
from each child's `transcript.jsonl` (`PLANNER_RESPONSE` `input_tokens + cache_read_tokens`). Agents
without a measured peak show none, never a zero.

### Compaction capsule

After a compaction, the session gets back the list of its outputs still stored in CCR (id, program, size, exit,
age) and how to retrieve them (`internal/capsule`, `CapsuleAfterCompaction`).

| harness | capsule |
|---|---|
| claude-code | automatic: SessionStart `additionalContext` for source `compact` |
| codex, kiro, cursor, opencode, antigravity, kirocrew | `downshift capsule [--session <id>]`: no post-compaction event declared |

### Session note

Off by default (`"session_note": true` or `DOWNSHIFT_SESSION_NOTE=1`). Same rule as the capsule above, read from
`CapsuleAfterCompaction`: Claude Code gets the note by itself after a compaction, because it fires SessionStart with
source `compact`. Every other harness reads it with `downshift note` or `downshift capsule`. Codex, Kiro and OpenCode
document an event that could carry it ([spike](../spikes/precompaction-events.md)); none was tested live, so none is
declared. Checked by tests on the hook payload, not in a live compaction. Cursor and Antigravity export no conversation id
to the shell, so their shell hook adds `--session=<hash>` to a plain `downshift note` or `downshift capsule`
(`internal/shellwrap/own_session.go`); that rewrite is documented by both vendors and unverified live.

## Context budget (`downshift context-budget`, 2026-12-21)

Which files count is data per harness (`internal/core/context_files.go`), from the harness's documentation and the
paths `downshift setup` writes. A category with no known place prints `unknown` and is in no total.

| harness | instructions | rules | listings (skills, agents, commands) | home override |
|---|---|---|---|---|
| claude-code | `~/.claude/CLAUDE.md`; `CLAUDE.md`, `.claude/CLAUDE.md`, `CLAUDE.local.md` from the working directory and every directory above it; `@path` imports, four hops | `.claude/rules` in the same directories and `~/.claude/rules`, without `paths` | `.claude/` up to the repository root, `~/.claude`, enabled plugins; agents and commands in subdirectories too | `CLAUDE_CONFIG_DIR` |
| codex | `~/.codex` and each directory up to the repository root: `AGENTS.override.md`, else `AGENTS.md` | unknown | skills in `~/.codex/skills`; agents and commands unknown | `CODEX_HOME` |
| cursor | `AGENTS.md` up to the repository root | `.cursor/rules/*.mdc`: whole with `alwaysApply: true`; description only without `globs`; a plain `.md` is ignored | skills in `~/.cursor/skills`; agents and commands unknown | none known |
| antigravity | `AGENTS.md` and `GEMINI.md` in `~/.gemini`, `~/.gemini/config`, and in the workspace and its `.agents/` up to the repository root | `.md` files directly in `~/.gemini/config/rules`, `.agents/rules` and `.agent/rules`: whole with `trigger: always_on`, description only with `model_decision` | skills and agents in `~/.gemini/config`; commands unknown | none known |
| kiro, kirocrew | unknown | steering files with `inclusion: always` or no `inclusion` | skills in `~/.kiro/skills`; agents and commands unknown | none known |
| opencode | `~/.config/opencode/AGENTS.md`, `AGENTS.md` up to the repository root | unknown | skills in `~/.config/opencode/skills`; agents and commands unknown | none known |

## Spawn state (2026-10-19)

`switched` / `held` / `observed` is computed in `telemetry.SpawnStateOf` and
shown by the shared runner for every harness: one stderr line per spawn, plus
`live.json` for panels. No harness-specific code. Limits: the stderr line only
helps where the harness surfaces hook stderr (unverified per harness), and the
statusline segment needs a statusline bridge (Claude Code today). Details:
[spawn-state.md](spawn-state.md).

## Session view (U3, 2026-10-13)

`downshift session` (tree, `--why`, `--pause`) is shared code; what differs is
whether a harness gives it a session id. `HarnessCapabilities.SessionEnv` names
the variable a harness exports to commands run from it: Claude Code
`CLAUDE_CODE_SESSION_ID` (seen set in a Bash tool call on Claude Code 2.1.289)
and KiroCrew `KIRO_SESSION_ID` (set by the KiroCrew gateway for every agent
process, PR #559, 2026-10-25); Codex `CODEX_SESSION_ID` (the root session id the hook payload also carries, Codex 0.155 and later; its ShellEnv stays `CODEX_THREAD_ID`, which differs in Codex's child agents); Cursor and Antigravity declare none and
the command uses the latest session in the log. With only `CODEX_THREAD_ID` set, Codex's thread id is used. When the environment carries two different sessions (Codex started from a Claude Code shell), no session is picked: `session`, `watch` and `capsule` name the harnesses, ask for `--session` and exit 2. The hook payload carries a verified session id for Claude Code, Codex, and OpenCode, and `SessionIdentifier()` is also implemented on `cursor`, `kiro`, `kirocrew`, and `antigravity` (`conversationId`/`sessionId`/`session_id`, added in `v0.18.1`) so decisions group and pause when a payload supplies one (live multi-event session correlation outside Claude Code, Codex, and OpenCode remains unverified). KiroCrew's `SessionEnv` does let a
command run from the harness (the `downshift compactor`/`exec` shell wrap)
attribute its exec event to `kirocrew` instead of `unknown`, through
`envHarness()` reading `KIRO_SESSION_ID`; the tree grouping still needs a
hook-payload id it does not have. The `/downshift` slash command is Claude
Code only. See [session-view.md](../guides/session-view.md).

## Main-session mechanical work (`MainToolEvent`, 2026-11-03)

`downshift report` counts the read, search and shell calls the main session
makes itself, which a small-tier subagent could take, and how many ran on a
frontier model. One row per harness, never summed. A record holds the tool
name, a category code (`read`, `search`, `shell`, `edit`, `other`), the hashed
session id and the harness (the session model's tier is resolved when the report runs, from the session's latest decision parent model, never per call); no command, path, pattern or prompt. A call with
an `agent_id` came from a subagent and is not recorded. The log is
`main-work.jsonl`, rotated like the event log.

The capability is data: `HarnessCapabilities.MainToolEvent` (the hook event that
reports each main-session tool call) and `MainToolCategories` (tool name to
category). An empty `MainToolEvent` means the row reads "unobserved", not 0.

| Harness | Observed | Evidence |
|---|---|---|
| claude-code | yes, for the tools its `PostToolUse` hook matches | `PostToolUse` carries `tool_name`; a top-level `agent_id` (with `agent_type`) marks a call made inside a subagent, as the Claude Code hooks reference documents for common hook input; the same `agent_id` field is what the SubagentStop hook reads here. Not yet confirmed from a live PostToolUse capture on this machine (the capture run was refused by the permission classifier), so a transcript path under a `subagents/` directory is also treated as a subagent call. Setup and the plugin wire the `Bash`, `Read|Grep|Glob`, `WebFetch|mcp__.*`, and `Skill` matchers, so read, search and shell calls are counted alongside `WebFetch`/`mcp__*` post-run compaction and `Skill` adoption telemetry (an install made before `v0.18.1` needs `downshift setup` or plugin update for the newer matchers). Read and search results are not measured by the context sensor. |
| kiro | yes, for `execute_bash`, `read_file`, `grep_search` and `file_search` | `kiro.HandlePostToolUse` (`v0.18.1`) wired via `setup` on `PostToolUse` (`execute_bash`, `read_file\|grep_search\|file_search`); live PostToolUse payload capture pending |
| cursor | no | no per-tool event wired (`preToolUse` is Task and Shell only, for routing) |
| codex | no | `PostToolUse` is wired for spawns only |
| kirocrew | no | `postToolUse` is wired for `spawn_run` only |
| antigravity | no | only `invoke_subagent` is hooked |
| opencode | no | the bridge forwards spawn intent, retries, shell commands and `child_done` only; no per-tool event |

Read result size (2026-11-06, #892, measure only): a `read` record also holds
`result_bytes_bucket`, the size class of the result (`<1K`, `1-4K`, `4-20K`,
`20-100K`, `>100K`; 1K = 1024 bytes), computed in `internal/mainwork` from a
byte length the adapter exposes. The exact byte count is stored too (`result_bytes`, a number); no content or path is, and
the hook emits nothing to the harness. Claude Code: yes, the length of the
string values in `tool_response` (Read's response shape is not documented; any
nesting is walked). Cursor, Codex, KiroCrew, Antigravity, OpenCode: no, they
send no per-tool event, so nothing is recorded. `downshift report` prints the
share of Read results and of Read bytes per class (`read_result_buckets` and
`read_result_bytes` in the JSON summary).

## Console or plain output per harness

A read-only command run by a person in a terminal opens the console; every
machine call stays plain ([cli.md](cli.md#read-only-commands-open-in-the-console)).
An agent's shell is usually not a terminal, so it gets plain text through the
TTY rule. When a harness runs commands in a pseudo-terminal, only a known
agent variable keeps it plain. The variables are data in
`HarnessCapabilities` (`ShellEnv`, `SessionEnv`, `AgentEnv`), declared only
when a source confirms them.

| Harness | Variable that keeps its agent shell plain | Gap |
|---|---|---|
| claude-code | `CLAUDE_CODE_SESSION_ID` | none known |
| codex | `CODEX_THREAD_ID`, `CODEX_SESSION_ID` | none known |
| kirocrew | `KIRO_SESSION_ID` | none known |
| opencode | `OPENCODE_SESSION_ID`, `OPENCODE` | none known |
| cursor | none verified | if its agent terminal is a pseudo-terminal, a read-only command opens the console |
| antigravity | none verified | same as cursor |

Where a gap is listed, the worst case is a read-only screen (commands that
write never open the console). Set `DOWNSHIFT_PLAIN=1` in that harness's agent
environment, or pass `--plain`, to force plain text.

## Mods

Downshift bundles no Claude Code mods: the vendored ones were removed on 2026-10-29. A mod is code Claude Code runs in its own process, so it exists only where mods load; the other harnesses have no mod system.

### Agents band and pane outside Claude Code (`downshift panel`, 2026-12-15)

Owner decision: Codex only, changed 2026-12-23: Claude Code also has `downshift panel`, for places where its mod may not draw (Antigravity has a reader too). The figures, rules and copy are the `downshift-agents` mod's, in `internal/agentpanel`; a harness needs a reader for its own subagent and plan logs.

| Harness | Terminal (`downshift panel`) | App tab (`downshift mcp serve`) | Browser (`downshift panel --web`) | Its own |
| --- | --- | --- | --- | --- |
| Claude Code | fallback where its mod does not draw; no task list | none | fallback, same reader | the `downshift-agents` mod, inside Claude Code |
| Codex | agents and plan from `$CODEX_HOME/sessions` rollouts | desktop app, no configuration | yes | none |
| Antigravity | agents from brain transcripts; no task list | none | yes | none |
| Cursor, Kiro, KiroCrew, OpenCode | none | none | none | none; `downshift session` and `report` still show their figures |

One screen: the figures and copy are built in `internal/agentpanel`, the tab and the browser draw the same page, and a harness adds only its reader. The tab and the browser page run the pane's own code: `web/panel` bundles the mod into `cmd/downshift/panel_tab.gen.js` (`make panel-web`, bun 1.3.14; CI and a Go test fail when it is out of date). Codex and Antigravity log no tool-call id, so their rows show no ⇄ or reason. The drawings are `data:` images; that the Codex app allows them in a tab was not tested. The tab takes the background colour the app names (MCP Apps `--color-background-primary`), else its own; the browser page follows the system's light or dark mode. The browser page was opened in T3 Code 0.1.17 on macOS on 2026-12-23, an app with a built-in browser: drawings, animation, refresh, buttons and both modes worked, with a Claude Code conversation. The terminal panel was not tested there. T3 Code archives a finished Codex thread, and the Codex reader lists only `sessions`, not `archived_sessions`, so such a thread is not found.

The Codex tab was opened in the desktop app 26.1215 on macOS on 2026-12-22; Windows was not tested. It names its conversation in each call, so the tab shows that one and not the latest. It does not open by itself when a subagent starts, and setup cannot pin it: the pins are private state of the app, which Downshift does not write. The app orders the shortcuts by the tabs opened in the last 7 days, unless the user chose them with Customize. A Codex plugin would not change that: the app highlights a new plugin only when it was installed from its own screen. With a fake local model endpoint, neither the CLI 0.163.0 nor the app's engine 0.179.0 put the `panel` tool in the model request.

### Advisor calls (`discover`, 2026-12-15)

Claude Code's `/advisor` lets the main model consult a stronger model; the provider reports each call in `usage.iterations[]` (type `advisor_message`, with its model), outside the message totals. `downshift discover` counts them for Claude Code. Codex has no advisor; the other harnesses' transcripts are not read by `discover`. A subagent can call the advisor too (probe, Claude Code 2.1.328: one Opus call re-read 58,468 input tokens uncached). Its SubagentStop usage record carries those calls in `advisor` (model, calls, tokens), apart from the child's own token fields, and the child-end line names them. The routing view (`report`, `stats`) counts them in the spawn's billable tokens, never as below the session model, weighs them at the advisor's tier on both sides of the quota estimate, and notes the calls under the routing table.

### Cut output read back (`discover`, 2026-12-17)

`downshift discover` counts the shell calls that bring cut output back without `downshift retrieve`, per harness whose transcripts it reads (Claude Code and Codex): the same command, before its first pipe, run again within 30 minutes of a cut with no file edit in between (Claude Code `Edit`, `Write`, `MultiEdit`, `NotebookEdit`; Codex `apply_patch`) and not cut again, and any command naming a CCR store file. Text output: "Cut output read back without retrieve"; `--json`: `reopen` (`reruns`, `rerun_bytes`, `store_reads`, `store_read_bytes`). Only Claude Code nets the reruns at hook time; on the other harnesses this count is the measure.

## Agent triggers in always-loaded instructions (`setup`, 2026-11-04)

`downshift setup` writes the agent triggers (`downshift full power`, `downshift shift <squad>`) into the instructions each harness loads every session, so the phrase works without the `downshift-orchestrator` skill being opened. Details: [install.md](../guides/install.md#agent-triggers-every-harness-with-an-instructions-file).

| Harness | Where | Status |
|---|---|---|
| Claude Code | `~/.claude/CLAUDE.md`, marked block `downshift:agents` | Written by setup |
| Codex | `~/.codex/AGENTS.md`, after the compact steering | Written by setup; an `AGENTS.override.md` wins and hides it |
| Antigravity | `~/.gemini/AGENTS.md`, after the compact steering | Written by setup |
| OpenCode | `~/.config/opencode/AGENTS.md`, after the compact steering | Written by setup |
| KiroCrew | workspace steering file `downshift-compact.md` | Written by setup |
| Grok Build (formerly Cursor) | none: no global instructions file setup can write | Gap: copy the asset into a project rule or User Rules by hand |
| Claude Desktop Chat | none: MCP host only | Not applicable |

Unverified: a new session in each real harness picking up the text.

## Answer when nothing is rewritten (2026-10-19)

An allow on an unchanged spawn can override the user's own ask rules, so the shared
runner answers neutrally where the host permits it (PR #192) and with the host's
required decision where it does not.

| Harness | Unchanged spawn | Why |
|---|---|---|
| claude-code, codex | neutral `{}` | `permissionDecision` is optional; `updatedInput` is only accepted together with `allow`, so `allow` is emitted only with a rewrite. Pinned by `TestHarnessConformance` ("unchanged spawn must emit no permissionDecision"). |
| antigravity | `{"decision":"allow"}` | The vendor summary lists `decision` as **required** output (allow, deny, ask, force_ask, deny_unless_prior_grant) (maintainer research notes, not public). A neutral object would be a missing required field. Not changed. |
| cursor | `{"permission":"allow"}` | The vendor summary documents `permission` allow/deny and says an invalid response blocks the action; it does not say the field is optional, and no capture of a neutral `{}` exists. Not changed. |
| opencode | `{"v":1,"action":"allow",...}` | The envelope's `action` is required by the plugin wire contract. |
| kirocrew | empty stdout, exit 0 | exit-code contract. |

Whether cursor or antigravity treat an explicit allow as overriding a user prompt
rule has **not** been verified on a live build (no Cursor or Antigravity session was
driven). To change either, first capture how the host treats `{}` for a spawn it has
a rule for, then add the harness to the neutral set and extend the conformance
decoders. Until then the safe answer is the documented one.

## Shell command rewrite: `downshift compact` (on by default, 2026-10-19)

CCR (on by default; `DOWNSHIFT_CCR=0` turns it off; `"ccr": false` keeps only failed runs) stores the raw output of a compacted command and adds `downshift retrieve <id>`. Both are plain commands, so CCR works in every harness, hooked or not; the MCP tool `retrieve` is the same read. See [ccr.md](../guides/ccr.md). Reads of cut output by other roads are subtracted too ([ccr.md](../guides/ccr.md#bytes-read-back-are-subtracted)): Claude Code nets a bare rerun of the cut command and a read of the store file with the exact bytes after the run; every other harness nets a store read before it runs, charged the whole stored file, and cannot net a bare rerun (its hook sees neither the result nor the file edits) (it is not charged); `downshift discover` counts it from the transcripts it reads.

On by default on Claude Code: the plugin registers the `Bash` PreToolUse hook. Set
`"exec": false` in the Downshift config or `DOWNSHIFT_EXEC=0` to turn it off. The decision is
shared (`internal/execwrap.Decide` plus `decide` in `internal/shellwrap`): the command must start with one of the families below, contain no
shell metacharacter (or match one of the compound shapes below, only on a harness whose `ShellDialect` is `posix`), not already start with `downshift`, and be rewritten to the
running binary's absolute path (single-quoted in the command, no PATH lookup).
No Bash allow rule is needed. The rewrite is skipped when a deny or ask rule
matches the command, or when the settings cannot be read, and never when
`"exec": false` or `DOWNSHIFT_EXEC=0` is set. The harness fact is
`HarnessCapabilities.CanRewriteShellCommand`. An adapter takes part by
exposing `ShellCommand()` and `ShellRewrite()`.

**Accepted families.** `FamilyOf` in `internal/execwrap/policy*.go` decides. The
first words must match one of these forms (the inventory below is checked against the code by `internal/execwrap/families_inventory_test.go`; the policy files decide the exact flags and subcommands); words after them are passed on as
written. The family name is the only command fact telemetry keeps.

| family | command forms | behaviour |
|---|---|---|
| `go-test` | `go test` | compresses |
| `pytest` | `pytest`, and through `poetry run`, `uv run` or `pdm run` with no runner option (so do `ruff`, `mypy`, `black`, `pyright`, `pylint` and `bandit`, with their own refusals) | compresses |
| `cargo-test` | `cargo test` | compresses |
| `flutter-test` | `flutter test` | compresses |
| `dart-test` | `dart test` | compresses |
| `flutter-build` | `flutter build` | passes through |
| `flutter-run` | `flutter run` (never wrapped: it runs the app until stopped) | passes through |
| `flutter-analyze` | `flutter analyze` | passes through |
| `flutter-pub` | `flutter pub` | passes through |
| `flutter-doctor` | `flutter doctor` | passes through |
| `flutter-clean` | `flutter clean` | passes through |
| `flutter-devices` | `flutter devices` | passes through |
| `dart-run` | `dart run` | passes through |
| `dart-analyze` | `dart analyze` | passes through |
| `dart-pub` | `dart pub` | passes through |
| `dart-format` | `dart format` | passes through |
| `dart-compile` | `dart compile` | passes through |
| `dart-fix` | `dart fix` | passes through |
| `gradle` | `gradle`, `gradlew`, `./gradlew` with the allowlisted tasks (build, check, test, assemble, lint, ...) | compresses |
| `maven` | `mvn`, `mvnw`, `./mvnw`, `mvnd` with compile, test-compile, test, verify, package, install or clean (flags `-B`, `-q`, `-o`, `-DskipTests`, `-DskipITs` in any position) | compresses |
| `phpunit` | `phpunit`, `vendor/bin/phpunit`, `./vendor/bin/phpunit`, `php vendor/bin/phpunit`, `php ./vendor/bin/phpunit`, and the same forms of `paratest` (its green run folds to `ParaTest: PASS`) | compresses |
| `composer` | `composer` (`install` and the read-only subcommands; `update` and `require` are not wrapped): an install drops each package's `Locking`, `Downloading` and `Installing ... Extracting archive` row, the progress bars and the fixed progress lines, and closes with `composer: N locked, N downloaded, N installed`; warnings, upgrades, removals, scripts and every unknown line stay; stderr is read (composer prints there); a failed run stays raw | compresses |
| `artisan` | `php artisan <command>` | compresses |
| `phpstan` | `phpstan`, `phpstan analyse`; `--generate-baseline`, `--watch`, `--fix`, `--pro` and other subcommands refused (clean run only) | compresses |
| `psalm` | `psalm` | passes through |
| `ecs` | `ecs check`, `vendor/bin/ecs check`, `php vendor/bin/ecs check` (clean run only; any finding keeps the diff raw); `--fix` refused | compresses |
| `gt-log` | `gt log`, `gt log --stack`/`--reverse`/`--all` (Graphite stack graph; rails-only lines fold, every branch and commit line stays); other `gt log` forms and every `gt` write command are not wrapped | compresses |
| `diff` | `diff a b` (runs as `diff -U0`), `diff -u a b`, `diff -ru dirA dirB` (also `-N`, `-w`, `-b`, `-B`, `-i`, `-a` and their long forms); exit 1 (the files differ) compacts and is returned as 1, exit 2 stays raw; context, side-by-side, `-U N`, stdin and `--from-file` forms are not wrapped | compresses |
| `pnpm-list` | `pnpm list`, `pnpm ls` (`--depth N`, `--prod`/`-P`, `--dev`/`-D`, `--no-optional`, `-r`, package names); each direct dependency stays with its version and its own tree becomes a ` (+N)` child count; `--json`, `--parseable`, `--long` and `pnpm ll` are not wrapped | compresses |
| `bun-pm-ls` | `bun pm ls`, `bun pm list`, either with `--all`; the header stays as printed, the tree drawing becomes two spaces per level and a run of two or more childless packages of one scope shares a line as `@scope/{a@1,b@2}`; every package and version stays, so no marker. Any other line (a warning, a nested scope group) keeps the tree raw; package names, `--json` and every other option are not wrapped, nor is `bun list`. A pipe filter after it is refused | compresses |
| `brew-outdated` | `brew outdated` with `-v`/`--verbose`, `-q`/`--quiet`, `--formula(e)`, `--cask(s)`, `-g`/`--greedy`, `--greedy-latest`, `--greedy-auto-updates` and names; `--json`, `--fetch-HEAD`, `-d` and every other option are refused. Each `name (installed) < latest` row (`!=` for a cask) becomes `name installed<latest`; a pinned row or one with several installed versions stays as printed, so no marker. Off a terminal, without `--verbose`, brew prints names only and the list stays raw. A pipe filter after it is refused | compresses |
| `pnpm-outdated` | `pnpm outdated` (`-r`, `-D`/`--dev`, `-P`/`--prod`, `--no-optional`, `--compatible`, `--long`, package names); the box borders go and each row prints as its cells two spaces apart; every package, version and column stays. pnpm exits 1 when a package is outdated, and that run is compacted too. `--json`, `--format` and every other option are not wrapped | compresses |
| `pnpm-audit` | `pnpm audit` (`--audit-level low\|moderate\|high\|critical`, `-D`/`--dev`, `-P`/`--prod`, `--no-optional`, `--ignore-registry-errors`); each advisory box becomes one line (`severity package: title \| vulnerable R \| patched R \| paths P; P \| URL`); every advisory and field stays, an unknown field keeps its name, the totals stay. The exit-1 run with findings is compacted; a box that is not a severity-headed advisory keeps the report raw. `--fix` and `--json` are not wrapped | compresses |
| `bundle-install` | `bundle install` (`--jobs N`, `--retry N` with N in digits, `--local`, `--prefer-local`): each gem's `Fetching`, `Installing` and `Using` row and the resolution progress are dropped and counted (`bundle: N installed, M already present`); `Bundle complete!`, post-install messages, git-sourced gems and every unknown line stay. A failed run stays raw | compresses |
| `php-cs-fixer` | `php-cs-fixer` | passes through |
| `pint` | `pint` | passes through |
| `pest` | `pest` | passes through |
| `rector` | `rector` | passes through |
| `sail-test` | `sail test` | passes through |
| `sail-artisan` | `sail artisan <command>` | compresses |
| `vitest` | `vitest`, `npx vitest`, `pnpm exec vitest`, `yarn vitest`, `bunx vitest`; not `vitest watch`, `vitest dev`, `--watch` or `-w` | compresses |
| `jest` | `jest`, `npx jest`, `pnpm exec jest`, `yarn jest`, `bunx jest`; not `--watch` or `--watchAll` | compresses |
| `node-test` | `node --test [PATH...]` with bare path operands only (`--eval`, `--require`, `--watch`, `--test-reporter` and every other flag refused); also the TAP report of `npm test` that runs it. Passing results, their YAML blocks and `# Subtest:` lines are cut; every `not ok` block and the summary are kept verbatim | compresses |
| `playwright` | `playwright test`, `npx playwright test`, `pnpm exec playwright test`, `yarn playwright test`, `bunx playwright test` | compresses |
| `cypress` | `cypress run`, `npx cypress run`, `pnpm exec cypress run`, `yarn cypress run`, `bunx cypress run` | compresses |
| `tsc` | `tsc`, `npx tsc`, `pnpm exec tsc`, `yarn tsc`, `bunx tsc`; not `--watch` or `-w` | compresses |
| `next-build` | `next build`, `npx next build`, `pnpm exec next build` | compresses |
| `ng-build` | `ng build` (or `ng b`), bare, through `npx`, `pnpm exec`, `yarn` or `bunx`; `--watch` refused (spinner lines dropped; three or more lazy chunk rows fold into one count line with summed sizes; any warning, error or budget message keeps it raw) | compresses |
| `ng-test` | `ng test` (or `ng t`) with `--watch=false` or `--no-watch` only, through the same runners (Karma green run folds to its final progress line; a failed spec, WARN, ERROR or console LOG keeps it raw) | compresses |
| `vite-build` | `vite build`, `npx vite build`; a successful build folds the asset table (code bundles named, other files counted); a failed build keeps its diagnostic and drops the bundler's own stack frames (those in `node_modules`) | compresses |
| `vite-preview` | `vite preview` (never wrapped: it serves until stopped) | passes through |
| `turbo-run` | `turbo run` | compresses |
| `npm-install` | `npm install` | compresses |
| `npm-test` | `npm test` | compresses |
| `npm-build` | `npm build`, `npm run build`; compacted when the script runs `vite build` (as `vite-build`), raw otherwise | compresses |
| `pnpm-test` | `pnpm test` | compresses |
| `pnpm-build` | `pnpm build`, `pnpm run build`; compacted when the script runs `vite build` (as `vite-build`), raw otherwise | compresses |
| `yarn-test` | `yarn test` | compresses |
| `yarn-build` | `yarn build`, `yarn run build`; compacted when the script runs `vite build` (as `vite-build`), raw otherwise | compresses |
| `bun-test` | `bun test` | passes through |
| `bun-build` | `bun build` | passes through |
| `eslint` | `eslint`, `pnpm exec eslint`, `yarn eslint` | compresses |
| `prettier` | `prettier --check` or `-c`; `-l`/`--list-different` (bare paths, kept raw) | compresses |
| `biome` | `biome` | passes through |
| `mysql-query` | `mysql -e <one read statement>`, with connection and output options only (no `INTO`, no `EXPLAIN ANALYZE`, no second statement) | passes through |
| `redis-read` | `redis-cli <read-only command>` (and `valkey-cli`), never `--pipe` | passes through |
| `kubectl-get` | `kubectl get` (or `oc get`, OpenShift); `-w`, `--watch`, `--watch-only` refused (the plain `NAME READY STATUS RESTARTS AGE` pod table only). Once CCR stores the table, a pod table of 6 or more rows folds every Running pod with all containers ready, and every Completed pod, into one count per namespace (with how many restarted and the highest count). A pod that is not ready, in any other status, or restarted 5 or more times stays whole | compresses |
| `kubectl-describe` | `kubectl describe`, `oc describe` | passes through |
| `kubectl-logs` | `kubectl logs`, `oc logs`; not `-f`/`--follow` | compresses |
| `helm-list` | `helm list` | passes through |
| `helm-status` | `helm status` | passes through |
| `terraform-plan` | `terraform plan` | compresses |
| `terraform-fmt` | `terraform fmt` | passes through |
| `az-list` | `az list` | passes through |
| `az-show` | `az show` | passes through |
| `aws-describe` | `aws describe` | passes through |
| `aws-list` | `aws list` | passes through |
| `aws-get` | `aws get` | passes through |
| `aws-s3-ls` | `aws s3 ls` | passes through |
| `aws-s3-cp` | `aws s3 cp` (read-only forms only) | passes through |
| `aws-logs` | `aws logs`; not `tail --follow` | passes through |
| `docker-ps` | `docker ps` (the default table only; a row that is not a container row keeps the output raw). Once CCR stores the table, a table of 6 or more rows folds `Up` (healthy included) and `Exited (0)` containers into counts; a non-zero exit, unhealthy, starting, restarting, paused, created or dead container stays whole | compresses |
| `docker-logs` | `docker logs`; not `-f`/`--follow` | compresses |
| `docker-images` | `docker images` (the default table only) | compresses |
| `docker-build` | `docker build`; `--push`, `-o`/`--output`, `--secret`, `--ssh`, `--cache-to` and a URL context refused (classic builder transcript; any error, failure or warning line keeps it raw) | compresses |
| `argocd-list` | `argocd list` | passes through |
| `argocd-get` | `argocd get` | passes through |
| `argocd-diff` | `argocd diff` | passes through |
| `kustomize-build` | `kustomize build` | passes through |
| `az-pipelines` | `az pipelines <read form>` | compresses |
| `logcli` | `logcli`; not `query --tail`/`-t` | passes through |
| `sentry-cli` | `sentry-cli` | passes through |
| `grafana-cli` | `grafana-cli` | passes through |
| `datadog-ci` | `datadog-ci` | passes through |
| `git-status` | `git status`, `gt status` (Graphite pass-through) | compresses |
| `git-log` | `git log`. Once CCR stores the log, a default-format (or `--stat`) log and a one-line log keep their first 10 commits as `hash [refs] subject` (72 characters; a `--stat` block as `[N files +A -D]`) and count the rest. A `git log -p` keeps the same commit lines with the patch totals, then one `path +A -D` row per file (`binary`, `(new)`, `(deleted)`, `(renamed from OLD)`, `(mode changed)`; 12 per commit, the rest counted); every hunk comes back with `downshift retrieve`. A quoted (non-ASCII) or ambiguous `diff --git` header takes its name from the `+++`, `---` or `rename to` line, unquoted to UTF-8. The digest is refused, and the old fold stays, when a file's name cannot be established, a line before the first hunk is not a git extended header, a hunk does not hold the lines its `@@` header announces, or the log holds a combined diff (`diff --cc`) | compresses |
| `git-diff` | `git diff`, `gt diff` (Graphite pass-through). Once CCR stores it, a `git diff --stat` folds a directory of 3 or more files into `dir/ (N files, ~M changes)`; a root file, a rename and a path with a danger word keep their own row, and the summary line stays | compresses |
| `git-show` | `git show` | compresses |
| `git-branch` | `git branch` (padding, remote prefix headers; lossless) | compresses |
| `git-fetch` | `git fetch` (progress and hook noise cut; refs and errors kept) | compresses |
| `git-pull` | `git pull` (progress and hook noise cut; refs and errors kept) | compresses |
| `git-push` | `git push` (progress, hook banners and clean go test lines cut; refs, errors, failing tests and the hook summary kept) | compresses |
| `git-commit` | `git commit` (hook banners and clean go test lines cut; the commit line, errors, failing tests and the hook summary kept) | compresses |
| `git-add` | `git add` | passes through |
| `git-stash` | `git stash` (only `git stash list` output is recognised; every other stash form prints raw) | compresses |
| `git-remote` | `git remote -v` (matching fetch/push URLs folded; lossless) | compresses |
| `git-tag` | `git tag` | passes through |
| `git-config-read` | `git config --get`, `--get-all`, `--get-regexp`, `--list` (read flags only) | passes through |
| `git-ls-files` | `git ls-files` (plain path list form, indented directory tree; `-s`, `-u`, `-t`, `-v`, `-z`, `--format` stay `git-other`) | compresses |
| `git-other` | any other `git <subcommand>` not listed above | passes through |
| `gh-pr` | `gh pr view`, `gh pr checks`, `gh pr list` (one `#N state title (branch)` line per row; date dropped, titles over 80 characters cut unless they carry a danger word) | compresses |
| `gh-run` | `gh run list` (runs of one title and branch under one group line, one `state workflow #id elapsed` line per run; event and timestamp dropped except on a failed run; titles over 60 characters cut unless a run failed or they carry a danger word), `gh run view --log` | compresses |
| `gh-api` | `gh api ENDPOINT` with only `-H`/`--header`, `--hostname`, `--cache` or a GET method: the JSON document is pruned (`json_prune`: hypermedia `*_url` keys, `node_id`, `gravatar_id`, `_links`; arrays past 20 items counted); `--jq`, `--template`, `--include`, `--paginate`, fields and other methods pass through | compresses |
| `gh-issue` | `gh issue view`, `gh issue list` (one `#N state title [labels]` line per row; date dropped, titles cut as for `gh pr list`) | compresses |
| `gh-repo` | `gh repo`, `gh release view` | compresses |
| `gh-auth` | `gh auth` | passes through |
| `gh-search` | `gh search` | passes through |
| `go-build` | `go build` | compresses |
| `go-run` | `go run` | passes through |
| `go-install` | `go install` | passes through |
| `go-mod` | `go mod` | passes through |
| `go-generate` | `go generate` | passes through |
| `go-fmt` | `go fmt` | passes through |
| `go-vet` | `go vet` | passes through |
| `go-doc` | `go doc` | passes through |
| `go-version` | `go version` | passes through |
| `go-env` | `go env` | passes through |
| `go-list` | `go list` | passes through |
| `go-get` | `go get` | passes through |
| `go-work` | `go work` | passes through |
| `staticcheck` | `staticcheck` | passes through |
| `golangci-lint` | `golangci-lint` | compresses |
| `govulncheck` | `govulncheck` | passes through |
| `cargo-build` | `cargo build` | compresses |
| `cargo-run` | `cargo run` | passes through |
| `cargo-check` | `cargo check` | compresses |
| `cargo-clippy` | `cargo clippy` | compresses |
| `cargo-fmt` | `cargo fmt` | passes through |
| `cargo-doc` | `cargo doc` | passes through |
| `cargo-add` | `cargo add` | passes through |
| `cargo-update` | `cargo update` | passes through |
| `cargo-tree` | `cargo tree` | compresses |
| `cargo-audit` | `cargo audit` | passes through |
| `cargo-outdated` | `cargo outdated` | passes through |
| `pip-list` | `pip list`, `uv pip list` | compresses |
| `shellcheck` | `shellcheck` (any args), default tty report: one `FILE:N: SCcode@col` row per flagged line, each fix as `fix:`, each distinct message once with its count; `-f gcc/json/diff` output stays raw | compresses |
| `pre-commit` | `pre-commit run` (any args): passed and skipped hook rows become one count line; a failed hook keeps its row and whole report | compresses |
| `pip-show` | `pip show` | passes through |
| `pip-freeze` | `pip freeze` | passes through |
| `pip-check` | `pip check` | passes through |
| `uv-pip` | `uv pip <read or install form>` | passes through |
| `uv-run` | `uv run <command>` | passes through |
| `ruff` | `ruff` | compresses |
| `mypy` | `mypy` | compresses |
| `black` | `black` | passes through |
| `isort` | `isort` | passes through |
| `pyright` | `pyright` | passes through |
| `bandit` | `bandit` | passes through |
| `poetry` | `poetry` | passes through |
| `pdm` | `pdm` | passes through |
| `make` | `make <target>` (a go test run in its output folds; a failed target cuts only the passing go tests, every other line is kept). Once CCR stores the output of a successful plain build, it prints `make ok, N lines cut`, every line with a problem word (warning, error, traceback, exception, `not ok`, killed, abort, segfault, no such file, duplicate, circular, invalid, unexpected, missing, ...), every `make:`/`make[N]:` message but Entering/Leaving directory, and the last line. A run that prints what was asked for is never digested: `-n`/`--just-print`/`--dry-run`/`--recon`, `-p`/`--print-data-base`, `-q`/`--question`, `-v`/`--version`, `-h`/`--help` (also inside a short-flag group such as `-np`, or as a long-option prefix), or a target `help`, `list`, `targets`, `var(s)`, `info`, `version`, `usage`, `print*` or `show*` | compresses |
| `cmake` | `cmake` | passes through |
| `ctest` | `ctest`; `-S`/`--script`, `-SP`/`--script-new-process`, `--build-and-test`, `--output-log`, `--output-junit`, `-D`/`--dashboard` refused | compresses |
| `ninja` | `ninja` | passes through |
| `bazel` | `bazel` | compresses |
| `just` | `just` | passes through |
| `task` | `task` | passes through |
| `nx` | `nx` | compresses |
| `lerna` | `lerna` | passes through |
| `changesets` | `changesets` | passes through |
| `mkdir` | `mkdir` | passes through |
| `touch` | `touch` | passes through |
| `cp` | `cp` | passes through |
| `mv` | `mv` | passes through |
| `rm` | `rm`, never recursive (`-r`, `-R` or `--recursive` in any spelling) | passes through |
| `ls` | `ls` with the flags `-a -A -l -1 -p -r -t -S -F` (and `-h` alongside `-l`) and at most one path; with `-R` any number of paths (`ls -R`, `ls -lR`, `ls -1R`): blank lines go, `dir:` headers stay, each block's names share one line with common prefixes in brace form (`ctest{.go,_test.go}`), `-lR` rows take the `ls -l` form, and a raw listing over the balanced threshold (16 KB) has that view cut with CCR keeping the original; `-s`, standalone `-h`, `-C`, `--color` and other long options are refused | compresses |
| `find` | `find`; `-exec`, `-execdir`, `-ok`, `-okdir`, `-delete`, `-fprint`, `-fprint0`, `-fprintf`, `-fls`, `-ls`, `-printf`, `-print0` and `-X` are refused | compresses |
| `tar-list` | `tar tf ARCHIVE` (also `-tf`, `tzf`, `tjf`, `tJf`): the path list goes through the find grouping; `v`, extract, create or a member argument stays raw | compresses |
| `grep` | `grep` with a pattern and a file name on each row (`-r`, `-R`, `-H` or two paths); flags `-r -R -n -H -i -w -x -E -F -G -l -c` and `-e`; rows are `path:line:text` with `-n`, `path:text` without, a path per line with `-l` and `path:count` with `-c` (`-l` with `-c` is refused); context, files-without-match, only-matching, quiet, inverted, NUL output and `-h` are refused | compresses |
| `rg` | `rg PATTERN PATH...` (or `-e PATTERN PATH...`), with or without `-n`; flags `-n -i -S -s -w -x -F -H -u -L -l -c`, `-e -g -t -T -m` and the long forms of the same; `-l` lists paths and `-c` counts per file (not together); a path is required (rg reads stdin without one); a run whose rows carry no path (one file operand) stays raw; `-r`, `--pre`, `-z`, context, `-o`, `-v`, `--json`, `--heading`, `--files-without-match` and every other flag are refused | compresses |
| `tree` | `tree` with the flags `-a -d -F --dirsfirst --gitignore`, `-L N`, `-I PAT`, `-P PAT` and at most one directory; `-o`, `-H`, `-X`, `-J`, `-f`, `-i`, `-p`, `-s`, `-h`, `-D`, `-C`, `--fromfile` and every other option are refused. Each entry prints indented two spaces a level instead of the drawn prefix, a directory ends in `/`, and a run of more than 24 sibling files folds to the first 12 and a count | compresses |
| `rg-files` | `rg --files [PATH...]`; flags `--hidden --no-ignore --follow -u -L -g -t -T`; any other flag is refused | compresses |
| `git-grep` | `git grep -n PATTERN [-- PATHSPEC...]`; flags `-n -i -w -F -E -I`, `-e`; `-O`, `-h`, `-c`, `-l`, `-o`, `-v`, `-p`, context and every other option are refused | compresses |
| `ast-grep` | `ast-grep` | passes through |
| `file-read` | `cat FILE`, `head`/`tail` `[-n N | -nN | -N] FILE`, `sed -n 'A,Bp' FILE`, `jq . FILE`: one named file, no other option; `tail -f`/`-F`/`-c`/`+N`, `head -c`/negative `N`, `sed -i`/`-e`/`-f`/`-s` and any script but a print range, any jq filter but `.` and any jq option, several files, `-` and `/dev`, `/proc`, `/sys` are refused. Compacts a long (300+ lines) source or Markdown file, a `.log` file of 40+ lines (repeated lines folded) and a JSON document of 4 KiB or more (`.json` or `jq .`; schema view), and never a file whose name looks like a secret or env file (`.env`, `*.pem`, `*key*`, `*secret*`, `*credential*`, `.ssh/`, `.aws/`) or an operand that is not a regular file | compresses |
| `curl` | `curl [-sSiIfL] [--silent --show-error --include --head --fail --location --compressed] [-m N] [-X GET\|HEAD] URL`: one `http://` or `https://` URL with no credentials in it; every other option (`-o`, `-O`, `-d`, `--data*`, `-T`, `-F`, `-K`, `-H`, `-u`, `-b`, `-x`, `-k`, `-v`, a method other than GET or HEAD) and any other scheme are refused. Compacts a response of 2 KiB or more to the status line, key headers (credential-looking headers show `[redacted]`) and the ends of the body (first 512 and last 256 bytes); a body of 2 KiB or more is shaped first: an HTML page becomes its text (title, `#` headings, `[text](href)` links; scripts, styles, `<nav>`, comments and tags dropped, a danger line of a dropped block kept), other text loses trailing blanks and repeated blank lines, and the marker names the body's type, size and what was dropped. A smaller body stays byte-identical; a status of 400 or more stays raw. A binary body (NUL, or not UTF-8 and not sniffed as text, in its first 8 KiB) is replaced by one line, `binary body not shown`, with its size, sha256 prefix and sniffed type, also past the 2 MiB hold limit; stderr text stays. A text body past the 2 MiB hold limit is capped as it streams: its first 512 and last 256 bytes, the first 30 lines with a failure word (each cut to 240 bytes) and a count of the others. A held body of 64 KiB or more with over 30 such lines is capped the same way; a smaller one stays raw. Never offered to the raw-output store | compresses |
| `wget` | `wget [-q] -O - URL` (also `-O-`, `-qO-`, `--output-document=-`): the document must go to standard output (a download to a file is `wget-download`); any other option is refused. Same cap, redaction and binary-body line as `curl`. wget's stderr log gets the `wget-download` rewrite (one line per transfer, `-> STDOUT [bytes]`, errors and unknown lines kept, no marker), also for a 404 with no body and while a binary body past the hold limit is digested; a log it cannot read stays raw | compresses |
| `wget-download` | `wget [options] URL...` saving to files: `-q`, `--spider`, `-r`, `-np`, `-nd`, `-nH`, `-N`, `-c`, `-nc` (and their long forms), `-l N`, `-T N`, `-t N`, `-O FILE`, `-P DIR`; one or more `http://` or `https://` URLs with no credentials. `-O` and `-P` must stay under the working directory (no absolute, `~`, drive-letter or `..` path, no `.git`). `-i`, `-e`, `--config`, `--post-*`, `--header`, `--user`, cookies, `-S`, `-o`, `-b`, `-m`, `-k`, `-nv` and any other option are refused. wget's stderr log, on success or failure, becomes one line per transfer (URL, status or `ERROR N`, redirect, content type, saved file and byte count); timestamps, rates, progress dots and connection lines go, every other line (DNS or connection failure, `Remote file exists.`) stays as printed, so no marker. Bar progress (`\r`) stays raw. Not read-only, never offered to the raw-output store | compresses |
| `glab` | `glab mr list\|view\|diff`, `glab issue list\|view`, `glab ci status\|list`, `glab pipeline list`; `-w`/`--web`, `--show-token`, `-l`/`--live` (also inside a short cluster such as `-cw`) and every other subcommand (`api`, `auth`, `config`, `variable`, `ci view`, `ci trace`, `job`, every write verb) refused. Redacts GitLab tokens, `PRIVATE-TOKEN`/`Bearer` values and URL credentials; cuts nothing. Never offered to the raw-output store | compresses |
| `agent-desktop` | `agent-desktop snapshot ...` and `agent-desktop find ...` with the subcommand first; `--debug`, `--screenshot`, `--help`, `--version` and any global flag before the subcommand refused. A successful envelope is re-encoded one line per element with every field kept (refs as `eN` under a legend, the common action list written once); a repeat read of the same window, in the same hook session or (for a direct call) the same working directory, is sent as a delta against the previous view ([agent-desktop guide](../guides/agent-desktop.md)). An error envelope, `find --count`/`--first` and any other subcommand stay raw | compresses |
| `wc` | `wc -l|-w|-c|-m FILE...` (or a join such as `-lw`); an unquoted glob is accepted for `wc` only, when its wildcard is in the last path segment and the word starts with a literal letter, digit, `_` or `.`; long options (`--files0-from`), any other flag, `-` and `/dev`, `/proc`, `/sys` are refused. Leading padding and column runs are stripped; every count and name is kept | compresses |
| `ps` | `ps aux` alone, or any mix of `-e`, `-f`, `-ef`, `-A`, `-o FIELDS`, `-eo FIELDS` (lower-case names, no `=header`), `-p PIDS` and `-u USERS`; width (`-w`, `auxww`), environment (`e`, `-E`), threads, `--sort` and every other option are refused. Column padding is collapsed. A table of more than 30 processes keeps the top 15 by `%CPU` and the top 15 by `%MEM` (by `C` and `TIME` for `ps -ef`; the first 30 rows when neither column is printed), in ps's own order, each command capped at 120 characters, then `… N more processes`. Passwords, tokens, secrets and API keys in arguments (`--password=x`, `X_TOKEN=x`, `--api-key x`, URL credentials) are redacted. Read-only; never offered to the raw-output store, so a cut has no recall. A row that does not split into the header's columns (`-o lstart`) stays raw. A pipe after it (`ps aux \| grep node`, `\| head`, `\| wc -l`) is refused, since the stage would read the cut table | compresses |
| `du` | `du` with `-h`, `-s`, `-c`, `-k` (alone or joined, `-sh`), `-d N` or `-dN`, and paths; `-a`, `-x`, `-L`, `--max-depth`, `--exclude` and every other option are refused. A listing of more than 30 rows keeps its 25 largest rows, largest first (sizes read as K/M/G/T with a decimal point or comma, or plain `-k` blocks), then its last line (the operand's total or the `-c` grand total), then `… N more entries`; every kept row is as printed but for the alignment spaces. Read-only; the raw listing may be stored for recall. A row that does not parse stays raw. A pipe after it (`\| sort -h`, `\| tail`) is refused | compresses |
| `df` | `df` with `-h`, `-k` (alone or joined) and paths; `-i`, `-T`, `-P`, `--output` and every other option are refused. Only the padding between columns goes; a filesystem name or mount point with a space stays as printed, so no marker. A row wrapped under a long filesystem name stays raw. A `head`/`tail` stage may follow it; a filter stage (`grep`, `sort`, `cut`) is refused | compresses |
| `env` | A bare `env` or `printenv`; any argument (a command to run, `-i`, `-0`, one variable name) is refused. The value of every credential variable (a name with TOKEN, SECRET, PASSWORD, API_KEY, ACCESS_KEY, AUTH, COOKIE, SESSION, CREDENTIAL, DSN, a connection string, or KEY, PASS, PAT or `_PWD` as a whole word; not `*_SOCK`, `*_FILE`, `*_DIR`, `*_PATH`, not `*AUTHOR*`, `XDG_SESSION*`, `SESSION_MANAGER`, and not a `*CREDENTIALS` or `XAUTHORITY` value that is a file path) and its continuation rows become `[redacted]`, and every token the redactor knows (GitHub, AWS, `sk-`, Slack, GitLab, Bearer, URL credentials) is redacted anywhere. A `*PATH` list loses its repeated entries; another value over 256 bytes keeps its first 64. A `Password=` inside a value and a private key (every line of its PEM block) are redacted whatever the variable is called. A listing kept raw for another reason (a CR, bytes that are not UTF-8, an escape) is still redacted. The listing is never stored, in any form of the command (`env -u X`, `printenv -0`), and a pipe stage after it is refused. A listing with nothing to redact or cut stays raw | compresses |
| `dotnet-build` | `dotnet build` | compresses |
| `dotnet-test` | `dotnet test`; `-d`/`--diag` and `--results-directory` refused (green run only) | compresses |
| `dotnet-run` | `dotnet run` | passes through |
| `deno-test` | `deno test`; `--watch` and remote URLs refused (generic chain only) | compresses |
| `deno-check` | `deno check`; `--watch` and remote URLs refused (generic chain only) | compresses |
| `deno-lint` | `deno lint`; `--fix`, `--watch` and remote URLs refused (generic chain only) | compresses |
| `zig-build` | `zig build`; a `run*` step, `--watch` and `--test-cmd*` refused (generic chain only) | compresses |
| `zig-test` | `zig test`; `--watch` and `--test-cmd*` refused (generic chain only) | compresses |
| `flake8` | `flake8`, `python -m flake8` (generic chain only) | compresses |
| `pylint` | `pylint`, `python -m pylint` (generic chain only) | compresses |
| `unittest` | `python -m unittest` (generic chain only) | compresses |
| `tox` | bare `tox`, `run`, `list`, `config` with only `-e`, `-p`, `--recreate`; `exec`, `devenv`, `-x`, `--override`, `--` and URLs refused (generic chain only) | compresses |
| `nox` | `nox` (generic chain only) | compresses |
| `coverage` | `coverage report`, `coverage run -m pytest` or `-m unittest` (generic chain only) | compresses |
| `django-test` | `python manage.py test`, `django-admin test` (generic chain only) | compresses |
| `django-check` | `python manage.py check`, `django-admin check` (generic chain only) | compresses |
| `django-migrations` | `showmigrations`; `makemigrations` only with `--dry-run` and `--noinput`; `migrate` only with `--plan` (plus `--noinput`, `--skip-checks`) (generic chain only) | compresses |
| `stylelint` | `stylelint`, also `npx`; `--fix` and remote URLs refused (generic chain only) | compresses |
| `htmlhint` | `htmlhint`, also `npx`; `--fix` and remote URLs refused (generic chain only) | compresses |
| `html-validate` | `html-validate`, also `npx`; `--fix` and remote URLs refused (generic chain only) | compresses |
| `tailwindcss` | `tailwindcss`, `npx tailwindcss`, `npx @tailwindcss/cli`; `init`, `--watch`, `-w` and remote URLs refused (generic chain only) | compresses |
| `sass` | `sass` with an argument, also `npx`; `--watch`, `-i`, `--interactive`, `--stdin` and remote URLs refused (generic chain only) | compresses |
| `postcss` | `postcss` with an argument, also `npx`; `--watch`, `-w`, `-r`, `--replace` and remote URLs refused (generic chain only) | compresses |
| `next-lint` | `next lint`, `npx next lint`; `--fix`, `--fix-type`, `--watch` and remote URLs refused (generic chain only) | compresses |
| `js-check-script` | `npm run` or `bun run`, and `pnpm`/`yarn` with or without `run`, for the scripts `lint`, `typecheck`, `type-check`, `check` only; `--fix`, `--write`, `--watch` and remote URLs refused (generic chain only) | compresses |
| `knip` | `knip`, `npx knip`; `--fix`, `--fix-type`, `--watch`, `--config` and remote URLs refused (generic chain only) | compresses |
| `depcheck` | `depcheck`, `npx depcheck`; `--parsers`, `--detectors`, `--specials` and remote URLs refused (generic chain only) | compresses |
| `madge` | `madge --circular <path>`, `npx madge ...`; `--image`, config options and remote URLs refused (generic chain only) | compresses |
| `rspec` | `rspec`, `bundle exec rspec`; `--init`, `-o`/`--out` refused (green run only; pending examples keep it raw) | compresses |
| `rake-test` | `rake test`, `bin/rake test`, `bundle exec rake test` exactly; `rails test`/`bin/rails test` with only test paths (no option) (Minitest green run only; any failure, error, warning or extra line keeps it raw); every other rake task runs raw | compresses |
| `rubocop` | `rubocop`, `bundle exec rubocop`; `-a`, `-A`, `-x`, `--auto-correct*`, `--autocorrect*`, `-o`/`--out`, `--auto-gen-config` and any `--format` other than `clang` refused | compresses |
| `mise` | `mise` | passes through |
| `asdf` | `asdf` | passes through |
| `direnv` | `direnv` | passes through |
| `psql` | `psql -c` with one plain read statement or one describe meta-command (`\d`, `\dt`, `\d+ name`, `\l`), `-l`, `--version`; `-f`, `-o`, `-L`, `-v`, connection strings and other backslash commands refused. Aligned tables lose their padding, rule and `(N rows)` footer, a table over 21 rows keeps its first 15 and last 5 rows with a count, `-x` records print one line each; a wrapped cell or a row off its rule keeps it raw | compresses |
| `gcloud` | `gcloud` | passes through |
| `journalctl` | `journalctl`; not `-f`/`--follow` | passes through |
| `systemctl` | `systemctl` | passes through |
| `kubectl-top` | `kubectl top`, `oc top` | passes through |
| `xcodebuild` | `xcodebuild` with `build`, `test`, `build-for-testing`, `test-without-building`, `-list` or `-showBuildSettings`; `clean`, `archive`, `install`, `-exportArchive` and remote URLs refused | passes through |
| `pod` | `pod install`, `update`, `outdated`, `list`, `spec lint`, `repo update`, `repo list`; `repo push`, `trunk` and other `spec` forms refused | passes through |
| `expo` | `expo` or `npx expo` with `prebuild`, `export`, `doctor`, `install`, `config`, `diagnostics`; `start`, `upgrade`, `run:*`, `--watch` and remote URLs refused | passes through |
| `react-native` | `react-native` or `npx react-native` with `run-android`, `run-ios`, `bundle`, `info`, `doctor`; `start`, `log-*`, `--watch` and remote URLs refused | passes through |
| `adb` | `adb devices`, `install`, `logcat -d` or `logcat -t N`; streaming `logcat`, `push`, `pull`, `bugreport` refused | passes through |
| `detox-test` | `detox test` or `npx detox test`; `--watch` and remote URLs refused (generic chain only) | compresses |
| `detox-build` | `detox build` or `npx detox build`; `--watch` and remote URLs refused (generic chain only) | compresses |
| `pip-install` | `pip install` (install form; a run with a WARNING or an error passes through) | compresses |
| `mix-test` | `mix test`; `--listen-on-stdin` refused (clean ExUnit dot runs only; warnings, debug lines and failures stay raw) | compresses |
| `mix` | `mix` (`compile`, `deps.get`, `deps.compile`, `format`, `clean`, `run`, `do`, `hex.info`) | passes through |
| `swift` | `swift build`, `swift run`, `swift package` | passes through |
| `swift-test` | `swift test` | compresses |
| `sbt` | `sbt` | passes through |
| `downshift` | `downshift` read-only subcommands (`stats`, `discover`, `report`, `doctor`, `version`, `help`, `session`, `models`) | compresses |

Container exec (`docker exec`, `docker compose exec`, `docker-compose exec`) is wrapped when its inner command is an allowlisted family above (`phpunit`, `npm-test`, `artisan`, ...); the recorded family is the inner one. Accepted flags before the service or container: `-T`, `--no-TTY`, `-i`, `-u`/`--user`, `-w`/`--workdir`, `-e`/`--env KEY=VAL`. `-t`, `-it` and any other flag (`-d`, `--index`, `--privileged`) leave the command unwrapped, because a TTY changes the output the compressor reads. Nested docker is not wrapped.

Any other command, including `npm test`, is not wrapped. The shell still parses the wrapped command, so the words after the
family expand as they would have.

**Compound shapes (2026-10-21).** `internal/execwrap/policy_compound.go` also
accepts the shapes agents use most, matched word by word, and wraps only the
allowlisted command inside them; the rest is kept as written:

| shape | rewritten to | exit code |
|---|---|---|
| `cd <dir> && <cmd>` | `cd <dir> && '<bin>' compact -- <cmd>` | cd's on failure, else the command's |
| `<cmd> \| tail -N` (also `head`, `-n N`, `-nN`, N up to 5 digits) | `'<bin>' compact -- <cmd> \| tail -N` | the pipe's last command, as before |
| `<cmd> 2>&1 \| tail -N` | `'<bin>' compact -- <cmd> 2>&1 \| tail -N` | same |
| `cd <dir> && <cmd> 2>&1 \| tail -N` | both of the above | same |
| `<cmd> \| grep <pat> \| sort \| head -N` (up to three stages, each a line filter or one of the accepted `grep`/`rg`/`sort`/`uniq`/`wc`/`cut` stdin filters) | `'<bin>' compact -- <cmd> \| grep <pat> \| sort \| head -N` | the pipe's last command, as before |

`<dir>` passes the same safe-byte gate as the command (no `~`, `$`, quote, glob)
and cannot start with `-`. A
fourth pipe stage, and any stage that is not one of those filters (`sh`, `awk`,
`xargs`, `tee`, a filter that names a file), refuse the command. A deny or ask rule that matches the whole command,
the inner command, `cd <dir>` or any pipe stage stops the rewrite. Under
`| head -N` the wrapped command runs to its end before the output is cut, where
the bare command could have been stopped early by the closed pipe.

**Chains (2026-10-21).** `internal/execwrap/policy_chain.go` splits a command
at each `;` and `&&` and decides every segment alone, as a plain command or one
of the shapes above. Only allowlisted segments are wrapped; every other segment
and every separator stays byte-identical:

| shape | rewritten to | exit code |
|---|---|---|
| `gofmt -l x; go test ./pkg` | `gofmt -l x; '<bin>' compact -- go test ./pkg` | the last segment's, as before |
| `go build ./... && go test ./...` | each segment wrapped | `&&` short-circuits on the first failure, as before |
| `git diff; go test ./... 2>&1 \| tail -15` | both wrapped, the pipe kept | same |

The session tag goes on each wrapped segment once. A deny or ask rule that
matches the whole command or any segment (wrapped or kept, and the `cd` or
`tail` part of a shape) stops the rewrite. A command that already holds
`downshift compact` is never wrapped again.

Left unwrapped on purpose, and a chain is refused whole when any segment holds
one: `||`, a lone `&`, an empty segment (`;;`, a trailing `;`), a pipe into
anything but `tail`/`head -N` (`git diff | grep '^[+-]'`, `tee`, a second
pipe), `tail -f`, `tail -n +N`, file redirects (`>`, `>>`, `1>&2`), heredocs,
subshells, a pipe with no spaces around `|`, and anything with an expansion or
a glob. A quote is allowed only inside the command that is wrapped (see Quoted
words below); a segment, `cd` dir or pipe part kept as written that holds one
refuses the command, and a `;` or `&&` inside a quote leaves an unclosed quote
in its segment, which refuses it too. Each of these can change what
the command does or which exit code the agent sees in ways a word match cannot
prove safe.

**Quoted words (2026-11-06).** One command may hold
closed `'...'` words, `"..."` words with no `$`, backtick, `\` or `!`, and an
exact trailing `2>/dev/null` and/or `|| true`; it is rewritten to
`'<bin>' compact [--discard-stderr] [--exit-zero] -- '<w0>' '<w1>' ...`.
Since 2026-11-10 the command a shape or a chain wraps may hold the same quoted
words and trailing `2>/dev/null` (`go test -run 'A|B' ./... 2>&1 | tail -20`,
`git status && grep -rn "x" .`); `|| true` there, and `2>/dev/null` before a
`2>&1` merge, are refused, because the list or the merge would change what
they mean. Such a command keeps the reason `allowlisted_quoted`, so the
`quoted_rule` skip still applies to it.
Since 2026-11-30 an argument of a git command may hold a `~` or `^` right
after a letter, a digit, `@` or another such suffix (`git show HEAD~2`,
`git diff main^`, `git log main~3..HEAD^`, `git show HEAD~1:path`;
`internal/execwrap/policy_refname.go`). `sh`, `bash` and `zsh` with default
options pass that position literally, and the command goes through the same
quoted rewrite, so the revision reaches git single-quoted whatever the shell's
options. A leading `~` or `^`, a suffix after `:` or `=`, `^!`, `^{...}`,
`@{...}` and either byte outside git stay refused.
The read-only approval path of Codex and Cursor still refuses all of them.
Threat note: [compactor-default-on-adr.md](../design/compactor-default-on-adr.md).

| harness | shell rewrite | status | limit |
|---|---|---|---|
| claude-code | `PreToolUse` on `Bash` → `updatedInput.command`, every sibling field kept, no `permissionDecision` | Wired, on by default | The plugin's `hooks.json` carries the `Bash` PreToolUse entry running `downshift claude-code`. Verified live on 2026-10-20. If Claude Code ever ignores `updatedInput` without a `permissionDecision`, the command runs unchanged: nothing breaks, nothing is saved. Permissions: no allow rule is installed or required. The rewrite is skipped when a deny or ask rule in the managed, user (`CLAUDE_CONFIG_DIR` honoured), project or local settings matches the **original** command (as written and normalised); an unreadable or invalid settings file also means no rewrite. The hook emits no `permissionDecision`, so Claude Code's own permission flow, including any approval prompt, applies to the rewritten command as it would to the original. Deny rules from `--disallowedTools`, Agent SDK `disallowedTools`, `--settings <file>`, server-managed policy or MDM cannot be read, and they would not match the wrapped form. In `auto` mode no command is rewritten (skip `reviewed_input`): the classifier reviews the call before the hook, and Claude Code can refuse a call a hook changed, and later calls of the same response with it ([hooks reference](https://code.claude.com/docs/en/hooks), read 2026-12-23); the post-run cut takes the output instead, except file reads, `wc` and `agent-desktop` reads, failed runs and outputs over ~30 KB, which Claude Code saves to a file and shows as a ~2 KB preview ([accounting](accounting.md)) (owner decision, 2026-12-23, replacing the one of 2026-12-08). In `bypassPermissions` or `dontAsk` mode (or any mode the adapter does not know) nothing prompts, so the rewrite is limited to one read-only command, as for Codex (skip `not_read_only`). A call with `run_in_background` set is never wrapped (skip `background`): the compactor holds output until the command exits. Never add a broad `Bash(downshift compact:*)`. |
| codex | `PreToolUse` on `Bash` (also reported for `exec_command`) → `permissionDecision: "allow"` plus `updatedInput.command`, every sibling field kept | Wired, Unverified live | `downshift setup` writes a `^Bash$` entry running `downshift codex` next to the `Agent` one. Codex honors `updatedInput` only together with `permissionDecision: "allow"` (the Codex hooks engine marks `updatedInput` without `allow`, and `allow` without `updatedInput`, as a failed hook and runs the original command; it also rejects unknown fields; checked by `internal/adapters/codex/wire_conformance_test.go`), so a rewritten call is approved by the hook and Codex does not ask the user (`RewriteImpliesApproval`). The shared runner therefore rewrites only one read-only command (`execwrap.ReadOnly`): no shell metacharacter at all (no `;`, `&&`, `\|\|`, `\|`, `&`, `$(`, backtick, redirection, quote or newline), no leading `NAME=value`, and one of `git status/log/diff/show` (without `--output`, `--ext-diff`, `--textconv`), `git branch` and `git remote` with listing flags only, `git stash list`, `git rev-parse`, `git ls-files`, `gh pr view/list/status/diff/checks`, `gh issue view/list/status`, `gh run/workflow/repo/release/gist view/list`, `gh search`, `go version`, `go doc`, `go env` (without `-w`/`-u`), `go list` (without `-toolexec`, `-exec`, `-export`, `-compiled`, `-mod`), `mise/rtx/asdf list/ls/current`, `direnv status`, `ls`, and `agent-desktop snapshot/find` (`v0.18.1`). Every runner, build, test and install family (`go test`, `make`, `npm test`, `uv run`, ...), every chain or compound shape and every mutating subcommand is left untouched with no `permissionDecision`, so Codex asks as usual; the skip is logged as `not_read_only`. An unchanged call emits `{}`. Codex has no deny or ask rules the adapter can read, so `ShellBlocked` is always false. Unverified live until a Codex session runs a wrapped `git status` (the hook must be trusted in `/hooks`). **Limit (2026-12-14):** in the maintainer's Codex 0.163 sessions all 41 shell calls in the last month went through the code-mode custom tool `exec`, whose input is a JavaScript string (the shell runs as a nested `tools.exec_command(...)` call inside it), none through `Bash`. The `^Bash$` entry therefore never fires there, and there is no `command` field to rewrite in a JS source string; the adapter does not parse it (`TestCodeModeExecIsNotShell`). Shell compaction on Codex applies only when the model calls `Bash` / `exec_command` directly; otherwise the agent wraps the command itself with `downshift compact --harness=codex -- ...` (the form setup writes into the steering), so the run is filed under Codex and under the session in `CODEX_SESSION_ID`; without `--harness` it is filed as `unknown`. |
| cursor | `preToolUse` on `Shell` → `updated_input.command`, every sibling field kept, no `permission` field | Wired | Unverified live; Cursor ignored `updated_input` for Task on some plans, Shell needs its own proof. `downshift setup` writes the `Shell` entry in `hooks.json`. No deny/ask rule is read (Cursor has no readable rule file), so a rule on the original text could miss the wrapped form (`UnknownUserRules`): the preToolUse rewrite is limited to the same single read-only command set as Codex (`execwrap.ReadOnly`, see the codex row), and every other command, such as `go test` or `gh repo delete x --yes`, is left as written (skip `not_read_only`). Advise fallback: `beforeShellExecution` (matcher `*`) answers `agent_message` with no `permission` field (never `allow`, so Cursor keeps its own approval flow), naming the `downshift compact` form for an allowlisted family (`CanAdviseShellWrap`); the advise is not limited to the read-only set. It never denies and cannot rewrite. Any other shell command gets the neutral `{}`. Unverified live: that Cursor shows `agent_message` when the answer carries no permission, and that `{}` defers to its own flow. |
| opencode | `shell.create.before` → the command is replaced in place (the session tag comes from `tool.execute.before`, which runs first) | Wired by the bridge; live-checked on `git status` (rewritten through the plugin, output unrecognised, passed through raw). `go test` compaction through the plugin not yet checked live | The rewrite runs only for allowlisted families with no shell metacharacters; any permission rule that is not `allow` blocks it, and so does a source the check cannot read or parse. The check reads `OPENCODE_CONFIG_CONTENT`, `OPENCODE_PERMISSION`, `OPENCODE_CONFIG`, the config dirs (`$XDG_CONFIG_HOME/opencode`, `~/.config/opencode`, the managed dir, `OPENCODE_CONFIG_DIR`), and for the session directory and the shell's directory each `opencode.jsonc`, `opencode.json` and `.opencode` folder from that directory up to the filesystem root. Markdown files under `agent`, `agents`, `mode` and `modes` that declare `permission` in their frontmatter count (the scan reads JSONC). Any doubt keeps the command unchanged: no known directory or a relative one, a linked `agent`, `agents`, `mode` or `modes` folder or an entry in one, a frontmatter the scan cannot read, a config file over 1 MiB, a non-regular file, or a macOS managed profile (`/Library/Managed Preferences/ai.opencode.managed.plist`, also under any user folder there). Each config read is capped at 1 MiB. The bridge applies a rewrite only when the original command has no quote, `$`, backtick, backslash or control character, only runs of ASCII spaces differ, and each wrapper is in command position (at the start, or after `;`, `&&`, `||` or `|`, optionally after `NAME=value` words) and names the pinned binary (`DOWNSHIFT_BIN`, or `downshift` resolved from PATH once at startup, skipping relative entries and files without an execute bit). A pending session tag of a shell call expires after 30 s, at most 500 are held in total (oldest dropped), and the bridge waits at most 2 s for the hook. |
| antigravity | `PreToolUse` on `run_command` → `decision: "allow"` plus `overwrite.CommandLine`, which the vendor shallow-merges into `toolCall.args`, so sibling arguments stay as sent | Wired, documented, not live-verified | Contract from the vendor hooks page (antigravity.google/docs/hooks); no Antigravity build with a hook that could be exercised non-interactively was available on 2026-11-06, so no run has shown `overwrite.CommandLine` honored. `downshift setup` writes a `run_command` entry next to `invoke_subagent`. The answer approves the call (`decision: "allow"`) and the user's rules cannot be read (`UnknownUserRules`), so the shared runner rewrites only one read-only command (`execwrap.ReadOnly`, see the codex row); every other command is left as written (skip `not_read_only`). `ShellBlocked` is always false. |
| kirocrew | not wired | No rewrite channel | Policy-mode only (allow or block), so it can never rewrite a command. |
| grok | none | No hook | Config only. |

`downshift compact -- <argv>` works the same from any shell, harness or not.

**Known layering gap (OpenCode shell guard).** The list of OpenCode config sources the guard reads (the env names, the config file and folder layout, the managed paths) is code in `internal/adapters/opencode`, not data in `HarnessCapabilities`, and the adapter decides from it whether the compactor stays off. It predates v0.8.1 and grew with it. Moving those facts into capability data is open work.

**Re-check on a live session (C14).** A unit test cannot show that Claude Code applies `updatedInput.command` when the hook returns no `permissionDecision`. To check it after a Claude Code upgrade:

1. Make sure the Downshift plugin is installed and no deny or ask rule matches `go test`. No allow rule is needed, and none should be added for `downshift compact`.
2. Start a new Claude Code session in a Go repository and ask it to run `go test ./...` (a repository with a dozen or more packages, all passing).
3. Look at the tool call Claude Code shows. The command must read `'<path>/downshift' compact -- go test ./...`, and a passing result must end with a `[downshift compact: N to M bytes; ...]` line (a small output ends `[downshift retrieve <id>]`).
4. Run `downshift context metrics`: `exec_metrics.commands` must have grown. With `DOWNSHIFT_EXEC=0` in the environment the command must run as typed.

If the command runs as typed with the hook on, Claude Code ignores the rewrite without a decision: nothing breaks and nothing is saved, and this feature should stay documented as not working there.

## Replace tool output after the run (2026-11-10)

Where a harness lets a hook replace a tool's result after the tool ran, the
Compactor no longer depends on wrapping the command first: pipes, redirects,
long commands and stderr reach it too, and so do the agent's own search tools.
The capability is data (`HarnessCapabilities.ReplacesToolOutput`, the tool
categories the harness allows); the policy is shared (`internal/postrun`,
reached from the honor runner); the adapter only reads its payload into
`hookport.ToolOutput` and writes the answer. Design and measurements:
[post-run compaction](../design/post-run-compaction.md).

| Harness | Replaces tool output | Evidence |
|---|---|---|
| claude-code | yes: `PostToolUse` `hookSpecificOutput.updatedToolOutput` (built-in `Bash`, `Read`, `Grep`, `Glob`, `WebFetch`) and `updatedMCPToolOutput` (`mcp__*`) | hooks reference, "PostToolUse decision control", read 2026-11-10; `WebFetch\|mcp__.*` and `Read > 64 KiB` added in `v0.18.0`, auto/background parity in `v0.18.1`. Bash's shape is documented (`stdout`, `stderr`, `interrupted`, `isImage`); Grep's and Glob's are not, so only the fields a result carries (`content`, `filenames`) are rewritten and every other field, counts included, is sent back as received. Read preserves `file.content`/`content` shape; MCP results keep text shapes and skip errors (`isError`) and image/non-text blocks. |
| cursor | no | no post-run event is wired; none documented that replaces a result |
| codex | no: PostToolUse accepts `additionalContext` only; `updatedMCPToolOutput` is rejected as unsupported and unknown fields fail the hook | Codex hooks engine (`codex-rs/hooks/src/schema.rs`, `engine/output_parser.rs`) |
| kiro | no | observation only |
| kirocrew | no | `postToolUse` exit 0 / exit 2 only |
| antigravity | no | no post-run event wired |
| opencode | no | the bridge forwards spawn intent, shell commands and `child_done`; no result replacement known |

What Downshift rewrites where the capability is declared (on by default;
`DOWNSHIFT_POST_COMPACT=0`, `DOWNSHIFT_EXEC=0` or `"exec": false` turn it off):

| Tool category | Rewritten | Rule |
|---|---|---|
| shell | `stdout`; `stderr` only when it alone is over 4 KB (`PostRunBalanceThreshold`) | A command the pre-run rewrite wrapped (or would wrap, evaluated via `WouldRewriteEvent` against the full hook payload so commands skipped as `reviewed_input` in `auto`, as `not_read_only` in `dontAsk`/`bypassPermissions`, or background runs still compact in `PostToolUse`) is left alone, and so is an output that already ends with the wrapper's marker. One plain allowlisted command — plus safe chained, quoted, `VAR=x`, and known-bin-dir commands via `extractPostRunFamily` — gets its family's compressor, as in the wrapper. Any other command (pipe, redirect, chain, unknown program) first gets the lossless pass (ANSI, `\r` progress, repeated lines), then the balanced log cut or, when it has too few lines for that, the byte-budget cut. Both cuts need output over 4 KB (2 KB for search, git and listing output, 8 KB for a range of one file, 16 KB for several files; a file read is cut later because the agent reads a cut file again), raw output stored by CCR and a gain of at least a quarter. See [CCR: output no family recognises](../guides/ccr.md#output-no-family-recognises). An interrupted run or an image is never changed |
| search | `content` (matches) and `filenames` | Only over 2 KiB or 40 lines (`SearchThresholdBytes`, `SearchThresholdLines`) and only once CCR stored the raw text: the first 20 matches of each file, a count per file of the rest, held to 12 KB; a file list keeps its head within 6 KiB (`searchPathMaxBytes`), up to 12 KiB with a larger configured `balanced_threshold_kb`. The last line or entry names the `downshift retrieve` id |
| read | `content` / `file.content` | Only over 32 KiB (`postrun.ReadThreshold`; 64 KiB from `v0.18.0` until `v0.33.15`) and only once CCR stored the raw text: keeps ~4 KiB head and ~4 KiB tail lines verbatim and cuts whole middle line ranges so later edits still match. A lock, generated or log file is cut from 8 KiB (`ReadOnlyFileThreshold`) with ~2 KiB head and ~2 KiB tail. A repeated Read of the same content from 512 B is checked by SHA-256 and trimmed, and a Read already seen in the session becomes a pointer; other smaller reads stay whole |
| other (`WebFetch`, `mcp__*`) | `content` / text blocks (`updatedToolOutput` for `WebFetch`, `updatedMCPToolOutput` for `mcp__*`) | `WebFetch` over 4 KB, `mcp__*` over 64 KiB (a configured `balanced_threshold_kb` replaces both), and only once CCR stored the raw text: balanced cut (`BalanceLog`) with retrieve hint (`v0.18.0`); `mcp__*` JSON is still pruned from 512 B. Errors (`isError`), image blocks, and non-text blocks stay whole, and so does any result of a subagent known to have no shell and no retrieve tool (`agent_type`, 2026-12-23) |

Each considered call adds one row to `exec-events.jsonl` with entry
`post_tool_use`, so `report` counts it like a wrapped run. The post-run hook
reads a payload up to 16 MiB where the capability is declared (every other
hook keeps the 1 MiB cap); a larger payload is not read, and its result stays
whole.

Whether the model used a replaced output is checked offline from the harness's
transcript (`Port.ReadToolResults`, shared classification in
`postrun.ClassifyHonor`, shown by `downshift doctor`; see the
[honor check](../design/post-run-compaction.md#honor-check)). Claude Code reads
`~/.claude/projects`. Every other harness has no reader: its post-run rows,
where it has any, are classified as unverified, still computed, never failed.

The persisted contract token `hook_cannot_replace_tool_output` in the context config
is kept for existing configs; it describes the native context provider, which
measures only, not the post-run compaction above.

## Several hooks rewriting one call (2026-11-06)

When another hook on the same event and tool also returns a rewritten input, the
harness picks one. Downshift computes the overlap for every harness whose hook
file `doctor` reads: each Downshift hook that rewrites input carries
`setup.Hook.Rewrites` (`model` or `shell`) in `setup.Targets`, and `doctor` warns
(`hook overlap`) when a recognised rewriter of the same kind shares its event and
tool. What the harness then does is a harness fact, and only one is measured.

| Harness | Downshift hooks tagged as rewriters | Which rewrite runs when two hooks answer | Evidence |
|---|---|---|---|
| claude-code | `Agent\|Task` (model), `Bash` (shell) | Not merged, not guaranteed by the documentation; measured on 2.1.319: the hook that returns last, not the first in the file. A permission `allow` from either hook still applies | [hook coexistence](../evidence/hook-coexistence-2026-11-07.md) |
| cursor | `Task` (model), `Shell` (shell) | not measured | none |
| codex | `(^Agent$\|.*spawn_agent$)` (model), `^Bash$` (shell) | not measured | none |
| antigravity | `invoke_subagent` (model), `run_command` (shell) | not measured | none |
| kirocrew | none: the hook cannot rewrite in place | not applicable | none |
| opencode | none in a hook file: the bridge is a plugin | not checked by `doctor` | none |

On Claude Code this qualifies the sentence "No Bash allow rule is needed" in the
shell-rewrite section below: Downshift emits no `permissionDecision`, so a hook
that answers `allow` for the same call also approves Downshift's rewritten
command, including when that hook's own rewrite was the one discarded.

## MCP registration (`setup`, on by default; `--no-mcp` skips it)

`downshift setup` registers `downshift mcp serve` as the `downshift` MCP server for every target that declares `Mcp` in `internal/setup/targets.go`: Claude Code (`claude mcp add -s user`, detected via `~/.claude.json`), Codex (marked TOML block in `~/.codex/config.toml`), Cursor (`~/.cursor/mcp.json`), OpenCode (`~/.config/opencode/opencode.jsonc`), Kiro IDE / KiroCrew (`~/.kiro/settings/mcp.json`), Antigravity (`~/.gemini/config/mcp_config.json`), and Claude Desktop (`Library/Application Support/Claude/claude_desktop_config.json`, with workers disabled via `WORKERS_OFF`). Unverified: what `claude mcp add` does on a duplicate name (setup never adds over an existing entry), where `.claude.json` lives under `CLAUDE_CONFIG_DIR`, and whether Codex loads the server without a trust step.

## Antigravity App 2.38: documented surface (2026-12-07)

From vendor pages, not a live run. The write-up is in the maintainer's private research notes.

| Surface | Documented | Downshift |
|---|---|---|
| Subagent model | `invoke_subagent` specs list `Prompt`, `Role`, `TypeName`, `Workspace`; no `Model` | Writes `Subagents[i].Model`: **unverified** on 2.38 |
| Custom agent model | Frontmatter `model: inherit`, `flash` or `pro` (the plugin authoring page adds `flash_lite`) | Setup writes two global agents (`downshift-economy`: `flash`, `downshift-strong`: `pro`), not verified live; the adapter does not read agent files, so it does not see a tier pinned there |
| Effort | No per-agent field; thinking level goes with the model choice, and `/effort` does not apply to Orchestrator | Cannot set effort (`CanApplyEffort` false) |
| Hooks | `.agents/hooks.json`, `~/.gemini/config/hooks.json`, plugin `hooks.json`; `timeout` in seconds, default 30 | Setup writes the global file with no `timeout`, so 30 s applies |
| `allow` | Delegates to the next hook or default policy; `auto_approve` is separate | Answers `allow`; the effect on user rules is not verified live |
| Orchestrator | Planner and executor pair inside one agent | Cannot choose either model or see the hand-offs |
| `/swarm` | Coordinator, named workers, verifier; workers use the conversation's model unless asked | Not verified that workers pass through `invoke_subagent`; do not assume routing |
| Plugins | `plugin.json` or `.antigravity-plugin/plugin.json` plus `skills/`, `rules/`, `agents/`, `mcp_config.json`, `hooks.json`; `.agents/plugins/` or `~/.gemini/config/plugins/` | Ships no Antigravity plugin; setup writes the hooks, MCP and skills files directly. A plugin rooted at this repository would also load the Claude `agents/*.md`, whose `tools` names are Claude's; the vendor [subagents page](https://antigravity.google/docs/subagents) says an unmapped name may hang the subagent, and the manifest has no field to move or exclude that folder. A plugin in a subfolder would need copies of `skills/` (docs read 2026-12-07; `agy` not run) |
| Skills | `.agents/skills/`, `~/.gemini/config/skills/`, plugin `skills/` | Setup installs into the global folder only |

## Fixed context per turn (`ContextLogFormat`, 2026-12-08)

`downshift doctor --verbose` prints one `fixed context` row per harness whose session log it can read: the tokens of system prompt and tool definitions the harness resends every turn, and their share of input tokens. Only lengths and usage numbers are read, in memory, and nothing is persisted. The reader is chosen by `HarnessCapabilities.ContextLogFormat`, never by harness name.

| Harness | Log | Status |
|---|---|---|
| claude-code | `~/.claude/projects` (`claude-jsonl`): `api-request-shape`, `api-request` and the usage on assistant records | measured; a session without `api-request-shape` is reported as not logging it |
| codex | system part in `session_meta` only; tool definitions are not logged | not available yet (partial reader planned) |
| antigravity | `~/.gemini/antigravity/brain` (`antigravity-jsonl`): `PLANNER_RESPONSE`, `GENERIC`, `USER_INPUT` | no fixed-context row: the log has no request shape. It is read for token calibration, and before each model call for the orchestrator's context size ([Large context](#large-context)) |
| cursor, opencode, kiro, kirocrew | no readable request log is known | cannot provide it: empty `ContextLogFormat` |

The same read feeds `downshift report`'s `own_context_estimated`: the estimated cache reads of Downshift's own MCP tool definitions in context, next to the tool-deny estimate. It exists wherever the row above does (claude-code); a harness with an empty `ContextLogFormat` is computed as nothing and prints no line. Skills, MCP instructions and mod agents are not measured on any harness.

### Unused built-in tools (`ToolDenyKey`, 2026-12-09)

`downshift doctor --verbose` also prints one `unused-tools` row (a warning with a fix when an unused tool is not yet in the user or current-directory deny list, otherwise `ok`; the [tools-deny study](../evidence/tools-deny-study-2026-12-09.md) found cache reads -32.8%, billable unchanged): the built-in tools the log shows loaded in full but never called in any session of the last 30 days, main and subagent, with their size per turn. It needs at least 10 sessions with a tool list; Deferred tools and `ToolDenyProtected` are never listed; MCP servers have their own row, `unused-mcp-servers`, and are denied only with `--mcp`, through `ToolDenyMCPPattern` (`mcp__%s__*` for claude-code, from its [permissions docs](https://code.claude.com/docs/en/permissions), read 2026-12-30, effect not measured here). Which harnesses have the row is data: `HarnessCapabilities.ToolDenyKey` (`permissions.deny` for claude-code).

| Harness | Status |
|---|---|
| claude-code | measured (`ToolDenyKey` `permissions.deny`) |
| codex, cursor, opencode, kiro, kirocrew, antigravity | not supported: empty `ToolDenyKey` and no readable tool log, so no row |

`downshift tools deny-unused` writes the same list to the deny key after a yes ([Claude Code guide §9](../guides/claude-code.md#9-deny-built-in-tools-no-session-called)). The files are data too: `ToolDenyLocalFile` below the project (scope `local`, sessions whose working directory is the project) and `ToolDenyUserFile` below home (scope `user`, every session). Verified 2026-12-09 on Claude Code 2.1.328: a bare tool name in `permissions.deny` of `.claude/settings.local.json` removes the tool from the tool list as the project `.claude/settings.json` does (29 to 24 tools with 5 names denied, in both files). Naming a harness without the key (`--harness cursor`) exits 2 with "not supported".

| Harness | `tools deny-unused` |
|---|---|
| claude-code | writes `.claude/settings.local.json` (local) or `~/.claude/settings.json` (user) |
| codex, cursor, opencode, kiro, kirocrew, antigravity | not supported: no `ToolDenyKey`, deny file or readable tool log |

## Session on the context Downshift adds (`added_*` rows, 2026-12-08)

A session-scoped report nets the context Downshift added only when the row carries the hashed session id. The session is read from what the harness sends and hashed like every other row (`telemetry.HashSessionID`); a harness that sends none keeps an empty session, and the row then counts in the harness and all-time scopes only.

| Row | Session source | Harnesses |
|---|---|---|
| `added_session_start` | `session_id` (also `sessionId`, `sessionID`) in the SessionStart hook's stdin JSON, read with the hook limits (1 MiB, 2 s) | claude-code, codex, kiro: filled when the payload has it. The others have no SessionStart hook and write no such row |
| `added_shell_advise` (advised skip) | the session the adapter already parsed (`SessionIdentifier()`) | cursor: only when the payload has `session_id`; kirocrew: its parsed `SessionIdentifier()`. The other harnesses never advise on shell (`CanAdviseShellWrap`), so no such row |
| `added_advice`, `added_nudge` | the session the hook already parsed | as for the hook's own rows |
| `added_mcp` | harness: the MCP client's `clientInfo.name` matched against `MCPClientNames`; session: the harness's `MCPSessionEnv` in the server's environment | claude-code: harness from `claude-code` (2.1.328 binary) and session from `CLAUDE_CODE_SESSION_ID`, the id its hooks send (checked on live MCP server processes, 2026-12-10). codex: harness from `codex-mcp-client` (0.163.0 binary); no session, none is known to reach an MCP server. cursor, kiro, kirocrew, antigravity, opencode: client name unverified, so harness `unknown` and no session; the rows count in all-time and window scopes only |
| `added_fixed_context` | MCP server rows: as `added_mcp` (client name and `MCPSessionEnv`). Steering rows: the session id of the first SessionStart or hook event of the session (the runner's `SessionIdentifier`), once per harness and session | MCP rows: as `added_mcp`; instructions and tool names only for claude-code and codex, which defer tool schemas (`MCPDefersToolSchemas`; codex 0.178 to 0.180: 40 of 43 session logs list the server under "Deferred tool namespaces" with no schema, the other three being its review subagents, 2026-12-23; the list holds about 200 bytes of the instructions and no tool name, so its charge is an upper bound; an older codex, such as 0.163, is undercharged). Steering rows: claude-code, codex, kiro, antigravity, kirocrew, opencode (a spawn names the child session, so each child gets one row); none without a session id; cursor installs no steering. Per-spawn rows (`scope: spawn`, the parent's session): claude-code only, steering (`SubagentLoadsSteering`) plus the MCP instructions size the server stamped for that session (`SubagentLoadsMCPInstructions`); no tool definitions per spawn. Listing rows (`part: listing`, once per session, beside the steering row): claude-code only (`ListsSkillDescriptions`); none per spawn. Rebuild rows (`scope: clear` or `scope: compact`, the id SessionStart carries): claude-code only (`ReloadsContextOnClear`), steering, MCP instructions (session stamp; on `clear` only, else the harness's newest) and listing once per `/clear` or compaction |

## Next steps (`report`, `session`, 2026-12-10)

`downshift report` and `downshift session` print a short Next steps block ([report guide](../guides/report.md#next-steps)). Each step is computed for every harness from shared data and kept only where the harness can honor it, read from `HarnessCapabilities`:

| Step | Needs | claude-code | cursor | codex | kiro | kirocrew | antigravity | opencode |
|---|---|---|---|---|---|---|---|---|
| Deny unused built-in tools (report only) | `ContextLogFormat`, `ToolDenyKey` | yes | no | no | no | no | no | no |
| Unused MCP server (report only) | `ContextLogFormat` | yes | no | no | no | no | no | no |
| Commands left unwrapped in a pipe or chain | `CanRewriteShellCommand` | yes (post-run still cuts large outputs) | yes | yes | no | no | yes | yes |
| Main-session work on a frontier model | `MainWorkObserved`, `CanRewriteModel` | yes | no | no | no (no model rewrite) | no | no | no |
| Child effort | `CanApplyEffort` and a recorded child effort | yes | no | computed, empty: no usage record carries the child's effort | no | no | no | no |
| The same output again (report only) | exec-log rows with a session and a stored original | yes | when the payload has a session | when the row has a session (5 of 29 in one log) | when the payload has a session | when the payload has a session | yes | when the payload has a session |

A harness marked no gets no step; Downshift never applies any of them for you.

## Changed-file re-reads (`report`, 2026-12-27)

Counted for Claude Code only: the count reads the read-dedup and stored-output records, which exist only where the post-run hook can replace a read's result (`ReplacesToolOutput`). Any harness that declares it gets the same line. Checked in code, not in a live session.

## Revalidation

Every TBD cell must be re-checked per harness release: hook contracts
evolve upstream and a green cell can regress silently. Failing proof,
the tool fails open and the spawn runs unchanged (README.md:755).

A 2026-10-09 sample of Codex `spawn_agent` inputs recorded key sets only
(`agent_type`, `message`, `task_name`, and sometimes `fork_turns`). It did
not include hook stdin, `transcript_path`, a model field, or executor
acknowledgement, so the Codex row above is not refreshed. See
[closeout-recheck-2026-10-09.md](../evidence/closeout-recheck-2026-10-09.md).

## Sources (README/docs only, no vendor claims)

- Claude paid: emission only until P1.3 (docs/evidence/rewrite-honored-protocol.md); plan limits: README § Plan compatibility
- Cursor free/legacy discard: README.md:734-735, README.md:738, README.md:1012-1013
- Codex flags + honored: README.md:744, README.md:746; evidence 2026-10-02: docs/evidence/codex-rewrite-honored-2026-10-02.md; evolving schema: README.md:373
- KiroCrew adapter capability and integration limits: [native hook setup](../guides/install.md#kirocrew-policy-mode-through-the-native-kiro-cli-hook), [routing guia](../guides/kirocrew-routing-guide.md), `internal/adapters/kirocrew/kirocrew.go`. A hook invocation counter or direct adapter smoke test does not prove live enforcement or the served child model.
- KiroCrew harness detection and `SessionEnv: KIRO_SESSION_ID` (PR #559, merged 2026-10-25): the KiroCrew detection spike (maintainer evidence, not public), `internal/core/capabilities.go` (`KiroCrewCaps`), `cmd/downshift/session.go` (`envHarness`). The env var lets `envHarness()` attribute `downshift compactor`/`exec` events to `kirocrew`; it is not a hook-payload session id, so the `downshift session` tree still cannot group or pause KiroCrew. The spike lists the model set reported by `kiro-cli chat --list-models` (with `rate_multiplier`); catalog membership for those ids (T4), `SessionFromCatalog` (T5), `PayloadMarkers` (T2) and `AgentTypeHints` (T7) are open follow-ups in that spike, not shipped, so they stay documented as the matrix shows: `SessionFromCatalog` no, no payload markers, no type hints.
- Vendor hook docs vs adapters (search summaries, 2026-10-11): maintainer research notes, not public
- Antigravity observed child, dated build and evidence limits: [native evidence](../evidence/antigravity-executor-ack.md) and [final QA](../evidence/final-gap-qa.md)
- Grok config-only: README.md:520-531, README.md:691, README.md:1236
- Emission vs honored: docs/reference/session-models.md:17; allowlist: docs/reference/session-models.md:34
