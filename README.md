<div align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/downshift-mark-darkbg.svg">
  <img src="docs/brand/downshift-mark-lightbg.svg" alt="Downshift mark" width="80">
</picture>

# Downshift

Save tokens with Claude Code, Codex and other coding agents.

**[Install](#get-started)** · [Docs](docs/README.md) · [Benchmarks](#what-the-evidence-shows) · [Supported agents](#works-with-your-coding-harness) · [Website](https://downshift-ai.app/) · [Português](docs/pt-br/README.md)

<a href="https://downshift-ai.app/#action">
<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/brand/readme-media/hero-phone-en-dark.webp">
  <source media="(max-width: 600px)" srcset="docs/brand/readme-media/hero-phone-en-light.webp">
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/readme-media/hero-en-dark.webp">
  <img src="docs/brand/readme-media/hero-en-light.webp" width="100%" alt="Watch the recorded Claude Code session. Downshift shows a failing test alongside three subagents working on Haiku, Sonnet and Opus.">
</picture>
</a>

[Watch the recorded session](https://downshift-ai.app/#action) · [Beta](https://github.com/tiagovilasboas/downshift-ai/releases) · [Apache 2.0](LICENSE)

</div>

**The right gear for each task.** To downshift is to move a car into a lower gear. The idea here is the same: a simple task goes to a lighter AI model, a hard one stays with the strongest, and the agent doesn't spend tokens reading the whole log of a passing test. That way, your plan's limit lasts longer.

Downshift is a free, open-source CLI (a terminal program) for people who use AI coding agents such as Claude Code and Codex. It shortens command output before the agent reads it. Where the integration supports it, Downshift also applies the model chosen for each subagent, a helper that takes one part of the work. When a test fails, the agent still gets the error and exit code. [Why the name](#why-the-name-downshift)

<a id="where-downshift-works"></a>
<a id="token-optimization-for-ai-coding-agents"></a>
## What you get

| Feature | What happens in your session |
| --- | --- |
| [Compaction](docs/features/compaction.md) | Downshift condenses passing tests and repeated lines in supported output. |
| [Recovery](docs/guides/ccr.md) | With Command Context Recovery (CCR) enabled, `downshift retrieve <id>` restores eligible output saved locally. |
| [Routing](docs/features/routing.md) | The main agent chooses the model and effort for each subagent. Downshift applies that choice within your policy where supported. |
| [Local reports](docs/guides/report.md) | `downshift report` shows which models ran and estimates how many tokens compaction saved. |

[When to use Downshift](docs/guides/when-to-use.md) · [Harness matrix](docs/reference/harness-matrix.md)

## Get started

Choose one installer. The compactor also works on its own, without a coding agent.

**macOS and Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.sh | bash
```

**Windows (PowerShell, amd64)**

```powershell
irm https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.ps1 | iex
```

Homebrew: `brew install tiagovilasboas/tap/downshift` (the tap can lag the latest release)

**Then, in your repository**

```bash
downshift setup --dry-run   # prints the full default diff, writes nothing
downshift setup             # wizard; asks before writing
downshift doctor
```

Open a new harness session, let it spawn a subagent, then run `downshift session`.

The wizard previews changes to hooks, MCP, skills and session policy before asking for confirmation. In Claude Code, the *Complete* profile and `--yes` also set `"model": "opusplan"` and enable plan mode for new sessions if those settings are unset. Use `--no-session-policy` to skip both.

[Releases](https://github.com/tiagovilasboas/downshift-ai/releases) · [Installation guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/install.md) · [Quickstart](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/quickstart.md) · [Configuration](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/config.md) · [Update](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md#downshift-update) · [Undo setup](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md#downshift-setup) · [Uninstall](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md#downshift-uninstall)

**What changed:** [Latest release](https://github.com/tiagovilasboas/downshift-ai/releases/latest) · [Changelog](CHANGELOG.md)

## See it in action

<p align="center">
<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/brand/readme-media/demo-phone-en-dark.svg">
  <source media="(max-width: 600px)" srcset="docs/brand/readme-media/demo-phone-en-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/readme-media/demo-en-dark.svg">
  <img src="docs/brand/readme-media/demo-en-light.svg" width="860" alt="Claude desktop app with the Downshift bar and agents pane, in four moments: a request being typed, a failing test run read in 13 of 147 lines, three subagents running on three models, and a 185-line diff read in 22 lines">
</picture>
</p>

In this [recorded session](https://downshift-ai.app/#action), Claude Code read 13 of 147 test lines, including the failure. Three subagents worked in parallel. The agent then read 22 lines of a 185-line diff.

The outputs and counts come from one run with Downshift 0.43.0 on December 24, 2026 in an example project inspired by the One Billion Row Challenge. The animation recreates the conversation, task titles, window and timing. The bar and panel use Downshift’s own rendering code. Results vary.

## See it on one command

`go test -v` on one package of this repository, as the agent would read it, raw and through Downshift:

```text
$ go test -v ./internal/docscheck/                          # 1,655 bytes
$ downshift compact -- go test -v ./internal/docscheck/     # 163 bytes
Go test -v: PASS (19 passed, 0 failed, 0 skipped) in (cached)
Package: github.com/tiagovilasboas/downshift-ai/internal/docscheck
[downshift retrieve 8d11f1554dcf]
```

More commands, from the public test files of this repository, run through v0.44.0:

| Command | Before | After | What stays |
| --- | --- | --- | --- |
| `go test -v` | 127 KB | 9 KB | The result of 244 tests, and what was skipped |
| `git show` | 37 KB | 3 KB | The commit and its 15 files, with lines added and removed |
| `pytest` | 8.1 KB | 3.1 KB | The 12 failing tests, with file and line |
| `npm test` | 958 bytes | 736 bytes | The whole failure: short output has little to cut |

[See each one before and after](https://downshift-ai.app/#compare)

<details>
<summary>Compaction, recovery and desktop apps</summary>

## Reduce command output, keep the details

A supported command runs as usual. Downshift gives the agent a shorter view while preserving the exit code and failure details. With **Command Context Recovery (CCR)** enabled, eligible raw output can be stored locally and retrieved later; repeated lines may be folded in the displayed result. Wrapping depends on the harness, and direct compactor invocation is available. Output reduction varies by command and format.

```bash
# Run any allowlisted command through the compactor:
downshift compact -- go test ./...
```

Downshift recognizes selected test, build, lint, Git and infrastructure command forms. Recognized formats can be compacted or passed through depending on the family and output. Unknown output formats stay raw; a command outside the allowlist is refused by the wrapper and can be run directly. Failure details and the command exit code are preserved. See the supported-tools reference for exact forms.

[Compaction](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/compaction.md) · [Supported tools](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/supported-tools.md) · [CCR](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/ccr.md)

### Desktop apps: computer use with fewer tokens

An agent that drives desktop apps with `agent-desktop` reads the app's accessibility tree as JSON after every action. Downshift compacts those reads too:

- **First read of a window:** one line per element, every field kept (a test decodes it back to the same JSON).
- **Repeat read of the same window:** only the lines that changed, with the full read one `downshift retrieve` away.
- **Every harness:** automatic in Claude Code outside auto mode (and in read-only pre-run rewrites where supported); elsewhere through `downshift compact -- agent-desktop snapshot ...`.

On synthetic fixtures, a first read had 53–60% fewer bytes, a repeat read after one action 97% fewer, and a read, act, verify loop of three reads 84.9% fewer. Not yet measured on a live desktop.

```bash
downshift compact -- agent-desktop snapshot --app Files -i
```

[agent-desktop guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/agent-desktop.md)

</details>

## What the evidence shows

Downshift produced **72.8% fewer bytes on a 202-fixture benchmark** with CCR enabled. This measures the size of the output in a synthetic corpus. [Benchmark and methodology](docs/reference/bench.md)

These are separate measurements in different units and workloads. The synthetic corpus totals include only fixtures the compactor processed, excluding preserved fixtures. The routing result is historical evidence; it does not establish the effect of the implementation after O8. Savings in unconstrained everyday use have not been established. Token estimates based on bytes are not an invoice or a measurement of plan limits.

**On the author's own machine:** 21.5M tokens saved in the 30 days to 24 December 2026, the net estimate of `downshift report`. It includes work on Downshift itself and is not a promise. Read [how the report counts](https://downshift-ai.app/docs/report/) and run `downshift report` for your number.

**Controlled Claude Code studies**

| Measurement and result | Scope |
| --- | --- |
| Whole-session compaction<br>**4.9% [1.6%, 8.3%] fewer billable tokens** | Controlled Claude Code study, 90 runs on three output-heavy tasks, same acceptance (29 of 45 in each arm). One task carries most of the effect, and its acceptance check failed in every run; on accepted runs only the result is 0.8% [-3.3%, 4.9%], no saving shown ([study](docs/evidence/compaction-token-study-v2-2026-12-09.md)). |
| Denying unused built-in tools<br>**32.8% [25.8%, 39.3%] fewer cache reads**; billable tokens unchanged | Controlled Claude Code study on two tasks with 20 tools denied, same acceptance (40 of 40 in each arm). Counts only where a plan counts cache reads ([study](docs/evidence/tools-deny-study-2026-12-09.md)). |
| Effort `low` vs `medium`<br>**8.2% [3.1%, 12.8%] fewer billable tokens** | Controlled Claude Code study on two tasks, same acceptance (40 of 40). One task carries most of it. Evidence for the effort the user or orchestrator chooses; Downshift does not set it ([study](docs/evidence/effort-study-2026-12-10.md)). |
| `opusplan` + Downshift vs Opus only<br>**35.9% [33.3%, 38.4%] fewer weighted tokens per accepted task** | 36-run Claude Code study on four Go tasks of this repository, 12 of 12 accepted in each arm. Tokens weighted by list-price ratio; without weights this arm used more tokens. No run opened a subagent and there was no `opusplan`-only arm, so most of the gain likely comes from the session model and Downshift's share is not isolated ([study](docs/evidence/opusplan-downshift-study-2026-12-28.md)). |
| Subagent routing<br>**24.1% fewer tokens per accepted run** | Controlled 46-run Claude Code study on mechanical tasks, conducted before decision O8. |

**Output compaction, measured in bytes**

| Measurement and result | Scope |
| --- | --- |
| Lossless output compaction<br>**57.5% fewer bytes** | 131 lossless fixtures in a synthetic corpus. |
| Output compaction with CCR<br>**72.8% fewer bytes** | 202-fixture synthetic corpus (57.6% with CCR off), command output and agent-desktop reads; displayed repetitions may be folded and raw output is recoverable, except `curl`, `wget`, `glab`, `ps` and `env` output, which is never stored. |
| Balanced compaction, large outputs<br>**80.9% fewer bytes** | 4 real outputs of this repository over 16 KB (`go test -v`, `git show`, `git log -p`, `grep -rn`); 45.2% with the lossless compressor alone. Cut lines stay retrievable with `downshift retrieve`. |

[Compaction benchmark](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/bench.md) · [Routing study](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/evidence/four-arm-mechanical-2026-10-21.md) · [Evidence guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/evidence.md)

### Reproduce it yourself

From a clone of this repository, with Go and Python 3: verify compaction, lossless CCR retrieval, failing-test signal retention, active anti-loop raw bypass, and prompt-cache invariance directly against the compiled binary with zero API cost:

```bash
make bench-proof
```

For live paired **Off vs. Downshift** runs on Claude Code or Codex (measuring acceptance on hidden `go test` checks alongside billable tokens and cache hit %), use the reproducible harness in [`scripts/bench-ab/`](docs/guides/reproduce-benchmark.md).

Downshift also publishes negative studies alongside positive ones: two pre-v0.20 controlled Claude Code batches found no billable-token drop when verbose outputs were already piped or small ([compaction study](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/evidence/compaction-token-study-2026-11-16.md), [post-O8 routing study](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/evidence/post-o8-mechanical-study-2026-11-16.md)), which is why `v0.18`–`v0.20` added post-run 4 KiB cuts, piped/chained extraction, and unclassified passes.

## Works with your coding harness

Downshift was built with Claude Code and supports other harnesses at different stages of verification. **Supported** means `doctor` verified the hook in a real session; **Beta** means the hook ran in a real session and is written up, but `doctor` has not verified it; **Experimental** means the effect is unconfirmed or seen once. Criteria and evidence: [support tiers](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/harness-matrix.md#support-tiers).

| Harness | Tier | Routing evidence |
| --- | --- | --- |
| Claude Code | Supported | Rewrite observed on a real child; `doctor` reads it from real sessions. |
| Codex | Beta | Rewrite emitted; honor inferred, not directly observed. Needs the hooks feature flag and `/hooks` trust; `doctor` reads the flag and names the fix. |
| OpenCode | Beta | Routing and child usage observed on OpenCode 2.2.5 through the bridge plugin. |
| KiroCrew | Beta | Policy block and retry observed; no in-place rewrite. |
| Kiro IDE | Beta | Hook payload captured live; observation-only, no rewrite. |
| Grok Build (formerly Cursor) | Experimental | Rewrite emitted; executor honor unconfirmed. |
| Antigravity | Experimental | One child observed on one build (2.21.1); model rewrite unverified on 2.38. |

Models available to one harness or session are not assumed to be available to another. See the [full harness matrix](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/harness-matrix.md) for integration details, evidence and limits.

## See your agents at work

Downshift includes agent profiles and orchestration playbooks for research, implementation, review, security, documentation and more. A lead coordinates independent work and brings the results together.

<a id="5-agent-orchestration-context-triggers"></a>
### Agent orchestration (context triggers)

In your coding harness chat, describe your task and type:
- `downshift full-power` (alias `potencia-total`): activates the domain leads within your session capacity ceiling.
- `downshift shift <squad>`: activates a specific domain squad (`core`, `quality`, `security`, `performance`, `support`, `leadership`).

[Agent guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/agents.md) · [Agent catalog](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/agents/README.md) · [Skills](https://github.com/tiagovilasboas/downshift-ai/blob/main/skills/README.md)

### The agents panel

In Claude Code, open `/ds-agents` to follow the tasks. A ✓ marks an observed model. A ⇄ means Downshift switched the model at spawn time. The panel only observes the session. [Panel guide](mods/downshift-agents/README.md)

<details>
<summary>How Downshift applies your model policy</summary>

## Route subagents within your policy

The orchestrator chooses the work to delegate. Downshift applies model decisions at the subagent spawn boundary, subject to your policy and the model information known for that harness and session. When it cannot establish a safe choice, the requested model stays in place.

Integration depth varies. A rewrite emitted by Downshift does not by itself prove that the harness honored it. Downshift's routing code makes no additional LLM call. The choice applies to a subagent spawn; Downshift does not change the main session's model mid-turn.

[Model routing](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/routing.md) · [Policy](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/policy.md) · [Session models](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/session-models.md)

### Full stack

Downshift recommends four layers, each cutting a different spend: routing picks the model and effort per subagent (quota), `downshift compact` cuts command output before the model sees it (original kept for `downshift retrieve`), a code-graph indexer such as Graphify answers "where is X?" from the graph, and the Headroom proxy compresses what still reaches the API. Downshift owns the first two and never installs the other two. The combined saving is not measured yet; it is pending a benchmark. [The full stack](docs/guides/companions.md#the-full-stack)

</details>

## Built for inspection and control

- Hooks fail open: errors or timeouts leave the requested spawn unchanged.
- Routing runs locally and makes no additional LLM call. Telemetry records counts, hashes and timings rather than prompts. Setup also asks to count the install: one random id, at most once a day of use; `downshift setup --no-count` turns it off ([details](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/telemetry.md#install-count)).
- CCR can store raw command output locally. Redaction covers common credential shapes, but secrets in arbitrary formats can remain; review the [raw-output limitations](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/known-limitations.md#raw-output-kept-by-ccr) and configuration before using sensitive output.
- Write workers are opt-in and run in separate worktrees. Downshift does not merge their branches or provide an approval gate for deploys and other risky actions.

[Safety](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/safety.md) · [Telemetry](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/telemetry.md) · [Known limitations](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/known-limitations.md)

<details>
<summary>Local reports, command reference and prompt caching</summary>

## AI FinOps for coding agents

Downshift brings local AI cost observability and context engineering to coding agents: measure net token savings against the harness baseline, inspect subagent model and effort routing, and find missed optimization opportunities with `downshift report`, `downshift stats` and `downshift discover`. Reports distinguish measured compaction, estimates and relative quota units; they are not billing invoices or a centralized enterprise FinOps platform.

## Why Downshift alongside native `/compact` and vendor routing?

- **Prompt-cache safe by construction:** Downshift never swaps your main session's model mid-turn or rewrites past conversation history. Routing acts strictly on fresh subagent spawns and compaction acts before tool results enter context, while `downshift stats --detail` / `downshift report --full` expose per-harness `cache hit %` and `cache write` counts directly ([Prompt-cache safety](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/prompt-cache-safety.md)).
- **Signal-first compaction with active anti-loop protection:** Six test runners keep failures verbatim; when an unrecognized failure hits a 2-attempt session loop (`anti_loop_bypass`), Downshift automatically bypasses lossy cuts to deliver full raw output, and `downshift report` tracks how often `downshift retrieve` had to pull cut bytes back (`% of cut`).
- **Vendor-neutral by design:** integrations for several harnesses at different [support tiers](#works-with-your-coding-harness); `downshift compact -- <cmd>` runs in any shell.
- **Transparent local FinOps & user-owned policy:** Vendors optimize inside opaque defaults. Downshift puts explicit tier floors and rules in `.downshift/policy.json` and measures rework by verdict, uncompacted coverage, and cache health locally without sending prompts off your machine.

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

</details>

## FAQ

<details>
<summary>How do I reduce token usage in Claude Code, Codex or Grok Build (formerly Cursor)?</summary>

Install Downshift and run `downshift setup`. Supported command output is compacted before it reaches the context window, and, where the harness honors the rewrite, each subagent runs on the model chosen for it, bounded by your policy. On Claude Code and OpenCode commands are rewritten into their compact form automatically (on Codex, Cursor and Antigravity, only single read-only commands); elsewhere the agent runs `downshift compact -- <command>`. Check your numbers with `downshift session` and `downshift report`. [Guide](https://downshift-ai.app/guides/claude-code-token-optimization/)

</details>

<details>
<summary>Do Claude Code subagents burn my usage limit faster?</summary>

They can. Each subagent starts with a fresh context and sends its own requests, which count toward the same usage limits as your main conversation, and it runs on your main model unless something sets another. Put routine subagents on a smaller model: `downshift policy init` writes an `explore` profile that sends Explore to the small tier. [Guide](https://downshift-ai.app/guides/claude-code-subagents-usage-limit/)

</details>

<details>
<summary>Does Downshift save my Claude Code usage limit?</summary>

Not measured on plan limits: how a plan converts tokens into its 5-hour and weekly limits is not published, so no limit saving is claimed. In tokens, `opusplan` with Downshift spent 35.9% fewer weighted tokens per accepted task than Opus only, a gain that likely comes mostly from the session model ([36-run study](docs/evidence/opusplan-downshift-study-2026-12-28.md)). `downshift report` shows your own numbers. [Guide](https://downshift-ai.app/guides/claude-code-usage-limit/)

</details>

<details>
<summary>Does subagent routing break prompt caching?</summary>

No. The choice applies to whole subagent spawns, not to turns of your main session, which keeps one model for the whole conversation.

</details>

<details>
<summary>How is this different from /compact?</summary>

`/compact` summarizes conversation history already in the context window. Downshift shrinks command output before it enters. They are complementary.

</details>

<details>
<summary>How is this different from RTK or Token Optimizer?</summary>

All three shorten what a coding agent reads. Downshift compacts supported command output, keeps the original for `downshift retrieve`, and also applies the model and effort chosen for each subagent within your policy, under Apache 2.0. Token Optimizer covers more of the session, such as checkpoints around a compaction, under a noncommercial license with a small-business permission. The [command-output results and method](https://downshift-ai.app/benchmarks/) are on the website.

</details>

<details>
<summary>How is this different from CLAUDE_CODE_SUBAGENT_MODEL?</summary>

That variable sets one default model for every subagent nothing else sets. Downshift applies the model chosen for each spawn within a policy you declare, keeps the requested model when in doubt, records where tokens ran, and has integrations for Codex and OpenCode (Beta) and Grok Build (Experimental).

</details>

## Why the name Downshift

To downshift is to move a car into a lower gear. Nobody drives all day in the same gear: it changes with the road. AI coding agents are no different: renaming a file asks for little, and a hard bug asks for a lot.

**The right gear for each task**

| The task | The gear | In Claude Code, for example |
| --- | --- | --- |
| Find a snippet, rename, run one command | Small | Haiku |
| Implement or fix with a clear test | Mid | Sonnet |
| Architecture, or a bug with several possible causes | Top | Opus |

Dropping a gear doesn't mean always using the cheapest model. When in doubt, Downshift keeps the model the agent asked for.

- **Each task on the right model.** The main agent splits the work with helpers, called subagents, and picks a model for each one. You set the limits, and Downshift applies the choice where the tool allows it.
- **Less text to read.** Tests and other commands print a lot of text, and reading it all uses tokens. Downshift shortens supported command output before the agent reads it. When a test fails, the agent still gets the error.
- **Free and open source.** You can read the code and check what we measured and what we haven't proven yet.

<details>
<summary>Why I built Downshift and the research behind it</summary>

**Made to fit an entry plan.** If you are paid in Brazilian reais, you think twice before moving from Claude Pro to Max, or from ChatGPT Plus to Pro: the price goes up about five times. Claude Code and Codex already come with those entry plans, so the answer is to make the limit last. That is what Downshift is for. It is free and open source.

**Why you may not know it yet.** Downshift is not popular yet, and that was my choice. First I wanted something worth using, something that saved tokens, orchestrated agents and showed its measurements with the caveats. Now it is time to spread the word.

<sub>Tiago Vilas Boas, author of Downshift. Monthly prices seen on 2026-12-24: Claude Pro US$20 and Max US$100; in Brazil, ChatGPT Plus R$99.90 and Pro from R$525. [Claude pricing](https://claude.com/pricing) · [ChatGPT pricing](https://chatgpt.com/pricing)</sub>

## Research behind the design

Downshift's design starts from Anthropic's published work on orchestration. A strong lead plans and checks, cheaper workers do bounded work, and every extra agent has to earn its tokens.

- [How we built our multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system) (2025): an Opus lead with Sonnet subagents beat a single Opus agent by 90.2% on research, at about 15× the tokens of a chat. The same post notes that coding parallelizes less than research.
- [Patterns and problems in emerging multiagent systems](https://www.anthropic.com/research/multiagent-systems) (2026): a coordinating swarm found 266 vulnerabilities to the independent agents' 21, largely by searching more ground; inside the same directories, tokens per finding were comparable.
- [Riemann zeta research with 60 subagents](https://www.anthropic.com/research/riemann-zeta) (2026): of 60 subagents, 2 developed the key ideas, 30 tried and failed, and 13 validated the arguments.

How each finding maps to a design principle, and what it does not show: [True north](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/true-north.md) · [Reconciliation](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/evidence/anthropic-references-benchmark-reconciliation-2026-11-07.md)

</details>

## Documentation and community

[Quickstart](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/quickstart.md) · [CLI reference](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md) · [Architecture](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/design/architecture.md) · [Português (Brasil)](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/pt-br/README.md) · [Article (pt-BR): how to save tokens in Claude Code](https://dev.to/tiagovilasboas/como-economizar-tokens-no-claude-code-conheca-o-downshift-4f0m)

Guides on the website: [Claude Code usage limit](https://downshift-ai.app/guides/claude-code-usage-limit/) · [Weekly limit](https://downshift-ai.app/guides/claude-code-weekly-limit/) · [Subagents and the usage limit](https://downshift-ai.app/guides/claude-code-subagents-usage-limit/) · [Codex usage limit](https://downshift-ai.app/guides/codex-usage-limit/) · [Cursor usage limit](https://downshift-ai.app/guides/cursor-usage-limit/) · [Effort and thinking tokens](https://downshift-ai.app/guides/claude-code-effort-thinking-tokens/) · [Token optimization](https://downshift-ai.app/guides/claude-code-token-optimization/) · [All guides](https://downshift-ai.app/guides/)

Found a bug or want to contribute? Read the [contributing guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/CONTRIBUTING.md) or [open an issue](https://github.com/tiagovilasboas/downshift-ai/issues).

## License

[Apache License 2.0](LICENSE). [Downshift by Tiago Vilas Boas](https://github.com/tiagovilasboas/downshift-ai).
