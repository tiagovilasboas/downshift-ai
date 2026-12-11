// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"encoding/json"
)

// Summary totals the exec log. SavedBytes is measured; EstimatedTokensSaved
// is SavedBytes / BytesPerToken and is an estimate.
type Summary struct {
	Commands             int64            `json:"commands"`
	Compacted            int64            `json:"compacted"`
	Failures             int64            `json:"failures,omitempty"`
	RawBytes             int64            `json:"raw_bytes"`
	EmittedBytes         int64            `json:"emitted_bytes"`
	SavedBytes           int64            `json:"saved_bytes"`
	EstimatedTokensSaved int64            `json:"estimated_tokens_saved"`
	TokenEstimate        string           `json:"token_estimate"`
	ByFamily             map[Family]int64 `json:"commands_by_family,omitempty"`
	SavedBytesByFamily   map[Family]int64 `json:"saved_bytes_by_family,omitempty"`
	CompactedByFamily    map[Family]int64 `json:"compacted_by_family,omitempty"`
	FailuresByFamily     map[Family]int64 `json:"failures_by_family,omitempty"`
	// PassthroughByReason counts the runs that were not compacted, by the
	// Passthrough reason on the row (PassthroughNotRecorded when the row has
	// none). Its values add up to Commands - Compacted.
	PassthroughByReason map[string]int64 `json:"passthrough_by_reason,omitempty"`
	// PassthroughByDetail counts the not-compacted rows that carry a
	// passthrough_detail code; older rows and other reasons add nothing.
	PassthroughByDetail map[string]int64 `json:"passthrough_by_detail,omitempty"`
	// PassthroughRawBytesByFamily is the raw bytes of the runs that were not
	// compacted, by family: the output that reached the model whole.
	PassthroughRawBytesByFamily map[Family]int64 `json:"passthrough_raw_bytes_by_family,omitempty"`
	// SkipsByReason counts the Bash calls the hook declined to wrap, by Skip*
	// reason, from the skip log (filled by SummarizeSkips; no command text).
	SkipsByReason map[string]int64 `json:"skips_by_reason,omitempty"`
	// SkipsByMetachar counts the metachar skips by the class of the first
	// shell metacharacter (semicolon, pipe, ...); filled by SummarizeSkipClasses.
	SkipsByMetachar map[string]int64 `json:"skips_by_metachar,omitempty"`
	// SkipsByKind counts the metachar skips by MetacharKind (heredoc, subst,
	// redirect, pipe_grep, ...); filled by SummarizeSkipKinds.
	SkipsByKind map[string]int64 `json:"skips_by_kind,omitempty"`
	// FailuresCompacted and FailuresPassedRaw split Failures by whether the
	// failing run was compacted or passed through raw; they add up to Failures.
	FailuresCompacted int64 `json:"failures_compacted,omitempty"`
	FailuresPassedRaw int64 `json:"failures_passed_raw,omitempty"`
	// FoldedRuns and FoldedSavedBytes are the part of Compacted and SavedBytes
	// that came from a lossy fold (raw kept in CCR), not the lossless
	// compressor. Totals above still include them.
	FoldedRuns       int64 `json:"folded_runs,omitempty"`
	FoldedSavedBytes int64 `json:"folded_saved_bytes,omitempty"`
	// RetrievedBytes is what `downshift retrieve` pulled back into context for
	// the runs counted here. SavedBytes is net of all of it but the part the
	// harness's cap hid anyway: RetrievedBytes - RetrievedPastCapBytes (see
	// Event.NetSavedBytes).
	RetrievedBytes int64 `json:"retrieved_bytes,omitempty"`
	// RetrievedPct is the share of the gross cut (GrossCutBytes, against the
	// harness default baseline) pulled back via `downshift retrieve`, capped at
	// 100.0; the raw cut stands in only when the gross cut is zero.
	RetrievedPct float64 `json:"retrieved_pct,omitempty"`
	// Refused and Retrieves count the rows that ran no program (Event.NotARun):
	// a refused command and a retrieve of stored output. They are not in
	// Commands, RawBytes or any other figure above.
	Refused   int64 `json:"refused,omitempty"`
	Retrieves int64 `json:"retrieves,omitempty"`
	// AddedBytes is the text Downshift added to the model's context (added
	// rows, Event.AddedBytes). SavedBytes is already net of it, so it can be
	// negative. GrossCutBytes is the cut (Event.CutBytes, against what the
	// harness would have shown) before read-back and added context.
	AddedBytes    int64 `json:"added_bytes,omitempty"`
	GrossCutBytes int64 `json:"gross_cut_bytes,omitempty"`
	// AddedByKind splits AddedBytes by the Entry of the added row (added_advice,
	// added_mcp, ...), so a report can name what the text came from.
	AddedByKind map[string]int64 `json:"added_by_kind,omitempty"`
	// Honor counts the post-run rows the transcript check classified (nil when
	// none was). NotHonoredBytes is the cut of the not-found rows, already left
	// out of SavedBytes; GrossCutBytes adds it back.
	Honor           *HonorCounts `json:"honor,omitempty"`
	NotHonoredBytes int64        `json:"not_honored_bytes,omitempty"`
	// UnverifiedBytes is the cut of the unverified rows: no proof the model got
	// it, so it is left out of SavedBytes and shown apart; GrossCutBytes adds
	// it back.
	UnverifiedBytes int64 `json:"unverified_bytes,omitempty"`
	// BaselineTotals measures the cut against what each harness would have
	// shown by default; its uncapped figures keep the old totals visible.
	BaselineTotals
}

// HonorCounts is how many classified post-run rows the harness honored (the
// model got the cut output), did not (not found in the transcript) or could
// not be checked (no transcript, no kept id, outside the read's coverage).
type HonorCounts struct {
	Honored    int64 `json:"honored"`
	NotFound   int64 `json:"not_found"`
	Unverified int64 `json:"unverified"`
	// UnverifiedNoKey is the part of Unverified with no join key at all: no
	// kept id and no tool-call id (rows logged before the tool-call id, or by a
	// harness that names none).
	UnverifiedNoKey int64 `json:"unverified_no_key,omitempty"`
	// UnverifiedNoTranscript is the part of Unverified with a join key whose
	// session transcript could not be read (none on this machine).
	UnverifiedNoTranscript int64 `json:"unverified_no_transcript,omitempty"`
}

// addHonor counts one row's verdict.
func (s *Summary) addHonor(ev Event) {
	if ev.Honor == "" {
		return
	}
	if s.Honor == nil {
		s.Honor = &HonorCounts{}
	}
	switch ev.Honor {
	case HonorHonored:
		s.Honor.Honored++
	case HonorNotFound:
		s.Honor.NotFound++
		s.NotHonoredBytes += ev.NotHonoredBytes()
	default:
		s.Honor.Unverified++
		s.UnverifiedBytes += ev.UnverifiedBytes()
		switch {
		case ev.Kept == "" && ev.ToolUse == "":
			s.Honor.UnverifiedNoKey++
		case ev.Honor == HonorNoTranscript:
			s.Honor.UnverifiedNoTranscript++
		}
	}
}

// PassthroughNotRecorded is the PassthroughByReason key of a not-compacted row
// that carries no reason: a row written before the gate recorded why it
// streamed (too_large, stderr_output, hold_timeout), or a run with compaction
// off.
const PassthroughNotRecorded = "not_recorded"

// addPassthrough counts a run that was not compacted: its reason and its raw
// bytes by family.
func (s *Summary) addPassthrough(ev Event) {
	reason := ev.Passthrough
	if reason == "" {
		reason = PassthroughNotRecorded
	}
	if s.PassthroughByReason == nil {
		s.PassthroughByReason = map[string]int64{}
		s.PassthroughRawBytesByFamily = map[Family]int64{}
	}
	s.PassthroughByReason[reason]++
	if ev.PassthroughDetail != "" {
		if s.PassthroughByDetail == nil {
			s.PassthroughByDetail = map[string]int64{}
		}
		s.PassthroughByDetail[ev.PassthroughDetail]++
	}
	s.PassthroughRawBytesByFamily[ev.Family] += ev.RawBytes
}

// addNotARun counts a row that ran no program apart from the runs.
func (s *Summary) addNotARun(ev Event) {
	switch ev.Passthrough {
	case PassthroughRefused:
		s.Refused++
		s.addNote(ev)
	case PassthroughAdded:
		s.AddedBytes += ev.AddedBytes
		if s.AddedByKind == nil {
			s.AddedByKind = map[string]int64{}
		}
		s.AddedByKind[ev.Entry] += ev.AddedBytes
		s.SavedBytes += ev.NetSavedBytes()
		s.addBaseline(ev)
	default:
		s.Retrieves++
	}
}

// addNote counts the notes Downshift wrote beside a run or a refusal
// (AddedBytes on a row that is not an added row) as added context. A run's
// NetSavedBytes already subtracts them; a refused row's net is the note alone.
func (s *Summary) addNote(ev Event) {
	if ev.AddedBytes <= 0 {
		return
	}
	s.AddedBytes += ev.AddedBytes
	if s.AddedByKind == nil {
		s.AddedByKind = map[string]int64{}
	}
	s.AddedByKind[EntryAddedCompactorNote] += ev.AddedBytes
	if ev.NotARun() {
		s.SavedBytes += ev.NetSavedBytes()
		s.addBaseline(ev)
	}
}

// addFailure counts a failing run, apart by family and by whether it was
// compacted or passed raw.
func (s *Summary) addFailure(ev Event) {
	s.Failures++
	if s.FailuresByFamily == nil {
		s.FailuresByFamily = map[Family]int64{}
	}
	s.FailuresByFamily[ev.Family]++
	if ev.Compacted {
		s.FailuresCompacted++
	} else {
		s.FailuresPassedRaw++
	}
}

// Summarize reads the exec log at path. A missing file is an empty summary.
// Malformed lines are skipped.
func Summarize(path string) (Summary, error) { return SummarizeSession(path, "") }

// SummarizeSession totals only the records of one hashed session; an empty
// session totals the whole log. Records written before the session field
// existed belong to no session. Retrievals are matched to the runs in scope by
// CCR id, and a read that carries a session only to that session's runs, so a
// session counts only what was read back from its own runs.
func SummarizeSession(path, session string) (Summary, error) {
	var evs []Event
	err := scanLog(path, func(line []byte) {
		var ev Event
		if json.Unmarshal(line, &ev) != nil {
			return
		}
		if session != "" && ev.Session != session {
			return
		}
		evs = append(evs, ev)
	})
	return SummarizeEvents(applyLogged(evs, path)), err
}

// SummarizeEvents totals already-read records. It is the one place the
// savings arithmetic lives: the file summary and the accounting package both
// call it.
func SummarizeEvents(evs []Event) Summary {
	s := Summary{TokenEstimate: "estimated: saved_bytes / 4"}
	var rawCut, grossCut int64
	for _, ev := range evs {
		if ev.NotARun() {
			s.addNotARun(ev)
			continue
		}
		s.Commands++
		s.addHonor(ev)
		if ev.Compacted {
			s.Compacted++
			if s.CompactedByFamily == nil {
				s.CompactedByFamily = map[Family]int64{}
			}
			s.CompactedByFamily[ev.Family]++
		} else {
			s.addPassthrough(ev)
		}
		if ev.ExitClass != "" && ev.ExitClass != ExitClassZero {
			s.addFailure(ev)
		}
		s.RawBytes += ev.RawBytes
		s.EmittedBytes += ev.EmittedBytes
		s.addNote(ev)
		rawCut += ev.RawCutBytes()
		grossCut += ev.CutBytes()
		s.addBaseline(ev)
		if ev.Folded {
			s.FoldedRuns++
		}
		s.RetrievedBytes += ev.RetrievedBytes
		if saved := ev.NetSavedBytes(); saved != 0 {
			s.SavedBytes += saved
			if ev.Folded {
				s.FoldedSavedBytes += saved
			}
			if s.SavedBytesByFamily == nil {
				s.SavedBytesByFamily = map[Family]int64{}
			}
			s.SavedBytesByFamily[ev.Family] += saved
		}
		if s.ByFamily == nil {
			s.ByFamily = map[Family]int64{}
		}
		s.ByFamily[ev.Family]++
	}
	// RetrievedPct is a share of the gross cut the report's Net line uses (the
	// cut against the harness default baseline); the raw cut only stands in
	// when the baseline cut is zero.
	denom := grossCut
	if denom <= 0 {
		denom = rawCut
	}
	if s.RetrievedBytes > 0 && denom > 0 {
		s.RetrievedPct = min(100.0, 100*float64(s.RetrievedBytes)/float64(denom))
	}
	// GrossCutBytes = SavedBytes + (RetrievedBytes - RetrievedPastCapBytes) +
	// AddedBytes + NotHonoredBytes + UnverifiedBytes.
	s.GrossCutBytes = grossCut
	s.EstimatedTokensSaved = s.SavedBytes / BytesPerToken
	return s
}
