# Head to head: output compaction

Downshift by Tiago Vilas Boas — https://github.com/tiagovilasboas/downshift-ai

`head_to_head.py` compares Downshift with other output-compaction tools on one fixed list of commands. The page is here, not in [docs/reference/bench.md](../../docs/reference/bench.md), because `make bench` generates that file and a test keeps it byte-for-byte.

## How to run it

```bash
make bench-h2h                 # builds ./downshift, prints the tables, writes dist/bench-h2h.md
python3 -I scripts/bench-proof/head_to_head.py --json          # for machines
python3 -I scripts/bench-proof/head_to_head.py --dump /tmp/h2h # keeps each tool's output per command
python3 -I scripts/bench-proof/head_to_head.py --suite polyglot # go | polyglot | all (default all)
PATH="$PWD/scripts/bench-proof/standins:$PATH" python3 -I scripts/bench-proof/head_to_head.py --dump /tmp/h2h  # rows 36, 38, 39 without tree, docker or kubectl
<headroom python> -I scripts/bench-proof/headroom_compare.py /tmp/h2h  # adds headroom, see "Results, three tools"
```

`standins/` holds a `tree`, a `docker` and a `kubectl` that print fixed, realistic output (36 containers, 64 pods sorted by namespace; `docker ps --format` answers the template rtk asks for). Both tools run the same stand-in, so their rows compare the filters, not a live daemon or cluster.

It needs `git`, `go` and Python 3; no network. The polyglot suite also uses whatever of `pytest`, `cargo`, `npm`/`node`, `make`, `rg`, `tree`, `docker`, `kubectl`, `eslint`, `bun`, `golangci-lint` (probed: it must lint a one-file module), `curl` and `wget` is on `PATH`. Rows 41-49 add `du`, `git branch -a`, `git log --oneline -n 200`, `golangci-lint run`, `eslint .`, `bun pm ls` (local `file:` deps) and `curl`/`wget` against a loopback `python3 -m http.server` on port 18765. Rows 50-56 (`families.py`) add `prettier --check .`, `npm ls` and `pnpm list` (local `file:` deps, installed with `--offline`), `go build ./...` (three compile errors), `go vet ./...` (three findings), `go test -v ./...` (30 passing, one failing) and `uv pip list` (18 local wheels in a fresh `uv venv`, `--offline`). A competitor is measured only when its binary is on `PATH` (today: `rtk`). With none installed, only the Downshift column prints.

## What it measures

- Suite `go`: 18 read-only commands (rows 1-18), run in a throwaway clone of this repository at commit `3357e60c8c30`. One is a test that fails on purpose (`testdata/failing`).
- Suite `polyglot` (rows 19 onward): about 20 commands over small fixture projects that `polyglot.py` writes into the temp dir from fixed seeds, with no install and no network: a Python package (40 passing tests, plus one failing in a second copy of the package), a Rust crate with no dependencies (30 tests, one failing, one warning), a Node package on `node --test` (31 tests, one failing), a 260-line log with one `ERROR`, 120 small text files and a 60-line Makefile. Failing rows record the test name and assertion lines to check "failure lines kept". A row whose tool is not on `PATH`, or whose daemon does not answer within 2 s (`docker`, `kubectl`, the `pytest` module of `python3`), prints `skipped` with the reason and does not count in the totals.
- Each command runs raw, then in the form each tool's own rewrite prints: Downshift's `PreToolUse` hook (`downshift compact -- …`) and `rtk rewrite`. When a rewrite leaves the command alone, the row says `not rewritten` and counts the raw bytes.
- Bytes are stdout plus stderr, markers included. Tokens~ are bytes/4, not a tokenizer.
- Exit code kept, the failure lines of the failing test kept word for word (when a row's failure pattern has a group, only the part it captures must survive: for `prettier --check`, the path after the `[warn] ` prefix, since both tools may drop the prefix), and whether the pointers a tool prints (`downshift retrieve`, `rtk recall --full`) return the raw bytes.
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
| 1 | `git status` | 217 | 61 (71.9%) | 61 (71.9%) | tie |
| 2 | `git log -20` | 27,998 | 1,888 (93.3%) | 5,572 (80.1%) | downshift |
| 3 | `git log -p -3` | 71,551 | 6,027 (91.6%) | 71,551 (0.0%) | downshift |
| 4 | `git show HEAD --stat` | 3,049 | 581 (80.9%) | 3,049 (0.0%) | downshift |
| 5 | `git show HEAD` | 34,583 | 4,129 (88.1%) | 22,515 (34.9%) | downshift |
| 6 | `git diff HEAD~3` | 66,094 | 3,131 (95.3%) | 28,316 (57.2%) | downshift |
| 7 | `ls -la` | 2,414 | 579 (76.0%) | 667 (72.4%) | downshift |
| 8 | `ls -la internal/execwrap` | 16,765 | 1,371 (91.8%) | 1,477 (91.2%) | downshift |
| 9 | `find internal -name '*_test.go'` | 33,291 | 1,066 (96.8%) | 1,260 (96.2%) | downshift |
| 10 | `grep -rn "func Test" internal/compressor` | 91,744 | 15,388 (83.2%) | 20,466 (77.7%) | downshift |
| 11 | `grep -n "func " internal/execwrap/policy.go` | 398 | 398 (not rewritten) | 398 (0.0%) | tie |
| 12 | `cat go.mod` | 3,079 | 3,079 (0.0%) | 3,079 (0.0%) | tie |
| 13 | `sed -n 1,200p internal/postrun/postrun.go` | 8,360 | 8,360 (0.0%) | 8,360 (not rewritten) | tie |
| 14 | `go vet ./internal/compressor` | 0 | 0 (0.0%) | 0 (0.0%) | tie |
| 15 | `go test ./internal/lazyre` | 69 | 28 (59.4%) | 32 (53.6%) | downshift |
| 16 | `go test ./scripts/bench-proof/testdata/failing` | 193 | 193 (0.0%) | 202 (-4.7%) | downshift |
| 17 | `cd internal && ls -la && grep -rn "TODO" compressor \| head -20` | 5,195 | 2,318 (55.4%) | 2,719 (47.7%) | downshift |
| 18 | `git status && git log -5` | 10,002 | 568 (94.3%) | 1,445 (85.6%) | downshift |

| Tool | Bytes | Tokens~ | Cut | Rewritten | Smallest alone | Exit code kept | Failure lines kept |
|---|--:|--:|--:|--:|--:|--:|--:|
| raw | 375,002 | 93,750 | - | - | - | - | - |
| downshift | 49,165 | 12,291 | 86.9% | 17/18 | 13/18 | 18/18 | 2/2 |
| rtk | 171,169 | 42,792 | 54.4% | 17/18 | 0/18 | 18/18 | 1/2 |

The first run of the day, with `v0.25.0-1-g3357e60c`, cut 67.4%: Downshift did not rewrite `git diff HEAD~3` (row 6, fixed in `#257`), printed `ls -la` and `find` listings one row per entry (rows 8, 9) and left a detached-HEAD `git status` raw (row 1).

Recovery of the original, by row number (`unchanged`: nothing was cut; `no pointer`: the output changed and names no stored copy):

| Tool | byte-exact | not exact | no pointer | unchanged | not rewritten |
|---|---|---|---|---|---|
| downshift | 2, 3, 4, 5, 6, 7, 8, 9, 10, 17, 18 | - | 1, 15 | 12, 13, 14, 16 | 11 |
| rtk | - | 8, 9, 10, 16, 17 | 1, 2, 5, 6, 7, 15, 18 | 3, 4, 11, 12, 14 | 13 |

Notes on the rows:

- Row 1 is a tie: both tools print the same two lines. Downshift's short form of `git status` drops only git's advice text, so it prints no pointer and stores nothing (`no pointer` below). On row 15 Downshift prints `ok internal/lazyre (cached)`: the module prefix and padding go and nothing else, so there is no pointer and nothing to recover (`no pointer` in the table below). Row 4 (`git show --stat`) drops the `+++---` bars and groups files by directory; neither tool cut it before. On rows 8 and 9 both tools keep a head of the listing and hide the rest behind a pointer; only Downshift's returns the raw bytes.
- Row 16, the failing test: both tools keep the exit code and the assertion line. rtk prints `[FAIL] TestBenchFixtureFails` in place of the `--- FAIL:` line, which is why it scores 1/2 on word-for-word lines; the test name is still there.
- `rtk recall --full` returned rtk's own listing (rows 8, 9), part of the matches (10, 17) or the `go test -json` stream (16), not the raw bytes. On rows 5 and 6 rtk names a command that reruns in full, not a stored copy.

## Results, polyglot

2026-11-30, Downshift built from the branch that becomes `v0.27.0`, `rtk 1.1.0`, macOS arm64, Python 3.14 with pytest 9.2 as a standalone tool (so `python3 -m pytest` has no module), cargo and node 20. `rg`, `tree`, Docker and kubectl gave no answer here, so those rows are skipped. Rows 19-21 and 23-25 are pytest; 26-28 cargo.

| # | Command | Raw bytes | downshift bytes (cut) | rtk bytes (cut) | Smallest |
|--:|---|--:|--:|--:|---|
| 19 | `pytest` | 1,205 | 177 (85.3%) | 178 (85.2%) | downshift |
| 20 | `pytest -q` | 572 | 177 (69.1%) | 178 (68.9%) | downshift |
| 21 | `pytest -x` | 1,232 | 177 (85.6%) | 178 (85.6%) | downshift |
| 22 | `python3 -m pytest -x` | - | skipped | skipped | pytest-module unavailable (probe failed or took over 2 s) |
| 23 | `pytest -v` | 4,185 | 177 (95.8%) | 221 (94.7%) | downshift |
| 24 | `pytest` | 662 | 19 (97.1%) | 27 (95.9%) | downshift |
| 25 | `pytest -q` | 99 | 19 (80.8%) | 27 (72.7%) | downshift |
| 26 | `cargo build` | 555 | 85 (84.7%) | 301 (45.8%) | downshift |
| 27 | `cargo test` | 1,970 | 352 (82.1%) | 383 (80.6%) | downshift |
| 28 | `cargo clippy` | 568 | 85 (85.0%) | 87 (84.7%) | downshift |
| 29 | `npm test` | 3,216 | 1,131 (64.8%) | 3,216 (not rewritten) | downshift |
| 30 | `node --test` | 3,177 | 1,093 (65.6%) | 3,177 (not rewritten) | downshift |
| 31 | `rg -n "def test_" .` | - | skipped | skipped | not on PATH: rg |
| 32 | `git log --stat -5` | 12,428 | 1,848 (85.1%) | 12,428 (0.0%) | downshift |
| 33 | `git diff --stat HEAD~5` | 2,438 | 1,043 (57.2%) | 2,438 (0.0%) | downshift |
| 34 | `wc -l file_*.txt` | 2,655 | 156 (94.1%) | 1,921 (27.6%) | downshift |
| 35 | `cat logs/app.log` | 17,034 | 609 (96.4%) | 17,034 (0.0%) | downshift |
| 36 | `tree` | - | skipped | skipped | not on PATH: tree |
| 37 | `make` | 5,340 | 274 (94.9%) | 2,292 (57.1%) | downshift |
| 38 | `docker ps -a` | - | skipped | skipped | docker unavailable (probe failed or took over 2 s) |
| 39 | `kubectl get pods -A` | - | skipped | skipped | kubectl unavailable (probe failed or took over 2 s) |
| 40 | `diff -ru old new` | 6,392 | 4,720 (26.2%) | 6,392 (0.0%) | downshift |

| Tool | Bytes | Tokens~ | Cut | Rewritten | Smallest alone | Exit code kept | Failure lines kept |
|---|--:|--:|--:|--:|--:|--:|--:|
| raw | 63,726 | 15,931 | - | - | - | - | - |
| downshift | 12,138 | 3,034 | 81.0% | 17/17 | 17/17 | 17/17 | 21/26 |
| rtk | 50,476 | 12,619 | 20.8% | 15/17 | 0/17 | 17/17 | 13/26 |

Both tools keep the exit code on every row. Downshift keeps the failure lines word for word more often (21/26 against 13/26: rtk rewrites them as `[FAIL] name` plus the assertion). Downshift keeps only the innermost traceback frame of a failing pytest test, drops the cargo code frames, prints a plain passing pytest run as its closing line (`40 passed in 0.02s`, no pointer: only the session header goes) and drops the `+++---` bars of `--stat` blocks, which rtk does not cut. A lone cargo warning prints as one line in the compiler's `file:line:col: warning: message` form, so rtk no longer prints fewer bytes on any row. A 17 KB log whose levels and workers alternate prints each line shape once, with its count and line span, and keeps the `ERROR` line whole with its number (17,034 to 609 bytes, byte-exact recovery); rtk leaves it whole. Recovery compares a separate raw run with the stored copy, so durations and thread ids are set aside; `cargo test` prints its parallel tests in another order on each run (`same lines, order varies`). Row 40, re-run on 2026-12-01, diffs two generated trees of Python views (seven of twelve files edited, one removed, one added): Downshift trims the unchanged context around each hunk (6,392 to 4,720 bytes) and rtk passes `diff` through whole. The previous run, before the pytest, cargo, `node --test`, `make`, `wc`, `--stat` and short-marker work, cut 3.5% here.

## The large-fetch row

`curl -s http://127.0.0.1:PORT/big.log` fetches a 3 MB log with one failure line in the middle: a body past the hold limit of every wrapper. It is one row, and its raw size is six times the other rows together, so it dominates any total it is added to: read the totals of the tables below without it, and read this row on its own.

Run of 2026-12-03 at main `5569e4ad`, Downshift and rtk 1.1.0 through their rewrite hooks (raw 3,024,071 bytes): Downshift 1,018 bytes with the failure line kept; rtk 3,024,071 (the body passes whole). The earlier tables predate this row.

## Results, three tools

Run of 2026-12-02 at main `05e1e1cc`: `--suite all` with `standins/` and `rg` on `PATH`, then `headroom_compare.py` over the dump. Downshift and rtk are measured through their rewrite hooks, as above. headroom 0.40.0 has no command hook, so each raw output goes through `headroom.compress` as one tool message, with telemetry off. 56 rows: three skipped (`python3 -m pytest`, `golangci-lint`, `pnpm` not available), and the empty `go vet ./internal/compressor` row left out. That leaves 52. Bytes include each tool's markers.

| Tool | Bytes | Cut | Smallest alone |
|---|--:|--:|--:|
| raw | 494,047 | - | - |
| downshift | 73,749 | 85.1% | 44/52 |
| rtk 1.1.0 | 258,975 | 47.6% | 0/52 |
| headroom 0.40.0 | 432,729 | 12.4% | 0/52 |

The other eight rows are ties. In five, no tool cuts anything: `grep -n` of one file, `cat go.mod`, `sed -n 1,200p`, `du -h -d1` (19 bytes) and a `go vet` with three findings. Two more are ties that rtk does not join: Downshift and headroom leave a 193-byte failing `go test` whole, which rtk grows to 202. Downshift and rtk share `git status` (61 bytes) and `bun pm ls` (169).

headroom cuts most on the search and log rows, and Downshift is smaller on each:
- `grep -rn`: headroom 61,477 bytes, Downshift 15,388;
- `rg -n`: 1,021 against 773;
- `cat logs/app.log`: 1,049 against 609;
- `kubectl get pods -A`: 3,464 against 1,760.

The previous run (2026-12-01, 37 rows) left headroom smallest on `cat go.mod`; this time it left the file whole.

The failure lines Downshift keeps (37/45, against rtk 29/45) count a line as kept only when it is still printed word for word. Downshift reprints a failing pytest test in a shorter form: the exception type after `file:line:` and the ` - message` of a `FAILED` line go, because an `E` line already says them. Those count as lost (8 lines), even though no fact is gone and the raw output is recoverable through `downshift retrieve`.

## Real daemon and cluster

On 2026-12-01 rows 38 and 39 ran against Docker 28.3.2 and a fresh kind v0.33.0 cluster (`kindest/node:v1.37.0`), not the stand-ins. A fresh cluster is small: one container and nine healthy pods.

| Row | Raw | Downshift | rtk 1.1.0 |
|---|--:|--:|--:|
| `docker ps -a` | 294 | 149 | 102 |
| `kubectl get pods -A` | 1,100 | 522; 109 since healthy pods fold | 10 |

rtk is smaller on both. Its `kubectl` output is `9 pods: 9`, with no pod name or namespace; Downshift prints `9 pods Running and ready, no restarts: kube-system 8, local-path-storage 1` and the retrieve marker (34 of its 109 bytes). On `docker ps -a` both keep name, image, status and ports; Downshift's marker is 34 of its 149 bytes. On outputs this small the marker is a large share; on the 36-container and 64-pod stand-ins Downshift is smaller.

## Why `make bench-proof` says 89.2% and bench.md says 80.9%

Both are current and use the same four fixtures. bench.md replays the compressor and the balanced cut in-process (324,913 to 62,126 bytes). `make bench-proof` sends the fixtures through the post-run hook of the built binary, which also applies the diff and search cuts (324,913 to 35,113 bytes).
