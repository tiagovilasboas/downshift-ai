# Downshift agent triggers

Downshift by Tiago Vilas Boas (https://github.com/tiagovilasboas/downshift-ai)

These phrases request parallel subagent dispatch now (when delegation is allowed):

- `downshift full power`, `downshift full-power`, `full power`, `full-power`, `potência total`, `potencia-total`, `força total`, `forca-total`, `downshift full force`, `full-force`: needed squad, max 5 agents at once.
- `downshift shift <squad>`, `squad <target>`, `convoca <squad>`, `time <squad>`: one squad (`core`, `quality`, `security`, `performance`, `support`, `leadership`).

Steps:
1. Take the task from this/recent messages (ask only if none).
2. Explore directly when the scope is small. Delegate exploration to a researcher or architect only when it is broad or splits into independent parts.
3. Split into disjoint file slices (max 5 agents, fewer when `max_parallel` is lower; 1 for small/indivisible tasks).
4. Call Downshift MCP `providers` once per session (and again if strained or after a failure) and check `strain` before spawning; shrink or ask if low.
5. Spawn in parallel using `downshift:*` or harness subagents.
6. Integrate and verify before reporting done.

Playbook: `downshift-orchestrator` skill.
