<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Spike: events before and after context compaction

Downshift by Tiago Vilas Boas\
https://github.com/tiagovilasboas/downshift-ai

Question: does each registered harness run something before and after it
compacts its context? Sources were read on 2026-12-27. Nothing was run in a live
session, so no behaviour below is verified end to end.

Marks: **D** official documentation, **C** harness source code, **L** seen on
the maintainer's Mac (version output or binary strings), **NF** not found.

## Result

"Add" means hook output can reach the summarizer or the model.

| Harness | Before: event, add, block | After: event, add, block | Minimum version | Local |
|---|---|---|---|---|
| claude-code | `PreCompact`; guides summary (D); blocks (D) | `PostCompact`, observe only (D); `SessionStart` source `compact` adds context (D), no block (D) | NF | 2.1.358 (L) |
| cursor | `preCompact`; no add, no block (D) | NF | NF | not installed |
| codex | `PreCompact`; no add (D, C); blocks with `continue:false` (D, C) | `PostCompact`, no add; `SessionStart` source `compact` adds context (D) | NF | 0.180.0 (L) |
| kiro | `PreCompact`; stdout added (D); exit 2 blocks (D) | `PostCompact`; stdout added (D); block NF | CLI 3.1.0, IDE 1.4.121 (D) | not installed |
| kirocrew | NF | NF | NF | not installed |
| antigravity | NF (D, L) | NF (D, L) | NF | agy 1.6.4 (L) |
| opencode | plugin hook `compaction`; edits input or replaces result (D, C); block NF | event `session.compaction.ended`, observe only (C) | NF | not installed |

Payload fields:

| Harness | Before | After |
|---|---|---|
| claude-code | `session_id`, `transcript_path`, `cwd`, `hook_event_name`, `trigger`, `custom_instructions` (D; last one L) | same common fields, `trigger`, `compact_summary` (D; last one L) |
| cursor | `trigger`, `context_usage_percent`, `context_tokens`, `context_window_size`, `message_count`, `messages_to_compact`, `is_first_compaction` (D) | NF |
| codex | `session_id`, `transcript_path`, `cwd`, `hook_event_name`, `model`, `turn_id`, `trigger`, optional `agent_id`, `agent_type` (C) | same as before (C) |
| kiro | NF | `summary`, `summary_path` (D); others NF |
| kirocrew, antigravity | NF | NF |
| opencode | `sessionID`, `agent`, `model`, `system`, `messages`, `tools`, `options`, `result` (D, C) | `sessionID`, `reason`, `text`, `model`, `cost`, `tokens` and others (C) |

## Per harness

**claude-code** (D: <https://code.claude.com/docs/en/hooks>). `PreCompact` stdout
on exit 0 becomes "instructions for the compaction summary", up to 10,000
characters. Exit 2 or `decision: "block"` blocks; on a compaction forced by a
context-limit error, blocking fails the request. `PostCompact` has "no decision
control". Downshift already uses `SessionStart` for its capsule.

**cursor** (D: <https://cursor.com/docs/agent/hooks>, which answered with a
redirect to <https://docs.grok.com/build/agents-window/hooks>). `preCompact` is
"observational"; it may only return `user_message`. `sessionStart` accepts
`additional_context`, but whether it fires again after compaction is NF.

**codex** (D: <https://learn.chatgpt.com/docs/hooks>; C:
<https://github.com/openai/codex/tree/main/codex-rs/hooks>). The two compaction
hooks accept `continue`, `stopReason`, `systemMessage` and `suppressOutput`;
plain stdout is ignored, and a non-zero exit is recorded as a failed hook (C).
After compacting, `SessionStart` with `source: "compact"` takes
`additionalContext` (default limit about 2,500 tokens). Downshift declares no
`ReloadsContextOnClear` for Codex, and setup has no Codex `SessionStart` row,
although the `codex-session-start` command exists.

**kiro** (D: <https://kiro.dev/docs/hooks/types/> and
<https://kiro.dev/docs/compaction/>). In the IDE, `PreCompact` stdout guides the
summarizer; in CLI V3 it is added to context, up to 3,000 characters.
`PostCompact` output is added to the conversation. From CLI 3.9.0 a matcher can
select the reason (`manual`, `auto`, `overflow`, `model_handoff`). Whether
`SessionStart` fires after compaction is NF.

**kirocrew.** The recorded evidence is on Kiro CLI 2.29
([harness matrix](../reference/harness-matrix.md)), older than the 3.1.0 that
Kiro documents for compaction hooks. Whether KiroCrew on a newer CLI passes
these events through `agent.kiro_hooks` is NF.

**antigravity** (D: <https://antigravity.google/docs/hooks>). Six events are
listed, none for compaction. The `agy` binary has hook types for those events
only, in a strings search. `PreInvocation` can inject steps, but no field in its
documented payload says that a compaction happened.

**opencode** (D, C:
<https://github.com/anomalyco/opencode/blob/dev/services/site/src/docs/content/build/plugins/server.mdx>,
`packages/plugin/src/promise/session.ts`,
`packages/schema/src/session-event.ts`). Downshift's bridge uses this plugin API.
Inside `compaction` a plugin can change `system` and `messages`, or set `result`
and skip the model call. The bridge already subscribes to events, and the
`context` hook runs before each agent request, so it could add text after
`session.compaction.ended` (inference, not tested). The older plugin API has
`experimental.session.compacting` and `session.compacted`
(`services/site/src/docs/v1/content/plugins.mdx`).

## What this means for an opt-in checkpoint

A checkpoint does not need the event before compaction. No documented hook
there asks the agent to write something first, so the agent would save the
checkpoint earlier with a command, and Downshift would give it back afterwards.

Shared behaviour, once, for every harness:

- save and read one size-capped checkpoint per session hash;
- off by default, with expiry and the same sweep as other stored state;
- render it next to the existing capsule, through the shared runner;
- print it with `downshift capsule` everywhere.

One capability field: `PostCompactionEvent string`, the event whose answer adds
context after a compaction. Empty means none.

| Harness | Value | Delivery |
|---|---|---|
| claude-code | `SessionStart` (source `compact`) | automatic, path already exists |
| codex | `SessionStart` (source `compact`) | automatic, needs the setup row and a live check |
| kiro | `PostCompact` | automatic on CLI 3.1.0+ or IDE 1.4.121+, needs a hook row |
| opencode | `session.compaction.ended` | needs bridge code and a live check |
| cursor, antigravity, kirocrew | empty | `downshift capsule` only |

The field would take over the decision `CapsuleAfterCompaction()` derives today.
It should not be done by setting `ReloadsContextOnClear` alone, which also
changes how fixed context is charged.

## Open questions for the owner

1. Downshift never stores prompt or conversation text today. A checkpoint stores
   text the agent wrote. Is that allowed, and with what cap, expiry and opt-in?
2. `compact_summary` (claude-code), `summary` and `summary_path` (kiro) and
   `text` (opencode) carry conversation text. The proposal is to ignore them.
3. Is the pre-compaction summary guidance wanted too (claude-code, kiro)? It is
   a separate feature and works on fewer harnesses.
4. Should Codex get the post-compaction capsule even without a checkpoint?
5. Who can test live on Cursor, Kiro, KiroCrew and OpenCode, none installed here?
