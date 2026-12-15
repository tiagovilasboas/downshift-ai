# Verification evidence

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Cost alone cannot show whether a cheaper subagent checked its work. On Claude
Code, `SubagentStop` reads the child's transcript and records the last recognized
test, lint or type-check command's result alongside its usage event.

The `verification-report` command was removed (2026-10-26). The values below describe the field on usage events; the direction is in [routing v2](../design/routing-v2.md).

| Value | What the sensor observed |
|---|---|
| `passed` | The last recognized check's matching tool result had `is_error: false` |
| `failed` | The last recognized check's matching tool result had `is_error: true` |
| `none` | No recognized completed check was found, or the transcript could not be read safely |
| `unrecorded` | The usage event has no verification field, for example an older record |

The allowlist includes commands such as `go test`, `go vet`, `pytest`, `npm test`,
`tsc` and `eslint`. Unrecognized commands do not count. The sensor pairs Bash
tool calls with their results and keeps the last recognized result; it does not
interpret assertions, shell output or the scope of the tests. A wrapper that
swallows failures can produce a misleading success signal. Command text and
output are not persisted by this sensor.

**Limits:** `passed` is not task acceptance, security approval or proof of
correctness. `none` does not prove that no verification happened. Coverage is
the share of usage events with a recognized verification field, not test
coverage. `token_calls` counts usage events with token counts; it is not a cost
or billing measure. Other harnesses have no equivalent validated child-usage
sensor today.

Guia: interpret these values using this contract (inferencial, behaviour).
Sensor: transcript matching (computacional, behaviour).
Code: `internal/adapters/claudecode/verification.go`, `internal/childend/record.go`.

## Main session

`downshift discover` applies the same allowlist to the main session's own
turns, from the Claude Code and Codex transcripts, and counts the turns that
edited code by how they ended: `verified`, `failed`, `unchecked` (no check after
the last edit) or `unknown` ([cli.md](../reference/cli.md#downshift-discover)).
It reads `is_error` on Claude Code and the printed exit code on Codex. A Codex
`exec` call that runs a check together with other commands has one output for
all of them, and a Claude Code check run in the background returns before it
ends, so both are `unknown`. The same limits apply: `verified` is a
check that passed, not a check that covers the change.

The Codex reading was checked against real Codex CLI 0.163 sessions, which
ended `verified`, `failed` and `unchecked` as expected; their trimmed tool
calls are the fixture `internal/missedsavings/testdata/codex-rollout-0.163.jsonl`.

Code: `internal/checkcmd`, `internal/missedsavings/turns.go`.

For actual delivery quality, follow the
[evidence ladder](evidence.md) and [benchmark protocol](benchmark-protocol.md).
