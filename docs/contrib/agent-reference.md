# Agent reference (on demand)

Detail moved out of `AGENTS.md` so every agent session loads fewer tokens. Read the
section you need; the mandatory rules stay in `AGENTS.md`.

## Context compressor

Routing is one token lever. The other is the native compressor
(`downshift context compress`, `internal/compressor`): it compacts an all-`ok`
`go test`, a clean `git status`, and repetitive logs only when safe mode is
given exit code 0. It preserves non-`ok` lines, search results, file lists,
and any non-zero exit. A default-format git log compacts to one line per commit. `context benchmark` does not measure
routing cost or accuracy. The compressor table is bytes from checked-in
fixtures, not tokens and not dollars.
Read [docs/design/context-optimization.md](../design/context-optimization.md) before
changing context handling or attributing savings to model routing alone.

A **companion** (`contextopt.Companion`) is an external tool the user runs next
to Downshift. Headroom is the default: detected on PATH, recorded by
`downshift context enable`, reported by `doctor`, never installed, launched or
wrapped by Downshift. When a companion is recorded, measured savings are not
routing alone. Guide and the other tools Downshift knows about (claude-code-setup,
task-observer): [docs/guides/companions.md](../guides/companions.md).

## Telemetry and cost reporting

Downshift records local routing decisions to `events.jsonl` in the state directory (`~/.downshift/events.jsonl`). Tasks, prompts, and file paths are never stored.

Exception: CCR (on by default; `DOWNSHIFT_CCR=0` turns it off; `"ccr": false` keeps only failed runs) stores raw compacted command output under `~/.downshift/ccr/`, locally, redacted by line and expiring. Telemetry still never stores it. See [docs/guides/ccr.md](../guides/ccr.md).

Commands for agents and operators to audit savings, costs, and optimization:
- `downshift stats`: display decision counts and estimated token savings (default: 30 days).
- `downshift stats --days=N`: filter metrics window to the last N days.
- `downshift stats --export`: generate sanitized, prompt-free JSON summary for audits and issues. See [docs/reference/stats-export.md](../reference/stats-export.md).
- `dsmon`: standalone terminal dashboard widget (`cmd/dsmon/launch.sh`).

---

Companions are detected and documented, never installed or wrapped.

## catalog.json — embedded vs user override

**Two distinct files:**

1. `internal/catalog/catalog.json` — the **embedded default**, committed to
   the repository and compiled into the binary via `go:embed`. This IS in the
   repo and IS versioned. Edit it to update model data for all users.

2. `~/.downshift/catalog.json` (legacy: `~/.harness-downshift/`) — the **user override**, personal data
   that lives outside the repo. This is excluded by `.gitignore`. The user
   creates it via `downshift models pull` or by copying `examples/catalog.sample.json`.

When the agent says "do not commit catalog.json", it means the **user override**
(under the state dir; see `docs/guides/config.md`), not the embedded default.

**Adding or updating a model:** edit `internal/catalog/catalog.json`. The
`_section` comment objects (entries with only a `_section` key, no `id` or
`harness`) are silently skipped by the parser — use them for readability.
Every real entry must have `id`, `harness`, `tier`, and `family`.

---

## Compactor exception

`internal/execwrap` (never an adapter): `downshift compact -- <argv>` rewrites
allowlisted commands with no metacharacters; `"exec": false`/`DOWNSHIFT_EXEC=0` turns it
off; a deny or ask rule stops it. CCR (`internal/ccr`, on by default since 2026-11-06;
`DOWNSHIFT_CCR=0` turns it off; `"ccr": false` keeps only failed runs) is the one store of
command output: [ccr.md](../guides/ccr.md). Balanced compaction (on;
`DOWNSHIFT_BALANCED=0` off) cuts an output over 16 KB only once CCR stored it.

Native compact works in any harness, supported or not: `downshift compact -- <command>` is
a plain shell command that needs no hook or adapter and keeps the real exit code, so tell
users it works even in an unsupported harness. Allowlist and auto-rewrite support:
[harness-matrix.md](../reference/harness-matrix.md).

## Orchestration triggers

`downshift full-power` (aliases `full power`, `potencia-total`) activates the agents needed
for the task within the session capacity and harness permissions; `downshift shift <squad>`
activates a domain (`core`, `quality`, `security`, `performance`, `support`, `leadership`).
No quotes: describe your task in chat, then say the trigger. See
[README §Agent Orchestration](../../README.md#5-agent-orchestration-context-triggers).

## Shared RAG memory

Maintainers may use a **private** Logseq vault (not in this repository) as durable shared
context across harnesses. Its contract is `pages/meta/harness-memory.md` in that vault. Do
not publish vault paths, employer KB dumps, or secrets in this repo; see
[publishing-boundaries.md](../reference/publishing-boundaries.md).

- Start memory or domain questions from the relevant scope hub.
- Verify live facts in their product system; the vault is durable context, not a
  replacement for runtime access.
- Do not add secrets, raw chat history, or transient UI state to the vault.
- `~/.codex/memories/MEMORY.md` is Codex-local runtime memory, not shared RAG input.
- Always-loaded rules and shared-memory contracts must remain at or below 200 lines; link
  to focused documents for detailed procedures.

## Post-spawn honor and usage seam

`downshift honor <harness>` and `downshift usage <harness>` are the generic entry points for the
two post-spawn observations (`internal/hookport`). They are not in `downshift help` because users
run the Claude Code names instead: `claude-code-post-tool-use` (records the model the child ran,
`resolved`) and `claude-code-subagent-stop` (child token usage and cost). Both Claude Code commands
call the same runners.

`downshift end <harness>` is the generic child-end entry (N5, `cmd/downshift/end.go`). The harness
adapter exposes `ParseChildEnd(payload) (hookport.ChildEnd, bool)` and nothing else; `internal/childend`
records `resolved`, `child_ended` and `usage` (pricing, linking, dedup, the child-end line) for every
harness. The two Claude Code commands above parse into the same `ChildEnd` and call the same recorder.
Declare the end event as data (`HarnessCapabilities.ChildEndEvent`, `UsageSource`) and add the matching
`internal/setup/targets.go` row; `TestSetupTargetsWireEveryChildEndEvent` and `TestEndParserMatchesDeclaredCapability`
keep data, parser and setup in step. Where no end event is documented, leave `ChildEndEvent` empty.

Only a harness whose own hook sends the field is registered in `hookPorts` (`cmd/downshift/main.go`).
Every other harness gets a port with nil functions, so the stage stays "unobserved" instead of
borrowing another harness's payload. To add a harness: implement its `hookport.Port`, register it,
then document its hook command. These observations feed the honest telemetry and real-cost pillars
in `docs/reference/beta-exit.md` (P1, P3), so keep the seam.

## Child end status and baseline source (E8, E7)

- `stats` prints "How children ended" and the export carries `child_status`, both from `Aggregate` (shared layer, only when non-zero).
- `child_ended` (`internal/telemetry/child_outcome.go`): a closed `ChildStatus` from
  `ClassifyChildEnd(event, tool_response.status, is_interrupt)`. The error text is
  never read. Recorded by `recordChildEnd` in the shared layer (`internal/childend`) for Agent/Task
  calls only. It is in `IsCostOnlyOutcome` and skipped in `Aggregate` before the
  decision count, so it can never move `total`.
- `baseline_source`: set to `requested` wherever a baseline cost is computed. The
  constant `telemetry.BaselineRequested` is the only producer. `inferred` and
  `declared` are not produced; adding one needs a reviewed design, and `inferred`
  must stay out of headline totals by default.

## Cost per session and subagent

