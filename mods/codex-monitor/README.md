# Downshift for Codex: band and pane

The Codex counterpart of the Claude Code mod [`downshift-agents`](../downshift-agents/README.md):
the same band and dashboard pane, with the same figures, rules and copy.

> Downshift by Tiago Vilas Boas
> https://github.com/tiagovilasboas/downshift-ai

## Where it shows

Codex has no mod API: no band above the prompt and no side pane a tool can
draw. So the same content sits next to Codex instead of inside it.

| Surface | Band | Pane |
| --- | --- | --- |
| Codex desktop, macOS | the menu bar | a floating pane beside Codex: shown while Codex is in front, hidden when you switch apps, and opened by itself (without focus) when a subagent is spawned |
| Codex CLI, any OS | `downshift panel --bar` in a split | `downshift panel` in a split (tmux pane or second tab), refreshed every 3 s |

The Codex CLI `[tui] status_line` only takes built-in items, so it cannot run
the band.

## Same behaviour as Claude Code

Ported rule by rule into `internal/agentpanel` (Go), with tests there:

- **Band** (`band.tsx`): brand and version (`↑ vX` when a release is newer),
  tasks meter, agents running and failed, the task in progress, blocked tasks,
  and `Compact ~24.1k*`, `Compact 3/10`, `Compact —` or `Downshift n/a`.
  Segments give way in the same order when there is no room. Hide band / Show band hides it.
- **Pane**: DOWNSHIFT AGENTS with the LIVE pill (Downshift read, not "work
  running"), Tasks, three tiles (agents, tokens saved, on a lighter model),
  Agents with the orchestrator as root, the Efficiency card (quota and
  rework), and the buttons All agents / Active only, Details / Less,
  Hide band / Show band and Refresh. Details expands in place.
- **Agents** (`agent-row.ts`, `stale.ts`): live and failed first, at most five
  rows, `+N more`. A running agent silent for 120 s is stale and stays listed
  as live for 10 minutes. An interrupted or closed turn is cancelled, never completed.
- **Savings** (`savings.ts`): this harness's figures only (`codex`). A figure
  Downshift did not observe is left out, never shown as 0. Tokens saved are the
  Compactor's estimate, marked `*`.
- **Language**: the copy is read from the mod's `en.ts` / `pt.ts`, chosen by
  `LC_ALL`, `LC_MESSAGES`, `LANG` (the app passes the macOS language).

What Codex provides in place of Claude Code's events, all read from its own
rollouts (`$CODEX_HOME/sessions`, `internal/adapters/codex/roster.go`): the
task list is the conversation's latest `update_plan`; agents are the threads
whose `session_meta` names the conversation, with their parent, role and the
task name the orchestrator gave the spawn; their state is each rollout's
start/end events. Message and tool text is never read into the view.

## Run

macOS app (builds on first run and when the sources change):

```bash
mods/codex-monitor/run.sh
```

With no argument it follows the latest Codex conversation. To pin one, pass its id.

Terminal (CLI or any OS):

```bash
downshift panel
```

`--bar` shows the band only, `--all` lists every agent, `--details` expands,
`--once` prints once and exits, and `--session ID` pins a conversation.

## Data handling

One long-lived process: `downshift panel --stream`, asked for a frame every
3 s. Prompts, transcripts and file paths never leave it.
When an update replaces the `downshift` binary, that process ends after its next
answer and the app starts the installed one, so the pane shows the new version
without a restart. If the installed binary does not start, the pane keeps the
running version and says what to do.
Labels are cut to 80 characters and stripped of control characters.

## Develop

```bash
go test ./internal/agentpanel ./internal/adapters/codex
```

Licence: Apache-2.0, see the repository's [LICENSE](../../LICENSE).
