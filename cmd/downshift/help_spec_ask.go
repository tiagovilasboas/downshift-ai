// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

// askHelp covers the command that answers a question about files with the small
// model of the current harness.
var askHelp = map[string]string{
	"ask": `downshift ask — Answer a question about files with your harness's small model

Usage:
  downshift ask --question "..." <file>... [--harness NAME] [--model ID]

Flags:
  --question TEXT  What you want to know about the files
  --harness NAME   claude-code or codex (default: the one this runs in)
  --model ID       Another model of that harness (default: its small one)

The files go to one separate model call, and only its short answer is printed,
with the location of each finding. The call spends your plan's tokens; the last
line (stderr) says how many. Files over 400 KB in total, binary files and files
that usually hold secrets are refused. Use it when you need an answer, not the
text: check the cited lines before you edit them.
Exit 0 on success, 1 when the model did not answer, 2 on bad arguments.

Examples:
  downshift ask --question "Which functions write to disk?" store.go cache.go
  downshift ask --harness codex --question "What does each job do?" ci.yml

Next: open only the lines the answer names
`,
}
