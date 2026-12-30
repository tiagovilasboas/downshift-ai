// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

// toolsHelp covers the built-in tool deny list.
var toolsHelp = map[string]string{
	"tools": `downshift tools — Deny the built-in tools no recent session called

Usage:
  downshift tools deny-unused [--scope local|user] [--mcp] [--harness NAME] [--dry-run] [--yes] [--json]

Reads the newest sessions of the last 30 days of each harness that has a tool
deny setting and lists the built-in tools they loaded but never called; the
same list as doctor's unused-tools row. With fewer than 10 sessions nothing is
judged unused. A protected tool (the subagent, search, read and write tools) is
never offered. It also shows each MCP server's size per turn and how many
sessions called it; --mcp denies the ones none called. It shows each tool's size per turn and a diff of the settings
file, then asks before writing. Existing entries are kept and never reordered;
a tool already denied is shown as such and not added twice, so a second run
changes nothing. An invalid settings file, a wrong type under the deny key or a
linked file is refused and nothing is written. A backup is kept; start a new
session for the change to apply.

Flags:
  --scope local   sessions started in this directory; writes the project's local settings file (default)
  --scope user    every session; writes the user settings file
  --mcp           also deny the MCP servers no session called
  --harness NAME  only this harness
  --dry-run       show the tools and the diff, write nothing
  --yes, -y       do not ask before writing
  --json          candidates, target, written and backup as JSON; without --yes nothing is written

Examples:
  downshift tools deny-unused --dry-run
  downshift tools deny-unused --scope user --dry-run

Next: downshift doctor, whose unused-tools row lists the same tools
`,
}
