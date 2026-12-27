<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Tools benchmark protocol: no tool, Downshift, RTK, Token Optimizer (2026-12-27)

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Status: **draft for owner approval. No run has been made.** It is pre-registered when merged, before the first run.
Later changes go in dated notes at the end, never by editing the rules above them.

## 1. Question and hypotheses

On the same coding tasks, at the same model, how many provider-reported tokens does each setup spend per accepted task?
Every comparison is two-sided. A result against Downshift is published the same way as one for it.

| Id | Comparison | Hypothesis: lower billable tokens per accepted task, acceptance not worse |
|---|---|---|
| H1 | Downshift vs no tool | Downshift |
| H2 | RTK vs no tool | RTK |
| H3 | Token Optimizer vs no tool | Token Optimizer |
| H4 | Downshift vs RTK | Downshift |
| H5 | Downshift vs Token Optimizer | Downshift |

| Result (rule in section 8) | Decision |
|---|---|
| H1 passes | State the saving, scoped to these tasks, versions, model and harness |
| H1 inconclusive or fails | Claim no saving from this study; correct any page that implies one; open an issue on the cause |
| H4 or H5 passes | State the difference, with its interval, naming both versions |
| H4 or H5 reversed (the other tool passes against Downshift) | Publish the loss, link it from the comparison pages, remove claims of being smaller or better, open an issue |
| H4 or H5 inconclusive | State that no difference was established; do not call it a tie |
| H2 or H3 passes and H1 does not | Publish it as such: another tool showed a saving and Downshift did not |

## 2. Arms

| Arm | Version (fill on run day: tag, commit, binary or package checksum) | Install |
|---|---|---|
| N no tool | harness `____` | No plugin, hook, MCP server or instruction file |
| D Downshift | `____` | Documented default install ([install.md](../guides/install.md)), policy `{"version":1}` |
| R [RTK](https://github.com/rtk-ai/rtk) | `____` (latest release on 2026-12-27: `v1.4.0`) | `rtk init -g --agent claude`, no pipeline, telemetry declined |
| T [Token Optimizer](https://github.com/alexgreensh/token-optimizer) | `____` (latest on 2026-12-27: `v5.13.90`) | Plugin from its marketplace at that tag, then `/token-optimizer` once; auto-update off |

- **Defaults only.** No environment switch, config edit or custom filter. Whatever each installer writes is kept and its
  diff is published. A question the installer asks gets its pre-selected answer, except telemetry (declined).
- RTK: the default `rtk` binary, not `rtk-oss`, as the README installs it.
- Token Optimizer: its hooks sit behind a consent gate
  ([HOOKS.md](https://github.com/alexgreensh/token-optimizer/blob/main/HOOKS.md)). A dry run must show that they fire.
  Keep-Warm is on by default and, per its README, pings only after it has shown one notice; record whether it did, and
  count any ping's tokens in arm T.
- Model: one fixed session model, `____` (the last study used `claude-sonnet-5-5`), effort at the harness default. All
  four arms get the same prompt, with no delegation nudge.

## 3. Isolation and order

- Each run gets a fresh checkout at the task's base commit, with no tool files from earlier runs, and new `HOME`,
  `CLAUDE_CONFIG_DIR`, XDG directories and `DOWNSHIFT_STATE_DIR`. Each arm is installed once into a template directory,
  which is copied per run; the three tools never share a template.
- Credentials come from the environment, identical in all arms, and are never written to a published file.
- The runner asserts from each session's init event and settings that only the arm's plugins, hooks and MCP servers are
  loaded. An assertion failure is a runner error (section 8).
- Runs are grouped in 8 blocks. A block holds one run of every task in every arm, shuffled with seed 20261227.
  Concurrency is the same for all arms, at most 3.
- A fresh state directory means features that learn from past sessions do not act. This applies to every tool and is a
  limit of the result, not fixed by seeding history.

## 4. Tasks

- **Six tasks**: three bug fixes or features from this repository's history (the shape of the earlier [compaction
  study](compaction-token-study-v2-protocol-2026-12-09.md)) and three from public third-party repositories in other
  languages. The author of Downshift wrote the first three's codebase, so results are also shown per group.
- The 40-task outcome suite ([inventory](evaluation-suite-inventory.md)) is not used: single-function tasks give the
  tools almost no output to act on.
- **Selection rule, frozen before any candidate runs.** Per repository, take merged commits that change code and add or
  change a test, newest first before 2026-12-01. Keep a candidate when its hidden check fails at the base commit and
  passes with the fix, on the run machine, twice.
- **Pilot, arm N only.** Run up to 10 candidates 5 times each. Keep the first six (three per group) accepted at least 3
  of 5 times. No tool arm is run on a candidate, and tasks are not chosen by output size. Rejected candidates and
  reasons are published.
- Runner: `downshift eval` ([cli.md](../reference/cli.md)), which makes a checkout per task and repeat, runs
  `agent_cmd`, then `check`; `agent_cmd` wraps the arm setup of section 3 and saves the usage record and transcript. It
  does not shuffle arms or aggregate, so a wrapper script does both and is committed before the first run.
- Published before the first run: the task file (`id`, `repo`, `commit`, `prompt_file`, `check`, `timeout_s`), prompts,
  checks, the needed-facts list (section 6), the wrapper and the analysis script.

## 5. Metrics

- **Primary**, per arm: accepted runs (hidden check exits 0), and **billable tokens per accepted task** = billable
  tokens of all runs ÷ accepted runs, so failures are charged to their arm. Billable = fresh input + output + cache
  write, parent, subagents and any request a tool makes, from the provider's final usage record.
- Always printed beside it, per accepted task and **by kind**: fresh input, cache read, cache write, output, and the sum
  of all four. If the billable figure and the four-kind sum point opposite ways, the verdict reads "mixed".
- **Secondary**: wall time, turns, tool calls, retries (failed commands run again and respawned subagents), checks
  failing by timeout, models used.
- Bytes, `bytes/4` and each tool's own savings counter (`downshift stats`, `rtk gain`, the Token Optimizer dashboard)
  are never headline figures. `make bench-h2h` ([README](../../scripts/bench-proof/README.md)) measures bytes on fixed
  commands and is not evidence for this study.

## 6. Information lost and recovered

- **Needed fact**: a literal string a correct solution needs that appears in a command or file output, such as the
  failing test name, `file:line` or expected value. Listed per task before any tool run.
- For every tool result in the transcript: **raw** is the tool's stored original (`downshift retrieve`, `rtk recall`,
  Token Optimizer `expand`), saved before the run directory is deleted; **delivered** is what the transcript holds.
  Where no raw copy exists, the result is counted as "unverifiable", with its number shown.
- **Cut**: the fact is in raw and not in delivered. **Recovered**: it reaches the model later in the run, by read-back,
  a rerun or reading a file. **Lost**: it never does. Report each per arm, with acceptance for runs that had a cut.
- **Cost of recovery**: the four token kinds of every request after the cut, up to and including the first one that
  carries the fact, listed apart from the run total (it is already inside it). The rule is applied by script.

## 7. Overhead of each tool

- Fixed added context: first-request input + cache write + cache read of an identical one-line prompt, arm minus N, 3
  times per arm (dry runs).
- Per run: tokens of text injected by hooks or instruction files, read-back requests, extra model requests, and hook
  wall time where the harness records it. All are already inside the primary figure; this table explains it.

## 8. Repeats, intervals, stopping, exclusions

**Sample.** 6 tasks × 4 arms × 8 repeats = **192 runs**, 48 per arm. Earlier per-cell coefficients of variation (CV) of
billable tokens were 4.6–9.5% ([v2 protocol](compaction-token-study-v2-protocol-2026-12-09.md) §4) and 7.4–10.8% ([v2
result](compaction-token-study-v2-2026-12-09.md)). With five comparisons at α = 0.05 / 5 two-sided (z = 2.576) and 80%
power (z = 0.842), the detectable difference is √(2 × (2.576 + 0.842)² × CV² / 48) = **7.0% at CV 10%** (7.5% at 10.8%).
A smaller true difference will probably read as inconclusive. This counts run-to-run noise only; failures and new tasks
can widen it. If the pilot CV of any kept task exceeds 15%, the owner decides on more repeats before the first tool run.

**Intervals.** Stratified bootstrap: runs resampled within each task × arm cell, 10,000 resamples, seed 20261227, 99%
percentile interval of 1 − (arm A ÷ arm B) for billable tokens per accepted task. Acceptance per arm with 95% Wilson
intervals. Per-task and per-group tables carry no verdict.

**Verdict.** A comparison **passes** when the lower bound of the saving is above zero and acceptance of the winner is at
least the other's minus 0.10. It is **reversed** when the upper bound is below zero under the same acceptance rule.
Otherwise it is **inconclusive**. A tool that saves tokens and loses more than 0.10 acceptance fails.

**Stopping.** Fixed size. No token result is computed until all 8 blocks end. At the token cap (section 10) or if the
owner stops, only complete blocks are analysed, published as partial, with no verdict.

**Exclusions.** Only infrastructure errors (provider error, usage limit, runner or machine failure), each logged and
rerun in the same slot. A tool's crash, hook error, timeout or blocked command counts as a failed run of its arm. No
outlier is removed. A tool version or default is not changed mid-study, even to fix a bug found here.

## 9. Licences and the gate for arm T

This is not legal advice.

- **RTK** `v1.4.0`: the CLI is Apache-2.0; the default binary also links `rtk-engine` under BUSL-1.1, whose
  [grant](https://github.com/rtk-ai/rtk/blob/v1.4.0/engine/LICENSE) allows production use without charge and not
  offering it as a paid or hosted product.
- **Token Optimizer** `v5.13.90`: [PolyForm Noncommercial
  1.0.0](https://github.com/alexgreensh/token-optimizer/blob/v5.13.90/LICENSE) plus a [small business
  permission](https://github.com/alexgreensh/token-optimizer/blob/v5.13.90/LICENSE-SMALL-BUSINESS.md): fewer than 5
  people **and** under US$20,000 monthly revenue, counted over the whole organization. Its README says personal, hobby
  and research use is free, and that work for an employer is the employer's use, even from home.

**Question the owner answers in writing before arm T is installed:** "Is this benchmark my own noncommercial or personal
research, with no anticipated commercial application, run without an employer's time, machine, account or paid
subscription? If not, does the organization it is for meet both small-business limits? Or do I hold written permission
from the licensor?" Publishing a comparison with a competing tool may bear on "commercial application"; if unsure, the
answer is no until the licensor (contact in the licence file) says yes in writing.

**If the answer is no: three arms (N, D, R).** H3 and H5 are removed, Token Optimizer is not installed or run, and the
page says why. 6 × 3 × 8 = 144 runs; with three comparisons (α = 0.05 / 3, z = 2.394) the detectable difference is 6.6%
at CV 10%.

## 10. Token budget (owner approval required before any run)

Per run, from earlier studies: billable 69.9k (6.29M ÷ 90 runs, [v2 result](compaction-token-study-v2-2026-12-09.md)) to
121k (5.8M ÷ 48, [routing quota study](routing-quota-study-2026-11-16.md)); cache reads about 1.37M (same v2 result, arm
off).

| Runs | Four arms | Three arms |
|---|---|---|
| Main | 192 | 144 |
| Pilot (10 candidates × 5, arm N) | 50 | 50 |
| Dry runs, 3 per arm | 12 | 9 |
| **Total** | **254** | **203** |
| Billable: total × 69.9k to total × 121k | **17.8M to 30.7M** | **14.2M to 24.6M** |
| Cache read: total × 1.37M | about 348M | about 278M |
| Cap to approve, billable | **33M** | **27M** |

The dry runs include the one-request overhead probes of section 7, budgeted here at a full run. A run that delegates
heavily can cost about 213k billable ([mechanical study](post-o8-mechanical-study-2026-11-16.md), control arm); at that
rate the cap would stop the study early. Token Optimizer's own requests are not in these estimates. No run starts
without the owner's written approval of the cap, recorded here with its date.

## 11. Harnesses

Claude Code, headless, runs first. Results name the harness, its version and the model in the title and every table. A
second harness (Codex is the candidate) needs a dated addendum merged before its first run: tool support and install at
pinned versions, how usage is read per token kind, its own dry runs, pilot and budget. Its verdicts are separate; runs
are never pooled across harnesses. An arm the harness cannot run is reported as unsupported.

## 12. Not claimed

- Money, invoices, subscription usage limits or quota.
- Anything about other harnesses, models, versions, settings, languages or task types, or about everyday use.
- Quality beyond the hidden checks, or the value of features this design does not exercise (dashboards, checkpoints,
  compaction survival, pipelines, history-based features, long sessions).
- Independence: the author of one of the tools designs and runs the study, on one operator and one machine.
- Privacy. Published: task file, prompts, checks, token counts by kind per run, verdicts, versions and installer diffs.
  Transcripts and stored outputs stay local; credentials and local paths are removed from anything published.
