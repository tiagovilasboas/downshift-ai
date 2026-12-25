# Downshift Agents

Five canonical, role-based agent definitions for Downshift orchestration.
Specialization comes from the task brief and playbook, not from large static personas.

## Architecture

- Agent definitions live in `agents/*.md` and declare `name`, `mode`, `default_tier`, and `playbook` in YAML frontmatter (read directly by `internal/routing/agenttier`).
- Orchestration rules, delegation boundaries, and trigger phrases live in [skills/downshift-orchestrator/SKILL.md](../../skills/downshift-orchestrator/SKILL.md).
- Coordination contracts live in [protocols/](protocols/):
  - [protocols/handoff.md](protocols/handoff.md) — transferring work between agents
  - [protocols/escalation.md](protocols/escalation.md) — escalating high-stakes changes
  - [protocols/parallel-slices.md](protocols/parallel-slices.md) — disjoint-file parallel waves
- Historical routing matrix reference: [routing.md](routing.md).

## Agent Catalog (5 canonical agents)

| Agent | Mode | Default tier | Playbook | Role |
|-------|------|--------------|----------|------|
| [mechanical-worker](../../agents/mechanical-worker.md) | write | small | `general` | Bounded mechanical edits, renames, single command |
| [researcher](../../agents/researcher.md) | read | small | `research` | Read-only codebase exploration, tracing, logs/tests |
| [coder](../../agents/coder.md) | write | mid | `implementation` | Bounded implementation, refactoring, bug fixes, tests (any stack) |
| [reviewer](../../agents/reviewer.md) | read | mid | `review` | Fresh-context code review, gate verification, `path:line` findings |
| [architect](../../agents/architect.md) | read | frontier | `review` | Design, decomposition, high-stakes review (security, auth, payments, data, infra, AI) |

## Usage

Default to inline execution for 1–2 point or tightly coupled changes. Delegate only
independent, disjoint-file slices or heavy read-only exploration (cap: 5 agents for
`full-power`, or `max_parallel` per wave halved when quota is strained).

```bash
downshift full-power              # needed squad (max 5 agents)
downshift shift <squad>           # core | quality | security | leadership | <agent>
potencia-total                    # Portuguese alias for full-power
```

---

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
