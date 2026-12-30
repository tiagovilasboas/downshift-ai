# opusplan + Downshift vs Opus only (36 runs, 2026-12-28)

Downshift by Tiago Vilas Boas
https://github.com/tiagovilasboas/downshift-ai

One question: on real coding tasks in Claude Code, does `opusplan` with Downshift
installed spend less per accepted task than a session fixed on Opus? In this test
it did: **35.9% fewer weighted tokens per accepted task (95% interval 33.3% to
38.4%)**, with 12 of 12 tasks accepted in both arms.

**What this does not show.** The study had no arm with `opusplan` alone, so it does
not isolate Downshift's share. No run opened a subagent, so routing played no part.
Sonnet weighs half of Opus in the metric and did the work after the plan in this
arm, so the model mix is the likely source of most of the gain. Downshift
contributed output compaction only.

## Setup

- Harness: Claude Code, headless, effort `medium`. Models: Opus 5.6 and Sonnet 5.6.
- Tasks: four Go tasks from one repository, Downshift itself: 11 defect fixes, a
  compactor change, a report change and a performance change.
- Each run: plan, implement, review, with a context compaction between steps. A
  hidden check then accepts or rejects; at most two correction rounds follow.
- 4 tasks x 3 arms x 3 runs = 36 runs. Three pilot runs are left out.
- The rule below was written to a local file before the first counted run. It was
  not published in advance.

| Arm | Main session | Downshift |
|---|---|---|
| A | Opus in every step | not loaded |
| C | `opusplan`: Opus plans, Sonnet does the rest | plugin loaded |
| B | Sonnet; a test script moved to Opus for the review when visible tests failed, and for every correction | not loaded |

Arm B is an experiment, not a Downshift feature: the script changed the model.

## Metric

Weighted tokens: each token class counts by its public list-price ratio, with one
Sonnet input token as 1. Input 1, output 5, cache read 0.05, cache write 1.25 (5
minutes) or 2 (1 hour). Opus counts twice as much in every class. Compaction
requests are included. The main figure is all the weighted tokens of an arm divided
by its accepted tasks. Intervals: bootstrap over runs inside each task, 10,000
resamples.

## Results

| Arm | Accepted | Accepted at the first try | Weighted tokens per accepted task |
|---|---|---|---|
| A, Opus only | 12 of 12 | 2 | 3.46M |
| C, `opusplan` + Downshift | 12 of 12 | 3 | 2.22M |
| B, Sonnet with the test script | 12 of 12 | 3 | 1.92M |

| Comparison | Change per accepted task | 95% interval |
|---|---|---|
| C vs A | -35.9% | -38.4% to -33.3% |
| B vs A | -44.6% | -47.6% to -41.5% |
| B vs C | -13.6% | -18.3% to -8.5% |

Mean weighted tokens per run, by task:

| Task | A | C |
|---|---|---|
| Defect fixes | 4.96M | 3.17M |
| Compactor | 3.87M | 2.60M |
| Report | 2.53M | 1.60M |
| Performance | 2.47M | 1.51M |

**Raw tokens went the other way.** Without weights, arm C processed more tokens per
run than arm A: 7.43M against 5.64M, most of them cache reads. The gain is in
weighted tokens, not in token count.

Compaction acted in arm C only: 467 tool results carried its marker there, none in
the other arms. Its effect on the total was not measured apart.

## Incidents

- The installed binary changed during the test (v0.48.0, a build from main, v0.48.0
  again, then v0.49.0). The diff showed no change to Claude Code compaction or
  routing.
- One arm C run (performance, run 3) had one hook failure during a swap. No shell
  command ran in that interval, so the run stays in. Without it, C vs A is -33.8%
  (-36.5% to -31.1%).
- One arm A run (report, run 3) was flagged for a reference outside its workspace.
  It stays in, and the effect was not analysed. Without it, C vs A is -37.0% (-39.3%
  to -34.6%). Without both runs, it is -34.9% (-37.3% to -32.4%).

## Limits

- One repository, one language, one operator, four tasks. Other work may differ.
- How a plan converts tokens into its 5-hour and weekly limits is not published, so
  this is not a measurement of plan limits.
- An earlier study had that missing arm: [post-O8 smoke](post-o8-smoke-2026-11-16.md).
  `opusplan` alone spent 28.7% fewer billable tokens than fixed Opus (15.2% to
  41.5%), and Downshift on top of it made no difference distinguishable from zero
  (+2.9%, -9.7% to +16.5%). Its tasks and metric differ, so the figures of the two
  studies cannot be subtracted.
- An arm with `opusplan` alone, on these tasks, is what would isolate Downshift.
