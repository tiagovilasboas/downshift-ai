// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

// readoutHelp covers the commands that only read: the health checklist and the
// figures measured from the local logs.
var readoutHelp = map[string]string{
	"doctor": `downshift doctor — Checklist: binary, hooks per harness, state, with a fix per failure

Usage:
  downshift doctor [--verbose] [--quiet] [--json] [--harness NAME] [--verify NAME]

By default: the checks that need attention, then one count per harness.

Flags:
  --verbose   Print every check, and every model without a verified efforts list
  --quiet     Print only the failed and warning checks
  --json      Machine-readable checklist
  --harness   Every check of NAME alongside global checks; MCP registration does not prove a connection
  --self-test Run isolated component probes (requires --harness); does not prove host execution
  --verify    Guide one real spawn and one shell command in NAME, then confirm both events arrived

Examples:
  downshift doctor
  downshift doctor --json

Next: open a new harness session, then run "downshift session"
`,
	"stats": `downshift stats — Decisions and the tiers spawns ran on

Usage:
  downshift stats [--days=N | --since=D] [--by-harness] [--detail | --export]

Flags:
  --days=N        Look back N days (default 30; 0 = all time)
  --since=D       Look back window: 24h, 7d, 2w (alternative to --days)
  --by-harness    Markdown table: spawns, tier and effort per harness
  --detail        Every figure: ledger, units, honor, quota, usage, per-session tokens
  --export        Print a pasteable JSON summary without prompts

By default: one figure per line, and any note on how far to trust them.

Examples:
  downshift stats
  downshift stats --days=7 --detail

Next: downshift report, for the rework and tokens per completed task of routed spawns
`,
	"report": `downshift report — Measured: routed spawns, tokens per completed task, rework per verdict

Usage:
  downshift report [--days=N | --since=D] [--json|--text] [--full]
  downshift report clear [--dry-run] [--yes]

Flags:
  --days=N   Look back N days (default 30)
  --since=D  Look back window: 24h, 7d, 2w (alternative to --days)
  --json     Machine-readable output
  --text     Plain columns for a terminal (same figures)
  --full     Every section, not only the summary

The default output is markdown a harness chat renders: the summary, the next
steps and the savings per harness. --full adds routing, efficiency, outcomes by
agent, quota and the Compactor section, which breaks down, per harness, each command family, why a
run was not compacted and why the hook left a command unwrapped.

clear moves every measurement log (routing, child-end, compaction, context and
compressor learning) to backups/report-clear-<time> in the state directory, so
the report starts again from zero. Config, policy, session models, model
discovery and quota are kept. It asks first; --yes skips the question and
--dry-run lists the files without moving them.

Examples:
  downshift report
  downshift report --days=14 --json
  downshift report --full
  downshift report clear --dry-run

Next: downshift session, to see one run as a tree
`,
	"export": `downshift export — Counts and token totals an outside operator can share

Usage:
  downshift export [--days=N]

Flags:
  --days=N   Look back N days (default 30; 0 = all time)

The one artefact an outside operator shares after a measurement week. It prints
JSON with counts and token totals only: no prompts, file paths, session ids,
model names, hostnames or usernames. It refuses to print anything a strict
allowlist of field names and string values does not pass, so nothing private
leaves the machine. Like downshift report, it first checks the compactor's cuts
against the transcripts, so a cut the model never saw is not counted as saved.
(This is a different command from downshift learning
export, which dumps the local compressor-learning store.)

Examples:
  downshift export
  downshift export --days=7

Next: downshift report, for the measured rework per routing verdict
`,
}
