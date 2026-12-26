# Routing Matrix

Human-readable reference for how the orchestrator chooses agents and tiers.
The executable guidance lives in [skills/downshift-orchestrator/SKILL.md](../../skills/downshift-orchestrator/SKILL.md)
and each agent's `default_tier` frontmatter in `agents/*.md` (`agents/config.toml` has been retired).

## Quick Reference

| Task Type | Primary Agent | Fallback | Default Tier |
|-----------|---------------|----------|--------------|
| Mechanical edit, rename, single command | mechanical-worker | — | small |
| Backend, API, database, endpoint | coder-back | coder | mid |
| Frontend, UI, state, accessibility, motion | coder-front | coder | mid |
| Full-stack integration, vertical slices | coder | — | mid |
| Implement, add feature | coder | — | mid |
| Refactor, cleanup | refactor | coder | mid |
| Analyze, investigate | researcher | — | small |
| Test, coverage | tester | debugger | small |
| Debug, failing test | debugger | coder | mid |
| Review, PR review | reviewer | — | mid |
| Document, README | documenter | — | mid |
| Security, audit, auth | security | architect | frontier |
| Performance, optimize, profile | performance | — | small |
| Architecture, design | architect | — | frontier |
| Deploy, CI/CD, infra | platform | — | mid |
| AI, LLM, model routing, FinOps | ai | architect | frontier |

## Domain Squads

Use these for broad tasks that need multiple agents (never more than 5 at once):

```bash
downshift shift core        # coder, coder-back, coder-front, refactor, researcher, mechanical-worker
downshift shift quality     # reviewer, tester, debugger
downshift shift security    # security
downshift shift performance # performance
downshift shift support     # documenter
downshift shift leadership  # architect, platform, ai
```

## Routing Rules

### 1. Default to inline

Handle 1–2 point edits or tightly coupled serial changes inline. Delegate only
independent slices of 3+ points with disjoint files, heavy read-only exploration,
or mechanical multi-file sweeps.

### 2. Escalation

Sensitive tasks go through `security` or `architect` before implementation:

- **Security patterns** → `security` agent
  - authentication, authorization, oauth
  - encryption, secrets, credentials
  - security, vulnerability

- **Data / contract patterns** → `architect` agent
  - database schema, migration
  - api contract, breaking change

- **Payments / billing** → `security` or `architect` before implementation

### 3. Complexity

- **Simple task** (1–2 files): inline or single matching agent
- **Complex task** (3+ independent parts): `architect` decomposes into disjoint slices
- **Unknown task**: `researcher` traces and summarizes first

### 4. Tier Selection

Each agent declares `default_tier` in `agents/*.md`; the dispatcher can pass a hint downward:

```
[tier=small]    # Mechanical work: search, read, rename, single edit
[tier=mid]      # Most work: implement, review, debug, docs, platform
[tier=frontier] # Complex decisions: design, security, AI/FinOps
```

## Adding or Updating Agent Tiers

Edit `default_tier` in the agent's YAML frontmatter under `agents/*.md`
(`internal/routing/agenttier` reads those files directly).

Then update this document with the human-readable explanation.

---

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
