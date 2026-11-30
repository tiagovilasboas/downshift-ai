# Head to head: output compaction

Downshift by Tiago Vilas Boas — https://github.com/tiagovilasboas/downshift-ai

`head_to_head.py` compares Downshift with other output-compaction tools on one fixed list of commands. The page is here, not in [docs/reference/bench.md](../../docs/reference/bench.md), because `make bench` generates that file and a test keeps it byte-for-byte.

## How to run it

```bash
make bench-h2h                 # builds ./downshift, prints the tables, writes dist/bench-h2h.md
python3 -I scripts/bench-proof/head_to_head.py --json          # for machines
python3 -I scripts/bench-proof/head_to_head.py --dump /tmp/h2h # keeps each tool's output per command
python3 -I scripts/bench-proof/head_to_head.py --suite polyglot # go | polyglot | all (default all)
```

It needs `git`, `go` and Python 3; no network. The polyglot suite also uses whatever of `pytest`, `cargo`, `npm`/`node`, `make`, `rg`, `tree`, `docker` and `kubectl` is on `PATH`. A competitor is measured only when its binary is on `PATH` (today: `rtk`). With none installed, only the Downshift column prints.

## What it measures

- Suite `go`: 18 read-only commands (rows 1-18), run in a throwaway clone of this repository at commit `3357e60c8c30`. One is a test that fails on purpose (`testdata/failing`).
- Suite `polyglot` (rows 19 onward): about 20 commands over small fixture projects that `polyglot.py` writes into the temp dir from fixed seeds, with no install and no network: a Python package (40 passing tests, plus one failing in a second copy of the package), a Rust crate with no dependencies (30 tests, one failing, one warning), a Node package on `node --test` (31 tests, one failing), a 260-line log with one `ERROR`, 120 small text files and a 60-line Makefile. Failing rows record the test name and assertion lines to check "failure lines kept". A row whose tool is not on `PATH`, or whose daemon does not answer within 2 s (`docker`, `kubectl`, the `pytest` module of `python3`), prints `skipped` with the reason and does not count in the totals.
- Each command runs raw, then in the form each tool's own rewrite prints: Downshift's `PreToolUse` hook (`downshift compact -- …`) and `rtk rewrite`. When a rewrite leaves the command alone, the row says `not rewritten` and counts the raw bytes.
- Bytes are stdout plus stderr, markers included. Tokens~ are bytes/4, not a tokenizer.
- Exit code kept, the failure lines of the failing test kept word for word, and whether the pointers a tool prints (`downshift retrieve`, `rtk recall --full`) return the raw bytes.
- `HOME` and the Downshift state dir are temp dirs, so each tool runs with its default settings and no history of yours is read or written.

## What it does not measure

- Real sessions. This is a fixed command list on one repository, chosen by the Downshift author.
- Whether the shorter output is enough for an agent to do its work. Smaller is not the same as better.
- Downshift's post-run hook, which can cut the output of a command the pre-run hook did not rewrite (row 6) in a harness that lets a hook replace tool output.
- Speed. Byte counts also move by a few bytes between machines and days (dates in `ls -la`, relative dates in `rtk git log`, test timings).

## Results, 2026-11-30

Downshift built from the branch that becomes `v0.27.0`, `rtk 1.1.0`, macOS arm64.

| # | Command | Raw bytes | downshift bytes (cut) | rtk bytes (cut) | Smallest |
|--:|---|--:|--:|--:|---|
| 1 | `git status` | 217 | 95 (56.2%) | 61 (71.9%) | rtk |
| 2 | `git log -20` | 27,998 | 1,888 (93.3%) | 5,572 (80.1%) | downshift |
| 3 | `git log -p -3` | 71,551 | 6,027 (91.6%) | 71,551 (0.0%) | downshift |
| 4 | `git show HEAD --stat` | 3,049 | 3,049 (0.0%) | 3,049 (0.0%) | tie |
| 5 | `git show HEAD` | 34,583 | 4,129 (88.1%) | 22,514 (34.9%) | downshift |
| 6 | `git diff HEAD~3` | 66,094 | 3,131 (95.3%) | 28,316 (57.2%) | downshift |
| 7 | `ls -la` | 2,414 | 579 (76.0%) | 667 (72.4%) | downshift |
| 8 | `ls -la internal/execwrap` | 16,765 | 1,371 (91.8%) | 1,477 (91.2%) | downshift |
| 9 | `find internal -name '*_test.go'` | 33,291 | 1,066 (96.8%) | 1,260 (96.2%) | downshift |
| 10 | `grep -rn "func Test" internal/compressor` | 91,744 | 15,388 (83.2%) | 20,466 (77.7%) | downshift |
| 11 | `grep -n "func " internal/execwrap/policy.go` | 398 | 398 (not rewritten) | 398 (0.0%) | tie |
| 12 | `cat go.mod` | 3,079 | 3,079 (0.0%) | 3,079 (0.0%) | tie |
| 13 | `sed -n 1,200p internal/postrun/postrun.go` | 8,360 | 8,360 (0.0%) | 8,360 (not rewritten) | tie |
| 14 | `go vet ./internal/compressor` | 0 | 0 (0.0%) | 0 (0.0%) | tie |
| 15 | `go test ./internal/lazyre` | 69 | 69 (0.0%) | 32 (53.6%) | rtk |
| 16 | `go test ./scripts/bench-proof/testdata/failing` | 193 | 193 (0.0%) | 202 (-4.7%) | downshift |
| 17 | `cd internal && ls -la && grep -rn "TODO" compressor \| head -20` | 5,195 | 2,318 (55.4%) | 2,719 (47.7%) | downshift |
| 18 | `git status && git log -5` | 10,002 | 663 (93.4%) | 1,445 (85.6%) | downshift |

| Tool | Bytes | Tokens~ | Cut | Rewritten | Smallest alone | Exit code kept | Failure lines kept |
|---|--:|--:|--:|--:|--:|--:|--:|
| raw | 375,002 | 93,750 | - | - | - | - | - |
| downshift | 51,803 | 12,950 | 86.2% | 17/18 | 11/18 | 18/18 | 2/2 |
| rtk | 171,168 | 42,792 | 54.4% | 17/18 | 2/18 | 18/18 | 1/2 |

The first run of the day, with `v0.25.0-1-g3357e60c`, cut 67.4%: Downshift did not rewrite `git diff HEAD~3` (row 6, fixed in `#257`), printed `ls -la` and `find` listings one row per entry (rows 8, 9) and left a detached-HEAD `git status` raw (row 1).

Recovery of the original, by row number (`unchanged`: nothing was cut; `no pointer`: the output changed and names no stored copy):

| Tool | byte-exact | not exact | no pointer | unchanged | not rewritten |
|---|---|---|---|---|---|
| downshift | 1, 2, 3, 5, 6, 7, 8, 9, 10, 17, 18 | - | - | 4, 12, 13, 14, 15, 16 | 11 |
| rtk | - | 8, 9, 10, 16, 17 | 1, 2, 5, 6, 7, 15, 18 | 3, 4, 11, 12, 14 | 13 |

Notes on the rows:

- rtk is smaller on rows 1 and 15. On row 1 both tools print the same two lines; Downshift adds its short `[downshift retrieve <id>]` line (34 bytes). On row 15 rtk replaces the `ok` line with a pass count. On rows 8 and 9 both tools keep a head of the listing and hide the rest behind a pointer; only Downshift's returns the raw bytes.
- Row 16, the failing test: both tools keep the exit code and the assertion line. rtk prints `[FAIL] TestBenchFixtureFails` in place of the `--- FAIL:` line, which is why it scores 1/2 on word-for-word lines; the test name is still there.
- `rtk recall --full` returned rtk's own listing (rows 8, 9), part of the matches (10, 17) or the `go test -json` stream (16), not the raw bytes. On rows 5 and 6 rtk names a command that reruns in full, not a stored copy.

## Results, polyglot

2026-11-30, Downshift built from the branch that becomes `v0.27.0`, `rtk 1.1.0`, macOS arm64, Python 3.14 with pytest 9.2 as a standalone tool (so `python3 -m pytest` has no module), cargo and node 20. `rg`, `tree`, Docker and kubectl gave no answer here, so those rows are skipped. Rows 19-21 and 23-25 are pytest; 26-28 cargo.

| # | Command | Raw bytes | downshift bytes (cut) | rtk bytes (cut) | Smallest |
|--:|---|--:|--:|--:|---|
| 19 | `pytest` | 1,205 | 177 (85.3%) | 178 (85.2%) | downshift |
| 20 | `pytest -q` | 572 | 177 (69.1%) | 178 (68.9%) | downshift |
| 21 | `pytest -x` | 1,232 | 203 (83.5%) | 178 (85.6%) | rtk |
| 22 | `python3 -m pytest -x` | - | skipped | skipped | pytest-module unavailable (probe failed or took over 2 s) |
| 23 | `pytest -v` | 4,185 | 288 (93.1%) | 221 (94.7%) | rtk |
| 24 | `pytest` | 662 | 59 (91.1%) | 27 (95.9%) | rtk |
| 25 | `pytest -q` | 99 | 59 (40.4%) | 27 (72.7%) | rtk |
| 26 | `cargo build` | 555 | 88 (84.1%) | 301 (45.8%) | downshift |
| 27 | `cargo test` | 1,970 | 352 (82.1%) | 383 (80.6%) | downshift |
| 28 | `cargo clippy` | 568 | 88 (84.5%) | 87 (84.7%) | rtk |
| 29 | `npm test` | 3,211 | 1,131 (64.8%) | 3,211 (not rewritten) | downshift |
| 30 | `node --test` | 3,182 | 1,093 (65.7%) | 3,182 (not rewritten) | downshift |
| 31 | `rg -n "def test_" .` | - | skipped | skipped | not on PATH: rg |
| 32 | `git log --stat -5` | 12,428 | 12,428 (0.0%) | 12,428 (0.0%) | tie |
| 33 | `git diff --stat HEAD~5` | 2,438 | 2,438 (0.0%) | 2,438 (0.0%) | tie |
| 34 | `wc -l file_*.txt` | 2,655 | 156 (94.1%) | 1,921 (27.6%) | downshift |
| 35 | `cat logs/app.log` | 17,034 | 17,034 (0.0%) | 17,034 (0.0%) | tie |
| 36 | `tree` | - | skipped | skipped | not on PATH: tree |
| 37 | `make` | 5,340 | 335 (93.7%) | 2,292 (57.1%) | downshift |
| 38 | `docker ps -a` | - | skipped | skipped | docker unavailable (probe failed or took over 2 s) |
| 39 | `kubectl get pods -A` | - | skipped | skipped | kubectl unavailable (probe failed or took over 2 s) |

| Tool | Bytes | Tokens~ | Cut | Rewritten | Smallest alone | Exit code kept | Failure lines kept |
|---|--:|--:|--:|--:|--:|--:|--:|
| raw | 57,336 | 14,334 | - | - | - | - | - |
| downshift | 36,106 | 9,026 | 37.0% | 16/16 | 8/16 | 16/16 | 20/26 |
| rtk | 44,086 | 11,021 | 23.1% | 14/16 | 5/16 | 16/16 | 12/26 |

Both tools keep the exit code on every row. Downshift keeps the failure lines word for word more often (20/26 against 12/26: rtk rewrites them as `[FAIL] name` plus the assertion). Downshift keeps only the innermost traceback frame of a failing pytest test and drops the cargo code frames, so it prints fewer bytes on the default and `-q` pytest rows and on `cargo test`. rtk still prints fewer bytes on `pytest -x`, `pytest -v`, the passing pytest rows (it prints no pointer to the original) and, by one byte, on `cargo clippy`. Neither tool cuts `git log --stat`, `git diff --stat` or a 17 KB `cat` under the 16 KiB pre-run threshold (in Claude Code, Downshift's post-run hook cuts the `cat`). The previous run, before the pytest, cargo, `node --test`, `make`, `wc` and short-marker work, cut 3.5% here.

## Why `make bench-proof` says 89.2% and bench.md says 80.9%

Both are current and use the same four fixtures. bench.md replays the compressor and the balanced cut in-process (324,913 to 62,126 bytes). `make bench-proof` sends the fixtures through the post-run hook of the built binary, which also applies the diff and search cuts (324,913 to 35,113 bytes).
