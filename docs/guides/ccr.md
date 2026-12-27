# CCR: compress, cache, retrieve

Downshift by Tiago Vilas Boas
https://github.com/tiagovilasboas/downshift-ai

CCR lets `downshift compact` cut more output without losing it: the raw output is
kept on disk and one command brings back any part of it. It is **on by default**
(owner decision, 2026-11-06): every compacted run is kept. Before that date full CCR
was opt-in and only the output of failed runs was kept; both settings below still exist.

## What is kept, and how to change it

| Setting | Effect |
|---------|--------|
| nothing set | Every compacted run is kept, failures included, except `curl`, `wget`, `glab`, `ps` and `env` output, which is never stored |
| `"ccr": false` in `context-optimization.json` (state dir) | Only the output of a **failed** compacted command is kept |
| `"ccr": false` and `"ccr_failures": false` | Nothing is kept |
| `DOWNSHIFT_CCR=0` | Nothing is kept, failures included, even if the file says otherwise |
| `DOWNSHIFT_CCR=1` | Every compacted run is kept, even if the file says `"ccr": false` |
| `DOWNSHIFT_CCR_FAILURES=0` / `1` | Failure-only keeping off / on, even if the file says otherwise; `DOWNSHIFT_CCR=0` still wins |
| `"exec": false` / `DOWNSHIFT_EXEC=0` | Compaction is off, so nothing is stored |

The environment wins over the file. A `context-optimization.json` that cannot be read
never turns on keeping every run: it falls back to failures only. See [config.md](config.md).

## Balanced: large outputs are cut, never lost

On by default (owner decision, 2026-11-10). When CCR stored the raw output of a run
and what the agent would read is still larger than 16 KB, the Compactor cuts it to
what is acted on first, and the marker names the id to read the rest back:

| Output | What the agent reads |
|--------|----------------------|
| test runs, builds, pushes, any log | the first 60 and last 80 lines, and every failure line in between (up to 300) with the 3 lines after it |
| `git diff`, `git show` | every file and hunk header, the first 30 lines of each hunk, at most 250 in all |
| `grep`, `rg`, `git grep` | the first 20 matches of each file, at most 250, then a count per file of the rest |
| a command led by `grep`, `rg` or `git grep` that no family covers (`grep -rn x . \| sort`), and plain `rg` under 16 KB, at any size | rows grouped by file, the first 25 of each file and 200 in all, each kept row cut at 80 bytes once a row is dropped (a directory over 40 bytes that every line starts with is printed once, first, and a row keeps at least 40 bytes after its path), a count per file of the rest. Only when nine lines in ten are search rows, never past an explicit `head -n N` / `tail -n N` the output fits |

`git show REV:path` prints a file, not a patch, so it is cut as a file read: head, tail and a
count of what is between. A text that also holds a patch keeps the diff cut. A source file of
300 lines or a JSON file of 4 KB is shown as an outline only when the command runs alone; in a
pipe or a list its text is not outlined. The note names the revision (`git show REV:path | cat`).

A line longer than 300 bytes is cut; a line the log cut keeps for a failure word keeps
its first 300 and its last 200 bytes, since an assertion often ends the line. File
reads and agent-desktop reads are never cut this way. The cut is made only when it saves at least a quarter of the text, and
never without stored raw output: with CCR off, this log, diff and search cut does not run.
Family summaries (`git log`, `docker ps`, lint and build reports, a long file read) still cut with CCR
off; their marker then ends `original not kept`.
### Output no family recognises

A command that no family covers (a pipe, a script, an unknown program) gets two more
steps, after the run on a harness that replaces tool output:

1. **Lossless pass, always.** ANSI colour and cursor codes are removed. A line that `\r`
   overwrote (a progress bar) keeps only its final state, plus any earlier state with a
   failure word. A run of identical lines becomes one line and `(repeated N times)`.
   Failure lines are never folded. Nothing needs to be stored for this step. CCR still
   keeps the original bytes when it stores the run.
2. **Byte budget, when the line cut cannot help.** Output of a few long lines (minified
   JSON, base64, a wide table) has too few lines for the 60 + 80 cut. When CCR stored the
   raw output, the run exited 0 and the cut saves at least a quarter, the agent reads a
   1.5 KB head and a 2 KB tail cut at line boundaries. It also reads every failure line in
   between, with the 3 lines after it, within 2 KB. Any line over 400 bytes keeps its first
   250 and last 100 bytes. A command whose output may carry credentials (`curl`, `wget` or
   `glab` anywhere in it) is never stored, so this step never runs for it.

A delimited table is the exception: when at least eight in ten lines are rows of `a|b|c` or
tab-separated cells (three or more), the run exited 0 and the command is not led by a search,
no row is cut from the middle. Up to 16 KiB the table is shown whole (`report`: `table`); a
larger one, once stored, keeps its first 8 KiB of rows and a count of the rest. A missing row
reads as a missing record, so the agent used to run the command again.

After the run, the size above which a shell output is cut depends on what the command
prints, read from the command line (`execwrap.OutputKindOf`):

| The command prints | Cut above | Examples |
|--------------------|-----------|----------|
| search, git read or listing output, in every printing segment | 2 KiB | `cd p && grep -rn x . \| sort`, `git status && git diff`, `find . -name '*.go' \| head -100` |
| anything else, mixed kinds included | 4 KiB | `./job.sh \| tee log`, `git status && cat a.go`, `find . -exec cat {} +` |
| one file, with a range or limit the agent chose | 8 KiB | `sed -n 10,80p f`, `head -50 f`, `tail -n 200 f`, `cat f \| head -n 120` |
| two or more files | 16 KiB | `cat a b`, `cat a && cat b`, `for f in a b; do cat $f; done` |

File reads are cut later because an agent reads a cut file again (one time in four for
one file, two in three for several, against one in a hundred for a cut search), which
costs more than the cut saved. `cd`, `pwd`, `echo` and `true` segments are ignored; any
doubt and a failed run keep 4 KiB; a configured `balanced_threshold_kb` replaces all four.

A `sed -n A,Bp` read under 8 KiB (the measured median is about 1.4 KiB) passes whole: the
lines were asked for, and the size is under the cut. Inside a compound command its row says
"no compressor", which is not a missing one, and the report's next step leaves it out
unless an `echo` comes first, which then names the row.
Search rows are grouped by file at any size, every row kept, including rows that hold
`error`, `fail` or `panic` when that is what was searched for.

A harness tool result (not a shell command) has its own sizes: `WebFetch` is cut above
4 KiB and an `mcp__*` result above 64 KiB (`postrun.MCPBalanceThreshold`); a configured
`balanced_threshold_kb` replaces both. MCP JSON is still pruned from 512 bytes. The agent
read back 39% to 83% of the MCP results of 4 KiB and more that were cut (one operator, 30
days), and none of 143 under 4 KiB.

Neither is cut when the call came from a subagent known to have no way to run
`downshift retrieve` (Claude Code's built-in `web-fetch`, or a definition whose `tools` has
no shell and no Downshift retrieve tool): the result passes whole and is logged as
`no_retrieve`. A type with no definition found keeps the cut.

`DOWNSHIFT_BALANCED=0` or `"balanced": false` in `context-optimization.json` turns it
off; `downshift doctor --verbose` shows the mode, the threshold and the line caps in effect as
`compactor mode`.

The threshold and the line caps can be set in `context-optimization.json` (state dir);
an absent or zero key keeps its default:

| Key | Default | What it sets |
|-----|---------|--------------|
| `balanced_threshold_kb` | 16 | size above which an output is cut (at most 2048) |
| `balanced_log_head` / `balanced_log_tail` | 60 / 80 | first and last lines of a log |
| `balanced_hunk_lines` / `balanced_diff_lines` | 30 / 250 | diff lines per hunk / in all |
| `balanced_matches_per_file` / `balanced_match_lines` | 20 / 250 | search matches per file / in all |

### Output over the hold limit

The Compactor holds at most 2 MB of a run's output in memory. Before 2026-11-10 a
larger output was released and printed whole (a 13 MB `git grep` printed 13 MB). Now,
when CCR keeps every run and balanced is on, stdout past 2 MB is written to a private
temporary file instead, and memory keeps only its first 24 KB and its last 8 KB. At
exit the file is read back once and stored, and the run prints the head, a line
`… N bytes cut (downshift retrieve <id>)`, the tail and the marker. Measured on this
repository: `git grep -n "[est] "` 13,647,888 bytes printed 32,876 bytes, and
`downshift retrieve` returned every line (171 secret-looking lines withheld by the
redaction below). Stderr is printed as it comes while stdout is spooled. With CCR or
balanced off, with an output over 32 MiB, or when the store refuses it, the run prints
everything raw as before and `report` lists it as `too_large`.

### Stderr is held, not a reason to stream

A run that wrote on stderr used to stream its whole output raw, unless its family
reads stderr with its report. Now both streams are held in write order: stdout is
compacted (or cut, as above) and the stderr lines follow it whole, on stderr. Output
that stays raw is replayed in the order it was written. When a terminal is on stdin,
the first stderr byte still releases the output, so a prompt is never hidden
(`report`: `stderr_output`).

Same limits, redaction and secret-path refusals for both modes (below); a file read of
a secret path is never held, so never stored.

## After the run: tool results the hook replaces

On a harness whose hook can replace a tool's result after it ran (Claude Code,
see the [harness matrix](../reference/harness-matrix.md#replace-tool-output-after-the-run-2026-11-10)),
the same store backs a second path. A shell command the pre-run rewrite did not
wrap (a pipe, a redirect, a long command) and a large Grep or Glob result are
cut after the run (a shell `cat`, `sed`, `head` or `tail` of a file is not cut on this
path, only checked for a repeat, see [Repeated file reads](#repeated-file-reads)), and only when CCR stored the raw text first: a log to its
head, tail and failure lines, a search to the first matches of each file and a
count of the rest, a file list to its head. The last line names the
`downshift retrieve` id, as for a wrapped run. A Read result over 32 KiB (8 KiB
for a lock, generated or log file) keeps its head and tail and loses whole
middle line ranges, and a repeated Read of the same content from 512 B up is
checked by SHA-256 and trimmed to a pointer. With CCR off nothing is cut this way; `DOWNSHIFT_POST_COMPACT=0` turns the path
off on its own. Design and measurements:
[post-run compaction](../design/post-run-compaction.md).

## What happens

With CCR on, when `downshift compact -- <cmd>` compacts output:

1. The raw output is stored at `~/.downshift/ccr/<id>.txt`.
2. The marker line names the id:
   `[downshift compact: N to M bytes; downshift retrieve <id>]`
   (with a session: `... downshift retrieve --session=<ref> <id>]`, see
   [Bytes read back are subtracted](#bytes-read-back-are-subtracted)).
   An output under 16384 bytes gets the short form `[downshift retrieve <id>]`
   instead: the marker costs more than a small cut saves, so it drops the byte
   counts and the session flag. `downshift retrieve` looks the id up in the whole
   store, so it needs neither; a read without a session is matched to the runs
   that kept the id. Every reader of the marker accepts both forms.
3. Runs of 8 or more same-shape lines (digits ignored, except the class of an HTTP status: a 500 never folds into 200s) fold to the first 3 and last 2
   lines plus `[... N similar lines folded]`. A clean run the compressor chain would
   have left raw gets this fold too. The fold happens only when the raw output was
   stored, so every cut line stays retrievable.

## Retrieve

```bash
downshift retrieve <id> [--grep RE] [--head N] [--tail N] [--lines A:B] [--session=REF]
downshift retrieve 3f9a1c2b7d40 --grep 'FAIL|panic' --tail 40
downshift retrieve 3f9a1c2b7d40 --lines 120:180
```

| Exit | Meaning |
|------|---------|
| 0 | Success |
| 1 | Id not found or expired |
| 2 | Bad arguments or a bad id |

The MCP tool `retrieve` takes `{id, grep, head, tail, lines}` and returns the same text.

## Storage limits

- Files are mode 0600 in a 0700 directory.
- Entries are kept for 24 hours.
- One entry is at most 32 MiB (8 MiB before 2026-11-10, raised so a spooled output
  fits); the total is pruned to 128 MiB.
- Lines that look like secrets are replaced with
  `[downshift ccr: line withheld, it looked like a secret]`, and structured credentials
  (AWS STS session credentials, SSM parameter values, AWS environment variables, and
  the string value of a JSON member named like a credential, such as `"access_token"`,
  `"client_secret"` or `"password"`) are redacted in place to `[REDACTED]`. A JSON key
  that pages a listing or counts tokens (`nextPageToken`, `token_count`) keeps its value.

## Samples of uncompressed output

To find where the next compaction gain is, the post-run hook keeps a raw copy of 1 in 10
outputs that no compressor handled (`no_compressor`) and that are 4 KiB or more. The pick is
a hash of the (redacted) content, so the same output always gets the same answer. Samples
live apart from the store, in `~/.downshift/ccr-samples/`, for 24 hours, pruned oldest first
to 20 MB. Each has a sidecar with only the family, a label (the command head or inner
program code telemetry already logs), the byte size and the time: no command, path or session text.

`downshift ccr samples` prints, per label, the sample count, the bytes and the share the
lossless pass would cut. On by default; `DOWNSHIFT_CCR_SAMPLES=0`, `"ccr_samples": false`
in `context-optimization.json`, or `DOWNSHIFT_CCR=0` turns it off.

## Privacy

This section is about command output. The one store of text an agent writes is the opt-in [session note](session-note.md).

CCR writes command output to disk, which telemetry never does; that is why it was
opt-in until 2026-11-06 and why it has an off switch. The output stays local, is
redacted line by line, and expires after 24 hours. Prompts and
file paths are still never stored in telemetry, but a stored output can contain
paths or text the command echoed.

- Redaction withholds whole lines that look like credentials (tokens, auth
  headers, cookies, URL credentials, JWTs, known key prefixes) and every line of
  a PEM block. When the output starts inside a private key (`tail key.pem`), the body
  lines above its `END ... PRIVATE KEY` line are withheld too. AWS STS credentials (`AccessKeyId`, `SecretAccessKey`, `SessionToken`,
  `ASIA...` keys across JSON, CLI table, text, and environment variables) and AWS SSM
  Parameter Store outputs (`Value` inside `Parameter`/`Parameters` JSON blocks, CLI text,
  and table parameter rows) are automatically redacted to `[REDACTED]` without breaking
  normal non-secret JSON fields or metadata. It is a heuristic: do not turn CCR on for
  commands that print secrets in other unsupported shapes. If you work with such output,
  set `DOWNSHIFT_CCR=0`, and run `rm -r ~/.downshift/ccr ~/.downshift/ccr-samples` to drop what is already kept.
- The store refuses a `ccr` directory that is a symlink or owned by another user,
  and never follows a link planted in place of an entry.
- On Windows the 0700/0600 modes do not apply; files inherit the profile's ACL.
- `downshift uninstall --purge` removes the store with the rest of `~/.downshift`.

## Measured effect

`make bench` ([bench.md](../reference/bench.md)): total saving is 57.6% with CCR off and
72.8% with CCR on, which is now the default; the generic family goes from 18.3% to 93.3%.

The exec log records raw and emitted bytes after the fold, so savings include CCR.

### Bytes read back are subtracted

A saving that the agent takes back is not a saving. Each compacted run that kept its
raw output records the CCR id (a hash of the stored text) in `exec-events.jsonl`. Each
`downshift retrieve` (the command and the MCP tool, both) appends the id and the
number of bytes it returned to `exec-retrievals.jsonl`, and nothing else: no query,
no output, no path. When the logs are read, the bytes returned for an id are matched
to the runs that kept it and subtracted from their saving, never below zero.

Two sessions that keep the same output share one id, so the id alone cannot say who
read it. When a run has a session, its marker carries a short reference to it:
`downshift retrieve --session=<ref> <id>`, where `<ref>` is the first 12
hex characters of the hashed session (the same hash the exec log carries). The
`retrieve` command takes `--session=<ref>` (12 to 64 lowercase hex characters, else it
is ignored) and records the 12-character reference in the row as `session`. A row with
a session is charged only to runs of that session that kept the id. Without a session
in the marker (a harness or a call that has none) the hint is just
`downshift retrieve <id>`.

Retrieve is not the only road back. The agent can also run the cut command
again with a pipe the wrapper refuses (`git show X | sed -n 1,80p`), or read the
store file itself (`cat ~/.downshift/ccr/<id>.txt`). Both are netted the same way,
in `exec-retrievals.jsonl`, with the `tool` field naming the road:

| Road | Harness | Bytes charged |
| --- | --- | --- |
| `rerun`: same command before its first pipe, run bare within 30 minutes of the cut, no file edit in between, its new output not cut | Claude Code (the post-run hook sees the result) | what the rerun printed |
| `ccr-direct`: any tool input naming `ccr/<id>.txt` | Claude Code | what the read printed |
| `ccr-direct-unseen`: a shell command naming `ccr/<id>.txt` | every other harness whose shell calls reach the pre-run hook | the whole stored file (the hook never sees the result) |

Every charge is capped at what the cut saved. A rerun on a harness whose hook sees
neither the result nor the file edits cannot be told apart from a rerun after a fix,
so it is not charged; `downshift discover` counts it from the transcripts it reads
(Claude Code and Codex) under "Cut output read back without retrieve".

When no copy of the raw output exists (CCR off, `"ccr": false` on a clean run, a family that
never stores its output such as `curl` or `wget`, or a store that failed), a cut output ends
`[downshift compact: N to M bytes; original not kept]`: the cut is final, so run the
command again if you need what was cut. When a store is on but the cut saves under 64 bytes
and no copy could be kept, the output stays raw: no lossy cut without a way back for a tiny gain. The older spelling
`compacted N to M bytes; full output: downshift retrieve <id>` is still read, never printed.

What is session-scoped and what is per id:

| Read | Charged to |
|------|------------|
| `downshift retrieve --session=<ref> <id>` (copied from a marker) | the runs of that session that kept `<id>` |
| `downshift retrieve <id>` without the flag | every run that kept `<id>`, in log order |
| MCP tool `retrieve` with a bare id | every run that kept `<id>`, in log order |
| Rows written before the `session` field | every run that kept `<id>`, in log order |

The post-run hook that cuts a large tool result carries the session in its hint the
same way, when the harness gave it a valid one. The MCP `retrieve` tool takes the id
as the last token of the hint. Paste `--session=<ref> <id>` to preserve the session.
A bare id shares the read across matching runs in log order before session filtering. A marker that would end up as long as the
raw output is not written: the run keeps the raw text.

- `report`, `session`, the panel, the context summary and `stats` show the net saving.
  The compactor line adds `Read back with retrieve: N bytes` when there is any.
- A session counts only the retrievals of its own runs (a read without a session
  is matched by id, see above).
- Two runs with the same output share one id, so one read is shared out between
  them in log order, each up to what it saved. The last run takes any excess.
  A failed CLI write counts only the bytes written and returns exit code 1.
- Logs written before this change have no ids and no retrievals, and their totals
  do not move.
- A small run can end at zero: the marker that names the id costs bytes, and a
  `retrieve` of the whole output returns more than the run saved.

## Repeated file reads

When a session reads the same text again (the Read tool, or a shell `cat`, `sed`, `head`,
`tail` or `bat`), and it is at least 512 bytes, byte-identical, and the harness can replace
tool output, the post-run hook replaces it with one line naming the earlier handle:
"unchanged ... downshift retrieve --session=<ref> <id>". The record is keyed by hashed
session plus a hash of the bytes (no path, no text) under `~/.downshift/read-seen`, and
expires after an hour, or as soon as the harness compacts or clears the conversation (where its
SessionStart hook says so, today Claude Code). It needs CCR on (`DOWNSHIFT_CCR=0` turns it off) and
`DOWNSHIFT_POST_COMPACT=0` disables it with the rest of post-run compaction. Different
content, another session, a small output or any error leaves the output unchanged.
The row counts as a folded post-run compaction, so the report shows the saving.

The pointer only claims what the model received. A Read over the threshold is
middle-cut (the model sees head and tail), so it is never recorded as seen: a repeat of
it is cut again, never answered "already read". The MCP doc/skill/schema pointer
("already loaded") likewise needs the same tool and arguments and the same content hash
as the stored text; changed content under the same key passes through whole.

### Reading a cut back

The cut marker invites `Read(offset=…, limit=…)`. When such a Read, in the same session
and agent, delivers lines inside the range a cut of the same unchanged file omitted,
the delivered bytes are recorded in the retrieval log as a retrieval of the cut's kept
id (`tool: read`), so the reports net them like a `downshift retrieve`. The range and a
running total live in the file's `read-cuts` record (hashed session and path, line
numbers, byte counts and a sha256 of the file, never the path or text). No harness tells
the hook when a session ends, so a record lives 30 days and the store keeps at most 512
(oldest dropped first): a re-read hours later still counts. "Unchanged" means the same
size and either the same mtime or, for a touched file up to 8 MiB, the same content
hash; the latest cut of a file replaces the earlier one. Bytes are
apportioned by line count to the omitted range, and the total is capped at the cut's
omitted bytes, so it never exceeds what the cut saved. Any error leaves the Read
untouched and unlogged.
