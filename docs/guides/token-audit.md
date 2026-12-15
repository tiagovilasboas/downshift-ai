# Compactor token audit

Run the same check as the Compactor token audit workflow on Linux or macOS.
Use Python 3.12 and the Go version in go.mod. The first run downloads the
tokenizer vocabulary. The encodings run locally. No fixture text is sent to a
model or a remote tokenizer.

```sh
work="$(mktemp -d)"
python3 -m venv "$work/env"
"$work/env/bin/python" -m pip install --only-binary=:all: tiktoken==0.14.0
go build -o "$work/downshift" ./cmd/downshift
"$work/env/bin/python" scripts/bench-proof/test_token_audit.py
"$work/env/bin/python" scripts/bench-proof/token_audit.py "$work/downshift"
```

Each fixture gets an isolated home, PATH and state directory. A stub returns the
fixture to the real CLI with `--harness=codex`. The check reconciles raw and
emitted bytes against the event, follows the printed retrieval marker, checks
the retrieved bytes against the retrieval log and compares the returned lines
to the fixture, allowing CCR's withholding marker. A separate failing Go run
must preserve exit code 1 and every critical diagnostic in the fixture.

## Reading the output

The reference binary at `ff3d181f` yielded the following counts with
`o200k_base`. Each count covers the text of a tool result. The CLI count
includes its marker and stderr. The full read is a separate tool result.

| Fixture | Original | CLI | Full read | Original minus both |
|---|---:|---:|---:|---:|
| git log -p | 16,939 | 414 | 16,779 | -254 |
| git show | 11,100 | 1,023 | 11,100 | -1,023 |
| go test -v | 41,439 | 2,663 | 41,439 | -2,663 |
| grep -rn | 26,063 | 347 | 26,063 | -347 |
| Total | 95,541 | 4,447 | 95,381 | -4,287 |

With no retrieval the reduction in tool output was 91,094 tokens. Reading
every original back cost 4,287 extra tokens relative to the raw results.
Nine lines in the git log fixture were withheld by CCR. Use targeted retrieval
when a diagnostic needs more context.

The CLI replay measures one encoding and four fixed inputs. Harness truncation,
message framing, model selection, the Downshift steering text and other context
charges are outside this measurement. Use the session ledger for its scoped
estimate. The benchmark provides no billing or developer-task success data.

## Reviewing changes

The workflow runs on relevant pull requests, merge groups and manual dispatch.
It fails if even one fixture exceeds its reviewed emitted-token ceiling, a
fixture digest changes, or the read-back and diagnostic checks fail.
Run with `--measure-only` to inspect a candidate without comparing ceilings.
Review any changed outputs, confirm diagnostic preservation and explain any
baseline change before editing `scripts/bench-proof/token_baseline.json`.
The script never updates its own thresholds.
