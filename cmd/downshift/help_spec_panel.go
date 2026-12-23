// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

// panelHelp is `downshift panel`, the band and pane outside a mod.
var panelHelp = map[string]string{
	"panel": `downshift panel — The agents band and pane for Codex, Antigravity and Claude
Code (the same rules and copy as the downshift-agents mod), in a terminal or a
browser on this machine

Usage:
  downshift panel [--harness=codex|antigravity|claude-code] [--session=ID] [--web [--port=N]|--bar|--json|--stream] [--all] [--details] [--once]

Flags:
  --harness=H      Whose conversation (default: the one whose session variable
                   is set; with none or several, codex, and it says so)
  --session=ID     Conversation id (default: CODEX_THREAD_ID,
                   CODEX_SESSION_ID or CLAUDE_CODE_SESSION_ID, else the latest)
  --web            Serve the pane to a browser: prints one URL with a token,
                   listens on 127.0.0.1 only, runs until Ctrl-C and stops by
                   itself after 30 minutes without a request. It opens no browser
  --port=N         Port for --web (default: a free one). With it the URL
                   stays the same across restarts, so an open page reconnects
  --bar            The band only
  --json           The whole view as JSON, once
  --stream         One JSON view per line read on stdin
  --all            Every agent, not only the active ones
  --details        The task list, each agent's models and the Compactor
  --once           Print once and exit
  --interval=D     Terminal redraw interval (default 3s)

Examples:
  downshift panel
  downshift panel --bar --once
  downshift panel --harness=claude-code
  downshift panel --web

Next: in the Codex desktop app, open the same pane as a tab: + and …, then Downshift
`,
}
