// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"encoding/json"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// EventsFileName is the prompt-free exec log under the state directory.
const EventsFileName = "exec-events.jsonl"

// BytesPerToken is the rough ratio behind EstimatedTokensSaved. It is an
// estimate, labelled as one wherever it is shown.
const BytesPerToken = 4

// Passthrough reasons: why an exec run's output went through raw. Each is a
// constant, so the log holds no free text.
const (
	// PassthroughSmallOutput: the output was empty, or the compressed summary
	// would not be shorter than the raw output.
	PassthroughSmallOutput = "small_output"
	// PassthroughNonZeroExit: the program failed (or never started) and the
	// failed output stayed raw. Failing go test, vitest, playwright, jest,
	// pytest and cargo test runs are compacted instead when every failure
	// line is kept.
	PassthroughNonZeroExit = "nonzero_exit"
	// PassthroughUnrecognized: the family's compressor did not recognise the
	// output shape, or the family has no compressor.
	PassthroughUnrecognized = "unrecognized_output"
	// PassthroughRefused: the command was not allowlisted and did not run
	// (exit 126).
	PassthroughRefused = "refused"
	// PassthroughTooLarge: the output passed the hold limit
	// (compressor.MaxProcessableBytes) and streamed raw, because its raw
	// output could not be kept for retrieve (CCR or balanced off, a spool
	// that could not be written or stored, or one past SpoolLimit).
	PassthroughTooLarge = "too_large"
	// PassthroughStderr: the program wrote on stderr while a terminal was on
	// stdin, in a family whose stderr is not part of its report, and the
	// output streamed raw so a prompt is never hidden.
	PassthroughStderr = "stderr_output"
	// PassthroughHoldTimeout: the output was held longer than HoldBound and
	// streamed raw.
	PassthroughHoldTimeout = "hold_timeout"
	// PassthroughAdded: the row is text Downshift added to the model's context
	// (an advice note, a nudge, the session-start line), not a command. It
	// ran no program; AddedBytes is its length and NetSavedBytes subtracts it.
	PassthroughAdded = "added"
	// PassthroughRetrieve: the call retrieved already-stored CCR output
	// (`downshift retrieve` or `mcp__downshift__retrieve`), which must never
	// be re-compacted or re-stored.
	PassthroughRetrieve = "retrieve"
	// PassthroughNoRetrieve: the output would have been cut, but the agent that
	// made the call has no tool to read the original back, so it got it whole.
	PassthroughNoRetrieve = "no_retrieve"
)

// Event is one `downshift exec` run. It carries the family, byte counts, the
// exit-code class and whether the output was compacted: never the command
// text, arguments, paths, working directory or output.
type Event struct {
	TS           string `json:"ts"`
	Family       Family `json:"family"`
	RawBytes     int64  `json:"raw_bytes"`
	EmittedBytes int64  `json:"emitted_bytes"`
	ExitClass    string `json:"exit_class"`
	Compacted    bool   `json:"compacted"`
	// Folded marks a compacted run whose output was a lossy fold with the raw
	// kept in the CCR store, apart from the lossless compressor. Only true
	// rows carry it; Compacted is true on those rows too.
	Folded bool `json:"folded,omitempty"`
	// Passthrough is one of the Passthrough* reasons when Compacted is false,
	// and empty when Compacted is true. Empty on a not-compacted row also means
	// the reason was not recorded: a row written before too_large,
	// stderr_output and hold_timeout existed, or a run with compaction off.
	Passthrough string `json:"passthrough,omitempty"`
	// PassthroughDetail refines Passthrough "unrecognized_output" with one of
	// the Detail* codes (danger_word, ansi, cr, ...). Optional: rows written
	// before this field, and every other passthrough reason, carry none.
	PassthroughDetail string `json:"passthrough_detail,omitempty"`
	// Session is the hashed session id (telemetry.HashSessionID) the hook put on
	// the wrapped command; empty when the harness gave none. Never the raw id.
	Session string `json:"session,omitempty"`
	// Harness is the harness that wrapped this call ("claude-code", "kirocrew",
	// etc.) when one can be identified from the adapter's environment, or
	// "unknown" when none is detected. Always present in new rows.
	Harness string `json:"harness,omitempty"`
	// Entry is EntryContextCompress when `downshift context compress` cut its
	// stdin; otherwise "hook" when the call arrived through a harness hook
	// (--session= was set by the adapter), "direct" when the agent or user ran
	// downshift compactor directly, or "unknown" for rows written before this
	// field was added (old readers can ignore it; new readers treat absence as
	// "unknown").
	Entry string `json:"entry,omitempty"`
	// Model is the LLM model that ran this command, when detectable from the
	// harness's session data (e.g. KiroCrew's session files). Empty when the
	// harness does not expose model information or when detection fails.
	Model string `json:"model,omitempty"`
	// Client names the harness client that produced this command, when the
	// harness exposes it to the child shell: for Claude Code,
	// CLAUDE_CODE_ENTRYPOINT (values such as claude-desktop, cli, sdk-cli,
	// sdk-ts). The caller fills it from the harness environment through
	// telemetry.ClientOrDrop, so a compacted command can be tied to its client
	// instead of being matched by time. Empty when the harness exposes no
	// client or the value is dropped by the sanitizer; absent on rows written
	// before this field was added.
	Client string `json:"client,omitempty"`
	// Kept is the CCR id named in the marker of a compacted run whose raw output
	// was stored: a hash of the stored text, never the text. A later
	// `downshift retrieve` of that id is matched to this row (retrievals.go).
	// KeptIDs holds any secondary CCR ids stored by the same run.
	Kept    string   `json:"kept,omitempty"`
	KeptIDs []string `json:"kept_ids,omitempty"`
	// ToolUse is the hashed tool-call id for direct shell grouping and
	// for matching post-run rows without CCR ids. An opaque id, never content.
	ToolUse string `json:"tool_use,omitempty"`
	// RetrievedBytes is filled when the log is read, never written: the bytes
	// that retrievals of Kept pulled back into context, matched to this run.
	// NetSavedBytes subtracts them.
	RetrievedBytes int64 `json:"retrieved_bytes,omitempty"`
	// Honor is set when the log is read for a report, never written: whether
	// the harness showed the model this post-run row's cut output (HonorHonored,
	// HonorNotFound, HonorUnverified), from its transcript. Empty on a row that
	// was not checked. A not-found row's cut did not reach the model, so
	// NetSavedBytes does not count it as saved.
	Honor string `json:"-"`
	// AddedBytes is the length of the text Downshift put into the model's
	// context: the whole text of an added row (Passthrough "added"), or on a
	// run or refused row the notes Downshift wrote beside the program's output
	// (Result.NoteBytes, kind EntryAddedCompactorNote). Bytes only, never the
	// text. NetSavedBytes subtracts it, so it is a cost against the savings.
	AddedBytes int64 `json:"added_bytes,omitempty"`
	// Scope is ScopeSpawn on a per-spawn added row, ScopeClear/ScopeCompact on a
	// fixed-context row charged again for a rebuilt context, else empty.
	Scope string `json:"scope,omitempty"`
	// Part is PartListing on the added_fixed_context row of the skill, agent
	// and command listing; empty on every other row. A label, never text.
	Part string `json:"part,omitempty"`
	// Inner and Kind are set only on a post-run row of a compound command
	// (Family "other"): Inner is InnerFamily, the first allowlisted program
	// inside it ("" when none), Kind its MetacharKind. Codes, never text.
	Inner string `json:"inner,omitempty"`
	Kind  string `json:"kind,omitempty"`
	// Head and LineBucket are set only on a post-run row with no family:
	// Head is CommandHead (a vocabulary code, "script" or "unknown"),
	// LineBucket the LineBucket code of the output. Never text.
	Head       string `json:"head,omitempty"`
	LineBucket string `json:"line_bucket,omitempty"`
	// Prog is ProducerProgram: the bounded code of the program that most
	// likely produced the output. Rows written before it carry none.
	Prog string `json:"prog,omitempty"`
	// Program is ProgramName: the lowercase basename of the program a shell
	// command ran (grep, python3), at most 32 characters of [a-z0-9._+-]. Never
	// an argument, path or environment assignment. Empty on rows of other tools
	// and on rows written before it existed.
	Program string `json:"p,omitempty"`

	// GhJSON is GhJSONUse of the command (GhJSONRaw, GhJSONFiltered): whether a
	// `gh ... --json` result reached the model whole. Empty for any other
	// command and on rows written before it. A code, never text.
	GhJSON string `json:"gh_json,omitempty"`
	// RereadBytes is set on a post-run read row whose file had changed since
	// the session's previous read of it: the bytes this read delivered
	// (measured). RereadDiffBytes is what a diff would have taken (estimated),
	// absent when it could not be computed. Observation only, sizes only.
	RereadBytes     int64 `json:"reread_bytes,omitempty"`
	RereadDiffBytes int64 `json:"reread_diff_bytes,omitempty"`

	// Writer is the Downshift version that wrote the row (release builds
	// only; empty for a dev build). A report compares it with its own version
	// to tell when the hooks run an older binary.
	Writer string `json:"w,omitempty"`
	// Limit is what the row's harness shows the model of this kind of output
	// by default, for the row's exit class. Set when the log is read
	// (ApplyOutputCaps), never written; zero means none known. See BaselineBytes.
	Limit OutputLimit `json:"-"`
	// Burst is the row's share of a burst of direct runs one shell call
	// made (ApplyBurstShares); nil for a run measured alone. Never written.
	Burst *BurstShare `json:"-"`
}

// NetSavedBytes is what the run saved after the agent read part of the raw
// output back with retrieve, after the text Downshift added to the context
// (AddedBytes, on added rows), after a post-run cut the harness did not
// honor (NotHonoredBytes) and after a post-run cut the transcript check could
// not confirm (UnverifiedBytes): the cut (CutBytes: what the harness would have
// shown, min(raw, its cap), minus what the model saw of the emitted output,
// never below zero), zero when not honored or unverified, minus the read-back
// charged to it (chargedRetrievedBytes: what the harness's cap did not hide
// anyway) and minus what the run put in beyond the harness default
// (OverBaselineBytes). It is negative when more was read back than the run
// counts as cut (a full read-back costs the emitted bytes again;
// RetrievedPastCutBytes says how much) or when the run showed more than the
// default. This is the one per-run savings figure; every surface uses it.
func (e Event) NetSavedBytes() int64 {
	return e.netAgainst(e.CutBytes(), e.chargedRetrievedBytes()) - e.OverBaselineBytes()
}

// NotARun reports a row that ran no program: a refused command (not
// allowlisted, never started), a retrieve of already-stored output, or an
// added-context row (text Downshift put in the context). Such
// rows are counted apart and never as commands or output bytes.
func (e Event) NotARun() bool {
	return e.Passthrough == PassthroughRefused || e.Passthrough == PassthroughRetrieve || e.Passthrough == PassthroughAdded
}

// EntryContextCompress is the Entry of a `downshift context compress` cut.
const EntryContextCompress = "context_compress"

// EntryMCPTool is the Entry of a cut one of Downshift's own MCP tools made to
// its result (collect, status, diff, the information tools); FamilyMCPServer is
// its Family. The row holds sizes only.
const (
	EntryMCPTool    = "mcp_tool"
	FamilyMCPServer = Family("mcp-server")
)

// EventFrom builds the log record for a Result.
func EventFrom(r Result, now time.Time) Event {
	family := r.Family
	if family == FamilyNone {
		family = "other"
	}
	class := r.ExitClass
	if class == ExitClassNonZero && r.ExitCode != 0 && !r.Failed() {
		class = ExitClassZero // an answer (diff found differences), not a failure
	}
	return Event{
		TS:           now.UTC().Format(time.RFC3339),
		Family:       family,
		RawBytes:     r.RawBytes,
		EmittedBytes: r.EmittedBytes,
		ExitClass:    class,
		Compacted:    r.Compacted,
		Folded:       r.Folded,
		Passthrough:  r.Passthrough,
		Kept:         r.KeptID,
		KeptIDs:      uniqueIDs(r.KeptIDs, r.KeptID),
		AddedBytes:   r.NoteBytes,

		PassthroughDetail: r.PassthroughDetail,
	}
}

// EventsPath is exec-events.jsonl in the state directory.
func EventsPath() (string, error) { return paths.Join(EventsFileName) }

// Append writes one record. Callers ignore the error: telemetry never changes
// what the wrapped command prints or returns.
func Append(path string, ev Event) error {
	line, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	return appendLine(path, line)
}

// ReadEvents reads every record from the exec log at path. A missing file is
// an empty slice, not an error. Malformed lines are skipped, mirroring
// Summarize. Callers that only need totals should use Summarize instead. Each
// run whose Kept id was read back carries its RetrievedBytes.
func ReadEvents(path string) ([]Event, error) {
	evs, _, err := ReadEventsStats(path)
	return evs, err
}

// ReadEventsStats is ReadEvents plus how complete the read was: malformed and
// over-long lines skipped, and files that could not be read. A read that lost
// either is partial, and a surface must not show its totals as complete.
func ReadEventsStats(path string) ([]Event, ReadStats, error) {
	var out []Event
	bad := 0
	st, err := scanLogStats(path, func(line []byte) {
		var ev Event
		if json.Unmarshal(line, &ev) == nil {
			out = append(out, ev)
		} else {
			bad++
		}
	})
	st.SkippedLines += bad
	return applyLogged(out, path), st, err
}
