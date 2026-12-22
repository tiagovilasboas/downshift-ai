# Downshift Agents

A Claude Code mod that shows, beside the chat, what your session's subagents
are doing: task progress, a live subagent list, Downshift Compactor figures and
Downshift routing decisions. It only observes. It never calls a model and never
changes a model, prompt, tool result or routing decision.

> Downshift by Tiago Vilas Boas
> https://github.com/tiagovilasboas/downshift-ai

## What you get

- **A band above the prompt**: one line with the brand and version (and the
  newer release when there is one), the task meter, the agents running and
  failed, the task in progress, blocked tasks (only when there are some), and
  the Compactor's estimated tokens saved this session (before any saving, the
  compacted runs out of all runs, such as `Compact 3/10`, or `Compact —`; `Downshift n/a` when Downshift cannot be
  read). Segments drop as the terminal narrows. The band yields to a
  survey and keeps any other mod's band beneath its own row.
  `/ds-agents band` hides it and shows it again.
- **A dashboard pane** that opens by itself whenever a subagent is spawned.
  It takes no focus, and in a terminal under 144 columns it waits until the
  terminal is wider or you run `/ds-agents`. It holds only what you need at a
  glance, about twenty rows:
  - **Header**: Downshift and whether it is live; one quiet line under it when
    an update is available or Downshift cannot be read.
  - **Tasks**: done of total, the meter, the task in progress, and the counts
    that need a look (blocked, failed, stale) only when they are not zero.
  - **Agents**: active and total, then the orchestrator (the main session) as
    the root row and one row per agent under it: status mark,
    type · task, the model in short form with `⇄` when Downshift moved the
    spawn to another model than the one asked for, the peak context Downshift
    measured (`ctx 212.4k`, with `!` past the threshold), and the elapsed time.
    Running and failed agents come first, at most five rows; the rest are
    counted ("+2 more").
  - **Savings · this session**: tokens saved by the Compactor, the share of
    subagent tokens on a lighter model, the quota estimate, and rework (the
    last 30 days, labelled so). A figure Downshift did not observe is left
    out, never shown as 0; with none, there is no card.
  - **Buttons**: All agents / Active only (every agent of the session, or the
    rows that need a look), Details / Less, Hide band / Show band and Refresh.
  - **Details** expands the pane in place: every task with its status, detail
    lines under each agent (requested and effective model, tools, tokens,
    Downshift's reason), and the Compactor, Routing and Efficiency cards.
  - On the desktop app the same content keeps its graphic look: the logo and
    LIVE pill, the tasks bar, three tiles (agents, tokens saved, on a lighter
    model), the agent rows with their sprites, and one small Efficiency card
    with the quota estimate and rework.
- **`/ds-agents summary`**: the pane's figures as plain text, for surfaces
  that draw no pane.
- **`downshift report`**, in a terminal, is the full report: the binary's
  last 30 days, with the Compactor per family. The mod adds no report of its
  own.

| Command | Does |
| --- | --- |
| `/ds-agents` or `/ds-agents open` | open the dashboard pane |
| `/ds-agents close` | close it |
| `/ds-agents summary` | print tasks, agents and savings as text |
| `/ds-agents band` | hide the band above the prompt, or show it again |
| `/ds-agents help` | list the options |

## Language

The band, the pane and `/ds-agents` speak English or
Brazilian Portuguese. The first source that names a language decides, read at
each render and command:

1. Claude Code's `language` setting (`/config`), read like the theme; the host's `Default (English)`, shown when none was picked, is not a choice;
2. the locale environment: `LC_ALL`, then `LC_MESSAGES`, then `LANG`;
3. the runtime's `Intl` locale.

A value that starts with `pt` (`pt`, `pt-BR`, `pt_BR.UTF-8`) or reads
`portuguese` / `português` gives Portuguese; anything else, or a source that
cannot be read, gives English. Numbers follow it (`~14.4k` or `~14,4 mil`).
Product terms stay as they are: Downshift, model ids, tier names, harness and
command names. Every string lives in `hooks/shared/i18n/en.ts` and `pt.ts`, which
carry the same keys.

## Install

Needs a Claude Code build with the mod API. No minimum version is pinned:
the tests run against the mod API declarations, and the only live check
recorded in them was on Claude Code 2.1.328 (`hooks/shared/i18n/speak.test.tsx`).
The `downshift` binary on `PATH` is optional: without it, the pane says
Downshift is unavailable and why, draws no savings, and everything else still
works.

`downshift setup` installs it: it writes this folder to
`~/.claude/skills/downshift-agents/`, which Claude Code loads as
`downshift-agents@skills-dir` in every new session. The files go through the
setup diff, get a backup, and `downshift setup --undo` removes them;
`--no-mods` skips the mod. Setup leaves the folder alone when the marketplace
copy below is already enabled, and it removes this folder from a
`CLAUDE_CODE_PLUGIN_DIRS` export in your shell profile (shown in the diff), so
the mod never loads twice.

For this session only, from a clone of this repository:

```bash
claude --plugin-dir ./mods/downshift-agents
```

From the repository's marketplace instead of setup:

```bash
claude plugin marketplace add tiagovilasboas/downshift-ai
```

```bash
claude plugin install downshift-agents@downshift
```

## Where each number comes from

| Figure | Source | Kind |
| --- | --- | --- |
| Tasks done / total | `TaskCreate` / `TaskUpdate` results, else `TodoWrite` | measured |
| Agent status | `agent.spawn` and the agent's `turn.complete` reason | measured |
| Effective model | `turn.complete` usage, or Downshift's observed model | measured |
| Requested / decided model | the Agent call's `model`; Downshift's decision | stated, labelled as such |
| Agent tokens | `turn.complete` usage (input + output, cache read apart) | measured |
| Compactor raw and cut bytes | `downshift session --panel`, `compactor` block | measured by Downshift |
| Est. tokens avoided `*` | Downshift: cut bytes / 4 | **estimate**, always marked `*` |
| Routing counts, lower-tier workload | `downshift session --panel` for this session id | measured by Downshift |
| Efficiency per harness | `downshift session --panel`, `efficiency` block (the `downshift report --json` block, last 30 days) | measured by Downshift |

Rules the mod keeps:

- A model is called effective only with evidence. The pane names the model in
  short form; Details says whether it was observed, decided, requested or
  inherited.
- `⇄` marks a spawn Downshift switched to another model than the one asked
  for. Downshift moves a spawn down by default; it moves one up only through
  the project floor or `raise_complex`, and the mark is the same, so the
  requested and effective models in Details are the place to check direction.
- An agent is completed only when its own turn ends with an answer. An aborted
  turn shows as cancelled, an error or refusal as failed.
- Tokens below the session model are workload, not savings: the pane shows
  them as a share ("On a lighter model"), and its only "tokens saved" figure
  is the Compactor's, an estimate (bytes cut ÷ 4), marked `*`.
- With no tasks reported, the pane shows no total and no percentage.

## Stale agents and tasks

An agent is closed only by its turn ending, and a task only by a successful
`TaskUpdate`. When that event never comes (an interrupted session, a spawn the
engine never named), the count would stay on "1 running" for good. So a
30-second tick marks a running agent, or an in-progress task, `stale` once it
has been silent for 120 s. `/ds-agents summary` counts it apart, and the
pane keeps its row until it has been silent for 10 minutes; it stays counted
in the total after that. Nothing is deleted or completed by the sweep: a later turn closes a
stale agent, a tool call from it makes it run again, and a task a tool states
as in progress runs again. A turn under an id no spawn named closes the single
open provisional agent when exactly one exists; with several it is left to the
sweep. The tick stops itself once nothing is running. A refresh dropped by the
3 s gap is repeated once after it, so the last update is not lost.

The statusline "N subagents" comes from the Go side and is a cumulative spawn
count with no running state. It is unchanged here; a Go-side liveness package
was deliberately deferred.

## Data handling

- State lives in the session's `$.state`: agents (at most 100), tasks (at most
  200) and the last Downshift snapshot. Prompts, tool output and file paths
  are never stored. Labels are the Agent tool's short description, cut to 80
  characters.
- The mod runs one process: `downshift session --panel --session=<this
  session id>`, at most once every 3 s and always with a 4 s timeout. The mod
  makes no network request itself; the update notice comes from the binary's
  release cache, which `downshift session --panel` refreshes in a detached
  background process when it is missing or over 24 h old (at most one attempt an hour,
  none with `DOWNSHIFT_NO_NETWORK=1`).

## Limitations

- The pane's Compactor figure is this session's runs; direct calls with no
  session and the 30-day windows are in `downshift report`.
- There is no "last compaction" event and no emitted-bytes field. Raw minus
  cut bytes is only an approximation, so the mod does not show it.
- The task tools have no "failed" state. A task fails only if the tool says
  so. A stopped agent does not complete or fail any task.
- No reliable per-agent "waiting for permission" state is exposed, so none is
  shown.
- Elapsed time moves when an event arrives. The only timer is the 30 s stale sweep, which runs while something is running.
- Workflow agents are left out. Their ids match no agent list.
- `claude -p` draws no pane or band. `/ds-agents summary` still works there.

## Develop

```bash
claude plugin validate mods/downshift-agents
```

```bash
claude plugin test mods/downshift-agents
```

Layout, by what each folder does: `hooks/features/agents` (roster),
`tasks` (board), `downshift` (panel reader), `metrics` (labels and evidence),
`band`, `dashboard` and `command`. `hooks/shared` holds the state accessors
and the formatting.

Licence: Apache-2.0, see the repository's [LICENSE](../../LICENSE).
