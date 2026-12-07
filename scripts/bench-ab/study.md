<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->
# Full-stack token study: kit contract (step 1)
Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

Protocol: `docs/roadmaps/full-stack-token-study.md`. Step 1 runs the heavy tasks with
everything OFF, records every tool output, replays the recordings through the `downshift` binary (no model call) and
reports the tool-output share of session tokens and what Downshift would cut. This file is the contract; code that
disagrees with it is the bug. Changing it, or `studylib/`, needs the study lead. Python stdlib only, run with
`sys.executable -I`; '/'-separated paths in data, `os.path.join` on disk; no `$HOME`, no shell wrappers; no dollars.

## 1. Layout (each owner writes only inside their directory)
| Path | Owner | Holds |
|---|---|---|
| `studylib/` | lead (frozen) | manifest loader and validator, RNG, hashes, tool families, task mains, contract tests |
| `capture/` | capture | OFF-arm driver; harness adapters (`capture/claude.py`), no harness branch elsewhere; writes §5 |
| `replay/` | replay | replays §5 through the binary; writes §6 per run and the per-task report |
| `fixtures/<id>/` | one task owner each | `task.json`, `prompt.md`, `generate.py`, `judge.py`, `solve.py`, `hidden/`, optional `test_*.py` |
| `run_study_tests.py` | lead | runs every test above offline |

Wave 1 tasks: `h1-go-multipkg-fix` (+ `h1q-go-multipkg-quiet`, same generator), `h3-log-triage`,
`h4-diff-regression`. `h2`, `h5`, `h6` (pinned public projects, MCP stub) come after. `x0-example` is the reference
task: copy its shape. New packages need an `__init__.py` and `test_*.py` files; the runner finds them. Test inputs
(recorded stream-json, captures) live in `<pkg>/testdata/`. Run outputs go to `--out`, default `dist/bench-study/`
(git-ignored); nothing a run produces is committed.

## 2. Task manifest: `fixtures/<id>/task.json`
Validated by `studylib.validate_manifest`; unknown keys are errors. Paths are relative, '/'-separated, without `..`.
| Key | Type | Rule |
|---|---|---|
| `schema` | int | `1` |
| `id` | str | `[a-z0-9][a-z0-9-]*`, equals the directory name |
| `title` | str | one line |
| `stratum` | str | `heavy`, `secondary`, `realistic`, `ordinary` or `example` |
| `prompt_file` | path | the frozen prompt (protocol §3 prompt rule) |
| `generator` | object | `entry` (`name.py` or `../<id>/name.py`), `seed` (int ≥ 0), `params` (object), `workspace_sha256` |
| `visible_test` | object | `argv` (list; `{python}` becomes the interpreter), `cwd` (path, default `.`) |
| `judge` | object | `entry`, `timeout_s` (hidden-check budget) |
| `solve` | object | `entry` |
| `restore` | list | fnmatch patterns over workspace paths (`*` also matches `/`): tests and kit-owned config |
| `timeout_s` | int | run cap, at most 2700 |
| `target_levers` | list | of `compactor`, `balanced`, `postrun`, `ccr`, `mcp`, `routing`, `none` |
| `tool_output_profile` | object | `families` (§7), `calls` [min, max], `tool_bytes` [min, max] per OFF run |
| `toolchain` | object | tool name to version constraint, e.g. `{"go": ">=1.22"}`; each non-`python` name must be on PATH |
| `licence` | object | `generated` and `vendored` [{`path`, `source`, `sha256`, `licence`}]; MIT, BSD-2/3-Clause, Apache-2.0 |

Seeds and params freeze with the protocol (§13). `workspace_sha256` is `studylib.tree_sha256` of the generated
workspace; the contract test checks it on every OS, which is how byte identity across OSes is proven.

## 3. Task scripts (each is a few lines around `studylib.taskcli`)
- **Generator.** `python -I <task>/generate.py --out <dir> --seed N [--params JSON]` calls
  `generator_main(build)`; `build(out, rng, params)` writes only through `write_file` (UTF-8, `\n`) and draws only
  from `rng` (`studylib.Rng`). No clock, no network, no `random`, no `os.linesep`, no unsorted listing. `--out` must
  be missing or empty. Exit 0 written, 2 error. Same seed and params give the same bytes on every OS and run.
- **Judge.** `python -I <task>/judge.py --workspace <dir> [--task <task dir>]` calls `judge_main(__file__, check)`.
  It never writes the agent workspace: it copies it to a scratch dir, regenerates the pristine workspace from the
  manifest, applies the restore rule (a missing or changed restored file rejects), then `check(scratch, manifest)`
  runs the hidden check from `<task>/hidden/` with `clean_env()`. Exit 0 accepted, 1 rejected, 2 judge error (the
  run is invalid, not failed). Deterministic, never an LLM. `--task` lets `h1q` reuse `h1`'s judge.
- **Solve.** `python -I <task>/solve.py --workspace <dir>` calls `solve_main(apply)`; writes a known-good fix.
- **Hidden.** `judge.py`, `solve.py` and `hidden/` never reach the workspace: the contract test fails if any
  workspace file has their bytes.
- **Contract test** (`studylib/test_tasks_contract.py`, every task, offline): generate twice with equal tree hash
  equal to `workspace_sha256`; judge exits 2 on a missing workspace; judge rejects unsolved and leaves it unchanged;
  solve, judge accepts; remove a restored file, judge rejects. A task whose toolchain is missing is skipped.

## 4. Imports from task scripts
`-I` drops the script dir from `sys.path`, so scripts insert the kit dir (three `dirname`s up from `__file__`) and
`from studylib import ...`. Nothing else is imported from the kit.

## 5. Capture record (one run = one directory, written by `capture/`)
`<out>/runs/<run_id>/capture.jsonl` (UTF-8, one JSON object per line, append and fsync per line) and
`<out>/runs/<run_id>/blobs/<sha256>` (raw bytes, name = `studylib.sha256_bytes`). Raw harness transcripts may be
copied to `<out>/runs/<run_id>/raw/`; replay must not read them. `run_id` = `<task id>-<arm>-r<rep>-<seed hex 8>`.
Record types, in transcript order; `seq` is unique and increasing within one `agent` (`main` or the subagent id):
- `meta` (first): `schema` 1, `run_id`, `task_id`, `arm` (`off` in step 1), `rep`, `model`, `effort`,
  `cli_version`, `kit_sha`, `workspace_sha256`, `started_at` (UTC ISO 8601).
- `usage`: `seq`, `agent`, `message_id` (deduplicated), `model`, `input`, `cache_write`, `cache_read`, `output`.
  One per API call, parent and subagents.
- `tool`: `seq`, `agent`, `turn` (`seq` of the `usage` record that issued the call), `tool_use_id`, `tool`, `family`
  (`studylib.tool_family`), `input` (summary, below), `is_error`, `exit_code` (int or null), `sent` (`sha256`,
  `bytes`: the tool_result content as sent to the model; text blocks joined by `\n`), `non_text_blocks` (int),
  `stdout` and `stderr` (`sha256`, `bytes`, or null when the harness does not split them).
- `compact`: `seq`, `agent`; an auto-compact boundary (resident outputs reset).
- `end` (last): `ended_at`, `status` (`ok`, `failed`, `censored`, `rate_limited`, `invalid`), `accepted` (bool or
  null), `judge_exit`, `invalid_reason` (str or null).
Input summary: Bash `command` and `cwd` (relative to the workspace); Read `path`, `offset`, `limit`; Grep `pattern`,
`path`, `glob`, `output_mode`; Glob `pattern`, `path`; `mcp__*` `server`, `name`, `args_sha256`, `args_bytes`;
Agent/Task `subagent_type`, `model`, `prompt_sha256`, `prompt_bytes`. Workspace paths become relative; anything
outside it becomes `<outside>`. Values of `*KEY*`, `*TOKEN*`, `*SECRET*`, `*PASSWORD*` assignments and bearer strings
become `<redacted>`. No prompt text and no auth token is ever written.

## 6. Replay report (written by `replay/`)
Replay feeds each `tool` record through the chain the ON arm would run, with a fresh `DOWNSHIFT_STATE_DIR` per run:
Bash: PreToolUse payload to `downshift claude-code`; if it rewrites to `downshift compact -- <argv>`, run that with
a PATH shim that prints the recorded stdout, stderr and exit code; then a PostToolUse payload to
`downshift claude-code-post-tool-use` with the result. Other tools: the PostToolUse payload only. Bytes after =
what the model would receive. No model, no network.

`<out>/runs/<run_id>/replay.json`:
- `schema` 1, `run_id`, `task_id`, `binary` {`version`, `sha256`}.
- `session`: `api_calls`, `input`, `cache_write`, `cache_read`, `output`, `total` (all four), `input_side`
  (input + cache write + cache read).
- `tool_output`: `calls`, `bytes`, `tokens_est` (`studylib.tokens_from_bytes`), `resident_tokens_est` (each result
  counted once per later `usage` of the same agent until a `compact`), `share_once` = tokens_est / input_side,
  `share_resident` = resident_tokens_est / input_side, `bands` {`lt_2k`, `2k_30k`, `gt_30k`: `calls`, `bytes`}.
- `downshift.by_family` {family: `calls`, `bytes_in`, `bytes_out`, `cut_bytes`, `cut_calls`, `ccr_calls`,
  `ccr_bytes` (cut bytes whose original is recoverable only through CCR), `passthrough` {reason: count}};
  `downshift.total` (same fields); `resident_cut_tokens_est`; `mechanical_cut_share` = resident_cut_tokens_est /
  input_side.
- `fidelity`: `errors` (list; a replay step that crashed or timed out keeps `bytes_out = bytes_in` and is listed).

`<out>/report.json` and `<out>/report.md`, per task over its runs: `runs`, sums and per-run means of every
`session`, `tool_output` and `downshift.total` number, `share_resident` and `mechanical_cut_share` as mean of runs
and as ratio of sums, `by_family` sums. Tokens, bytes and shares only.

## 7. Tool families (`studylib.FAMILIES`)
`bash:test`, `bash:build`, `bash:vcs`, `bash:search`, `bash:read`, `bash:other`, `read`, `grep`, `glob`, `mcp`,
`agent`, `other`. A compound Bash command takes the first family present in the order test, build, vcs, search,
read. Token estimate: `ceil(bytes / 4)`. Size bands: under 2 KiB, under 30 KiB, the rest.

## 8. Tests
`python3 -I scripts/bench-ab/run_study_tests.py [-v]` (also `make test-bench-study`; CI `python` job). Offline: no
model or agent CLI session, no network, no token spend. Capture tests use recorded stream-json in
`capture/testdata/`; replay tests use a hand-written capture and a stub `downshift` (a Python script run with `sys.executable`), plus an optional
`DOWNSHIFT_BIN` case skipped when absent. Every behaviour gets a unittest; files stay under 300 lines.
