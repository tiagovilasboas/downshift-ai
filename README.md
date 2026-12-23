<div align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/downshift-mark-darkbg.svg">
  <img src="docs/brand/downshift-mark-lightbg.svg" alt="Downshift mark" width="90">
</picture>

# Downshift

### Save tokens with Claude Code, Codex and other coding agents.

[![Latest release](https://img.shields.io/github/v/release/tiagovilasboas/downshift-ai)](https://github.com/tiagovilasboas/downshift-ai/releases) [![License: Apache 2.0](https://img.shields.io/badge/license-Apache_2.0-blue)](https://github.com/tiagovilasboas/downshift-ai/blob/main/LICENSE)

AI coding agents spend much of their context on test logs, build output and status dumps, and every subagent runs on your main model unless something sets another. That burns tokens and fills the context window. Downshift is an open-source CLI that compacts supported command output before the agent reads it, with failures and exit codes kept: 72.8% fewer bytes on a 202-fixture benchmark. It also applies the model and effort chosen for each subagent, within the policy you declare. Single Go binary.

Downshift is vendor-neutral and designed for multiple harnesses, including Claude Code and Codex CLI. The orchestrator chooses the model and, where the integration supports it, Downshift applies your policy locally. Claude Code is supported; Codex, OpenCode, KiroCrew and Kiro IDE are beta; Cursor and Antigravity are experimental. See the [harness matrix](docs/reference/harness-matrix.md) for capabilities and limitations.

[Get started](#get-started) · [Documentation](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/install.md) · [Harness support](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/harness-matrix.md) · [Evidence](#what-the-evidence-shows) · [Contributing](https://github.com/tiagovilasboas/downshift-ai/blob/main/CONTRIBUTING.md) · [Website](https://downshift-ai.app/)

[English](README.md) · [Português (Brasil)](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/pt-br/README.md)

**Open source · Apache 2.0 · Product status: beta**
</div>

![Downshift agents working together on a dark background](docs/brand/readme-media/hero.png)

## See it on one command

`go test -v` on one package of this repository, as the agent would read it, raw and through Downshift:

```text
$ go test -v ./internal/docscheck/                          # 1,655 bytes
$ downshift compact -- go test -v ./internal/docscheck/     # 163 bytes
Go test -v: PASS (19 passed, 0 failed, 0 skipped) in (cached)
Package: github.com/tiagovilasboas/downshift-ai/internal/docscheck
[downshift retrieve 8d11f1554dcf]
```

A failing test keeps its failure details and exit code, and `downshift retrieve <id>` returns the raw output.

If Downshift saves you tokens, **star the repository** (the ★ Star button at the top of this page) so other Claude Code and Codex users can find it.

## AI FinOps for coding agents

Downshift brings local AI cost observability and context engineering to coding agents: measure net token savings against the harness baseline, inspect subagent model and effort routing, and find missed optimization opportunities with `downshift report`, `downshift stats` and `downshift discover`. The orchestrator chooses the model; Downshift applies it within your policy without an additional LLM call. Reports distinguish measured compaction, estimates and relative quota units; they are not billing invoices or a centralized enterprise FinOps platform. Actual savings depend on the workload and harness. See [the evidence](#what-the-evidence-shows).

## Get started

Install a compatible release binary, choose your harness, review the proposed configuration, and verify the setup. For integrated routing, the relevant supported harness must be installed; the direct compactor can also be run as a standalone CLI. The interactive setup wizard can configure hooks, MCP, skills and session policy depending on your selections. It shows its proposed changes and asks before writing.

Release archives target macOS and Linux on arm64 and amd64, and Windows on amd64. Asset availability varies by release; check the release page for your platform and verification files. Homebrew (`tiagovilasboas/tap`), macOS/Linux (`install.sh`), and Windows PowerShell (`install.ps1`) are supported.

[Releases](https://github.com/tiagovilasboas/downshift-ai/releases) · [Installation guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/install.md) · [Quickstart](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/quickstart.md) · [Configuration](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/config.md) · [Update](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md#downshift-update) · [Undo setup](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md#downshift-setup) · [Uninstall](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md#downshift-uninstall)

```bash
# macOS & Linux (Homebrew)
brew install tiagovilasboas/tap/downshift

# macOS & Linux (arm64 / amd64)
curl -fsSL https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.sh | bash

# Windows (PowerShell, amd64)
irm https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.ps1 | iex

# In your repository:
downshift setup
downshift doctor

# Optional shell completions (bash, zsh, fish, powershell):
downshift completion zsh > "${fpath[1]}/_downshift"

# Later, on any OS: install the next release and refresh every harness
downshift update
```

[![Interactive setup detects harnesses, lets you choose components and review changes, writes after confirmation, then the user verifies the setup](docs/brand/readme-media/setup-flow.svg)](docs/brand/readme-media/setup-flow.png)

## New in v0.42.5

- **Cleaner `downshift doctor` sections and `last decision` (`#580`)**: each harness shows its own `<harness> mcp registered` row inside its own section (including OpenCode), and `resolved`/`child_ended` lifecycle rows no longer mask the last real routing decision.
- **OpenCode Gemini catalog tiers and deterministic `models list` (`#581`)**: adds `gemini-helium` (`mid`) and `gemini-4-neon` (`frontier`) for `opencode` and sorts `models list` deterministically by harness, tier, and model ID.
- **Fresh catalog tiers for cached `unranked` models (`#582`)**: `models.Resolve` safely rechecks cached `unranked` models against the embedded catalog while keeping `gateway: true`, explicit-tier, and `explicit_only`/`shadow` models protected.

- **47.8% smaller always-loaded steering (`#578`)**: `compact-steering.md` and `agent-triggers.md` shrink from `3,497 B` to `1,825 B`, fixing outdated shell-rewrite wording while keeping all required invariants.
- **`go -C <dir>` and `go -C=<dir>` support (`#578`)**: `execwrap` now allowlists and performs read-only checks for `go -C` invocations (`version`, `doc`, `env`, `list`) while rejecting malformed, repeated, or unsafe `-C` values.
- **Fail-closed read-only `gh api` GET (`#578`)**: strict allowlist of safe flags and single REST endpoint validation enable safe `gh api` GET compaction, blocking unknown flags, `--cache`, `-H`/`--header`, `--hostname`, `--`, non-GET methods, GraphQL, and full URLs.

- **The Codex tab shows only its own conversation (`#576`)**: it lists the agents of a conversation resumed weeks later, and says when its figures are old instead of staying `LIVE`.
- **`downshift doctor --verify` proves the hook (`#576`)**: a command wrapped by hand no longer passes for the shell hook, where the harness has one.

- **Less space between agents in the Codex tab (`#574`)**: more agents fit in the panel without scrolling.

- **One panel for the Codex app, in the Claude Code colors (`#572`)**: the tab uses the same green and orange as the Claude Code panel, readable in the light theme too, and replaces the floating pane and the menu bar band on macOS.

- **The panel inside the Codex app (`#570`)**: agents, tasks and tokens saved open as a tab of the conversation, refreshed every 3 seconds. The MCP server `downshift setup` registers brings it, at no cost in context.

- **Floating Codex pane follows updates (`#567`)**: switches to the newly installed binary after an update and invalidates stale cached releases older than the installed version.
- **Security & routing hardening (`#568`)**: `claudeBin` enforces `trustedBinaryFn` and `/bin/ps` uses a minimal env + timeout; Antigravity `StrictModelName` downshifts cleanly on mixed Claude + Gemini accounts; OpenCode `sameProvider` holds on unlisted providers; `discovery` is now covered by cross-OS `test-os`.
- **Context, `childend`, pane & `capsule` fixes (`#568`)**: Codex `ContextTokens()` blocks FIFOs/symlinks, `childend.Record` dedupes mixed `SourceTranscript` + `SourcePayload` by `agentHash`, `mods/downshift-agents` stops `spawnDenied` from deleting settled agents, and `capsule` checks TTL/existence and rejects positional args.
- **`playbook`, `evalrun`, `contextbudget`, `setup`, `doctor` & CLI fixes (`#568`)**: `review-loop` resolves by ID with no duplicate rows in `playbook list`, `evalrun` fixes Windows race/cleanup/cancel handling, `contextbudget` handles inline `#` comments and empty YAML literals, `setup`/`doctor` enforce flat `PreInvocation`, `AgentTypeHints` respect explicit `[tier=...]` hints, and no-arg `models`/`context`/`learning` subcommands reject extra args.

- **`downshift doctor` finds older hook events (`#565`)**: a harness you use rarely is no longer reported as one whose hook never ran, and a period without model changes is no longer a warning.

- **Subagent usage counted once (`#561`)**: when two hooks report the end of the same subagent at the same moment, its tokens are no longer recorded twice.

- **Antigravity gets only names it accepts (`#559`)**: a Claude model id is never written into a subagent, which Antigravity would reject.
- **One model list per Claude Code build (`#559`)**: the desktop app and the terminal no longer replace each other's detected models.
- **`downshift eval` no longer touches your repository (`#554`)**: each run gets its own throwaway repository; before, an agent's `git config`, branches and commits could reach yours.
- **The right session (`#554`)**: when the environment names two sessions, `capsule`, `session`, `panel` and `watch` ask for `--session` instead of picking one.
- **Context size (`#554`)**: the 200k note is no longer lost on Antigravity, and the size resets after a compaction on Claude Code and Codex.

- **Models found when the CLI is not on PATH (`#556`)**: detection also looks inside the OpenCode desktop app and in the default install directories of OpenCode, Cursor, Antigravity and Claude Code.
- **Claude and GPT through GitHub Copilot in OpenCode**: these models now have a tier, newer versions included. Fable and Astra stay manual choices.
- **A spawn stays on its own provider**: a tier choice never moves it to another provider's account.
- **Cleaner `downshift doctor` sections (`#555`)**: groups all global checks at the top, renders each harness heading only once, and skips orphan `security skill` sections for inactive or not-detected harnesses.

- **Claude Code models are detected without an API key (`#552`)**: discovery asks the `claude` binary running the session, so a new release shows up with the tier of its line, without a Downshift update.
- **Newer session model, fresh list (`#552`)**: when a session runs a model newer than the detected list, the list is refreshed at that spawn instead of after 24 h.
- **Your tier floor now works on Claude Code (`#552`)**: with a detected list, a declared `min_tier` can lift a spawn, up to Opus. `only.claude-code` in `session-models.json` still filters the list.

- **Setup wizard honors CLI harness parameter (`#550`)**: `downshift setup antigravity` filters the wizard to only the requested harness(es), skips step 1 (`step 1/5`), and hides Claude Code-only components (`plugin`, `mods`, `session-policy`, `you-should-know`) when `claude-code` is not selected.
- **Explicit rejection of unexpected CLI positional arguments (`#550`)**: `context-budget`, `models available`, `models discover`, `plan`, `eval-outcome`, and `panel` now exit `2` with actionable stderr hints instead of ignoring positional args or failing silently.
- **`retrieve` usage text (`#550`)**: updated from `[--context N]` to `[-C|--context N]` to match accepted flags.

- **Antigravity `AgentTypeHints` (doubt-filling)**: routes unsure `research` / `downshift-economy` spawns to `flash_lite` and keeps `downshift-strong`, explicit models, and `COMPLEX` prompts untouched.
- **Antigravity `PreInvocation` 200k orchestrator note**: emits the strict `injectSteps[].systemMessage.systemMessage` payload once per 200k band per session, wired into `downshift setup` and `downshift doctor`.
- **`downshift panel --harness antigravity`**: reads `~/.gemini/antigravity/brain` (`DOWNSHIFT_ANTIGRAVITY_BRAIN_DIR`) to display the root session, subagent tree, models, status, and verified `PeakContext` with symlink/traversal guards.
- **`downshift capsule` session isolation (`#547`)**: resolves the session from the harness environment variable before falling back to the newest stored session on the machine.

- **Verified context peak in the Claude Code pane**: `downshift session --panel` exports each spawn's transcript-measured `peak_context_tokens` and `context_peak_threshold`, and the `downshift-agents` pane displays `ctx 212.4k` (`!` over threshold) in terminal, desktop, and Details views without relying on mod turn estimates.
- **Antigravity context size & `context-budget`**: Downshift reads the orchestrator's context size from `transcript.jsonl` (the note about it reaches Antigravity from v0.41.0 on), and `context-budget` includes `~/.gemini/config/GEMINI.md` alongside `~/.gemini/AGENTS.md`.
- **Companion stack recommendations, proxy check, and Headroom savings (`#546`)**: `setup` recommends Headroom and a code-graph indexer (text only), `doctor` probes the local Headroom proxy and lists indexers on PATH, and `context status` reports Headroom's own token savings separately.

- **Context peak per agent**: Claude Code subagents report their peak context, and the orchestrator gets a note when its own context passes 200k (adjustable): at the next spawn, or before the next model call on Antigravity. The peak shows in the agents pane on Claude Code and in `downshift panel` on Codex and Antigravity.
- **`review-loop` playbook**: implementer, executable gate, fresh-context reviewer, at most 3 rounds, never merges.
- **Experimental `context-budget`, compaction capsule and `eval`**: fixed context per harness against a budget, CCR outputs handed back after a Claude Code compaction, and deterministic agent evals with no LLM judge.


- **Strict downshift ceiling, future-version effort routing, and pool prefix coverage**: enforces `maxTier` on non-catalog fallbacks in `leastSessionModelAtOrAbove`, strips effort suffixes in `lookupVersionEntry` so future versioned models pass `HarnessOwnsID`, gates `appendCatalogWireModels` by reported provider and uncovered `native_name`, adds `ModelPrefixes` + `EffortMap` effort variants to Antigravity quota pools, and fixes the `.reclaim` TOCTOU race with atomic rename.
- **Exact `IsWrapped`, `StoreReads`, Cursor pre-run, `missedsavings`, compaction, roster, panel, and `devcheck` fixes**: replaces substring `IsWrapped` with quote-aware segment unwrapping (`UnwrapCommand`), handles `\"` escapes, fd-prefixed redirects (`2>`, `&>`, `2>&1`, `>|`, `<`), and clustered `sed -ni`/`-Ei`/`-ri`, stops Cursor `ccr-direct-unseen` double-counting, ignores `tools.apply_patch(` inside JS strings/comments and bounds `reopenTracker`, preserves trailing `FAIL`/`ERROR` lines in `CutDelimitedTable`, tightens `isJiraExpand` to Jira-only token lists, evicts oldest Codex `metaCache`/`scanCache` entries by mtime, clamps future `Ended` in `agentpanel`, and hardens Windows `.cmd`/`.bat` + `cmd/devcheck`.

- **Antigravity small tier, safe downshift ceiling, and cross-pool catalog fix (`#541`)**: restores `flash_lite` (`TierSmall`) from catalog wire metadata (`appendCatalogWireModels`) with zero hardcoded model IDs in Go, blocks sideways/upward downshifts (`tier >= current.Tier`), and removes cross-provider Gemini `native_name` (`"flash"` / `"pro"`) from Antigravity Claude entries.
- **Per-pool Antigravity quota scoping and atomic lock reclaim (`#541`)**: maps real `agy -p /usage` group names (`"Gemini Models"`, `"Claude and GPT models"`) to `Scope: "models"` windows with effort-suffixed IDs, evaluates model-scoped windows cleanly when `quota status` is called without `--model`, and guards stale `quota.json.lock` reclamation with a sibling `.reclaim` lock and atomic `os.Rename`.
- **Reopen parsing, `missedsavings`, compaction, panel, and Windows env fixes (`#541`, `#540`)**: coalesces `>>` redirects and handles long search flags / attached `-e`/`-f` in `execwrap.StoreReads`, supports quoted/`.exe` paths in `IsWrapped`, skips prerun store-read tracking when advised or post-run is disabled, switches `missedsavings` to `StoreReads` with multi-call `call_id` tracking and full `tools.apply_patch(` scanning, preserves order on table byte-budget cuts, narrows generic MCP `expand` pruning to Jira-style lists, evicts half of Codex `metaCache` at capacity, fixes future/zero `Ended` handling in `agentpanel`, hardens Windows/AGY env allowlisting in `cli_exec`, and runs local CI gates once through a shared cache.

- **Exact `| sed -n` / `| nl` pipelines and `git grep` security fix (`#537`)**: stops rewriting producer-only `sed`/`nl` pipelines so downstream line numbering stays exact, and rejects abbreviated `--open-files-in-pager`, `--output`, `--ext-diff`, and `--textconv` prefixes in `git grep` read-only checks.
- **Catalog, post-run, `missedsavings`, panel, and `retrieve` fixes (`#537`, `#538`)**: stops older unlisted versions from inheriting newer tiers, propagates `explicit_only` across unlisted versions, advances reopen edit generation on subagent/mutating-shell calls with cross-platform locking and a `postRunOn()` gate, unifies CCR store-read netting (`execwrap.StoreReads`, `postrun.StoreReadsAfterRun`), recognizes Codex `apply_patch` in `exec` and deduplicates resumed-session turns, excludes stopped agents from `Active`, and clears `-C` without `--grep` in `retrieve`.
- **Antigravity hardening, compaction, and CLI fixes (`#538`)**: runs `agy -p /usage` via discovery's env-allowlisted spawner with 2 s `WaitDelay`, stops injecting synthetic aliases in discovery, scopes usage pools per model group, expires stale `quota.json.lock` dirs, keeps error/non-row lines on delimited-table cuts, limits MCP `expand` pruning to Jira strings, scans 30 days in `doctor` (64 MiB cap), throttles `panel` refreshes, and fixes `codex-monitor`/orchestrator docs.
- **Discovery fixes (`#530`, `#532`)**: recovers automatic discovery after future-dated cache entries and bootstraps Kiro model discovery without a prior KiroCrew cache.

- **Flat Antigravity subagent routing and exec-active `doctor` (`#527`)**: handles flat top-level `invoke_subagent` / `spawn_agent` payloads alongside legacy `Subagents[]` (refusing non-spawn tools via `isSubagentTool`), reads parent `modelName` (`inherit`), `TypeName`, and `transcriptPath`, and scans the bounded tail of `exec-events.jsonl` so active harnesses are not reported as `inactive`.
- **Automatic `agy` model discovery and catalog coverage (`#527`, `#528`)**: discovers live models via `agy --output-format json models` (trusted binary + effort-variant collapsing), adds `gemini-4-neon`, `gemini-helium`, `gemini-pro-orchestrator`, `claude-sonnet-5-5`, `claude-opus-5-5`, `native_name` mappings, `gemini-3.5-flash-lite`, and `gemini-4-carbon` efforts.
- **Automatic `agy` quota collection and status accuracy (`#527`, `#528`)**: parses `agy -p /usage --output-format json` (`antigravity-usage`), skips untouched `0%`-used rolling windows without `reset_time` when active windows exist, wires `quota collect --harness antigravity`, and adds fail-open detached background refresh in hooks.
- **Antigravity transcript token calibration (`#527`)**: adds `antigravity.ReadTokenSteps` (`antigravity-jsonl`) with `Model` attribution, model-switch off-chain detection, and `transcript_full.jsonl` deduplication, plus `ParseShellEvent` wiring and parity matrix updates.

- **`WebFetch`/`Fetch` pruning, dedup, and base64 elision (`#525`)**: `compressor.PruneFetch` and `VerboseKindFetch` (`postrun/verbose.go`, unified via `dedupVerbose`) semantically compact and deduplicate HTML, Markdown, JSON, and plain-text fetch outputs while preserving structure, and `elideBase64` (`>= minBase64Run`) strips embedded base64 blobs in both `fetch_prune.go` and generic MCP payloads (`mcp_prune_generic.go`).
- **Rare-MCP fixed-context audit (`#525`)**: `fixedcontext.RareMCP` and `StepRareMCP` (`internal/accounting/next_steps.go`, wired in `cmd/downshift/next_steps_*.go`) surface heavy MCP tool definitions rarely called across sessions, sharing `collectMCPUsage` and `sortMCPByChars` with `UnusedMCP` (unused `MCPServerUsage.Calls` removed).
- **Tighter search budget and `Grep` dedup (`#525`)**: `SearchBudget` drops from `12 KiB` to `8 KiB` in `internal/postrun/search.go`, and untruncated repeated `Grep`/search content outputs are deduplicated per session via `seenReadWith`.

- **Safe `git` pathspec globs (`#523`)**: read-only `git` inspection commands (`git status`, `git diff`, `git log --`, `git show --`, `git ls-files`, `git grep`) accept safe last-segment pathspec globs in both `execwrap.Decide` and `execwrap.ReadOnly` across every harness (`git log` and `git show` require wildcards strictly after `--`; `git add`, `-C` globs, and write flags `--output`, `--ext-diff`, `--textconv` stay refused).
- **Safe `sed -n` and `nl` pipe filter stages (`#523`)**: stdin-only `sed -n <range>p` and `nl` pipe filter stages (`ValidSedPipeRange`, `ValidNlPipeArgs`) are supported in `execwrap` and `postrun/piped_family.go`, keeping file operands, in-place/substitution scripts, `-w 0`, and regex styles refused.
- **Sharper large `Read` middle-cut hints (`#523`)**: `buildReadCut` now leads with `downshift retrieve <arg> --grep RE -C 3 (or --lines A:B)` and caps the suggested `Read(offset=..., limit=...)` to `min(omitted, 120)` instead of suggesting all omitted lines at once.

- **Tighter large Read cuts and 1h dedup TTL (`#521`)**: `readHeadBudget` and `readTailBudget` drop from `8+8 KiB` to `4+4 KiB` (saving up to `8 KiB` more per large read while keeping head/tail verbatim for edits), and `readDedupTTL` (shared with `seenRead`) rises from `10m` to `1h` (still verified by mtime, size, and content hash).
- **More MCP compaction across harnesses (`#519`, `#521`)**: `PruneMCPPayload` prunes MCP outputs without requiring the `mcp__` prefix, trims safe API metadata (`expand`, `_expandable`, `avatar_urls`, `iconurl`, `gravatar_url`, `selflink`), accepts `>=8%` reductions on JSON payloads `>=2 KiB`, and expands `mcpDocAllowlist` with 25 static/read-only doc, file, and metadata tools (identical content hash required).
- **Context lines and hints for `retrieve` (`#519`)**: `downshift retrieve` accepts `--context N` / `-C N` (and MCP `retrieve` accepts `context`) to return surrounding lines around `grep` matches without duplicating overlapping windows; unfiltered retrievals above 16 KiB (MCP) or 32 KiB (CLI `stderr`) include a short narrowing hint.

- **Routing kept on the models you choose (`#500`)**: `only` in `session-models.json` names, per harness, the models routing may use, as exact ids or patterns (`"codex": ["gpt-6*-sol"]`). It narrows whatever list the session offers, for every harness, never adds a model, holds routing when nothing matches, and `models available` names the hidden ones.
- **New models routed before the catalog lists them (`#497`, `#498`)**: `models discover` gives a model the harness offers but the catalog does not list yet the tier of the model it succeeds, the one the harness says it replaces (Codex's `upgrade` field) or the newest catalog row of its version line, so routing reaches the newest models instead of the older ones the catalog knows. `models available` marks each inherited tier and `doctor` counts them; `explicit_only` rows are never inherited from.
- **Advisor calls counted, tables kept whole (`#492`-`#495`)**: Claude Code's advisor (`/advisor`) re-reads the conversation on the advisor model, and the message totals leave those tokens out. `downshift discover` now counts the main session's advisor calls and tokens per advisor model, a subagent's usage record carries its own, and `report` and `stats` add them to the subagent's cost without moving the estimated saving. A delimited table no command family covers is no longer cut in the middle, `git show REV:path` is cut like a file read, and `stats` says how many file reads went through the shell.
- **Agents band and pane for Codex, savings per harness and model (`#490`)**: `downshift panel` shows Codex, which has no mod API, the same band and pane as the Claude Code `downshift-agents` mod (subagent tree, plan, tokens saved, efficiency), in the terminal or, on macOS, in the menu bar with a floating pane beside the Codex app (`mods/codex-monitor`). A Claude token calibration no longer scales Codex rows, and the Compactor's savings are split by harness and model.
- **Verified turns and change size per turn (`#483`, `#485`)**: `downshift discover` says how the main session's turns that edited code ended (the last test, lint or type check after the last edit passed, failed, did not run, or has no result in the transcript) and gives the median and 90th percentile of lines added per edit turn, for Claude Code and Codex, offline and with counts only.
- **Accounting coverage closed, more output cut (`#480`, `#481`)**: on one week of real data the net went from 2.0M to 3.1M tokens and verified post-run cuts from 72% to 95%: Claude Desktop sessions are verified, `compact --harness=<name>` counts for its harness and session, Downshift's own MCP info tools no longer count as savings, and the all-time window shows its coverage. Read results are cut from 32 KiB, `git push` progress folds, and patch logs are no longer kept raw for a danger word in a later commit message.
- **Honest net for a second Claude Code account, no double steering in Codex children (`#473`, `#474`, `#475`)**: the transcript check and `discover` also read the transcripts under `CLAUDE_CONFIG_DIR`, and a later "honored" verdict replaces a cached "not found"; on one day of real data the net went from -128k to +289k tokens, with 98% of cuts verified instead of 28%. Codex steering is keyed on `CODEX_SESSION_ID`, so a child agent no longer charges it a second time.
- **Error searches compacted, honest plugin check (`#470`, `#471`)**: a `grep` for `error`, `fail` or `panic` is grouped by file like any other search, every row kept whole (it passed uncut before); `doctor` no longer says the plugin lags when it already holds the binary's release.
- **Measured `providers` results, Codex steering by thread (`#468`)**: each `providers` result is logged with its real size and only unmeasured calls are estimated (measured ones were counted twice before); Codex is charged its steering once per thread through `CODEX_THREAD_ID`, with no `--session` needed; Codex code-mode `exec` is documented as a limit no hook can rewrite.
- **Five accounting fixes from a measured review (`#460`)**: Claude Code's MCP setup is charged by what it actually loads (instructions and tool names, not full schemas); rows with no known harness are no longer written; steering is charged once per session on harnesses without hooks; the missing-cost estimate includes `providers` results; base64 images leave the read-result size classes and get their own line.
- **Same check date everywhere, safer compaction charge (`#458`)**: `report` dates the transcript check from the verdicts it kept, so it matches `stats`, `session` and `export`; after a compaction, MCP instructions are charged again only from the session's own stamp, never another session's.
- **40% shorter listing (`#456`)**: Downshift's skill, agent and command descriptions, which Claude Code lists in every session and again after `/clear`, went from 5,268 to 3,134 bytes; every trigger phrase is kept.
- **`doctor` flags older MCP servers (`#456`)**: a server still in use that an older Downshift started does not log its results; `doctor` names it and says to restart the sessions. The missing-cost estimate now includes MCP results.
- **One net line at the top of `report` (`#454`)**: net tokens for the window, the share of post-run cuts verified against the transcript, and the own-context estimate not yet subtracted. `--days 7` and `--since 2w` now work with a space.
- **Honest Next steps (`#454`)**: the delegation step says its gain is quota, not tokens; the tool and MCP steps say how to undo them; the missing-cost note says when it comes from sessions an older Downshift logged, and the "No row yet" note names the harness.
- **Fixed context charged again after `/clear` and compaction (`#451`)**: on Claude Code, when SessionStart fires with `clear` or `compact`, Downshift's steering, skill and agent listing and MCP instructions are charged once more, never twice if the session id changed.
- **Cuts count only when delivered (`#449`)**: a post-run cut is logged once the hook's answer reaches the harness; a replacement the harness never got counts as no cut.
- **Missing-cost estimate per session (`#448`)**: each session is covered only by its own fixed-context row, and the skill and agent listing is included. `doctor`'s MCP probe no longer logs costs, and `doctor` shows Downshift's disk use.
- **Sturdier "Steps you followed" and program names (`#448`)**: no gain from a stale before or a quiet week; user scripts and wrapper-flag values never reach the log.
- **Steps you followed are measured (`#446`)**: `report` records each Next step's own metric when it is shown and, once the step stops applying, compares an equal window after, per session or per turn, under "Steps you followed". It says "too little data" or "not attributable" when it cannot tell.
- **Programs with no compressor are named (`#446`)**: shell rows record the program name (no arguments or paths), and the uncut-output step splits the no-compressor bucket by program.
- **grep and rg context output grouped (`#446`)**: `grep -n`/`rg -n` output with context lines is grouped by file; the original stays in CCR.
- **Storage has a purpose (`#444`)**: every file Downshift writes now has a purge policy, and an hourly sweep runs it even when nothing new is written. Log caps are smaller (20 MB × 3 for telemetry), and leftovers of old versions (old binaries in `backups/`) are removed.
- **More of Downshift's own context is netted (`#442`, `#443`)**: Claude Code subagents are charged for Downshift's MCP instructions, and the name and description lines of Downshift's own skills, agents and commands are charged once per session.
- **Missing costs are bounded (`#442`)**: when Downshift's own costs have no rows yet (an older hook binary), `report` prints an estimated upper bound of what is missing beside the net.
- **No harness is measured against raw output (`#443`)**: Cursor, Kiro, KiroCrew, Antigravity and MCP rows use the strictest known output limit, so their savings are not overstated.
- **Honest next steps and labels (`#442`)**: runs with no compressor are not counted as a command family, and the summed lines say they add every harness plus direct runs.
- **Subagent steering counted (`#439`)**: on Claude Code each subagent spawn subtracts the installed steering block the child loads again; it was charged once per session only.
- **Next steps say what they are (`#440`)**: token-saving steps come first and the rest sit under "Not a token saving (quota or unmeasured)"; a new step names the command families that passed the most output uncut.
- **Older hook binary is flagged (`#440`)**: rows record the Downshift version that wrote them, and `report` and `stats` say when the hooks run an older binary than the one printing the report.
- **Steering counted once, on every harness (`#437`)**: the installed steering block is subtracted once per harness and session, not on every SessionStart firing, and harnesses with no SessionStart hook (Codex, OpenCode, Antigravity, KiroCrew) log it on the first hook event of a session.
- **Costs with no row are named (`#437`)**: `report` and `stats` say when Downshift's MCP was used and no MCP-result or fixed-context cost was ever logged, and the read-back share is of the cut the Net line uses.
- **Fixed context counted (`#435`)**: the instructions and tool definitions Downshift's MCP server adds, and the steering block setup installs, are subtracted from net savings once per session.
- **Scripted runs measured as one call (`#432`)**: direct runs of one harness logged in the same second are one shell output under the harness limit, not one limit per run; on the author's log the direct runs' net went from 1,098,806 B to 362,451 B.
- **Context over the default netted (`#428`-`#431`)**: a run that put more in context than the harness default would have is subtracted; direct runs are inside the headline; the report says since when each added cost is logged.
- **Go 1.27.5**: standard-library fixes in `net/http` and `encoding/json`.
- **Savings against the harness default (`#423`)**: a cut is measured against what the harness would have shown the model, not the whole raw output (Claude Code shows a 2,000-character preview of a Bash result over 30,000 characters). On the author's 30-day log the headline went from 14.8M to 7.3M tokens; the uncapped figure is shown beside it.
- **Next steps (`#424`, `#426`)**: `downshift report` and `downshift session` list up to five actions that would save the most here, each with its command and a gain labelled measured, estimated or study evidence.
- **One checked net everywhere (`#424`, `#426`)**: `stats`, `session`, the panel and `export` show the same net as `report` and say whether it was checked against the transcripts.
- **Downshift's own cost is counted (`#422`, `#424`, `#425`, `#426`)**: its MCP tool results, re-reads of a cut file, hook routing text and the compactor's own notes are subtracted from net savings.
- **Deny the tools you never call (`#415`, `#417`)**: `downshift tools deny-unused` lists the built-in tools your own sessions load but never call, with their tokens per turn, and adds them to the Claude Code deny list only after a yes. `downshift doctor` warns when there are some. In a pre-registered study, denying 20 unused tools cut cache reads by 32.8% [25.8%, 39.3%] at the same acceptance; billable tokens did not change ([study](docs/evidence/tools-deny-study-2026-12-09.md)).
- **Tool-deny savings in the report (`#419`)**: `downshift report` shows the cache reads the denied tools avoided, labelled as an estimate and kept out of the measured totals.
- **Effort respects the orchestrator (`#414`)**: on Claude Code, Downshift applies the effort the orchestrator asked for and never raises it. A study measured what choosing `low` over `medium` saves (8.2% [3.1%, 12.8%] fewer billable tokens at the same acceptance on two tasks); it is evidence for that choice, not a Downshift saving ([study](docs/evidence/effort-study-2026-12-10.md)).
- **Only proven cuts count (`#405`)**: `downshift report` leaves a post-run cut out of the net savings unless the harness transcript shows the model got it, and shows the rest apart with the reason: no key (old rows) or no transcript (session not on this machine). On one 30-day log that moved 408 KB (about 1.7%) out of the net.
- **Large file reads cut (`#403`)**: a large `cat`, `sed -n` or `git show <rev>:<path>` run through `downshift compact` is cut once CCR stored the original, and `downshift retrieve` gives the file back byte-identical. A 121 KB read went to 3.6 KB, counted under `file-read` in `downshift report`.
- **Report names its version (`#401`)**: `downshift report` says which build made it, with `version` and `commit` in `--json`.
- **Net savings you can trust (`#397`, `#398`)**: `downshift report` subtracts the text Downshift itself adds to the context and every cut the harness did not use, checked against the harness transcript for the whole window. On one operator's 30-day log, cuts above Claude Code's ~30 KB limit were replaced by its own file preview, so 2.4 MB of claimed cuts are no longer counted as saved.
- **Token figures calibrated on your sessions (`#392`, `#394`)**: `downshift doctor` measures how many bytes of tool output make one input token in your own session logs, and every token figure uses that ratio instead of 4, with a label that says so. On one real 30-day log the measured ratio was 2.3 bytes per token and the compactor ledger went from 4.8M to 8.4M tokens; byte figures are unchanged.
- **Real use** ([studies](docs/evidence/real-usage-studies-2026-12-06.md), [correction](docs/evidence/real-usage-2026-12-06.md)): in the author's own Claude Code use over 30 days, the compactor cut about half of the output of the runs it compacted (50.5%, net of read-back), 16% of all command output; the agent read back 4% of what was cut. In context that is a small share: under 1% of main-session input tokens and about 1.5-2.3% in subagents (two independent analyses). Downshift rewrote 157 of 682 subagent spawns (23%). One operator, not a controlled study; an earlier 37% figure included bench traffic and is retired. Run `downshift stats` to see yours.
- **Fixed context per turn (`#389`)**: `downshift doctor` reports how many tokens of system prompt and tool definitions are resent on every turn and their share of input tokens, measured from the Claude Code session log and calibrated on your own sessions.
- **Honest compactor totals (`#387`, `#388`)**: direct runs with no session leave the headline for their own line, every byte read back is subtracted, and a subagent no longer gets an "already read" pointer for a file only its parent read.
- **`setup --undo` takes back one run (`#386`)**: `--all` keeps the full restore.
- **Plan roles and tier agents (`#377`, `#378`, `#379`)**: optional planner, executor and verifier roles per plan part, economy and strong agent files for Antigravity, and re-planning advice after a task fails twice.
- **Wider compaction (`#359`, `#365`, `#366`)**: more safe shell forms are wrapped (read-only single commands, `cd ~/...`, safe globs on `ls`/`grep`/`rg`/`head`/`tail`, stdin-only `cat`/`tr` pipes); after a run, a repeated `Read` of the same content is trimmed, `sed -n`/`grep`/`rg` slices and piped `git log`/`diff`/`show`/`status` fold, and a large `git show <sha>` prints a per-file patch digest.
- **`go test -v` failures keep their lines (`#364`)**: the balanced cut no longer drops the `file.go:N:` lines `go test -v` prints above a `--- FAIL:` header. MCP results still get the JSON prune from 512 B and repeated doc results are deduplicated, but the balanced cut waits for 64 KiB, where the agent rarely reads them back.
- **One time window for `report`, `stats` and `discover` (`#358`)**: all three take `--days=N` or `--since=D` (`24h`, `7d`, `2w`); both together exit 2.
- **Main-session nudge, quota note and catalog fallback (`#361`, `#362`, `#360`)**: a frontier main session doing repeated mechanical work with no subagent gets one hint per session (`DOWNSHIFT_MAINWORK_NUDGE=0` turns it off); `downshift stats --detail` says why quota stays unknown; prefixed non-gateway models such as `opencode/big-pickle` resolve through the catalog instead of staying `unknown`.
- **Codex quota and doctor (`#363`)**: Codex transcript readings persist to `quota.json`, `downshift quota collect --harness codex` finds the newest transcript itself, and an abandoned quota snapshot no longer warns.
- **Desktop apps through `agent-desktop` (`#354`)**: setup installs an `agent-desktop` skill that tells every harness to read a native app's accessibility tree through `downshift compact` and act with plain `agent-desktop` commands, falling back to the harness's computer use only when the CLI is missing; `downshift doctor` reports whether `agent-desktop` is on PATH. Downshift does not install the CLI.

[v0.42.5 release notes](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/releases/v0.42.5.md)

<details>
<summary>Earlier releases</summary>

## New in v0.25.0

- **Higher bash & `Read` compaction (`#245`, `#246`, `#247`)**: compacts multi-line outputs without trailing EOF `\n`, runs `--harness=<name>` invocations non-interactively even under agent PTYs, lowers `Read` threshold to `8 KiB` for read-only files (the lockfiles `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, `Cargo.lock`, `composer.lock`, `poetry.lock`, `uv.lock`, `go.sum`, `Gemfile.lock`, `flake.lock`, `bun.lock`, `bun.lockb` by exact name, not every `*.lock`, and files ending in `.jsonl`, `.log`, `.min.js`, `.min.css` or `.map`) with line-hash-verified sub-range dedup, and expands safe read-only pre-run rules (`git -C`, `git tag -l`, `git config --list`, `git grep`, `docker ps`/`images`/`logs`).
- **Stale plugin detection & cleaner attribution (`#244`)**: `doctor` warns when an installed plugin's commit lags behind the binary, and `downshift compact` infers the harness via `core.AllHarnessCaps()` when unambiguous.

[v0.25.0 release notes](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/releases/v0.25.0.md)

## New in v0.24.1

- **Automatic detached update-cache refresh (`#241`)**: `session --panel` keeps `latest_release.json` fresh via a throttled detached background refresh (`DOWNSHIFT_NO_NETWORK=1` disables), so the `downshift-agents` `↑ vX.Y.Z` notice updates automatically.
- **Tight stderr-redirect pipes, safe `/dev/null` chain segments & `|| :` (`#242`)**: supports `2>&1|tail` / `2>/dev/null|grep`, kept non-guarded segments with `/dev/null` discard in chains, and `|| :` alongside `|| true`.

[v0.24.1 release notes](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/releases/v0.24.1.md)

## New in v0.24.0

- **Wider pre-run rewrites & safe pipes (`#235`, `#238`)**: quote-aware chain splitting up to 32 segments, safe `git -C <dir>`, tight and two-stage read-only pipes (`cmd|grep|tail`), `cat -n` / `sed -n 'A,$p'`, guarded read-only families (`wc`, `find`, `grep`, `rg`, `cat`, `git fetch`), and binary-scoped `quoted_rules`.
- **Higher post-run & MCP compaction coverage (`#233`, `#234`, `#239`)**: generic MCP JSON pruner, unnumbered `search_cap`, family stderr compaction (`git fetch`/`pull`/`push`), scaled verbose fallback, `512` B read dedup floor, and `BalanceFailed` fallback for failing `FamilyNone` runs.
- **Live version & update notice in `downshift-agents` (`#236`, `#237`)**: the agents band shows `Downshift - vX.Y.Z` (with `↑ vY.Z.W` when `latest_release.json` cache is newer), plus a one-line update notice in the pane and `/ds-agents summary`; `discover` also skips `run_in_background` and zero-timestamp leaks (`#232`).

[v0.24.0 release notes](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/releases/v0.24.0.md)

## New in v0.23.0

- **MCP pruning, dedup & slimmer `providers` (`#222`, `#226`, `#230`)**: semantic pruners for Sentry (`search_issues`, `search_events`) and Datadog (`execute_code`) cut fixture payloads `4,682 -> 2,497` bytes (`-46.7%`), repeated MCP doc reads in the same session emit short CCR pointers, and `providers` drops from `1,089 -> 176` bytes (`-83.8%`) by default.
- **No `retrieve` re-compaction & accurate `discover` (`#223`, `#224`)**: `downshift retrieve` (CLI and MCP) is never re-compacted, and `downshift discover` counts postrun bash + MCP compaction.
- **Unified telemetry, `report`, `stats` & `doctor` (`#225`, `#227`, `#228`, `#229`)**: real `context-compactions` savings + rotation, windowed `exec-retrievals` with tool/family, `childend` effort/complexity propagation, compound shell family classification, and stale `scores.json` / inactive-harness checks in `doctor`.

[v0.23.0 release notes](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/releases/v0.23.0.md)

## New in v0.22.0

- **Subprocess hang & prompt guards (`#219`)**: `DOWNSHIFT_EXEC_TIMEOUT` bounds `downshift compact` child runs (exiting `124` on timeout), and non-TTY invocations inject `GIT_TERMINAL_PROMPT=0` and `GH_PROMPT_DISABLED=1` so background `git`/`gh` commands fail fast instead of hanging.
- **Cleaner telemetry & startup wiring (`#218`)**: split `internal/telemetry` read-outs into `internal/telemetry/readout` and replaced implicit `init()` hook registration with explicit `wireRuntime()` wiring in `cmd/downshift`.

[v0.22.0 release notes](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/releases/v0.22.0.md)

## New in v0.21.0

- **Active anti-loop bypass (`#211`)**: after two consecutive identical failing CCR digests in the same session within 30 minutes, lossy compaction steps aside (`anti_loop_bypass`) and passes the raw failure output verbatim until the command passes.
- **Prompt-cache health & CCR retrieval telemetry (`#212`)**: `downshift report` and `downshift stats` surface per-harness prompt `cache hit %` (`cache_read`, `cache_write`, `input`) alongside CCR retrieval share (`% of cut`).
- **1-command offline proof benchmark & public A/B kit (`#213`)**: `make bench-proof` verifies 89.2% byte compaction (`324,913 -> 35,113` bytes), 4/4 byte-exact `downshift retrieve` recovery, `anti_loop_bypass`, prompt-cache invariance, and `.downshift/policy.json` risk floors offline; `scripts/bench-ab/` adds a paired live A/B kit.
- **Prompt-cache safety & positioning docs (`#214`)**: added [Prompt-cache safety](docs/features/prompt-cache-safety.md), [Reproducing benchmarks](docs/guides/reproduce-benchmark.md), and native `/compact` coexistence notes.

[v0.21.0 release notes](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/releases/v0.21.0.md)

</details>

## Token optimization for AI coding agents

For developers using AI coding agents, long test suites, build logs, and repetitive terminal outputs do not just consume tokens — they cause context rot. As verbose scrollback accumulates in the context window, the model's recall of earlier system prompts, architectural invariants, and business constraints degrades. Downshift compacts supported command output before it reaches the agent, preserving working-memory focus, exit codes, and failure details verbatim. Shorter output protects context capacity and reduces billable tokens on every subsequent turn.

Downshift also applies model choices and reasoning effort for delegated work within the policy you declare. High-effort frontier models stay reserved for architectural trade-offs, security audits, and difficult root-cause debugging, while mechanical subagents run on proportional, cost-effective tiers without invalidating your main session's prompt cache.

| Capability | What it does |
| --- | --- |
| **Context & output compaction** | Prevents context degradation by cutting clean command noise while preserving failure logs, with 24 h raw recovery (`downshift retrieve <id>`). |
| **Desktop read compaction** | Shortens `agent-desktop` accessibility-tree reads with every field kept, and sends a repeat read of the same window as the lines that changed ([guide](docs/guides/agent-desktop.md)). |
| **Subagent model & effort routing** | Applies model tier and reasoning effort at the spawn boundary within your policy, keeping frontier capacity for complex decisions. |
| **Local reporting & telemetry** | Tracks tokens, relative quota-unit estimates, main-session mechanical work, and uncompacted coverage without sending prompts or code outside your machine. |

### Practical value in daily sessions

Even when teams already separate planning from execution or delegate work to subagents, daily agent sessions burn quota and context in predictable ways. Downshift targets four practical gaps directly in the harness flow:

- **Keep frontier quota for hard decisions:** mechanical searches and checks delegated to subagents run on lighter, proportional tiers while keeping your main session's prompt cache intact; `downshift stats`, `downshift report`, and the `downshift-agents` pane also show relative quota-unit estimates (assuming equal tokens, per harness — not a billing invoice).
- **Cut noisy bloat without losing the raw trace:** noisy test runs, `git` lists, `WebFetch` (> 4 KiB on Claude Code), `mcp__*` (JSON pruned from 512 B, repeated doc results deduplicated, balanced cut > 64 KiB), and large `Read` (> 64 KiB, or > 8 KiB for lock/generated/log files; repeated reads trimmed) outputs stay compact so the model keeps earlier system rules in view, while exit codes stay intact and CCR retains eligible raw output locally for 24 h via `downshift retrieve <id>`.
- **Spot missed delegation and uncompacted volume:** `downshift report` highlights mechanical tool calls still running directly inside the main frontier session, and `downshift discover --dedup` surfaces shell and non-shell volume per harness.
- **Zero extra LLM latency plus lightweight skills:** routing and compaction execute in local deterministic Go code (fail-open, prompt-free `events.jsonl`), while `downshift setup --yes` installs concise workflow skills such as `ponytail` across supported harnesses (`SkillsDir`) and tracks 30-day adoption locally.

### Full stack

Downshift recommends four layers, each cutting a different spend: routing picks the model and effort per subagent (quota), `downshift compact` cuts command output before the model sees it (original kept for `downshift retrieve`), a code-graph indexer such as Graphify answers "where is X?" from the graph, and the Headroom proxy compresses what still reaches the API. Downshift owns the first two and never installs the other two. The combined saving is not measured yet; it is pending a benchmark. [The full stack](docs/guides/companions.md#the-full-stack)

[See when to use Downshift](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/when-to-use.md) · [Explore the architecture](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/design/architecture.md)

Select any diagram to view it at full size.

## Where Downshift works

[![A coding harness reaches Downshift through separate subagent routing and command execution paths; observations depend on the harness](docs/brand/readme-media/operating-surfaces.svg)](docs/brand/readme-media/operating-surfaces.png)

Downshift participates at two distinct points: a subagent spawn can be checked against policy and known session models, and supported command output can be compacted before it reaches the agent. Integration and observation differ across harnesses; direct compactor invocation is available where automatic wrapping is not.

## Reduce command output, keep the details

[![A development command produces full output; Downshift gives the agent a shorter result while eligible raw output can be stored locally with CCR and retrieved later](docs/brand/readme-media/compaction.svg)](docs/brand/readme-media/compaction.png)

A supported command runs as usual. Downshift gives the agent a shorter view while preserving the exit code and failure details. With **Command Context Recovery (CCR)** enabled, eligible raw output can be stored locally and retrieved later; repeated lines may be folded in the displayed result. Wrapping depends on the harness, and direct compactor invocation is available. Output reduction varies by command and format.

[![Recognized families include tests, builds and checks, Git, and infrastructure; behavior depends on the exact command and output format](docs/brand/readme-media/command-families.svg)](docs/brand/readme-media/command-families.png)

Downshift recognizes selected test, build, lint, Git and infrastructure command forms. Recognized formats can be compacted or passed through depending on the family and output. Unknown output formats stay raw; a command outside the allowlist is refused by the wrapper and can be run directly. Failure details and the command exit code are preserved. See the supported-tools reference for exact forms.

```bash
# Run any allowlisted command through the compactor:
downshift compact -- go test ./...
```

Non-interactive runs inject `GIT_TERMINAL_PROMPT=0` and `GH_PROMPT_DISABLED=1` when `stdin` is not a TTY so background `git`/`gh` commands fail fast instead of hanging, and `DOWNSHIFT_EXEC_TIMEOUT` (e.g. `30s`, `2m`) bounds child execution with exit code `124` on timeout.

Clean output is compacted to save context tokens, while non-zero exit codes and failure logs are preserved in full.

[Compaction](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/compaction.md) · [Supported tools](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/supported-tools.md) · [CCR](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/ccr.md)

### Desktop apps: computer use with fewer tokens

An agent that drives desktop apps with `agent-desktop` reads the app's accessibility tree as JSON after every action. Downshift compacts those reads too:

- **First read of a window:** one line per element, every field kept (a test decodes it back to the same JSON).
- **Repeat read of the same window:** only the lines that changed, with the full read one `downshift retrieve` away.
- **Every harness:** automatic in Claude Code (and in read-only pre-run rewrites where supported); elsewhere through `downshift compact -- agent-desktop snapshot ...`.

On synthetic fixtures, a first read had 53–60% fewer bytes, a repeat read after one action 97% fewer, and a read, act, verify loop of three reads 84.9% fewer. Not yet measured on a live desktop.

```bash
downshift compact -- agent-desktop snapshot --app Files -i
```

[agent-desktop guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/agent-desktop.md)

## Route subagents within your policy

[![The orchestrator delegates work; Downshift checks the policy, known session models and harness capabilities before applying a model choice or keeping the requested model](docs/brand/readme-media/routing.svg)](docs/brand/readme-media/routing.png)

The orchestrator chooses the work to delegate. Downshift applies model decisions at the subagent spawn boundary, subject to your policy and the model information known for that harness and session. When it cannot establish a safe choice, the requested model stays in place.

Integration depth varies. A rewrite emitted by Downshift does not by itself prove that the harness honored it. Downshift's routing code makes no additional LLM call. The choice applies to a subagent spawn; Downshift does not change the main session's model mid-turn.

[Model routing](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/routing.md) · [Policy](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/policy.md) · [Session models](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/session-models.md)

## See your agents at work

![Concept illustration inspired by the Downshift Agents panel: a lead coordinates specialist agents](docs/brand/readme-media/agents.png)

Downshift includes agent profiles and orchestration playbooks for research, implementation, review, security, documentation and more. A lead coordinates independent work and brings the results together.

<p align="center"><img src="docs/brand/readme-media/agents-panel-illustration.png" width="420" alt="Sanitized illustration based on a Downshift Agents panel"></p>

*Sanitized illustration based on a Claude Code session screenshot. Task labels, model names and session metrics are concealed. This is an edited visual preview, not a benchmark or an unaltered screenshot.*

<a id="5-agent-orchestration-context-triggers"></a>
### Agent orchestration (context triggers)

In your coding harness chat, describe your task and type:
- `downshift full-power` (alias `potencia-total`): activates the domain leads within your session capacity ceiling.
- `downshift shift <squad>`: activates a specific domain squad (`core`, `quality`, `security`, `leadership`).

[Agent guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/agents.md) · [Agent catalog](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/agents/README.md) · [Skills](https://github.com/tiagovilasboas/downshift-ai/blob/main/skills/README.md)

## Works with your coding harness

Downshift was built with Claude Code and supports other harnesses at different stages of verification. **Supported** means `doctor` verified the hook in a real session; **Beta** means the hook ran in a real session and is written up, but `doctor` has not verified it; **Experimental** means the effect is unconfirmed or seen once. Criteria and evidence: [support tiers](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/harness-matrix.md#support-tiers).

| Harness | Tier | Routing evidence |
| --- | --- | --- |
| Claude Code | Supported | Rewrite observed on a real child; `doctor` reads it from real sessions. |
| Codex | Beta | Rewrite emitted; honor inferred, not directly observed. Needs the hooks feature flag and `/hooks` trust; `doctor` reads the flag and names the fix. |
| OpenCode | Beta | Routing and child usage observed on OpenCode 2.2.5 through the bridge plugin. |
| KiroCrew | Beta | Policy block and retry observed; no in-place rewrite. |
| Kiro IDE | Beta | Hook payload captured live; observation-only, no rewrite. |
| Cursor | Experimental | Rewrite emitted; executor honor unconfirmed. |
| Antigravity | Experimental | One child observed on one build. |

Models available to one harness or session are not assumed to be available to another. See the [full harness matrix](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/harness-matrix.md) for integration details, evidence and limits.

## What the evidence shows

| Measurement | Result | Scope |
| --- | --- | --- |
| Whole-session compaction | **4.9% [1.6%, 8.3%] fewer billable tokens** | Controlled Claude Code study, 90 runs on three output-heavy tasks, same acceptance (29 of 45 in each arm). One task carries most of the effect, and its acceptance check failed in every run; on accepted runs only the result is 0.8% [-3.3%, 4.9%], no saving shown ([study](docs/evidence/compaction-token-study-v2-2026-12-09.md)). |
| Denying unused built-in tools | **32.8% [25.8%, 39.3%] fewer cache reads**; billable tokens unchanged | Controlled Claude Code study on two tasks with 20 tools denied, same acceptance (40 of 40 in each arm). Counts only where a plan counts cache reads ([study](docs/evidence/tools-deny-study-2026-12-09.md)). |
| Effort `low` vs `medium` | **8.2% [3.1%, 12.8%] fewer billable tokens** | Controlled Claude Code study on two tasks, same acceptance (40 of 40). One task carries most of it. Evidence for the effort the user or orchestrator chooses; Downshift does not set it ([study](docs/evidence/effort-study-2026-12-10.md)). |
| Lossless output compaction | **57.5% fewer bytes** | 131 lossless fixtures in a synthetic corpus. |
| Output compaction with CCR | **72.8% fewer bytes** | 202-fixture synthetic corpus (57.6% with CCR off), command output and agent-desktop reads; displayed repetitions may be folded and raw output is recoverable, except `curl`, `wget`, `glab`, `ps` and `env` output, which is never stored. |
| Balanced compaction, large outputs | **80.9% fewer bytes** | 4 real outputs of this repository over 16 KB (`go test -v`, `git show`, `git log -p`, `grep -rn`); 45.2% with the lossless compressor alone. Cut lines stay retrievable with `downshift retrieve`. |
| Subagent routing | **24.1% fewer tokens per accepted run** | Controlled 46-run Claude Code study on mechanical tasks, conducted before decision O8. |

These are separate measurements in different units and workloads. The synthetic corpus totals include only fixtures the compactor processed, excluding preserved fixtures. The routing result is historical evidence; it does not establish the effect of the implementation after O8. Savings in unconstrained everyday use have not been established. Token estimates based on bytes are not an invoice or a measurement of plan limits.

[Compaction benchmark](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/bench.md) · [Routing study](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/evidence/four-arm-mechanical-2026-10-21.md) · [Evidence guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/evidence.md)

### Reproduce it yourself in 5 seconds

Verify compaction, lossless CCR retrieval, failing-test signal retention, active anti-loop raw bypass, and prompt-cache invariance directly against the compiled binary with zero API cost:

```bash
make bench-proof
```

For live paired **Off vs. Downshift** runs on Claude Code or Codex (measuring acceptance on hidden `go test` checks alongside billable tokens and cache hit %), use the reproducible harness in [`scripts/bench-ab/`](docs/guides/reproduce-benchmark.md).

Downshift also publishes negative studies alongside positive ones: two pre-v0.20 controlled Claude Code batches found no billable-token drop when verbose outputs were already piped or small ([compaction study](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/evidence/compaction-token-study-2026-11-16.md), [post-O8 routing study](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/evidence/post-o8-mechanical-study-2026-11-16.md)), which is why `v0.18`–`v0.20` added post-run 4 KiB cuts, piped/chained extraction, and unclassified passes.

## Why Downshift alongside native `/compact` and vendor routing?

- **Prompt-cache safe by construction:** Downshift never swaps your main session's model mid-turn or rewrites past conversation history. Routing acts strictly on fresh subagent spawns and compaction acts before tool results enter context, while `downshift stats` / `downshift report` expose per-harness `cache hit %` and `cache write` counts directly ([Prompt-cache safety](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/prompt-cache-safety.md)).
- **Signal-first compaction with active anti-loop protection:** Six test runners keep failures verbatim; when an unrecognized failure hits a 2-attempt session loop (`anti_loop_bypass`), Downshift automatically bypasses lossy cuts to deliver full raw output, and `downshift report` tracks how often `downshift retrieve` had to pull cut bytes back (`% of cut`).
- **Vendor-neutral across harnesses:** Works across Claude Code, Codex, OpenCode, Cursor, Kiro, KiroCrew, and Antigravity — plus `downshift compact -- <cmd>` runs in any shell without vendor lock-in.
- **Transparent local FinOps & user-owned policy:** Vendors optimize inside opaque defaults. Downshift puts explicit tier floors and rules in `.downshift/policy.json` and measures rework by verdict, uncompacted coverage, and cache health locally without sending prompts off your machine.

## Research behind the design

Downshift's design starts from Anthropic's published work on orchestration. A strong lead plans and checks, cheaper workers do bounded work, and every extra agent has to earn its tokens.

- [How we built our multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system) (2025): an Opus lead with Sonnet subagents beat a single Opus agent by 90.2% on research, at about 15× the tokens of a chat. The same post notes that coding parallelizes less than research.
- [Patterns and problems in emerging multiagent systems](https://www.anthropic.com/research/multiagent-systems) (2026): a coordinating swarm found 266 vulnerabilities to the independent agents' 21, largely by searching more ground; inside the same directories, tokens per finding were comparable.
- [Riemann zeta research with 60 subagents](https://www.anthropic.com/research/riemann-zeta) (2026): of 60 subagents, 2 developed the key ideas, 30 tried and failed, and 13 validated the arguments.

How each finding maps to a design principle, and what it does not show: [True north](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/true-north.md) · [Reconciliation](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/evidence/anthropic-references-benchmark-reconciliation-2026-11-07.md)

## Built for inspection and control

- Hooks fail open: errors or timeouts leave the requested spawn unchanged.
- Routing runs locally and makes no additional LLM call. Telemetry records counts, hashes and timings rather than prompts.
- CCR can store raw command output locally. Redaction covers common credential shapes, but secrets in arbitrary formats can remain; review the [raw-output limitations](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/known-limitations.md#raw-output-kept-by-ccr) and configuration before using sensitive output.
- Write workers are opt-in and run in separate worktrees. Downshift does not merge their branches or provide an approval gate for deploys and other risky actions.

| Command | What it does |
|---|---|
| `downshift setup [--dry-run]` | Configure hooks for detected harnesses with preview |
| `downshift doctor` | Diagnostic health check; each failed check carries a suggested `fix` |
| `downshift compact -- <cmd>` | Run allowlisted command with compacted clean output |
| `downshift retrieve <id>` | Retrieve raw output from local CCR storage |
| `downshift session [--why]` | Show session subagent tree and decision reasons |
| `downshift stats` | Summary of routing decisions and token savings |
| `downshift report` | Consolidated report of tokens routed per completed task |
| `downshift policy check` | Validate `.downshift/policy.json` |
| `downshift quota` | Inspect model quotas and windows across providers |
| `downshift mcp serve` | Run local stdio MCP server (13 native tools) |

[Safety](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/safety.md) · [Telemetry](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/telemetry.md) · [Known limitations](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/known-limitations.md)

## FAQ

**How do I reduce token usage in Claude Code, Codex or Cursor?** Install Downshift and run `downshift setup`. Supported command output is compacted before it reaches the context window, and each subagent runs on the model chosen for it, bounded by your policy. On Claude Code the rewrite is automatic; elsewhere the agent runs `downshift compact -- <command>`. Check your numbers with `downshift session` and `downshift report`. [Guide](https://downshift-ai.app/guides/claude-code-token-optimization/)

**Do Claude Code subagents burn my usage limit faster?** They can. Each subagent starts with a fresh context and sends its own requests, which count toward the same usage limits as your main conversation, and it runs on your main model unless something sets another. Put routine subagents on a smaller model: `downshift policy init` writes an `explore` profile that sends Explore to the small tier. [Guide](https://downshift-ai.app/guides/claude-code-subagents-usage-limit/)

**Does Downshift save my Claude Code usage limit?** Not measured yet. Downshift reports the tokens that ran below your session model and the bytes compaction removed. How a plan converts tokens into its 5-hour and weekly limits is not published, so no limit saving is claimed. [Guide](https://downshift-ai.app/guides/claude-code-usage-limit/)

**Does subagent routing break prompt caching?** No. The choice applies to whole subagent spawns, not to turns of your main session, which keeps one model for the whole conversation.

**How is this different from `/compact`?** `/compact` summarizes conversation history already in the context window. Downshift shrinks command output before it enters. They are complementary.

**How is this different from `CLAUDE_CODE_SUBAGENT_MODEL`?** That variable sets one default model for every subagent nothing else sets. Downshift applies the model chosen for each spawn within a policy you declare, keeps the requested model when in doubt, records where tokens ran, and also works in Codex, Cursor and OpenCode.

## Documentation and community

[Quickstart](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/quickstart.md) · [CLI reference](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md) · [Architecture](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/design/architecture.md) · [Português (Brasil)](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/pt-br/README.md) · [Article (pt-BR): how to save tokens in Claude Code](https://dev.to/tiagovilasboas/como-economizar-tokens-no-claude-code-conheca-o-downshift-4f0m)

Guides on the website: [Claude Code usage limit](https://downshift-ai.app/guides/claude-code-usage-limit/) · [Weekly limit](https://downshift-ai.app/guides/claude-code-weekly-limit/) · [Subagents and the usage limit](https://downshift-ai.app/guides/claude-code-subagents-usage-limit/) · [Codex usage limit](https://downshift-ai.app/guides/codex-usage-limit/) · [Token optimization](https://downshift-ai.app/guides/claude-code-token-optimization/) · [All guides](https://downshift-ai.app/guides/)

Found a bug or want to contribute? Read the [contributing guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/CONTRIBUTING.md) or [open an issue](https://github.com/tiagovilasboas/downshift-ai/issues).

## License

[Apache License 2.0](https://github.com/tiagovilasboas/downshift-ai/blob/main/LICENSE). Downshift by Tiago Vilas Boas.
