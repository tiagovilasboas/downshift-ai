<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Full-stack token study: whole-session tokens, everything on vs everything off

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Status: **protocol, not run.** No run has started. Before the first pilot run, this file is frozen by a commit, and the
binary and kit revisions are recorded in §13. After that, changes go only into dated notes at the end. The rules above
those notes are never edited.

## 1. Question, hypotheses, metric

**Question.** With every Downshift feature switched on, how many whole-session tokens does a coding session save
against everything off, in work where Downshift should matter: long sessions with heavy tool output? And how does
that saving change with the share of the session that is tool output?

**Why a new study.** The 24.1% figure
([four-arm-mechanical-2026-10-21.md](../evidence/four-arm-mechanical-2026-10-21.md)) measured routing alone. It used
forced delegation, counted tokens per accepted run, and predates O8. Later controlled studies on short mechanical
tasks found no significant effect. Billable savings were +0.9% [-2.9, +4.4] in
[compaction-token-study-2026-11-16.md](../evidence/compaction-token-study-2026-11-16.md) and +0.9% [-0.3, +2.1] in the
#369 A/B ([reproduce-benchmark.md](../guides/reproduce-benchmark.md)). In those tasks command output averaged about
2 KB, no output reached 16 KB, and the model filtered its own output with `tail` and `grep`. The owner expects the
real full-stack saving on heavy work to be well above 24.1%. This study is built so that it can confirm that view or
refute it.

**Pre-registered hypotheses** (heavy stratum, §3):

- **H1 (primary).** The on arm uses fewer whole-session tokens than the off arm. The primary statistic is the saving
  `S = 1 − exp(mean_d)`, where `d = ln(tokens_on / tokens_off)` per matched pair. Pairs are weighted equally per task.
- **H2 (owner's claim).** `S > 24.1%`. H2 is confirmed only if the lower bound of the 95% interval is above 24.1%. It
  is refuted if the upper bound is below 24.1%. Otherwise it is undecided. The 24.1% is used only as a threshold on
  this study's own metric. The two figures do not measure the same thing (§9).
- **H3 (dose response).** Within pairs, the saving grows with the off-arm tool-output share `s` (§4). The test is
  whether the regression slope of `−d` on `s` has a 95% interval above 0.
- **H4 (non-inferiority on acceptance).** On-arm acceptance is no more than 10 points below off-arm acceptance. If H4
  fails, any token saving is reported as "fewer tokens, lower acceptance" and never as a plain saving.

**Primary metric.** Whole-session tokens per run, defined as input + cache write + cache read + output. The sum covers
every API call of the parent session and of every subagent. It is read from per-call usage (§11, W1), not from a
single result object.

**Secondary metrics**, reported with intervals but not used to decide:

1. Billable tokens (input + output + cache write) and cache read, each reported on its own. Earlier studies found
   cache read to be 98–99% of the total and the noisiest series.
2. Quota units: tokens weighted by tier and token class, normalized so mid = 1, as defined in
   [routing-quota-study-protocol-2026-11-16.md §2](../evidence/routing-quota-study-protocol-2026-11-16.md). Routing
   shows up here. It does not show up in tokens.
3. Tokens per accepted run (§7).

All results are in tokens and quota units. No price, cost or currency appears anywhere.

**Single primary comparison.** Arm OFF vs arm ON on the six heavy tasks, pooled. Every other comparison is secondary
or exploratory and is labelled that way.

## 2. Arms

All arms use the same binary (§13), the same CLI version, the same pinned model and effort, and a fresh isolated
`DOWNSHIFT_STATE_DIR` per run. The environment is scrubbed of `DOWNSHIFT_*`, `CLAUDECODE*`, `CLAUDE_CODE_*` and
`CODEX_*`. Then only the variables listed below are set.

| Arm | Hooks wired | Env set | Purpose |
|---|---|---|---|
| **OFF** | none: `disableAllHooks: true`, `hooks: {}`, Downshift plugin disabled, no Downshift MCP server | none | baseline |
| **ON** | the exact production hook set that `downshift setup` writes for the harness. For Claude Code that is PreToolUse `Agent\|Task` and `Bash`, PostToolUse `Bash`, `Read\|Grep\|Glob`, `WebFetch\|mcp__.*` and `Agent\|Task`, plus SubagentStop, SessionStart and PostToolUseFailure, and the Downshift MCP server | none (defaults: exec on, CCR on, balanced on, routing on) | everything on, as shipped |
| C-only *(optional)* | ON minus PreToolUse `Agent\|Task` and SubagentStop | none | compaction family alone |
| R-only *(optional)* | ON | `DOWNSHIFT_EXEC=0`, `DOWNSHIFT_CCR=0`, `DOWNSHIFT_BALANCED=0`, and no PostToolUse hooks | routing alone |

- The ON hook set is generated from `downshift setup --dry-run` output for a throwaway HOME. It is never hand-copied.
  A kit test fails if the generated set and the production set differ. Today the kit omits `mcp__.*`, SessionStart
  and PostToolUseFailure, so it does not yet measure "everything on".
- Both arms get the same permission settings (`acceptEdits`, Bash allowed), so the off arm is never slowed by prompts.
- SessionStart context and the MCP server's tool list add tokens to the on arm. They are counted. They are part of
  "everything on".
- The factorial arms run only if budget remains after the primary study (§10). They never replace it.

## 3. Task suite

Each task is a real engineering job. The model is told what is wrong, never how to read output. Each task meets five
rules:

- It ships a fixture whose baseline fails the hidden check. The kit's `--dry-run` proves this at zero spend.
- It has an objective hidden acceptance check that runs after the session.
- It is sized for 40–150 API calls in the off arm, confirmed in the pilot.
- Its natural test or build command is verbose by construction. The project's own `make test` runs `-v` or the
  equivalent, the way many real repositories do.
- It is reproducible. Fixtures are produced by a committed generator with a fixed seed, or taken from a public
  repository pinned by commit SHA and tarball checksum, under a licence that permits redistribution (MIT, BSD or
  Apache-2.0). Generated outputs are not committed when they are larger than 1 MB.

**Prompt rule.** A prompt may name the project's test command, as a teammate would ("CI runs `make test`"). A prompt
never says to read the whole output, to avoid `tail` or `grep`, or anything about Downshift. Prompts are frozen with
this file.

### Heavy stratum (primary)

| ID | Work | Where the output comes from | Built from | Hidden check |
|---|---|---|---|---|
| H1 `go-multipkg-fix` | Fix 3 seeded bugs in different packages of a 40-package Go module | `make test` = `go test -v -count=1 ./...`, about 60–150 KB per run, repeated after each fix | generator script with a seed, which emits packages, tests and bugs | hidden table tests in each buggy package, plus the full suite green |
| H2 `py-refactor-pytest` | Rename and re-sign a public API used across about 30 modules, keeping behaviour | `pytest -v` on a suite of about 1,500 tests, many runs | public Python library pinned by SHA | hidden pytest file for the new API, a check that the old name is gone, and the suite green |
| H3 `log-triage` | Find the root cause of intermittent 500s in a service from 5–20 MB of logs, then fix it | `grep`, `cat`, Read and Grep over the logs | generator writing service code and logs, with one causal defect hidden among noise and decoy errors | hidden test reproducing the failing request |
| H4 `diff-regression` | A 3,000-line, 40-commit branch broke a test. Find the regression commit and fix it without dropping the other changes | `git log -p`, `git show`, `git diff` over large hunks | generator building the repo history from a seed | hidden test green, plus hashes of the files the fix must not touch |
| H5 `mcp-docs-client` | Implement a client for an API documented only through a docs MCP server | `mcp__docs__search` and `mcp__docs__page` return 5–40 KB JSON each | deterministic local stub MCP server (stdlib Python, no network) shipped with the kit | hidden contract tests against the documented spec |
| H6 `ts-strict-migration` | Turn on `strict` in a TypeScript project and fix the resulting errors | `tsc --noEmit` with hundreds of errors at first, plus `vitest run` | public TypeScript project pinned by SHA, or a generator if no suitable licence exists | `tsc --noEmit` clean, the test suite green, and no new `any` or `@ts-ignore` (grep) |

WebFetch is not covered, because a reproducible remote fetch cannot be guaranteed. §9 says so.

### Ordinary stratum (honesty control)

| ID | Work | Source |
|---|---|---|
| O1 `refactor-clamp` | one-file refactor | existing `scripts/bench-ab` task |
| O2 `debug-reverse` | one-file UTF-8 bug | existing `scripts/bench-ab` task |

The ordinary tasks are run and reported at the same prominence as the heavy ones. They show what a short session
gets, and they anchor the low end of the dose-response line.

## 4. Stratification by tool-output share

The saving is reported as a function of the tool-output share `s`, not only as one average.

- **Definition.** Per run, `s` is the residency-weighted share of tool-result bytes in the context:
  `s = Σ_calls Σ_{tool results resident at that call} bytes / Σ_calls context bytes`. It is computed from the
  transcript (stream-json).
  - It is a byte share. It is used only as a covariate and is never quoted as tokens. Tokens are never derived from
    characters.
- **Which arm defines s.** `s` is taken from the **OFF** run of each pair. The on-arm share is changed by the
  treatment, and conditioning on a post-treatment value would bias the result.
- **Reported:**
  - a scatter of per-pair saving against off-arm `s`, for all 8 tasks;
  - the pre-registered regression of `−d` on `s` (H3), with a bootstrap interval;
  - means in four bins: `s` < 5%, 5–15%, 15–30%, > 30%;
  - for each task, its mean `s` next to its saving.
- **Mapping to real use.** The measured line is applied to the distribution of `s` in real sessions. Per
  [real-usage-studies-2026-12-06.md](../evidence/real-usage-studies-2026-12-06.md), main sessions sit around 4% and
  subagents around 10–15%, an upper-bound derivation. The result is labelled a projection, not a measurement.

## 5. Pairing, order, pinning, cache

- **Pair.** One OFF run and one ON run of the same task and repetition form a pair, with id `task × rep`. The analysis
  pairs on this id. The pairing is real: both runs start from a byte-identical fixture and the same prompt.
- **Order.**
  - Within each pair, which arm runs first is randomized from a seed recorded in §13. Each task has as many
    OFF-first as ON-first pairs.
  - Pairs run in a shuffled order across tasks, never task by task.
  - The schedule is written to the results file before the first run.
- **Pinning.** The model id (for example `claude-sonnet-5-5`), the effort and the CLI version are pinned and recorded
  per run. A run whose reported model id differs from the pinned one is invalid.
  - The whole study runs within 7 days. Any CLI or model update during the study stops the study. That is a recorded
    failure, not something to adjust around.
- **Fresh session.** Every run uses a new temp workspace, a new state dir and a new CLI session. There is no
  `--resume` and no shared memory files. User-level CLAUDE.md, memory and plugins are isolated by a throwaway HOME.
- **Cache state.**
  - The two runs of a pair share a system-prompt prefix, so the second run may read a cache the first one wrote.
  - The kit waits at least the cache TTL between runs. The default is 6 minutes. The pilot measures the TTL the
    harness actually uses, and a longer TTL raises the wait.
  - The kit records the first call's `cache_read`. A pair whose two runs differ in first-call warmth is flagged.
  - A pre-registered sensitivity analysis drops flagged pairs.
  - Randomized order balances any residual warmth across the arms.
- **Repetitions.** 5 per heavy task, 5 per ordinary task. Final n is fixed by the stopping rule in §6.

## 6. Sample size

Earlier studies publish no per-run SD. The values below are back-solved from published intervals and are
approximate:

- billable paired SD of about 11.6 points (post-O8, 20 pairs);
- total-token paired SD of about 19 points (post-O8);
- an unpaired total-incl.-cache CV of about 45% (compaction study);
- a billable CV of about 1.3% (#369).

Long sessions with many turns add path variance. The assumed SD of the per-pair log ratio `σ_d` is therefore 20%
(central) and 30% (pessimistic). For a two-sided α = 0.05 and 80% power, `n_pairs ≈ 7.84 σ_d² / δ²` (normal
approximation, plus 2 for the t correction):

| Effect δ to detect | σ_d = 12% | σ_d = 20% | σ_d = 30% |
|---|--:|--:|--:|
| 10% | 14 | 34 | 73 |
| 20% | 6 | 10 | 20 |
| 30% | 4 | 6 | 10 |

**Design choice.** 6 heavy tasks × 5 reps = 30 heavy pairs. The minimum detectable effect is about 10% at
σ_d = 20% and about 15% at 30%.

H2 asks for a stricter interval: a lower bound above 24.1% when the true saving is about 35% means a half-width of
about 11 points. That needs about 13 pairs at σ_d = 20% and 29 at 30%, so 30 pairs covers H2 in both cases.

**Stopping rule, fixed in advance.** The pilot (§10) estimates σ_d. Pilot runs never enter the final analysis.

| Pilot σ_d | Full study |
|---|---|
| ≤ 20% | 5 reps per task (30 heavy pairs) |
| 20–30% | 8 reps per task (48 heavy pairs) |
| > 30% | do not run. Redesign the tasks to cut variance, and record why in a dated note |

After that decision, n is fixed. There is no interim analysis, no early stop for success or futility, and no added
reps. The one exception is replacing invalid runs (§7).

## 7. Analysis

- **Primary.** `S` with a 95% paired bootstrap interval:
  - resample pairs with replacement within each task, 10,000 resamples, seed `20261207`;
  - compute the task-weighted mean of `d`, then `S = 1 − exp(mean_d)`;
  - use the percentile interval.
  - Also reported, for comparison with earlier studies: the ratio-of-sums saving `1 − Σon/Σoff` with a stratified
    bootstrap.
- **Per task.** Saving and interval for each of the 8 tasks. With 5 pairs per task the intervals are wide and are
  labelled descriptive.
- **Acceptance-adjusted.** Tokens per accepted run, `Σ tokens / accepted runs` per arm, failed runs included in the
  numerator. Also the primary statistic restricted to pairs where both runs are accepted. Acceptance rates per arm
  are reported with an exact interval (H4).
- **Failed vs invalid.**
  - A *failed* run finished, but its hidden check did not pass. It stays in the data, its tokens count, and it is
    never dropped.
  - An *invalid* run produced no usable measurement. Causes: rate limit, API or CLI error, no usage record, a model
    id other than the pinned one, a wall-clock timeout before the CLI reported usage, or a kit crash.
  - For an invalid run, both runs of the pair are rerun under the same seed and order.
  - At most 1 rerun per pair. A pair invalid twice is dropped and reported.
  - If more than 10% of pairs are dropped, the study is reported as inconclusive.
- **No peeking.**
  - During the full study the kit writes raw records only.
  - `score` refuses to run until the scheduled pair count is complete, unless `--pilot` is passed, and `--pilot`
    is rejected on the full-study results file.
  - The operator sees only validity status (valid or invalid) while runs are in flight.
- **Outcome class** (fixed now, used in §12):

| Class | Rule |
|---|---|
| Large | lower bound > 10% |
| Small | lower bound in (0%, 10%] |
| Null | the interval contains 0 |
| Negative | upper bound < 0 |

  H2 is confirmed, refuted or undecided as defined in §1.

## 8. Manipulation checks (per run)

The kit records these counts per run from the state dir: `downshift report --json`, the exec log, telemetry events
and the CCR store. None of them stores task text or file paths.

| Check | Recorded |
|---|---|
| Compactor | commands seen, commands compacted, raw bytes, cut bytes, passthrough reasons by count |
| Post-run | per tool (Bash, Read, Grep, Glob, `mcp__*`, Agent/Task) and per firing: outputs seen and outputs cut, with bytes |
| CCR | outputs stored with their bytes, retrievals with their bytes. Cut vs read-back is reported as `retrieved / cut` |
| Balanced | outputs over threshold, cuts applied |
| Routing | spawns seen, moved, held (R7/R8), by tier |
| SessionStart / MCP | fired yes or no, tokens of injected context (from the per-call usage delta of the first call) |
| OFF arm | assertion that the state dir holds no hook event. A run that violates it is invalid |

Each heavy task names its target lever (H1/H2/H6 compactor and balanced, H3 Read/Grep post-run, H4 balanced on
diffs, H5 MCP post-run). An ON run where the target lever did not fire is flagged **lever inactive**. It stays in the
primary analysis, because a lever that does not fire on real work is part of the real result. Lever-active pairs are
also reported on their own. If more than 30% of heavy ON runs are lever inactive, the report says that the study
measured the model's own filtering more than Downshift.

## 9. Threats to validity and what the study cannot claim

- **Task selection.** The heavy tasks are built to have large tool output. That is the question asked, not a flaw,
  but it means the result is conditional. It is never presented as the saving of a typical session. The ordinary
  tasks, the dose-response line and the real-usage projection (§4) are the guard against that reading.
- **Representativeness.** Real main sessions show a tool-output share of about 4%. If the saving is mostly explained
  by `s`, an average user gets far less than the heavy-stratum number. The report states the projected figure next to
  the measured one.
- **One operator, one machine, one harness, one model.** Token data per call is only available on Claude Code
  ([value-per-harness.md](../reference/value-per-harness.md)). A Codex replication is optional (W9). Other harnesses
  are not measured.
- **Model nondeterminism.** Different reasoning paths dominate the variance. Pairing and repetitions handle it; they
  do not remove it.
- **Harness behaviour.** Claude Code saves output over about 30 KB to a file and shows a preview. That truncation acts
  in both arms, so the study measures Downshift on top of it.
- **Model filtering.** The model may pipe output through `tail` on its own. That is real behaviour and is not
  suppressed.
- **Acceptance checks** test behaviour, not code quality. A cut that hides a failure detail may cost acceptance. H4
  and the per-task acceptance table expose that.
- **Byte share as covariate.** `s` is a byte proxy. It orders runs, but it does not convert to tokens.
- **Not claimed:**
  - money;
  - plan-limit savings. How a plan turns tokens into its 5-hour and weekly limits is not published
    ([known-limitations.md](../reference/known-limitations.md));
  - quality;
  - harnesses other than the one measured;
  - a comparison with other tools.
- **The 24.1% threshold** compares a full-stack, whole-session number with a routing-only, forced-delegation,
  per-accepted-run number. H2 is a threshold the owner chose, not a like-for-like comparison, and public text must
  say so.

## 10. Token budget and pilot

Plan windows are not published, so no plan share can be derived. The budget is given in tokens and quota units only.
With a mid-tier session model, quota units equal tokens for the parent, and they are lower for spawns routed down.

The figures below are estimates. The pilot replaces them.

| Item | Runs | Mean total tokens per run (est.) | Total tokens | Of which billable (est.) |
|---|--:|--:|--:|--:|
| Heavy, 5 reps × 2 arms × 6 tasks | 60 | 5M (80 calls × about 60k context) | 300M | about 25M |
| Ordinary, 5 reps × 2 arms × 2 tasks | 20 | 0.4M | 8M | about 1.5M |
| Reruns, about 10% | 8 | — | about 30M | about 2.5M |
| **Primary study** | **88** | | **about 340M** | **about 29M** |
| If 8 reps (§6) | 136 | | about 520M | about 45M |
| Each optional factorial arm | +30 heavy | 5M | +150M | +12M |

**Pilot (10 runs, about 45M total, about 3–4M billable):** H1 × 2 pairs, H3 × 1 pair, H5 × 1 pair, O1 × 1 pair. The
pilot informs five decisions:

- **σ_d.** It sets the rep count, or a no-go (§6).
- **Task sizing.** The off arm must reach 40–150 calls and a mean `s` of at least 15% on heavy tasks. A heavy task
  below 10% is redesigned before the full study.
- **Lever firing.** Every target lever must fire at least once per task.
- **Cache TTL and warm-pair rate.**
- **Real tokens per run.** The budget table is replaced with measured figures.

The pilot is a go/no-go gate. It is not evidence and is never published as a result.

## 11. What to build in `scripts/bench-ab`

Shared kit code holds no harness branch. Each harness is one adapter module with four functions: write arm settings,
build the command line, parse per-call usage, and locate the transcript. Everything else is shared: schedule, arms
table, checks, scoring. This follows the repo layering rule ([layering.md](../contrib/layering.md)).

| # | Work item | SP | Depends on | Parallel group |
|---|---|--:|---|---|
| W0 | Split `run_ab.py` into `schedule.py`, `arms.py`, `capture.py`, `adapters/claude.py`, `adapters/codex.py`, `judge.py` with no behaviour change, keeping `test_ab.py` green | 2 | — | A |
| W1 | Per-call capture: stream-json, raw stdout and stderr stored per run, per-call usage incl. subagents, resolve the `usage`/`modelUsage` double count with a test | 3 | W0 | B |
| W2 | Pair schedule: seeded per-pair order balanced per task, shuffled pairs, TTL wait, per-task timeouts (session 45 min, judge 10 min), first-call warmth flag, invalid-run rerun rule | 2 | W0 | B |
| W3 | Arms table: OFF, ON generated from `downshift setup --dry-run` in a throwaway HOME (adds `mcp__.*`, SessionStart, PostToolUseFailure, MCP server), C-only and R-only, with a test that ON equals production | 3 | W0 | B |
| W4 | Manipulation-check collector from the state dir (§8), OFF-arm zero-event assertion, lever-inactive flag | 3 | W0 | B |
| W5 | Tool-output share `s` from the transcript (§4) | 2 | W1 | C |
| W6a–f | Heavy tasks H1–H6: generator or pinned source, verbose test command, hidden check, `--dry-run` baseline-fails test. About 3 SP each, H5 includes the stub MCP server | 6 × 3 | W0 | B, all six in parallel (one directory each under `fixtures/`) |
| W7 | Scorer v2: paired log-ratio bootstrap within task, ratio-of-sums, acceptance-adjusted, H1–H4 and outcome class, `s` regression and bins, quota units, refusal to score before completion, JSON evidence output | 5 | W1, W4, W5 | D |
| W8 | Docs: reproduce-benchmark update, stale `--task` help, evidence template for this study | 1 | W7 | D |
| W9 | *(optional)* Codex adapter writes its own ON hook wiring and maps the cached-token fields, verified on one pair | 3 | W0, W3 | C |
| W10 | Freeze: record binary SHA, kit SHA, CLI version, model id and seeds in §13 | 1 | all above | E |

**Order.** W0, then B (W1, W2, W3, W4, W6a–f in parallel, each touching its own files), then C (W5, W9), then D (W7,
W8), then E (W10), then the pilot, then the go/no-go decision, then the full study.

**Size and PRs.** About 41 SP without W9. That is above the 5 SP limit for one piece, so each row is its own PR of
400 lines or fewer, with at most three open at once.

## 12. Site wording, decided before running

Fill-ins are in braces. Every sentence carries the interval, n, model, harness and task scope. The ordinary-task
figure and the projected real-use figure appear next to the headline in every case.

- **Large** (lower bound > 10%): "On six long coding tasks with heavy tool output, a Claude Code session ({model})
  with Downshift fully on used {S}% fewer tokens than with it off (95% CI {lo}–{hi}%, {n} paired runs, acceptance
  {a_on} vs {a_off}). On two short tasks the difference was {S_o}% ({lo_o}–{hi_o}%). The saving grows with how much of
  a session is tool output; at the share we see in typical sessions it projects to about {S_proj}%."
- **Small** (0 < lower bound ≤ 10%): "On six long coding tasks with heavy tool output, Downshift fully on used {S}%
  fewer tokens (95% CI {lo}–{hi}%, {n} paired runs). The effect is real but modest, and it is smaller on short tasks
  ({S_o}%)."
- **Null** (CI contains 0): "On six long coding tasks with heavy tool output, we found no measurable difference in
  whole-session tokens with Downshift fully on ({S}%, 95% CI {lo}–{hi}%, {n} paired runs). We publish this because a
  claim we cannot measure is not a claim."
- **Negative** (upper bound < 0): "On six long coding tasks with heavy tool output, Downshift fully on used {−S}% more
  tokens (95% CI {lo}–{hi}%). We are investigating why; until then we make no token-saving claim for whole sessions."
- **Owner's claim line** (added in every case):
  - confirmed: "This is above the 24.1% routing figure measured in 2026-10, which used a different metric."
  - refuted: "This is below the 24.1% routing figure, which measured routing alone under forced delegation."
  - undecided: the line is omitted.
- **If H4 fails**, every case leads with: "Acceptance was lower with Downshift on ({a_on} vs {a_off})", and the
  token figure is not called a saving.

## 13. Freeze record

To be filled by W10 before the first pilot run:

- binary SHA
- kit SHA
- CLI version
- model id and effort
- schedule seed
- bootstrap seed `20261207`
- TTL wait
