# Routing Matrix

Squads, agents, default tiers and delegation rules live in one place, so they cannot
drift apart:

- [Orchestrator skill](../../skills/downshift-orchestrator/SKILL.md): which agent and squad
  to use, tier and effort by kind of work, and when to delegate.
- [Agent catalog](README.md#agent-catalog-15-lean-agents): each agent's domain, mode,
  default tier and playbook.
- `agents/*.md`: the source of `default_tier`, read by `internal/routing/agenttier`.

A `[tier=...]` hint only moves a spawn down. To move up, pass a `model` of the higher tier.

---

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
