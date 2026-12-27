# Agent Squad System

Downshift by Tiago Vilas Boas
https://github.com/tiagovilasboas/downshift-ai

Downshift ships 15 agents in six squads and a playbook that tells the session's
model when to delegate to them. The session's model is the orchestrator: it reads
the playbook, picks the agents and their tier, and spawns them. Downshift's own
code calls no model; it applies the choice within your policy and measures it.

What each harness can honor is in the [harness matrix](../reference/harness-matrix.md).

## Triggers

Describe the task in chat, then say one of these:

| You say | What happens |
|---|---|
| `downshift full-power` (or `downshift full power`, `full power`, `full-power`) | Only the agents the task needs, at most 5 at once; a small task gets one |
| `potência total`, `potencia-total` | The same, in Portuguese |
| `downshift shift <squad>` | One squad: `core`, `quality`, `security`, `performance`, `support` or `leadership` |

```text
User: add rate limiting to /api/users with tests
User: downshift full-power
```

No quotes and no arguments: the task comes from the message or the recent chat. If
there is none, the orchestrator asks one short question first.

`downshift setup` writes these phrases into the instructions each harness always
loads, so they work before the skill is opened
([install.md](install.md#agent-triggers-every-harness-with-an-instructions-file)).
Earlier aliases (`força total`, `downshift full force`, `squad <target>`,
`time <squad>`, `convoca <squad>`) were retired on 2026-12-27; run
`downshift setup` once to refresh the block an earlier version wrote.

## What the orchestrator does

The rules live in one file,
[skills/downshift-orchestrator/SKILL.md](../../skills/downshift-orchestrator/SKILL.md):

1. **Inline by default.** A small or tightly coupled change is done in the session,
   with no agent. Only independent parts with disjoint files, heavy read-only
   exploration or a mechanical sweep are delegated.
2. **Capacity first.** It calls the MCP `providers` tool once per session, reads the
   strain block and shrinks the squad, or asks you, when headroom is low.
3. **Tier, never a model name.** Each agent declares a default tier; the orchestrator
   may choose another for the task at hand. Mechanical work starts its prompt with
   `[tier=small]`. A hint only moves down; a pinned model and your policy floors win.
4. **A brief for every worker.** One goal, the files it may edit and the command that
   must exit 0.
5. **Sensitive work is reviewed first.** Auth, secrets, payments, billing, schema
   migrations and data protection go to `security` or `architect` before
   implementation ([escalation.md](../agents/protocols/escalation.md)).

Nothing here is a keyword router: the same model that reads your request decides.
Without any trigger, Downshift still moves a clearly simple spawn to the small tier
([config.md](config.md#routing-by-task-class-on-by-default)).

## Squads and default tiers

| Squad | Agents (default tier) |
|---|---|
| `core` | `coder`, `coder-back`, `coder-front`, `refactor` (mid); `researcher`, `mechanical-worker` (small) |
| `quality` | `reviewer`, `debugger` (mid); `tester` (small) |
| `security` | `security` (frontier) |
| `performance` | `performance` (small) |
| `support` | `documenter` (mid) |
| `leadership` | `architect`, `ai` (frontier); `platform` (mid) |

The tier is declared as `default_tier` in `agents/*.md` and read by
`internal/routing/agenttier`. What each agent does, its mode (read or write) and its
playbook are in the [agent catalog](../agents/README.md).

## See what the squad did

`downshift report` lists each of these agents by name under "Outcomes by agent": how
many tasks ran on each tier and how they ended ([report.md](report.md)).
`downshift session --why` explains the decisions of one session
([session-view.md](session-view.md)).

## Files

| File | Purpose |
|---|---|
| `skills/downshift-orchestrator/SKILL.md` | The orchestrator playbook |
| `agents/*.md` | The 15 agent definitions (source of `default_tier`) |
| `internal/setup/assets/agent-triggers.md` | The trigger block `setup` writes |
| `docs/agents/protocols/escalation.md` | What is reviewed first, and by whom |
| `docs/agents/protocols/handoff.md` | How one agent hands work to another |
| `docs/agents/protocols/parallel-slices.md` | Parallel work in disjoint files |
