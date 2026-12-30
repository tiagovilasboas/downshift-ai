# Upshift: work on a mid model, fix on a strong one

Set the session to a mid model (in Claude Code, `/model sonnet`). When a delivery is still wrong,
type `/upshift` and say what failed. With the plugin, the command is `/downshift:upshift`.

In Claude Code the skill's `model` field applies to that turn, with the whole conversation, and the
next turn returns to the session model. It applies when you type the command, not when the model
runs the skill. Checked on 2026-12-29 with Claude Code 2.1.358, `claude -p`, default and auto
permission modes. Not checked: the interactive terminal and the Desktop app.

In other harnesses, switch with the harness's model picker, then type the command. We have not
verified that any of them reads the `model` field.

When the same failure repeats 3 times in a session, the compactor's warning also suggests asking
for a stronger model. It shows where Downshift compacts the command, in any harness, and never
changes the model. This trigger was not measured.

## What was measured

Local run of 2026-12-28: 4 coding tasks in Go from this repository, 3 runs each, per arm. Units are
list-price weighted tokens until a hidden check accepted the work, compaction included.

| Arm | Accepted | Units per accepted task |
|---|---|---|
| Strong model only | 12 of 12 | 3.46M |
| `opusplan` plus Downshift | 12 of 12 | 2.22M |
| Mid model, strong model for the corrections | 12 of 12 | 1.92M |

The third arm used 45% fewer units than the first (95% interval 42% to 48%).

## Limits

- A test script changed the model, resuming the session. The `/upshift` skill itself was not
  measured.
- The corrections were triggered by a hidden check. In real use, you notice the failure.
- Four tasks from one repository. The raw data is not published.
- There was no arm that stayed on the mid model for the corrections.
