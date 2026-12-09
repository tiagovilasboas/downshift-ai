<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Full-stack token study: whole-session tokens, everything on vs everything off
Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Status: **protocol, not run** (revision 2, after statistics, validity and feasibility reviews). Before the first
pilot run this file is frozen by a commit and §13 is filled. After that, changes go only into dated notes at the end.

## 1. Question, hypotheses, metric
**Question.** With every Downshift feature on, how many tokens does a whole coding session use against everything off,
in long sessions with heavy tool output? How much is the mechanical cut, and does the saving grow with dose?

**Why.** The 24.1% figure ([four-arm-mechanical-2026-10-21.md](../evidence/four-arm-mechanical-2026-10-21.md)) measured
routing alone, under forced delegation, per accepted run, before O8. Short-task studies since found billable +0.9%
[-2.9, +4.4] ([compaction-token-study-2026-11-16.md](../evidence/compaction-token-study-2026-11-16.md)) and +0.9%
[-0.3, +2.1] (#369, [reproduce-benchmark.md](../guides/reproduce-benchmark.md)), with about 2 KB of output per command.
The owner expects well above 24.1% on heavy work; this study can confirm or refute that.

**Scale.** `δ = −ln(1 − S)`: S = 10% is δ = 0.105, 20% is 0.223, 30% is 0.357. Every SD here is on the log scale.
**Primary statistic.** Per task `t`, `D_t = mean ln(tokens_on) − mean ln(tokens_off)`; `D` is the mean of `D_t` over
the six heavy tasks (equal task weights); `S = 1 − exp(D)`, the geometric-mean saving. With no missing run, `D` equals
the mean per-pair log ratio. The site quotes this `S` and no other statistic.

**Hypotheses, tested in a fixed sequence at α = 0.05** (a later step is tested only if the earlier one passes):
1. **H1 (primary).** ON uses fewer tokens: the 95% interval of `S` (§7) lies above 0.
2. **H2 (owner's claim, nested in H1).** Confirmed if the lower bound is above 24.1%, refuted if the upper bound is
   below 24.1%, otherwise undecided. 24.1% is only a threshold on this study's own metric (§9). H2 is powered only
   under the owner's prior of a true S near 35%; the repo's earlier effects were 0–1%. Only confirmation is gated on
   H1; refutation is read from the primary interval in every case.
3. **H3 (dose).** On one fixture at two output levels, the saving is larger at the verbose level (H1 vs H1q, §3):
   the 95% interval of `D_H1q − D_H1` lies above 0. Tested only if H1 passes. Low power is accepted and stated.

Everything else (per-task results, the `s` slope, subsets, realistic and ordinary strata, acceptance, optional arms)
is **exploratory**, with no "significant" wording.

**Primary metric.** Total tokens processed, including cached reads: input + cache write + cache read + output, summed
over every API call of the parent session and of every subagent, read from per-call usage (W1). Cache read is
98–99% of it, so public text always names it this way and prints next to it, each with an interval, billable tokens
(input + output + cache write) and quota units (mid = 1,
[routing-quota-study-protocol-2026-11-16.md §2](../evidence/routing-quota-study-protocol-2026-11-16.md)), where routing
shows up. Also reported: cache read, tokens per accepted run, ratio-of-sums (evidence page only) and the **mechanical
cut share** (§4). No price, cost or currency appears anywhere.

## 2. Arms
All arms use one binary (§13), one CLI version, one pinned model and effort, and per-run isolation (W3b):
`CLAUDE_CONFIG_DIR`, HOME and USERPROFILE point to a fresh temp dir; `DOWNSHIFT_STATE_DIR` is fresh; PATH is a fixed
minimal list; `DISABLE_AUTOUPDATER=1`; auth comes only from an allowlisted env token made by `claude setup-token`
(credential files are never copied). The env is scrubbed of `DOWNSHIFT_*`, `CLAUDECODE*`, `CLAUDE_CODE_*` (except the
token), `CODEX_*`, `ANTHROPIC_*`, `BASH_MAX_OUTPUT_LENGTH` and `MAX_MCP_OUTPUT_TOKENS`. Both arms run with
`--strict-mcp-config --mcp-config <file>`, `acceptEdits` and Bash allowed. The kit asserts no managed-settings file is
present and logs the effective hook list from the CLI's debug output per run.

| Arm | Wiring | Purpose |
|---|---|---|
| **OFF** | `disableAllHooks: true`, `hooks: {}`; MCP file holds only the task's servers (the H5 stub) | baseline |
| **ON** | `downshift setup claude-code --yes --no-plugin --no-session-policy --no-mods` run in the per-run config dir; the kit reads the **written** `settings.json` and MCP entry, never a diff; MCP file = task servers + Downshift | everything on |
| C-only, R-only *(optional)* | ON minus PreToolUse `Agent\|Task` and SubagentStop / ON with `DOWNSHIFT_EXEC=0 DOWNSHIFT_CCR=0 DOWNSHIFT_BALANCED=0` and PostToolUse kept only for `Agent\|Task` | one family alone |

- A kit test fails unless the written ON hook set equals `hooks/hooks.json` (incl. the `Skill` matcher). The flags keep
  model and permission mode equal across arms (`--no-session-policy`), drop a UI-only mod and put the same hooks in the
  isolated settings. Skills stay as setup installs them (§14). SessionStart, skills and MCP tool lists are ON tokens.
- Optional arms are decided before the freeze and, if run, share the randomized schedule; later arms are never compared.

## 3. Task suite
Every task ships a per-task manifest `fixtures/<id>/task.json` (W0b): `prepare` (seeded generator, or pinned tarball
plus checksum, prefetched, then offline), `judge` as an argv list with extra checks, timeouts, target lever,
toolchain versions. Rules for every task:
- The baseline fails the hidden check (`--dry-run`, zero spend). The judge is deterministic, never an LLM. It first
  restores original tests and kit-owned config (`tsconfig.json`, `conftest.py`, `pytest.ini`, `Makefile`); a
  modified or removed test file fails the run.
- Dependencies vendored, runs offline, build caches pre-warmed identically; fixtures `-text` in `.gitattributes`.
  Generator parameters and seeds freeze **before** the pilot. Licences MIT, BSD or Apache-2.0; outputs over 1 MB
  are not committed.
- **Prompt rule.** A prompt may name the project's test command, as a teammate would. It never says how to read
  output, never mentions subagents, and never mentions Downshift. Prompts freeze with this file.

The heavy tasks were **built by us to produce heavy tool output**; public text says so.

### Heavy stratum (primary)
| ID | Work | Output source | Built from | Hidden check (plus restore rule) |
|---|---|---|---|---|
| H1 `go-multipkg-fix` | fix 3 seeded bugs in a 40-package Go module | `make test` = `go test -v -count=1 ./...` | seeded generator | hidden table tests per buggy package |
| H2 `py-refactor-pytest` | rename and re-sign an API used in ~30 modules | `pytest -v`, ~1,500 tests | public library pinned by SHA | hidden tests for the new API; a test that importing the old name **fails** |
| H3 `log-triage` | root cause of intermittent 500s in 5–20 MB of logs, then fix | `grep`, `cat`, Read, Grep | seeded generator with decoys | hidden test reproducing the request |
| H4 `diff-regression` | find and fix the regression in a 40-commit, 3,000-line branch | `git log -p`, `git show`, `git diff` | seeded history, fixed author and dates | hidden test; the other commits' semantic tests still pass; whitespace-normalized hashes |
| H5 `mcp-docs-client` | client for an API documented only via a docs MCP server | `mcp__docs__*`, 5–40 KB JSON | stdlib stub server run with `sys.executable` | hidden contract tests |
| H6 `ts-strict-migration` | enable `strict` and fix the errors | `tsc --noEmit`, `vitest run` | public project pinned by SHA, or generator | `tsc --noEmit` clean, tests green, `tsc --showConfig` equals the expected options, `include`/`exclude` hash unchanged, no `any`, `as any`, `as unknown as`, `@ts-ignore`, `@ts-expect-error`, `@ts-nocheck`, new non-null `!` |

### Secondary strata (same schedule, reported at the same prominence)
| ID | Purpose | Work |
|---|---|---|
| H1q `go-multipkg-quiet` | dose contrast for H3 | H1's fixture and seed, `make test` = `go test -count=1 ./...` (no `-v`) |
| R1 `explore-delegate` | realistic: delegation | answer a design question across a 12-module repo, then implement a small change; delegation is not prompted, spawns are recorded |
| R2 `feature-plain-tests` | realistic: implementation | implement a feature with ordinary non-verbose tests |
| R3 `code-reading` | realistic: cat/sed/grep reading | trace a bug through unfamiliar code with no test output involved |
| O1 `refactor-clamp`, O2 `debug-reverse` | short-session control | existing kit tasks; O2's `check_test.go` is split so the hidden part is not visible |

The realistic stratum is shaped from the real-usage mix
([real-usage-studies-2026-12-06.md](../evidence/real-usage-studies-2026-12-06.md) Studies 3 and 5: subagent-heavy,
cat/sed/grep reads). WebFetch is not covered, because a remote fetch is not reproducible.

## 4. Mechanical cut, tool-output share, projection
- **Mechanical cut share (deterministic, no LLM, W11).** Each OFF run's tool results are replayed through the binary:
  post-run and balanced via synthesized PostToolUse payloads to the hook entrypoint, the compactor via
  `downshift compact -- <argv>` with a PATH shim that prints the recorded stdout, stderr and exit code. Result: the
  residency-weighted bytes removed, as a share of OFF context bytes. No model variance and no behavioural response
  (retrievals, extra calls); reported next to the A/B, in bytes only.
- **Tool-output share `s`.** `Σ_calls Σ_resident tool results bytes / Σ_calls context bytes`, from the `tool_result`
  content actually sent (stream-json user events, not `toolUseResult`), reset at each auto-compact. Bytes only.
  **Size bands**: share of results under 2 KB, 2–30 KB, over 30 KB, per arm and task.
- **Task-level `s`** comes from the pilot's independent OFF calibration runs (§10), never from scored runs, so one
  run's path cannot drive both `s` and its tokens.
- **Exploratory slope**, two forms: per task, `−D_t` on calibrated `s` over all 12 tasks, t with 10 df; per pair, `−d`
  on OFF-run `s`, tested only by sign-flip randomization (10,000 flips within pairs, `s` recomputed from the run
  labelled OFF). Both mix dose with task type; only H3 tests dose.
- **Real-use projection.** W5 runs in memory on the operator's real transcripts (aggregates only). Those ran with
  Downshift on, so the OFF-equivalent share is rebuilt from raw bytes in CCR and the exec log. The projection carries
  the clustered slope and intercept uncertainty and is published **only if** the real median `s` lies inside the
  calibrated task range. (Revision 1 cited a 4% / 10–15% share; Study 3 reports at most 0.62% / 2.31% of input-side
  tokens as re-read cut bytes, a different quantity.)

## 5. Schedule, pairing, pinning, cache
- **Pairs.** One OFF and one ON run of a task and rep, back to back: independent model draws sharing fixture and time
  slot. Pairing is time blocking only; no analysis keeps or drops a run because of its partner.
- **Order.** Even reps per task, exactly half OFF-first, from a seed (§13); pairs shuffled across tasks and strata;
  the schedule file is written before the first run.
- **Pinning.** Model id (for example `claude-sonnet-5-5`), effort and CLI version. The pinned-model rule covers the
  parent's main-loop calls only; spawn models must be in the tier set catalog and policy allow; every model id is
  recorded. **Window** 10 days, auto-update off; a CLI or model change stops the study and partial data are reported
  as incomplete, never scored.
- **Fresh session** per run (workspace, config dir, state dir; no `--resume`) on a dedicated account with no other
  traffic in the window (§14). Auto-compact events are recorded per run.
- **Cache.** Warmth moves tokens between cache write and cache read, both in the primary sum, so it matters for
  billable and quota units only. The kit waits the measured TTL if it is 10 minutes or less, else no wait; first-call
  `cache_read` is recorded and billable and quota units get a sensitivity analysis on warmth-flagged runs.

## 6. Sample size
Back-solved SDs from repo studies (log scale): post-O8 billable paired SD 11.6 points; post-O8 total paired SD 19.2
(short tasks, forced delegation); compaction study cache read CV = SE/√(2/24) = 23.5%, so for independent draws
σ_d ≈ √2 × 23.5% ≈ **33%**, the closest prior for this metric. The #369 bootstrap (n = 3 per task) is too narrow and
is discarded. Long sessions should be noisier: cache read grows roughly with the square of the call count.

Pairs for 80% power, two-sided α = 0.05, `n ≈ 7.84 σ_d² / δ² + 2`, δ on the log scale:

| σ_d | S = 10% | 15% | 20% | 30% |
|---|--:|--:|--:|--:|
| 20% | 31 | 14 | 9 | 5 |
| 33% (repo prior) | 79 | 35 | 20 | 9 |
| 45% | 146 | 63 | 34 | 15 |

**Design.** 8 reps per heavy task by default: 48 heavy pairs, minimum detectable S about 13% at σ_d = 33% with the six
tasks fixed. Treating tasks as random (τ = 0.10–0.15) it is about 21–25%. H2 needs 38 pairs at σ_d = 33% for 80%
power under the owner's prior S = 35%. H1q 8 reps; R1–R3, O1, O2 6 reps each.

**Rep rule, fixed in advance.** The pilot pools 12 within-task df from OFF calibration runs (§10),
`σ_d = √2 σ_within`, and decides on the **80% upper confidence limit** of σ_d, not the point estimate: UCL80 ≤ 40%
gives 8 heavy reps (48 pairs); 40–55% gives 12 (72 pairs, H1q also 12); above 55% is a no-go (redesign, dated note,
recalibrate). After that n is fixed: no interim look, no early stop, no added reps.

## 7. Analysis
- **Primary interval.** t interval on `D` with Satterthwaite df, from per-task Welch variances. A BCa bootstrap
  (10,000 resamples within task, seed `20261207`) is reported beside it. Per-task intervals: t with n−1 df,
  descriptive.
- **Beyond six tasks.** A task-random-effects interval (t with 5 df) is pre-registered and is the only basis for any
  statement beyond the six tasks; the fixed-task interval supports only "on these six tasks". Leave-one-task-out `S`
  is reported.
- **H3.** Welch t interval on `D_H1q − D_H1`.
- **Acceptance (descriptive).** Rates per arm, and the difference with a Newcombe interval. The study is not powered
  for non-inferiority (about 250 runs per arm would be needed for a 10-point margin), and says so. Tokens per accepted
  run per arm. Both-accepted and lever-active views are reported **arm-wise** and labelled exploratory, because they
  condition on outcomes after treatment.
- **Run status.** *Failed* (hidden check failed): kept, tokens count. *Censored* (45-minute cap; process tree killed):
  counts as failed with partial tokens, reported per arm. *Rate limited*: pause, repeat the slot, not counted.
  *Invalid* (CLI or API error, no usage, main-loop model mismatch, OFF hook event, kit crash): that run alone is rerun
  once at the next slot, else missing. Invalid rates per arm; over 10% in either arm makes the study inconclusive.
- **No peeking.** The kit writes raw records only. `score` refuses an incomplete schedule; `--pilot` is refused on the
  full-study file and never computes ON-arm tokens.

**Outcome classes** (primary interval, first match): **Large** lower bound > 10%; **Positive** lower bound in (0%, 10%];
**Negative** upper bound < 0; **No difference** interval inside [−5%, +5%]; **Inconclusive** otherwise.

## 8. Manipulation checks (per run)
From the state dir (`downshift report --json`, exec log, telemetry, CCR), with no task text or file paths. Per-tool
post-run counts, balanced cuts and SessionStart firing need the W4a Go change (tool code and balanced flag on the exec
event, SessionStart count), made in the shared hook runner and postrun, not in an adapter.

- Compactor: commands seen and compacted, raw and cut bytes, passthrough reasons. Balanced: outputs over threshold, cuts.
- Post-run per tool (Bash, Read, Grep, Glob, `mcp__*`, Agent/Task): seen, cut, bytes. CCR: stored and retrieved
  outputs and bytes, `retrieved / cut`. Routing: spawns seen, moved, held (R7/R8), by tier.
- SessionStart and MCP fired; injected tokens only between arms, as ON minus OFF first-call input. OFF: zero hook
  events, else invalid.

Target levers: H1/H1q/H2/H6 compactor and balanced, H3 Read/Grep post-run, H4 balanced on diffs, H5 MCP post-run,
R1 routing. An ON run whose lever did not fire is flagged **lever inactive** and stays in the primary analysis. Over
30% inactive in heavy ON runs: the report says the study measured the model's own filtering more than Downshift. Mean
spawns below 1 per ON run: every sentence says "routing was not exercised".

## 9. Threats to validity
- **Selection.** Heavy tasks are built to make heavy output, and pilot redesign enriches that stratum further. The
  heavy number is never a typical-session number; real-use statements come only from the realistic stratum and a
  projection that passes §4.
- **One operator, machine (macOS or Linux), harness, model.** Kit unit tests are OS-agnostic on the CI matrix. Per-call
  token data exist only on Claude Code ([value-per-harness.md](../reference/value-per-harness.md)).
- **Harness truncation** (preview over about 30 KB) acts in both arms; size bands show how much rides on it, tied to
  the pinned CLI. **Model filtering** (`tail`, `grep`) is real and not suppressed. Checks test behaviour, not quality.
- **Binary fidelity.** The balanced-cut defect on `go test -v ./...` was fixed in 06f8806a (#364); §13 asserts the
  binary contains it, and a fidelity check runs on H1 views.
- **Not claimed:** money; plan-limit savings ([known-limitations.md](../reference/known-limitations.md)); quality;
  other harnesses; comparisons with other tools. The 24.1% threshold compares different metrics; text says so (§12).

## 10. Token budget and pilot
Estimates only; the pilot replaces them. Per-run means are ranges: recorded short tasks spent 45–84k billable per run,
and a 150-call heavy run can reach about 13M total. Billable is shown at 2–8% of total. A pre-registered total-token
**hard ceiling** (§14) applies: if the pilot projects the full study above it, the study does not start; if the
running total reaches it, the study stops and is reported as incomplete.

| Item (8 heavy reps) | Runs | Total per run (est.) | Total tokens | Billable at 2–8% |
|---|--:|--:|--:|--:|
| Heavy, 8 reps × 2 arms × 6 tasks | 96 | 5M (3–13M) | 480M (290M–1.25B) | 10–38M |
| H1q, 8 × 2 | 16 | 4M | 64M | 1–5M |
| Realistic, 6 × 2 × 3 | 36 | 3M | 108M | 2–9M |
| Ordinary, 6 × 2 × 2 | 24 | 0.4M | 10M | under 1M |
| Reruns, about 10% | 17 | — | 66M | 1–5M |
| **Full study** | **189** | | **about 730M (0.45–1.7B)** | **15–58M** |
| With 12 heavy reps | 251 | | about 1.0B | 20–80M |
| Each optional arm (8 reps, heavy) | +48 | 5M | +240M | 5–19M |

**Pilot (33 runs, about 140M total, range 90–330M).** Never published as a result.
- OFF calibration: 3 OFF runs × 6 heavy tasks (12 within-task df for σ_d and task-level `s`), plus 1 OFF run per
  H1q, R1–R3, O1 and O2.
- 1 ON run per heavy and realistic task: lever firing and validity only; ON tokens are not computed.
- Decisions, on OFF metrics only: rep count (§6); sizing (40–150 calls, task `s` ≥ 15% on heavy tasks); size bands;
  TTL; measured tokens per run for the budget. A task with `s` < 10%, calls outside range, or a lever that did not
  fire is redesigned, disclosed, and recalibrated with 3 OFF runs before the full study.

## 11. What to build for the study kit
The kit (tasks, judges, capture, replay, stats) is maintainer tooling kept outside this repository; only Go changes
(W4a) land here. Shared kit code holds no harness branch; each harness is one adapter module (arm settings, command
line, per-call usage, transcript location), per [layering.md](../contrib/layering.md). Go changes stay in shared layers.

| # | Work item | SP | Depends on | Wave |
|---|---|--:|---|---|
| W0 | Module seams with no behaviour change: `runner.py` (thin), `schedule.py`, `arms.py`, `isolation.py`, `capture.py`, `judge.py`, `checks.py`, `share.py`, `adapters/claude.py`; `test_ab.py` green | 2 | — | A |
| W4a | Go: tool code and balanced flag on the exec event, SessionStart count, set in `runHookAdapter`/postrun, shared-layer tests | 3 | — | A |
| W12 | CI: the kit's unit and contract tests run on Linux, Windows and macOS | 1 | — | A |
| W0b | Per-task manifest, generic prepare and judge, restore rule, O2 split | 3 | W0 | B |
| W1 | Capture: `stream-json --verbose`, dedupe by `message.id`, subagent transcripts, raw captures copied out and gitignored | 3 | W0 | B |
| W2 | Schedule: seeded balanced order, schedule file first, JSONL append with fsync, `--resume`, per-run exceptions become invalid records, rate-limit pause, TTL rule | 3 | W0 | B |
| W3 | Arms: ON via setup flags, read written settings and MCP entry, parity test with `hooks/hooks.json` | 3 | W0 | B |
| W3b | Isolation and auth: config dir, HOME/USERPROFILE, token allowlist, strict MCP, env scrub, minimal PATH, managed-settings check, process-tree kill, quoted hook path, `shutil.which` | 3 | W0 | B |
| W4 | Manipulation-check collector, OFF zero-event assertion, lever-inactive flag | 2 | W0, W4a | C |
| W5 | `s` from sent tool results, auto-compact reset, size bands; in-memory mode for real transcripts | 3 | W1 | C |
| W6 | Tasks: H1+H1q 4, H2 5, H3 3, H4 5, H5 5, H6 5, R1–R3 3 each | 36 | W0b | C (≤ 3 PRs open) |
| W7a | Stats: Satterthwaite t, BCa, random effects, Welch H3, Newcombe, sign-flip, clustered slope, gatekeeping, classes | 3 | W1, W2 | D |
| W7b | Quota units, `s` aggregates, projection gate | 2 | W5, W7a | D |
| W7c | Refusal, pilot mode (OFF-only), evidence JSON | 2 | W2, W4 | D |
| W11 | Mechanical replay: PostToolUse payload replay and PATH shim for the compactor | 3 | W1, W5 | D |
| W8 | Docs: reproduce-benchmark update, evidence template | 1 | W7a–c | E |
| W10 | Freeze record (§13) | 1 | all | E |

About 74 SP, plus optional W9 (Codex adapter, 3 SP, after W0 and W3). Each row is its own PR of 400 lines or fewer, at most three open at once. Then: pilot,
go/no-go, full study.

## 12. Site wording, decided before running
Every sentence names the metric as "total tokens processed, including cached reads", carries the interval, n, model,
harness and task scope, and prints next to it the billable and quota-unit figures with intervals, the realistic and
ordinary figures, and the acceptance rates. `{S}` is the geometric-mean saving of §1 on the site and the evidence page.
Every class opens "On six long coding tasks we built to produce heavy tool output, a Claude Code session ({model})
with Downshift fully on" and closes "Billable tokens: {B}% ({lo_b}–{hi_b}%). Quota units: {Q}% ({lo_q}–{hi_q}%)."
- **Large:** "... processed {S}% fewer total tokens, including cached reads, than with it off (95% CI {lo}–{hi}%, {n}
  paired runs)."
- **Positive:** "... processed at least {lo}% fewer total tokens, including cached reads (estimate {S}%, 95% CI
  {lo}–{hi}%). The effect is distinguishable from zero but modest."
- **No difference:** "... showed no difference beyond ±5% in total tokens ({S}%, 95% CI {lo}–{hi}%)." **Inconclusive:**
  "... the study could not tell whether Downshift changes total tokens ({S}%, 95% CI {lo}–{hi}%)."
- **Negative:** "... processed {−S}% more total tokens (95% CI {lo}–{hi}%). We make no whole-session saving claim
  until we know why."
- **Dose clause**, only if H3 passes: "On the same project, the saving was larger when its tests printed verbose
  output." **Projection clause**, only if §4 allows it, labelled a projection.
- **Acceptance.** If the upper bound of the acceptance difference is below 0: lead with "Acceptance was lower with
  Downshift on ({a_on} vs {a_off})" and do not call the token figure a saving. If the point estimate is 5 points or
  more below but the interval includes 0: put "acceptance {a_on} vs {a_off}; the study is not powered to show it is
  not lower" in the first sentence. Otherwise: "acceptance {a_on} vs {a_off}". If routing was not exercised (§8),
  say so.
- **Owner's claim line** (evidence page; on the site only if the owner chooses, §14), one symmetric caveat:
  "{Above / Below} the 24.1% routing-only figure from 2026-10, which used a different metric, forced delegation and
  short tasks." Omitted when H2 is undecided.

## 13. Freeze record
Filled by W10 before the first pilot run: binary SHA (contains 06f8806a), kit SHA, CLI version, model id and effort,
setup flags used, schedule seed, bootstrap seed `20261207`, generator seeds per task, pinned tarball checksums,
toolchain versions (go, python, node, git), OS and arch, measured TTL and wait, token ceiling, optional arms in or out.

## 14. Decisions reserved for the owner (resolve before W10; recommendation in brackets)
- Token ceiling and budget [ceiling 1.2B total; pilot about 140M; full study about 730M].
- Session model [Sonnet 5.5, comparable with earlier studies]. Dedicated account [yes].
- Skills in ON [in, as setup installs them]. Optional arms and Codex [out].
- 24.1% line on the site [evidence page only]. Primary metric [keep total, billable and quota units beside it].
