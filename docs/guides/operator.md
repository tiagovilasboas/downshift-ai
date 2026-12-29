<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Operator guide: one week, one export

You are asked for one thing: use Claude Code as you normally do for seven days with Downshift
installed, then run two commands and share what the second one prints. That export is the evidence
[beta exit](../reference/beta-exit.md#pillar-2--multi-user-evidence) needs from people who are not
the maintainer. It holds counts and token totals only. Absolutely no prompts, file paths,
repository names, session IDs, model text, hostnames, or usernames leave your machine.

**2026-11-02:** there is no control group any more, so the export holds the routed spawns only.

| | |
|---|---|
| Time | About 10 minutes on day 1, about 5 minutes on day 8. Nothing in between |
| Harness | Claude Code. It is the only harness where completion and tokens per task are measured today |
| What you share | One JSON file printed by `downshift export --days=7` |
| What changes for you | Nothing. Every subagent spawn is routed |

## Day 1: install and start

1. **Install a build that has `downshift export`.** The command ships from v0.5.1 (v0.5.0 was tagged but published no binaries). Check with
   `downshift export --help`: it prints the export's help. `unknown command "export"` means the
   build is too old; install from `main`:
   ```bash
   go install github.com/tiagovilasboas/downshift-ai/cmd/downshift@main
   ```
   A later release from the [Releases](https://github.com/tiagovilasboas/downshift-ai/releases) page
   works too. See [install.md](install.md) for the installer and PATH notes.
2. **Wire the hooks.** `downshift setup` finds Claude Code and merges its hooks, with a diff and a
   backup. Then `downshift doctor` must show the Claude Code hooks as wired.
3. **Start from zero.** `downshift report clear --yes` moves the old logs to a dated backup, so
   the week only counts this week. Write down the time you ran it.
4. **Write down four facts** for the day-8 post: the Claude Code plan you are on, the output of
   `downshift --version`, the start date, and the harness (Claude Code).

## Days 1 to 7: work normally

- Use subagents the way you usually do. Do not pick tasks for the test.
- Keep the same Downshift binary all week. A new binary mid-week starts a new week.
- Do not pause routing (`/downshift:status --pause`). Paused spawns are left out of the figures and
  shrink the sample.
- `downshift report` shows where the week stands at any time.

## Day 8: export and share

```bash
downshift report --days=7
downshift export --days=7 > downshift-export.json
```

Run `report` first. It checks the compactor's post-run cuts against the transcripts, and `export`
only reads back the result. A cut that was not checked counts as saved, so `compactor_avoided` can
be too high. In the export, `data_quality` shows how far the check reached: `post_run_checked` should
be equal or close to `post_run_cuts` (commands that run between the two add a few unchecked cuts). If
it is far below, say so when you post, with any warning `report` printed.

Open the file and read it before you share it. It has these fields and nothing else:

| Field | What it holds |
|---|---|
| `schema`, `window_days`, `generated_at` | Format version (`6`), the window, when it was made |
| `routed` | `spawns`, `ended`, `completed`, `reworked` (counts) |
| `tokens` | `routed_billable`, `compactor_avoided`, `compactor_avoided_direct` (token totals; `compactor_avoided` is the same figure as `downshift report`'s Compactor tokens, direct runs included; `compactor_avoided_direct` is the part from direct runs, so the harness rows plus it equal `compactor_avoided`) |
| `token_ratio` | The bytes-per-token ratio behind `compactor_avoided`: `bytes_per_token`, `calibrated`, `steps`, `sessions`, `window_days`, `source` (a log-format code or `assumed`), `measured_at`, `age_days`, `freshness` (`fresh`, `stale` or empty) |
| `harnesses` | Per harness name: `session_billable`, `below_session_billable`, `fallback_billable`, `fallback_below_billable`, `unobserved_spawns`, `cache_read`, `compactor_avoided` (never summed across harnesses; direct runs are in no row) |
| `data_quality` | How far to trust the totals: `window`, `honor_state` (`checked`, `partial`, `not_checked` or `none`), `post_run_cuts`, `post_run_checked`, `checked_at`, `skipped_lines`, `failed_files` |
| `note` | A fixed sentence saying what the export is |

It never contains prompts, task text, file paths, repository names, session IDs, model names, hostnames,
or usernames. The command validates its own output against a strict allowlist of field names and
values, and refuses to print anything that does not pass. That check is continuously tested in
`internal/operatorexport`.

### Submitting your export

1. Copy the output of `downshift export --days=7` or attach `downshift-export.json`.
2. Open an issue with the [`stats-export` template](https://github.com/tiagovilasboas/downshift-ai/issues/new?template=stats-export.md) and paste the contents of `downshift-export.json` in its Export block, not the output of `downshift stats --export` that the template mentions. Set the days window to 7 and add the four facts noted on Day 1 (Claude Code plan, `downshift --version`, start date, end date).
3. A public GitHub handle is sufficient as your contributor reference (or state that you prefer to stay anonymous in release notes).

> [!TIP]
> Use `downshift export`, not `downshift stats --export`. The `downshift export` command produces a minimal, allowlisted JSON payload designed specifically for multi-user evidence, whereas `stats --export` is the larger diagnostic format for maintainer analysis.

## Afterwards: undo

- `downshift setup --undo` takes back the last `setup` run; add `--all` to restore every file `setup` wrote.
- `downshift report clear --yes` again if you want the week's logs out of the way.

## What your export can and cannot show

One week from one operator is a direction, not a result. It shows how many routed spawns ran,
ended and completed on your work, their billable tokens, and how many were redone. It has no
unrouted side, so it cannot show that tokens were saved, and it cannot show a money saving: the
export has no prices. The maintainer combines two or more independent exports, keeps each
one's sample size and limits next to its number, and publishes the summary linked from
[beta-exit.md](../reference/beta-exit.md).

For a team running two weeks with three or more people, use the [pilot](pilot.md) instead.
