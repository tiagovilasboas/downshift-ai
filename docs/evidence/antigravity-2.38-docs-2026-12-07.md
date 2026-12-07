# Antigravity App 2.38: capabilities in the vendor docs (2026-12-07)

Downshift by Tiago Vilas Boas
https://github.com/tiagovilasboas/downshift-ai

What the vendor's own pages said on 2026-12-07. This is a documentation read, not
a live run, except the one observation at the end. The
[2.21.1 observation](antigravity-executor-ack.md) is a separate, older record.

The latest App version in the changelog is **v2.38.0** (December 3, 2026). The
pages read here describe no "Antigravity 3.0".

## Facts

| Fact | Source |
|---|---|
| App v2.38.0 is marked latest; it names continuing automations, an account privacy toggle and a context quota indicator. `/swarm` arrived in v2.31.0, Gemini 4 Neon in the App in v2.34.0. | https://antigravity.google/docs/changelog |
| Hook events: `SessionStart`, `PreToolUse`, `PostToolUse`, `PreInvocation`, `PostInvocation`, `Stop`. | https://antigravity.google/docs/hooks |
| Hook files: `.agents/hooks.json`, `~/.gemini/config/hooks.json`, a plugin's `hooks.json`. `timeout` is in seconds, default 30. | https://antigravity.google/docs/hooks |
| `PreToolUse` output: `decision` (required) and `overwrite` (shallow top-level merge into `toolCall.args`). `allow` delegates to the next hook or default policy; `auto_approve` is a separate value. | https://antigravity.google/docs/hooks |
| `invoke_subagent` arguments: `Subagents`, an array of specs with `Prompt`, `Role`, `TypeName`, `Workspace` (optional). **No `Model` field is listed.** | https://antigravity.google/docs/hooks |
| `PostToolUse` receives the tool call (`id`, `name`, `args`), `stepIdx` and `error`, not the tool output. | https://antigravity.google/docs/hooks and https://antigravity.google/docs/build-plugins |
| All hooks receive `modelName`, the model handling the invocation. | https://antigravity.google/docs/hooks |
| Custom agents: `.agents/agents/<name>.md` or `~/.gemini/config/agents/<name>.md` (or `<name>/agent.md`), or a plugin's `agents/`. Frontmatter `model`: `inherit` (default), `flash`, `pro`. A tier, not a model ID; no effort field is listed. | https://antigravity.google/docs/subagents |
| The plugin authoring page lists one more tier for the same field: `flash_lite`. The two pages disagree. | https://antigravity.google/docs/build-plugins |
| Thinking levels `Low`, `Medium`, `High`, plus `Extra` on Gemini 4 Neon and Hydrogen. `agy models` lists the model IDs of the account. | https://antigravity.google/docs/models |
| Orchestrator pairs a planner (Gemini 4 Neon, Gemini 4 Carbon, Claude Opus 5.5) with an executor (Gemini 4 Hydrogen, Gemini 4 Neon, Claude Sonnet 5.5) in one agent. The executor hands back on friction, such as a verification step that fails twice; the planner reviews longer tasks. `--effort` and `/effort` do not apply to it. Plan limits apply. | https://antigravity.google/docs/models |
| `/swarm` (preview): the conversation becomes the coordinator of named workers on one shared board, usually with a `@verifier` per two to four workers. Workers run on the conversation's model unless the prompt asks otherwise. Waiting members use no tokens; a member out of quota pauses. | https://antigravity.google/docs/swarm |
| Plugins: `plugin.json` or `.antigravity-plugin/plugin.json`, with `skills/`, `rules/`, `agents/`, `mcp_config.json`, `hooks.json`. Install to `.agents/plugins/` or `~/.gemini/config/plugins/<name>/`; check with `agy plugin validate`. | https://antigravity.google/docs/plugins and https://antigravity.google/docs/build-plugins |
| App skills: `.agents/skills/` and `~/.gemini/config/skills/`, one `SKILL.md` per folder. Plugins bundle more under `skills/`. | https://antigravity.google/docs/skills |

## Not found or not reviewed

- `https://antigravity.google/docs/automations/` and `/docs/scheduled-tasks/`
  answered 404. The navigation links `/docs/commands/automation/` and
  `/docs/commands/schedule/`, which were not reviewed.
- `https://antigravity.google/docs/usage/` and `/docs/quota/` answered 404.
  `/docs/cli/commands/usage/` and `/docs/plans/` answer 200 and were not reviewed.
- `/agy-customizations` is listed in the navigation and its page
  (`/docs/commands/agy-customizations/`) answers 200, but its content was not
  reviewed.

## What this means for Downshift

- The adapter writes `Subagents[i].Model`. With no such field in the 2.38 hooks
  page, that rewrite is **unverified** on current builds until a captured 2.38
  payload and a child's executed model show it.
- What Downshift can and cannot honor:
  [harness matrix](../reference/harness-matrix.md#antigravity-app-238-documented-surface-2026-12-07).

## One live observation (App 2.38.0, 2026-12-07)

Not part of the vendor read above. A workspace `.agents/hooks.json` with a `Stop`
hook fired in a new project. The payload carried `terminationReason: "ERROR"`
(the plan quota was exhausted, HTTP 429), `modelName` with the thinking level in
the name (`claude-sonnet-5-5-medium`), and `rootConversationId`, a field the
hooks page does not list. No subagent ran, so the `invoke_subagent` arguments on
2.38 are still unobserved.
