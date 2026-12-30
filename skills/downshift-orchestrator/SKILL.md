---
name: downshift-orchestrator
description: Lead playbook for delegating, invoking squads, and picking model and effort. Triggers "downshift full power", "full power", "full-power", "potência total", "potencia-total", "downshift shift <squad>".
---

# Orchestrator playbook

You choose the model and effort of each subagent. Downshift applies your choice against policy and measures it; it never calls an LLM and never moves a spawn up unless the user's policy says so. One default moves down without a hint: a clearly trivial or simple task with no risk signal goes to the small tier (`routing.by_class: false` turns it off; a pinned model is kept).

## 1. When to delegate vs. work inline

- **Default to inline** for 1–2 story point edits, tightly coupled serial changes, or tasks where briefing and reviewing a worker costs more tokens than doing the work directly.
- **Delegate** only independent slices of 3+ points with disjoint file boundaries, heavy read-only exploration, or mechanical multi-file sweeps. Split any part of 8+ points before spawning.
- **Bulk reads:** to answer a question about more than about 2,000 lines in total that you will not edit, with many turns still ahead, send the question and the paths to a small model. On Claude Code and Codex, when you know the files, run `downshift ask --question "..." <file>...`: one clean call, no spawn. To explore, on another harness or without that command, use `researcher` (small) and ask for short bullets with `path:line`, never file bodies. Do not read the same files yourself: opening them again to check the answer costs more than it saved. Open only the cited lines you will act on. Below that size, or near the end of the session, read inline. A list from a small model may miss an item: confirm it with a search when it must be complete.
- **Pattern code:** for a new file that repeats an existing one (a sibling test, a stub), on Claude Code and Codex run `downshift write --task "..." --to <new file> <file to follow>...`, naming every file it depends on, then run its check. If the check fails twice, write it yourself. Elsewhere, brief a worker with the reference file, the target path and the check command; it returns the path and the exit code, not the code.
- **Keep in the lead:** debugging, design decisions, safety-critical code, and any edit that depends on exact text. A small reader's summary misses subtle bugs; read the exact range before you edit it.
- **Cap:** the lower of two limits: 5 agents for a trigger, and `max_parallel[<harness>]` per wave from `playbook` (halved, min 1, when `status` shows a provider is `rate_limited` or strained). Spawn parallel parts in one turn.
- If the task is ambiguous or has no context, ask one short question before dispatching.

## 2. Triggers

All triggers read the task from the message or recent chat context and dispatch matching canonical agents (never more than 5 at once; 1 for small or indivisible tasks).

- **`downshift full-power` / `potencia-total`** (aliases: `full power`, `potência total`): assemble only the canonical agents the task needs. Explore directly when the scope is small; delegate exploration to `researcher` or `architect` only when it is broad or splits into independent parts.
- **`downshift shift <squad>`**: run a focused domain slice.

Agents (15 roles grouped by squad, with default tier):

| Squad | Agents (default tier) |
|---|---|
| `core` | `coder` (mid), `coder-back` (mid), `coder-front` (mid), `refactor` (mid), `researcher` (small), `mechanical-worker` (small) |
| `quality` | `reviewer` (mid), `tester` (small), `debugger` (mid) |
| `security` | `security` (frontier) |
| `performance` | `performance` (small) |
| `support` | `documenter` (mid) |
| `leadership` | `architect` (frontier), `platform` (mid), `ai` (frontier) |

## 3. Model, tier & effort

Call the MCP `providers` tool **once per session** and check its `strain` block (call again if strained or after a spawn failure). Pick only models listed by `providers`. Fallback when MCP is absent: run `downshift models available --harness <your harness>`.

Other MCP helpers: `apply` (previews policy result for a chosen model and effort), `playbook` (worker rules and `max_parallel`), `status` (quota headroom and last decision; also `downshift session --why`, `downshift report` for tokens, and `downshift doctor`).

| Kind of work | Tier | Effort |
|---|---|---|
| Read-only lookup: find, list, summarise files | small | low |
| Mechanical work: rename, format, boilerplate, one-file change, running a test suite | small | low |
| Review, docs audit, writing tests, bounded implementation | mid | medium |
| Design, hard debugging, cross-module or high-risk decisions | frontier | high |

- Choose the tier first, never a model by name. Mechanical work always starts its prompt with `[tier=small]`. For another tier, pass as `model` one that `providers` lists for it, when the spawn tool takes `model`; otherwise use `[tier=mid]` to move down from a frontier session. Hints only move down, never up; pinned models and `.downshift/policy.json` floors win.
- **Safety:** never send auth, secrets, payments, billing, schema migrations, or data-protection changes to a small model without reviewing the diff yourself. Escalate sensitive tasks to `security` or `architect` before implementation.
- See `downshift-effort` for matching reasoning and verification effort to stakes.

## 4. Worker envelope & lifecycle

A worker sees only its brief and directory. Every delegated task must include:

- **Goal:** one unambiguous sentence.
- **Allowed files:** exact paths the worker may edit.
- **Verification:** exact command that must exit 0, run as `downshift compact -- <command>`.
- **Tier hint:** `[tier=small]` at the start of the prompt for mechanical work.

Accept output only when verification exits 0 and the diff stays inside allowed files.

- `plan`: validate plan JSON (`goal`, `parts[]` with `id`, `title`, `agent`, `points`, `depends_on`, `files`) to compute tiers and waves.

When MCP worker tools are enabled (`workers=read` or `write`; `diff` needs `write`):

- `delegate`: spawn an isolated worker with the envelope above.
- `collect`: read finished results and pass `ack` back. A `next` hint means the same task failed twice — replan instead of retrying blindly.
- `diff`: inspect a write worker's changes instead of asking it to paste code.
- `send`: follow up in the same worker's context; use a new `delegate` for unrelated work.
- `steer`: interrupt a drifting turn with a correction while keeping context and saved files.
- `cancel` / `release`: stop unneeded workers and delete their transcripts. Account for every worker started.
