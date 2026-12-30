// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

// writeHelp covers the command that has the small model of the current harness
// write a new file.
var writeHelp = map[string]string{
	"write": `downshift write — Have your harness's small model write a new file like an existing one

Usage:
  downshift write --task "..." --to <new file> <file to follow>... [--harness NAME] [--model ID]

Flags:
  --task TEXT      What the new file must do
  --to PATH        The file to create, inside the working directory
  --harness NAME   claude-code or codex (default: the one this runs in)
  --model ID       Another model of that harness (default: its small one)

The files to follow go to one separate model call, and its reply is saved as the
new file, so neither enters the conversation. Name every file the new one
depends on: the model sees nothing else. An existing file is never replaced. The
call spends your plan's tokens; the last line (stderr) says how many. The result
is not checked: run its test or build. Limits on the files are those of ask.
Exit 0 when the file was written, 1 when it was not, 2 on bad arguments.

Examples:
  downshift write --task "Same cases for Load" --to load_test.go save_test.go load.go
  downshift write --task "A stub for the queue client" --to queue/stub.go cache/stub.go queue/client.go

Next: run the test or build of the new file
`,
}
