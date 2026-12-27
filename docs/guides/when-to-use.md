# When to use Downshift

Downshift gives your coding agent the right model and less noise, with no extra AI call. It runs locally, hooks into your coding harness, and rests on two pillars, in this order:

1. **Model delegation per subagent.** The orchestrator chooses model and effort for each spawn; Downshift applies the choice within your declared policy, and when unsure your model stays. Implemented; honored on Claude Code (Completed), inferred on Codex (Functional), unconfirmed on Grok Build (formerly Cursor) (Experimental).
2. **The Compactor** (`downshift compact`). Shorter output from allowlisted commands, exit code kept, failure details kept. Implemented, on by default. Pre-run automatic rewrite runs on Claude Code (allowlisted commands, chains, quoted words), OpenCode (bridge plugin), and single read-only commands (including `agent-desktop snapshot`/`find`) on Codex, Cursor, and Antigravity; on Claude Code, `PostToolUse` also compacts shell outputs (from 2 to 16 KiB by kind), search outputs over 2 KiB or 40 lines, `WebFetch` outputs over 4 KiB, `mcp__*` outputs (JSON pruned from 512 B, repeated doc results deduplicated, balanced cut over 64 KiB), and `Read` outputs over 32 KiB (8 KiB for lock, generated or log files), and trims a repeated `Read` of the same content (including suppressed permission modes and background runs). Elsewhere the agent runs `downshift compact -- <command>`.

Next: [install](install.md), [how it works](../design/architecture.md), [evidence](evidence.md). Numbers and their limits are in [evidence.md](evidence.md). Routing: after decision O8, no saving is shown: on mechanical tasks the routed arm spent 4.7% more billable tokens (20 matched pairs, Claude Code, 2026-11-16, [the mechanical study](../evidence/post-o8-mechanical-study-2026-11-16.md)), and the quota-unit study failed its verdict ([record](../evidence/routing-quota-study-2026-11-16.md)); no savings from natural use are attributable yet. Compaction is bytes on a synthetic corpus ([current totals](../reference/bench.md)).

Every harness with an adapter gets every feature, computed in shared layers. **Claude Code is the primary harness**: the most complete and the most verified. Start there if you can choose; the [harness matrix](../reference/harness-matrix.md) says what the others honor today. Harnesses carry one of four status words: Completed (Claude Code), Functional (Codex, Kiro, KiroCrew), Beta (OpenCode; bridge plugin integration) or Experimental (Cursor, Antigravity, Claude Desktop Chat/Cowork), defined in the [status table](../reference/harness-matrix.md#status-per-harness).

## Use Downshift when

- You run **agentic coding sessions** where subagents inherit the session’s most expensive model.
- You want **declared policy** (profiles, rules, floors) bounding the orchestrator's model choices, with **no LLM call in Downshift's own code**.
- You need **offline, keyless model selection** for hooks: the decider reads your declared policy and the orchestrator's tier hint, and rewrites `updatedInput` before the child starts. No classifier.
- You care about **measurement**: `downshift report` shows tokens per completed task, rework for routed spawns, and **main-session mechanical work** that stayed on the frontier model; `downshift stats`, `downshift report`, and the `downshift-agents` pane also show relative quota-unit estimates (assuming equal tokens, per harness, never a billing invoice), and [evidence.md](evidence.md) lists what is shown and what is not.
- You want **context clean without blind truncation**: Compactor strips clean scrollback and CCR retains eligible raw output locally for 24 h so your agent can inspect full logs on demand with `downshift retrieve <id>`.
- You want **local, prompt-free telemetry** (`events.jsonl`) and lightweight installed skills (such as `downshift-orchestrator` via `downshift setup --yes`) across harnesses, not a hosted analytics product.
- Your agent **drives desktop apps** with `agent-desktop` and reads the same window again after every action: Downshift compacts each read and sends repeat reads as the lines that changed ([agent-desktop](agent-desktop.md)).

## When not to use it

- **Your sessions rarely spawn subagents.** Delegation is the lever; without it there is little to route.
- **The work needs judgment on the raw material.** Keep the requested model there. Our routing design records this as a limit, and the Anthropic research on multi-agent systems points the same way for tasks with few parallel parts ([true north](../true-north.md)).
- **You need savings in money.** Downshift reports tokens per harness, never invoices.
- **You need savings proven for everyday use.** That is not established yet; the controlled trial is the evidence we have.

## Consider something else when

| Need | Better fit | Why |
|------|------------|-----|
| **Unified HTTP API** to 100+ providers, keys, retries, fallbacks | A model gateway | Downshift does not terminate HTTP chat/completions today; it routes at the harness hook layer. |
| **Hosted model marketplace** and billing in one dashboard | A hosted model API from your provider | Downshift does not proxy traffic or add a provider markup layer. |
| **Compress what the agent reads** (tool output, logs, files) in the request path | A compression proxy (a companion, detected and recorded) | The Compactor shortens the output of allowlisted commands (and on Claude Code `PostToolUse` replaces shell output by kind (2/8/16 KiB, 4 KiB otherwise) and search over 2 KiB or 40 lines, `WebFetch` outputs over 4 KiB, `mcp__*` outputs (JSON pruned from 512 B, repeated doc results deduplicated, balanced cut over 64 KiB), and `Read` over 32 KiB), while other harnesses do not support arbitrary tool-result replacement (see the harness matrix); a proxy can. Downshift detects and records a companion, never wraps it. |
| **One model for everything** in a simple script | Direct provider SDK | No spawn delegation → little value from subagent routing. |
| **A separate model call that picks the model** | Router products that call a model for routing | Downshift adds no such call. The orchestrator you already run chooses the model; Downshift applies it, bounds it with your policy, and measures. See [router-comparison-routellm-2026-11-07.md](../evidence/router-comparison-routellm-2026-11-07.md) for the detailed benchmark against RouteLLM, RouterBench, SWE-Router, and FrugalGPT. |

## Downshift + gateways and compressors (complementary)

Many teams use **a model gateway behind the harness** for provider access, and **Downshift in front of subagent spawns** for tier selection. Those layers solve different problems: gateway = transport and credentials; Downshift = **which model id / effort** this spawn should use. A compression proxy is a third layer that neither of the others replaces. Which companions Downshift detects, and what it will never do for them: [companions.md](companions.md).

What each saving claim must prove (same provider smaller model, same model lower effort, cross-provider) and where Downshift adds value beyond native `opusplan` and gateways, with each claim marked shown or unproven: [evidence.md](evidence.md).

## Today vs roadmap

- **Today:** PreToolUse hooks, single Go binary, embedded catalog, user override under the [state dir](config.md) (`~/.downshift`, legacy `~/.harness-downshift`).
- **Not today:** HTTP gateway, multi-tenant hosted router, or automatic training without reviewed labels.

For roadmap and doc tiers, see [roadmap.md](../roadmap.md) and [publishing-boundaries.md](../reference/publishing-boundaries.md).
