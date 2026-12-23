// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

// panelHelp is `downshift panel`, the band and pane outside a mod.
var panelHelp = map[string]string{
	"panel": `downshift panel — The agents band and pane for Codex, Antigravity and Claude
Code in a terminal (the same rules and copy as the downshift-agents mod)

Usage:
  downshift panel [--harness=codex|antigravity|claude-code] [--session=ID] [--bar|--json|--stream] [--all] [--details] [--once]

Flags:
  --harness=H      Whose conversation (default codex)
  --session=ID     Conversation id (default: CODEX_THREAD_ID or
                   CLAUDE_CODE_SESSION_ID, else the latest)
  --bar            The band only
  --json           The whole view as JSON, once
  --stream         One JSON view per line read on stdin
  --all            Every agent, not only the active ones
  --details        The task list, each agent's models and the Compactor
  --once           Print once and exit
  --interval=D     Redraw interval (default 3s)

Examples:
  downshift panel
  downshift panel --bar --once
  downshift panel --harness=claude-code

Next: in the Codex desktop app, open the same pane as a tab: + and …, then Downshift
`,
}
