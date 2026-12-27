<div align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/downshift-mark-darkbg.svg">
  <img src="docs/brand/downshift-mark-lightbg.svg" alt="Downshift mark" width="80">
</picture>

# Downshift

### Save tokens with Claude Code, Codex and other coding agents.

<p>
<img src="docs/brand/readme-media/readme-cover.webp" width="860" alt="Orange robot with a headset supervising from the top of a compactor. A black pickup brings crates marked with real command output, 127 KB of go test and 96 KB of grep; small crates of 26 KB and 23 KB leave on a forklift to a truck">
</p>

Downshift is an open-source CLI that compacts supported command output before the agent reads it, with failures and exit codes kept: 72.8% fewer bytes on a 202-fixture benchmark (synthetic corpus, raw output kept locally for recovery; 57.6% with that off). It also applies the model and effort chosen for each subagent, within the policy you declare. Single Go binary.

```bash
curl -fsSL https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.sh | bash
```

<sub>macOS and Linux · [Windows and Homebrew](#get-started)</sub>

**[Get started](#get-started)** · [Documentation](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/install.md) · [Harness support](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/harness-matrix.md) · [Evidence](#what-the-evidence-shows) · [Contributing](https://github.com/tiagovilasboas/downshift-ai/blob/main/CONTRIBUTING.md) · [Website](https://downshift-ai.app/)<br>
[English](README.md) · [Português (Brasil)](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/pt-br/README.md)

<a href="https://github.com/tiagovilasboas/downshift-ai/releases"><img src="https://img.shields.io/github/v/release/tiagovilasboas/downshift-ai" alt="Latest release" align="absmiddle"></a>
Open source · [Apache 2.0](https://github.com/tiagovilasboas/downshift-ai/blob/main/LICENSE) · Product status: beta
</div>

AI coding agents spend much of their context on test logs, build output and status dumps, and every subagent runs on your main model unless something sets another. That burns tokens and fills the context window.

Vendor-neutral by design: Claude Code is supported; Codex, OpenCode, KiroCrew and Kiro IDE are beta; Cursor and Antigravity are experimental. See the [harness matrix](docs/reference/harness-matrix.md) for capabilities and limitations.

## See it in action

<p align="center">
<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/brand/readme-media/demo-phone-en-dark.svg">
  <source media="(max-width: 600px)" srcset="docs/brand/readme-media/demo-phone-en-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/readme-media/demo-en-dark.svg">
  <img src="docs/brand/readme-media/demo-en-light.svg" width="860" alt="Claude desktop app with the Downshift bar and agents pane, in four moments: a request being typed, a failing test run read in 13 of 147 lines, three subagents running on three models, and a 185-line diff read in 22 lines">
</picture>
</p>

*Example project, inspired by the One Billion Row Challenge. One run, recorded on December 24, 2026 with Downshift 0.43.0 in Claude Code; results vary. The outputs and the numbers are from that run, and the bar and the pane are drawn by Downshift's own code. The main agent chooses the model of each subagent; Downshift applies the choice. The window is redrawn; the request, the conversation, the task and agent titles and the pacing belong to the animation. [Go through it step by step on the site](https://downshift-ai.app/#action).*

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

A failing test keeps its failure details and exit code, and `downshift retrieve <id>` returns the raw output.

If Downshift saves you tokens, **star the repository** (the ★ Star button at the top of this page) so other Claude Code and Codex users can find it.

## Get started

Install a compatible release binary, choose your harness, review the proposed configuration, and verify the setup.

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

For integrated routing, the relevant supported harness must be installed; the direct compactor can also be run as a standalone CLI. The interactive setup wizard can configure hooks, MCP, skills and session policy depending on your selections. It shows its proposed changes and asks before writing. On Claude Code, the *Complete* profile and `--yes` also set `"model": "opusplan"` and start sessions in plan mode where you have not set those keys; `--no-session-policy` skips both.

Release archives target macOS and Linux on arm64 and amd64, and Windows on amd64. Asset availability varies by release; check the release page for your platform and verification files. Homebrew (`tiagovilasboas/tap`), macOS/Linux (`install.sh`), and Windows PowerShell (`install.ps1`) are supported.

[Releases](https://github.com/tiagovilasboas/downshift-ai/releases) · [Installation guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/install.md) · [Quickstart](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/quickstart.md) · [Configuration](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/config.md) · [Update](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md#downshift-update) · [Undo setup](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md#downshift-setup) · [Uninstall](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md#downshift-uninstall)

**What changed:** [Latest release](https://github.com/tiagovilasboas/downshift-ai/releases/latest) · [Changelog](CHANGELOG.md)

Diagrams on this page are folded. Open one and select it to view it at full size.

<details>
<summary>Diagram: from setup to a verified session</summary>

[![Interactive setup detects harnesses, lets you choose components and review changes, writes after confirmation, then the user verifies the setup](docs/brand/readme-media/setup-flow.svg)](docs/brand/readme-media/setup-flow.png)

</details>

## Why the name Downshift

To downshift is to drop a gear. Nobody drives all day in the same gear. Coding agents are no different.

**The right gear for the task.** I don't need the most expensive model to rename a variable. And when a test passes, the agent doesn't need to read the whole log to know it. You set the policy and the main agent picks the model for each subagent. Downshift applies that choice, shortens command output and counts the tokens.

**Made to fit an entry plan.** If you are paid in Brazilian reais, you think twice before moving from Claude Pro to Max, or from ChatGPT Plus to Pro: the price goes up about five times. Claude Code and Codex already come with those entry plans, so the answer is to make the limit last. That is what Downshift is for. It is free and open source.

**Why you may not know it yet.** Downshift is not popular yet, and that was my choice. First I wanted something worth using, something that saved tokens, orchestrated agents and showed its measurements with the caveats. Now it is time to spread the word.

<sub>Tiago Vilas Boas, author of Downshift. Monthly prices seen on 2026-12-24: Claude Pro US$20 and Max US$100; in Brazil, ChatGPT Plus R$99.90 and Pro from R$525. [Claude pricing](https://claude.com/pricing) · [ChatGPT pricing](https://chatgpt.com/pricing)</sub>

## Token optimization for AI coding agents

Downshift works at two points: it shortens supported command output before the agent reads it, and it applies the model and effort chosen for each subagent within your policy. How much that saves depends on the workload; see [the evidence](#what-the-evidence-shows).

| Capability | What it does |
| --- | --- |
| **Context & output compaction** | Cuts clean command noise and keeps failure details and exit codes, with 24 h raw recovery (`downshift retrieve <id>`). |
| **Desktop read compaction** | Shortens `agent-desktop` accessibility-tree reads with every field kept, and sends a repeat read of the same window as the lines that changed ([guide](docs/guides/agent-desktop.md)). |
| **Subagent model & effort routing** | Applies model tier and reasoning effort at the spawn boundary within your policy, keeping frontier capacity for complex decisions. |
| **Local reporting & telemetry** | Tracks tokens, relative quota-unit estimates, main-session mechanical work, and uncompacted coverage without sending prompts or code outside your machine. |

[See when to use Downshift](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/when-to-use.md) · [Explore the architecture](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/design/architecture.md)

## Where Downshift works

Downshift participates at two distinct points: a subagent spawn can be checked against policy and known session models, and supported command output can be compacted before it reaches the agent. Integration and observation differ across harnesses; direct compactor invocation is available where automatic wrapping is not.

<details>
<summary>Diagram: the two points where Downshift works</summary>

[![A coding harness reaches Downshift through separate subagent routing and command execution paths; observations depend on the harness](docs/brand/readme-media/operating-surfaces.svg)](docs/brand/readme-media/operating-surfaces.png)

</details>

## Reduce command output, keep the details

A supported command runs as usual. Downshift gives the agent a shorter view while preserving the exit code and failure details. With **Command Context Recovery (CCR)** enabled, eligible raw output can be stored locally and retrieved later; repeated lines may be folded in the displayed result. Wrapping depends on the harness, and direct compactor invocation is available. Output reduction varies by command and format.

```bash
# Run any allowlisted command through the compactor:
downshift compact -- go test ./...
```

Downshift recognizes selected test, build, lint, Git and infrastructure command forms. Recognized formats can be compacted or passed through depending on the family and output. Unknown output formats stay raw; a command outside the allowlist is refused by the wrapper and can be run directly. Failure details and the command exit code are preserved. See the supported-tools reference for exact forms.

<details>
<summary>Diagram: raw output, compactor and shorter result</summary>

[![A development command produces full output; Downshift gives the agent a shorter result while eligible raw output can be stored locally with CCR and retrieved later](docs/brand/readme-media/compaction.svg)](docs/brand/readme-media/compaction.png)

</details>

<details>
<summary>Diagram: recognized command families</summary>

[![Recognized families include tests, builds and checks, Git, and infrastructure; behavior depends on the exact command and output format](docs/brand/readme-media/command-families.svg)](docs/brand/readme-media/command-families.png)

</details>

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

## Route subagents within your policy

The orchestrator chooses the work to delegate. Downshift applies model decisions at the subagent spawn boundary, subject to your policy and the model information known for that harness and session. When it cannot establish a safe choice, the requested model stays in place.

Integration depth varies. A rewrite emitted by Downshift does not by itself prove that the harness honored it. Downshift's routing code makes no additional LLM call. The choice applies to a subagent spawn; Downshift does not change the main session's model mid-turn.

<details>
<summary>Diagram: model routing within your policy</summary>

[![The orchestrator delegates work; Downshift checks the policy, known session models and harness capabilities before applying a model choice or keeping the requested model](docs/brand/readme-media/routing.svg)](docs/brand/readme-media/routing.png)

</details>

[Model routing](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/routing.md) · [Policy](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/policy.md) · [Session models](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/session-models.md)

## See your agents at work

Downshift includes agent profiles and orchestration playbooks for research, implementation, review, security, documentation and more. A lead coordinates independent work and brings the results together.

<a id="5-agent-orchestration-context-triggers"></a>
### Agent orchestration (context triggers)

In your coding harness chat, describe your task and type:
- `downshift full-power` (alias `potencia-total`): activates the domain leads within your session capacity ceiling.
- `downshift shift <squad>`: activates a specific domain squad (`core`, `quality`, `security`, `performance`, `support`, `leadership`).

[Agent guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/agents.md) · [Agent catalog](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/agents/README.md) · [Skills](https://github.com/tiagovilasboas/downshift-ai/blob/main/skills/README.md)

### The agents panel

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/readme-media/agents-panel-dark.png">
  <img src="docs/brand/readme-media/agents-panel-light.png" width="380" alt="An orchestrator robot on opus-5-6 stands on the top step; a blue line leads down to two agent robots, both running on sonnet-5-6 after Downshift switched the model">
</picture>
</p>

*Drawn with real rows of the Downshift agents panel replaying a recorded Claude Code session, task names translated. `✓` means the model was observed; `⇄` means Downshift switched the spawn to a model other than the one it asked for. Not a benchmark.*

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
| Antigravity | Experimental | One child observed on one build (2.21.1); model rewrite unverified on 2.38. |

Models available to one harness or session are not assumed to be available to another. See the [full harness matrix](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/harness-matrix.md) for integration details, evidence and limits.

### Full stack

Downshift recommends four layers, each cutting a different spend: routing picks the model and effort per subagent (quota), `downshift compact` cuts command output before the model sees it (original kept for `downshift retrieve`), a code-graph indexer such as Graphify answers "where is X?" from the graph, and the Headroom proxy compresses what still reaches the API. Downshift owns the first two and never installs the other two. The combined saving is not measured yet; it is pending a benchmark. [The full stack](docs/guides/companions.md#the-full-stack)

## What the evidence shows

These are separate measurements in different units and workloads. The synthetic corpus totals include only fixtures the compactor processed, excluding preserved fixtures. The routing result is historical evidence; it does not establish the effect of the implementation after O8. Savings in unconstrained everyday use have not been established. Token estimates based on bytes are not an invoice or a measurement of plan limits.

**On the author's own machine:** 21.5M tokens saved in the 30 days to 24 December 2026, the net estimate of `downshift report`. It includes work on Downshift itself and is not a promise: run `downshift report` for your number ([how it counts](https://downshift-ai.app/docs/report/)).

**Controlled Claude Code studies**

| Measurement and result | Scope |
| --- | --- |
| Whole-session compaction<br>**4.9% [1.6%, 8.3%] fewer billable tokens** | Controlled Claude Code study, 90 runs on three output-heavy tasks, same acceptance (29 of 45 in each arm). One task carries most of the effect, and its acceptance check failed in every run; on accepted runs only the result is 0.8% [-3.3%, 4.9%], no saving shown ([study](docs/evidence/compaction-token-study-v2-2026-12-09.md)). |
| Denying unused built-in tools<br>**32.8% [25.8%, 39.3%] fewer cache reads**; billable tokens unchanged | Controlled Claude Code study on two tasks with 20 tools denied, same acceptance (40 of 40 in each arm). Counts only where a plan counts cache reads ([study](docs/evidence/tools-deny-study-2026-12-09.md)). |
| Effort `low` vs `medium`<br>**8.2% [3.1%, 12.8%] fewer billable tokens** | Controlled Claude Code study on two tasks, same acceptance (40 of 40). One task carries most of it. Evidence for the effort the user or orchestrator chooses; Downshift does not set it ([study](docs/evidence/effort-study-2026-12-10.md)). |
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

## AI FinOps for coding agents

Downshift brings local AI cost observability and context engineering to coding agents: measure net token savings against the harness baseline, inspect subagent model and effort routing, and find missed optimization opportunities with `downshift report`, `downshift stats` and `downshift discover`. Reports distinguish measured compaction, estimates and relative quota units; they are not billing invoices or a centralized enterprise FinOps platform.

## Why Downshift alongside native `/compact` and vendor routing?

- **Prompt-cache safe by construction:** Downshift never swaps your main session's model mid-turn or rewrites past conversation history. Routing acts strictly on fresh subagent spawns and compaction acts before tool results enter context, while `downshift stats` / `downshift report` expose per-harness `cache hit %` and `cache write` counts directly ([Prompt-cache safety](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/prompt-cache-safety.md)).
- **Signal-first compaction with active anti-loop protection:** Six test runners keep failures verbatim; when an unrecognized failure hits a 2-attempt session loop (`anti_loop_bypass`), Downshift automatically bypasses lossy cuts to deliver full raw output, and `downshift report` tracks how often `downshift retrieve` had to pull cut bytes back (`% of cut`).
- **Vendor-neutral by design:** integrations for several harnesses at different [support tiers](#works-with-your-coding-harness); `downshift compact -- <cmd>` runs in any shell.
- **Transparent local FinOps & user-owned policy:** Vendors optimize inside opaque defaults. Downshift puts explicit tier floors and rules in `.downshift/policy.json` and measures rework by verdict, uncompacted coverage, and cache health locally without sending prompts off your machine.

## Research behind the design

Downshift's design starts from Anthropic's published work on orchestration. A strong lead plans and checks, cheaper workers do bounded work, and every extra agent has to earn its tokens.

- [How we built our multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system) (2025): an Opus lead with Sonnet subagents beat a single Opus agent by 90.2% on research, at about 15× the tokens of a chat. The same post notes that coding parallelizes less than research.
- [Patterns and problems in emerging multiagent systems](https://www.anthropic.com/research/multiagent-systems) (2026): a coordinating swarm found 266 vulnerabilities to the independent agents' 21, largely by searching more ground; inside the same directories, tokens per finding were comparable.
- [Riemann zeta research with 60 subagents](https://www.anthropic.com/research/riemann-zeta) (2026): of 60 subagents, 2 developed the key ideas, 30 tried and failed, and 13 validated the arguments.

How each finding maps to a design principle, and what it does not show: [True north](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/true-north.md) · [Reconciliation](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/evidence/anthropic-references-benchmark-reconciliation-2026-11-07.md)

## Built for inspection and control

- Hooks fail open: errors or timeouts leave the requested spawn unchanged.
- Routing runs locally and makes no additional LLM call. Telemetry records counts, hashes and timings rather than prompts. Setup also asks to count the install: one random id, at most once a day of use; `downshift setup --no-count` turns it off ([details](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/features/telemetry.md#install-count)).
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

**How do I reduce token usage in Claude Code, Codex or Cursor?** Install Downshift and run `downshift setup`. Supported command output is compacted before it reaches the context window, and, where the harness honors the rewrite, each subagent runs on the model chosen for it, bounded by your policy. On Claude Code and OpenCode commands are rewritten into their compact form automatically (on Codex, Cursor and Antigravity, only single read-only commands); elsewhere the agent runs `downshift compact -- <command>`. Check your numbers with `downshift session` and `downshift report`. [Guide](https://downshift-ai.app/guides/claude-code-token-optimization/)

**Do Claude Code subagents burn my usage limit faster?** They can. Each subagent starts with a fresh context and sends its own requests, which count toward the same usage limits as your main conversation, and it runs on your main model unless something sets another. Put routine subagents on a smaller model: `downshift policy init` writes an `explore` profile that sends Explore to the small tier. [Guide](https://downshift-ai.app/guides/claude-code-subagents-usage-limit/)

**Does Downshift save my Claude Code usage limit?** Not measured yet. Downshift reports the tokens that ran below your session model and the bytes compaction removed. How a plan converts tokens into its 5-hour and weekly limits is not published, so no limit saving is claimed. [Guide](https://downshift-ai.app/guides/claude-code-usage-limit/)

**Does subagent routing break prompt caching?** No. The choice applies to whole subagent spawns, not to turns of your main session, which keeps one model for the whole conversation.

**How is this different from `/compact`?** `/compact` summarizes conversation history already in the context window. Downshift shrinks command output before it enters. They are complementary.

**How is this different from RTK or Token Optimizer?** All three shorten what a coding agent reads. Downshift compacts supported command output, keeps the original for `downshift retrieve`, and also applies the model and effort chosen for each subagent within your policy, under Apache 2.0. Token Optimizer covers more of the session, such as checkpoints around a compaction, under a noncommercial license with a small-business permission. [Command-output results and method](https://downshift-ai.app/benchmarks/).

**How is this different from `CLAUDE_CODE_SUBAGENT_MODEL`?** That variable sets one default model for every subagent nothing else sets. Downshift applies the model chosen for each spawn within a policy you declare, keeps the requested model when in doubt, records where tokens ran, and has integrations for Codex and OpenCode (Beta) and Cursor (Experimental).

## Documentation and community

[Quickstart](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/quickstart.md) · [CLI reference](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/reference/cli.md) · [Architecture](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/design/architecture.md) · [Português (Brasil)](https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/pt-br/README.md) · [Article (pt-BR): how to save tokens in Claude Code](https://dev.to/tiagovilasboas/como-economizar-tokens-no-claude-code-conheca-o-downshift-4f0m)

Guides on the website: [Claude Code usage limit](https://downshift-ai.app/guides/claude-code-usage-limit/) · [Weekly limit](https://downshift-ai.app/guides/claude-code-weekly-limit/) · [Subagents and the usage limit](https://downshift-ai.app/guides/claude-code-subagents-usage-limit/) · [Codex usage limit](https://downshift-ai.app/guides/codex-usage-limit/) · [Token optimization](https://downshift-ai.app/guides/claude-code-token-optimization/) · [All guides](https://downshift-ai.app/guides/)

Found a bug or want to contribute? Read the [contributing guide](https://github.com/tiagovilasboas/downshift-ai/blob/main/CONTRIBUTING.md) or [open an issue](https://github.com/tiagovilasboas/downshift-ai/issues).

## License

[Apache License 2.0](https://github.com/tiagovilasboas/downshift-ai/blob/main/LICENSE). Downshift by Tiago Vilas Boas.
