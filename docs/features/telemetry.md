# Telemetry & Observability

Downshift records every routing decision locally so you can measure savings,
debug issues, and validate changes. These records never leave your machine.

## Privacy First

All telemetry is:

- **Local only** — stored in `~/.downshift/events.jsonl` (`DOWNSHIFT_EVENT_LOG` overrides the path)
- **No network** — no routing, token or command record is sent to external services
- **No prompts** — task content is never logged

## Install count

Accepting `downshift setup` (or the setup that `downshift update` runs) also accepts
counting the install. Setup shows it before the question, as the file
`~/.downshift/install.json`.

- **What is sent:** one random id, created on your machine for this only. No
  version, system, name, path, prompt or usage figure.
- **When:** at most once per day of use, from a separate process, so no hook waits.
- **Where:** `https://downshift-ai.app/api/installs/`, which stores the id and the
  last day it was seen. The function does not store the IP address. An id not seen
  for 13 months is deleted.
- **What for:** the number of installs and of installs active in 7 and 30 days.
- **Off:** `downshift setup --no-count`; updates keep it off. `DO_NOT_TRACK=1` and
  `DOWNSHIFT_NO_NETWORK=1` also stop it, and CI is never counted.
- **Older installs** are not counted until they accept a setup that shows this.

## What's Recorded

Each routing event captures:

```json
{
  "timestamp": "2026-10-21T05:00:00Z",
  "harness": "claude-code",
  "complexity": "SIMPLE",
  "tier": "SMALL",
  "requested_model": "claude-sonnet-4",
  "final_model": "claude-haiku-4",
  "outcome": "rewrite_emitted",
  "input_tokens": 1200,
  "output_tokens": 450
}
```

### Event Types

| Outcome | Meaning |
|---------|---------|
| `rewrite_emitted` | Model was changed (savings occurred) |
| `allow` | No change needed (already optimal) |
| `baseline` | Spawn left unrouted by a session pause (older versions also wrote it for their control group) |
| `blocked` | Routing disabled or policy prevented |
| `fail_open` | The hook failed and the spawn went through unchanged |
| `error` | A hook failure record (error code only, no input); counted in no decision aggregate |
| `dci` | Legacy decision-intelligence record (DCI was removed 2026-11-01); the reader still recognises it as a non-decision row |

Other rows share the same log: `usage`, `resolved`, `child_ended`, `worker_ended`, `skill_used`, `mcp_tool` and `acceptance`.

## Viewing Telemetry

### Session Summary

```bash
downshift session
```

Output:
```
Session: abc123
Started: 2026-10-21 04:30:00
Duration: 35 minutes

Spawns: 12
  Routed: 10 (83%)
  Unchanged: 2 (17%)

Tokens:
  Without routing: 145,000
  With routing: 89,000
  Saved: 56,000 (39%)
```

### Historical Stats

```bash
downshift stats --days=7
```

### Export for Analysis

```bash
downshift report --days=30 --json > monthly.json
```

## Telemetry Schema

Events are stored as newline-delimited JSON (JSONL) in one file:

```
~/.downshift/events.jsonl
```

### Schema Version

The `schema_version` field tracks format changes:

```json
{
  "schema_version": "2",
  ...
}
```

Version 2 added:
- `actual_cost_usd` / `baseline_cost_usd` (legacy: older builds wrote them; the reader ignores them)
- `decision_intelligence` (legacy: DCI was removed 2026-11-01; the reader ignores it)
- `quota_status` for budget integration

## Rotation Policy

The log rotates by size, not by age; old backups expire by age:

- **Size** — rotates when it passes 20 MB
- **Backups** — keeps 3 rotated files, and deletes any whose last write is older than 90 days
- **Compression** — none

Change the limits with environment variables (`DOWNSHIFT_LOG_MAX_MB=0` turns rotation off):

```bash
DOWNSHIFT_LOG_MAX_MB=50 DOWNSHIFT_LOG_MAX_BACKUPS=5
```

## Aggregation

### By Harness

```bash
downshift stats --by-harness
```

It prints a Markdown table, one row per harness, tier and effort. Real output from one
operator's machine (2026-12-07, `--days=7`, rows cut):

```
# Spawns by harness, tier and effort

| Harness | Tier | Effort | Spawns | Applied | Held | Up | Down | Usage | In tok | Out tok | Cached tok |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| claude-code | mid | medium | 24 | 20 | 4 | 0 | 20 | 24 | 960 | 318577 | 22380796 |
| claude-code | small | low | 9 | 9 | 0 | 0 | 9 | 9 | 424 | 274668 | 16240902 |
| opencode | frontier | unobserved | 6 | 0 | 6 | 0 | 0 | 3 | 57851 | 199 | 55974 |

Held = the spawn ran unchanged (allow, blocked or a guardrail). Tier is the recommendation;
effort is applied only where the harness can (Codex today). Usage rows with tier (unlinked)
could not be tied to a decision. Figures are the tokens the harness reported, not a bill.
```

## Live Dashboard

```bash
downshift watch
```

Real-time terminal view of routing events:

```
05:01:23  claude-code  SIMPLE→SMALL  haiku    ✓ lower tier
05:01:45  cursor       MEDIUM→MID    sonnet   ✓ lower tier       
05:02:01  kirocrew     COMPLEX       opus     ○ no change
05:02:15  claude-code  TRIVIAL→SMALL haiku    ● paused session
```

Press `q` to quit.

## Debugging

### Why Was This Routed?

```bash
downshift session --why --session=<id>
```

Shows classification signals, tier selection, and model mapping.

## Integration

There is no Prometheus export.

### JSON Export

```bash
downshift stats --export
```

For custom dashboards and analysis.
