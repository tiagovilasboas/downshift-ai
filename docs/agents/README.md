# Downshift Agents

Fifteen lean, role-based agent definitions for Downshift orchestration.
Each agent keeps a short (~20–27 line) operational contract; task-specific
context comes from the brief and playbook.

## Architecture

- Agent definitions live in `agents/*.md` and declare `name`, `mode`, `default_tier`, and `playbook` in YAML frontmatter (read directly by `internal/routing/agenttier`).
- Orchestration rules, delegation boundaries, squad mapping, and trigger phrases live in [skills/downshift-orchestrator/SKILL.md](../../skills/downshift-orchestrator/SKILL.md) (`agents/config.toml` has been retired).
- Coordination contracts live in [protocols/](protocols/):
  - [protocols/handoff.md](protocols/handoff.md) — transferring work between agents
  - [protocols/escalation.md](protocols/escalation.md) — escalating high-stakes changes
  - [protocols/parallel-slices.md](protocols/parallel-slices.md) — disjoint-file parallel waves
- [routing.md](routing.md) points to where each routing rule lives.

## Agent Catalog (15 lean agents)

| Agent | Domain | Mode | Default tier | Playbook | Role |
|-------|--------|------|--------------|----------|------|
| [mechanical-worker](../../agents/mechanical-worker.md) | core | write | small | `general` | Bounded mechanical edits, renames, single command |
| [researcher](../../agents/researcher.md) | core | read | small | `research` | Read-only codebase exploration, tracing, logs/tests |
| [coder](../../agents/coder.md) | core | write | mid | `implementation` | Bounded implementation, refactoring, bug fixes, tests (any stack) |
| [coder-back](../../agents/coder-back.md) | core | write | mid | `backend` | Bounded backend implementation: APIs, persistence, concurrency, idempotency |
| [coder-front](../../agents/coder-front.md) | core | write | mid | `frontend` | Bounded frontend implementation: UI, state, accessibility, motion |
| [refactor](../../agents/refactor.md) | core | write | mid | `implementation` | Behavior-preserving renames, extraction, simplification, deduplication |
| [tester](../../agents/tester.md) | quality | read | small | `tdd-verification` | Test runner, slice boundary checks, coverage gap analysis |
| [debugger](../../agents/debugger.md) | quality | read | mid | `incident-rescue` | Reproduces failures, flaky tests, runtime bugs, and E2E issues |
| [reviewer](../../agents/reviewer.md) | quality | read | mid | `review` | Fresh-context code review, gate verification, `path:line` findings |
| [security](../../agents/security.md) | security | read | frontier | `review` | Threat modeling, vulnerability audit, auth, secrets, trust boundaries |
| [performance](../../agents/performance.md) | performance | read | small | `research` | Read-only profiling, bottlenecks, and complexity analysis |
| [documenter](../../agents/documenter.md) | support | write | mid | `docs` | README, guides, and API docs grounded in code |
| [architect](../../agents/architect.md) | leadership | read | frontier | `review` | System design, task decomposition, cross-module architecture |
| [platform](../../agents/platform.md) | leadership | read | mid | `general` | Read-only infra, DevOps, CI/CD, database, migration, reliability review |
| [ai](../../agents/ai.md) | leadership | read | frontier | `general` | Read-only AI/LLM architecture, model routing, evals, and FinOps review |

## Usage

Default to inline execution for 1–2 point or tightly coupled changes. Delegate only
independent, disjoint-file slices or heavy read-only exploration (cap: 5 agents for
`full-power`, or `max_parallel` per wave halved when quota is strained).

```bash
downshift full-power              # needed squad (max 5 agents)
downshift shift <squad>           # core | quality | security | performance | support | leadership | <agent>
potencia-total                    # Portuguese alias for full-power
```

---

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
