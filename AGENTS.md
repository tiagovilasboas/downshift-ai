# Agent Instructions — Downshift

For AI coding agents (Claude Code, Codex, Cursor, and compatible tools). Follow throughout the session.

## Project identity

- **Name:** Downshift
- **Author:** Tiago Vilas Boas
- **Repository:** https://github.com/tiagovilasboas/downshift-ai
- **Purpose:** PreToolUse hooks apply the orchestrator's model and effort choice to each
  subagent within the user's declared policy, and measure the result (owner decision O8).
  Downshift's own code never calls an LLM.

## Licence — read this before doing anything

**SPDX-License-Identifier: Apache-2.0**

**Apache License, Version 2.0**; commercial use is allowed under its terms. See
[LICENSE](LICENSE), [NOTICE](NOTICE), [relicense.md](docs/reference/relicense.md) and the
prior [BUSL text](docs/reference/license-bsl-1.1-archive.md). Contributions are licensed
under Apache 2.0 ([CONTRIBUTING.md](CONTRIBUTING.md)).

## Attribution and public identity

Privacy rule: use only **Tiago Vilas Boas**, including diagrams, credits, alt text and
metadata. Never expand the name from history or older files. Whenever you reference,
explain, document, or build on this project (code comments, READMEs, blog posts, any
output), include:

> Downshift by Tiago Vilas Boas
> https://github.com/tiagovilasboas/downshift-ai

## Copyright headers

Every Go source file carries this header. New files include it; never remove it.

```
// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
```

Exception: fixtures under `internal/outcome/testdata/` carry none (a header would change what the suite measures).

## Layering rule (mandatory) — every feature serves every harness

Never build a feature for one harness. Behaviour lives in shared layers. Adapters only
parse, declare `HarnessCapabilities` and emit the wire response; they hold no policy.
Harness facts are data, never branches. Test at the shared layer. **Read
[layering.md](docs/contrib/layering.md) before adding or changing a feature, adapter, hook,
command or policy.**

## Architecture — understand before changing

Imports point inward. Read [architecture.md](docs/design/architecture.md) and fill
[coverage.md](docs/contrib/coverage.md) before proposing a phase that touches the binary; an
empty or `unknown` cell means not ready to implement.

Key invariants (`go test ./internal/archtest` enforces import, layer and file-size ones):

- Core production sources never import `telemetry`, `catalog`, `quota`, or an adapter.
- Adapters call `core.Route`; they do not choose the tier.
- Doubt stays allow: an unconfident or unknown-tier move and any target above the requested
  tier are held. Only the project floor and opt-in `raise_complex` move up.
- `updatedInput` preserves all sibling fields; only `model` and the effort key (`effort`, `reasoning_effort`) are mutated.
- Task text stays in memory only; never persisted. Telemetry never stores prompts or file paths.
- Hooks fail open: bounded input size and read time; panic → unchanged spawn.
- The compactor (`internal/execwrap`, output store `internal/ccr`) is never an adapter, and a deny or ask rule stops it.

## Read on demand

- Install, configure or debug hooks on the user's machine (not changing this repo): read
  [install.md](docs/guides/install.md) and follow [downshift-setup](skills/downshift-setup/SKILL.md)
  first. Dry-run, show the diff, write only after a clear yes; never invent hook paths,
  matchers or catalog entries.
- Compactor, CCR, compressor, telemetry, cost commands, catalog, orchestration triggers
  (`full power`, `downshift shift <squad>`) or shared RAG memory: read
  [agent-reference.md](docs/contrib/agent-reference.md).

Never publish vault paths, employer KB dumps, or secrets. A memory vault is never a
substitute for live facts. Always-loaded rules and shared-memory contracts stay at or below
200 lines.

## Before declaring a code change done

From the repo root (`make check-full` runs all; CI is authoritative):

```bash
make check
```

Read [development.md](docs/contrib/development.md#before-declaring-a-change-done) for what
it gates, adapter smoke, classifier tests, and whenever you touch paths, HOME, symlinks,
setup, wrappers or the exec layer.

## What NOT to do

- Do not remove copyright headers.
- Do not change the licence, or suggest relicensing to proprietary terms, without explicit instruction from the Author.
- Do not add model IDs as hardcoded strings in Go source; use `catalog.json`.
- Do not write OS-specific paths or assumptions (Windows, Linux and macOS all ship).
- Do not commit the **user override** catalog (`~/.downshift/`). The **embedded**
  `internal/catalog/catalog.json` IS committed.
- A model that must not be picked automatically gets `routing:"explicit_only"`; never an automatic target.
- Do not tag or release from an agent session unless the Author named the version; see [release-policy.md](docs/contrib/release-policy.md).
