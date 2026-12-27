// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

// contextHelp documents the context and eval commands: context-budget, capsule, eval.
var contextHelp = map[string]string{
	"context-budget": `downshift context-budget — Fixed context each session loads

Usage:
  downshift context-budget [--harness=<id>] [--project=<dir>] [--json]

Reads the files a harness loads into every session (instruction files and
their imports, always-on rules, skill, agent and command listings) and
estimates their tokens per category against a review budget. The estimate is
bytes / 4, not calibrated. MCP tool descriptions are not measured. Reads
only; prints sizes and paths, never file contents; nothing goes to telemetry.

Flags:
  --harness  harness id (default: the current one, else every harness with files)
  --project  project directory (default: the working directory)
  --json     print JSON

Examples:
  downshift context-budget
  downshift context-budget --harness=codex --json

Next: trim the largest items it lists, then run it again
`,
	"note": `downshift note — Keep a short note across a compaction

Usage:
  downshift note '<text>'      save it (replaces the previous note)
  downshift note -             save it from stdin
  downshift note               read it back
  downshift note --clear       delete it

One note per session, up to 2000 bytes, for the constraints and next steps the
agent must not lose. Claude Code gets it back by itself after a compaction;
other harnesses use this command or downshift capsule. Off by default, because
it stores text on this machine: turn it on with "session_note": true in
context-optimization.json or DOWNSHIFT_SESSION_NOTE=1. Lines that look like a
secret are withheld, and the note expires 72 hours after the last save.

Flags:
  --session  session id or its hash (default: the session in the environment)
  --clear    delete the session's note

Examples:
  downshift note 'Do not touch folder X. Next: test the login.'

Next: downshift capsule, for the note and the stored outputs together
`,
	"capsule": `downshift capsule — Stored outputs to read back after a compaction

Usage:
  downshift capsule [--session=<id>]

Lists the command outputs Downshift cut and still keeps in CCR for one
session (id, program, size, exit, age; newest first, at most 10), with how to
read one back. Claude Code gets the same text automatically after a
compaction; other harnesses use this command. Shows no command arguments.

Flags:
  --session  session id, its hash or a hash prefix (default: the session in the
              environment, else the latest with stored output)

Examples:
  downshift capsule

Next: downshift retrieve <id>, to read one output back
`,
	"eval": `downshift eval — Deterministic eval runner

Usage:
  downshift eval --tasks=<file> --config=<file> [--out=<file>] [--repeats=N]

Runs each task x repeat in a throwaway git checkout (repo at commit), runs
your agent command there ({prompt_file} and {workdir} are replaced), then the
task's check. Pass = check exit 0. Downshift makes no model call; your agent
command does. Prints pass rate, consistency (all-pass / flaky / all-fail) and
median time per task. Runs your commands with your privileges, no sandbox.

Flags:
  --tasks    tasks JSON: [{id, repo, commit, prompt_file, check, timeout_s}]
  --config   run config JSON: {agent_cmd, repeats}
  --out      write the JSON results (runs and summary) to this file
  --repeats  repeats per task (overrides the config)

Exit: 0 all runs passed, 1 any failed, 2 usage or input error, 130 interrupted.

Examples:
  downshift eval --tasks=tasks.json --config=run.json --repeats=3 --out=results.json

Next: compare results.json before and after a model, effort or routing change
`,
}
