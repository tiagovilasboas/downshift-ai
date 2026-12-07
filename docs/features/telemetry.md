# Telemetry & Observability

Downshift records every routing decision locally so you can measure savings,
debug issues, and validate changes — all without sending data anywhere.

## Privacy First

All telemetry is:

- **Local only** — stored in `~/.downshift/events.jsonl` (`DOWNSHIFT_EVENT_LOG` overrides the path)
- **No network** — nothing sent to external services
- **No prompts** — task content is never logged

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

The log rotates by size, not by age:

- **Size** — rotates when it passes 100 MB
- **Backups** — keeps 10 rotated files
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

```
Harness        Spawns  Routed  Saved
claude-code    1,234   89%     42%
cursor         567     85%     38%
kirocrew       234     91%     45%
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
