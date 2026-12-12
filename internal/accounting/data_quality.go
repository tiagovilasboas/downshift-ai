// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// ReadExecEventsStats is ReadExecEvents that also says how complete the exec
// log read was (lines skipped, files unreadable), so a surface never shows a
// partial total as complete.
func ReadExecEventsStats(caps execwrap.OutputCaps) ([]execwrap.Event, execwrap.ReadStats, error) {
	path, err := execwrap.EventsPath()
	if err != nil {
		return nil, execwrap.ReadStats{}, err
	}
	evs, st, err := execwrap.ReadEventsStats(path)
	skips, _ := ReadSkipEvents()
	return execwrap.ApplyOutputCaps(append(evs, advisedAsAdded(skips)...), caps), st, err
}

// ReadNote is the one line that says a total is partial because log lines were
// skipped or a log file could not be read. Empty when the read was complete.
func ReadNote(st execwrap.ReadStats) string {
	if !st.Partial() {
		return ""
	}
	return fmt.Sprintf("Partial totals: %d log line(s) skipped, %d log file(s) unreadable; the figures may be incomplete.", st.SkippedLines, st.FailedFiles)
}

// HonorCheck is the post-run check state as JSON.
type HonorCheck struct {
	State       string `json:"state"`
	PostRunCuts int    `json:"post_run_cuts"`
	Checked     int    `json:"checked"`
	CheckedAt   string `json:"checked_at,omitempty"`
	Note        string `json:"note,omitempty"`
}

// DataQuality is what a surface says about how far its totals can be trusted:
// the post-run honor check state and the completeness of the log read. Counts,
// times and fixed text only.
type DataQuality struct {
	Honor   HonorCheck         `json:"honor_check"`
	LogRead execwrap.ReadStats `json:"log_read"`
	Window  string             `json:"window,omitempty"`
	// TranscriptsUnread lists the harnesses whose transcripts the report could
	// not read at all; their post-run cuts are unchecked.
	TranscriptsUnread []TranscriptUnread `json:"transcripts_unread,omitempty"`
	// AddedLoggedFrom is, per added-context kind, the date its logging starts
	// inside the window, or "none" (AddedLoggedFrom): before it, that cost is
	// missing from the net.
	AddedLoggedFrom map[string]string `json:"added_logged_from,omitempty"`
	// AddedNeverLogged lists the added-context kinds with no row in the log
	// although the log shows the cost exists (AddedNeverLogged).
	AddedNeverLogged []string `json:"added_never_logged,omitempty"`
	// FixedContextOwedBy names the harnesses behind a fixed-context entry of
	// AddedNeverLogged (FixedContextOwedBy); empty when MCP use alone raised it.
	FixedContextOwedBy []string `json:"fixed_context_owed_by,omitempty"`
	// HookWriters is, per hook-written entry class, the newest Downshift
	// version seen on its rows in the last 24 h (WriterVersionsOf).
	HookWriters map[string]string `json:"hook_writers,omitempty"`
	// HookWriterNote is the sentence shown when the hooks run an older
	// Downshift than the one printing the report; empty when nothing is amiss.
	HookWriterNote string `json:"hook_writer_note,omitempty"`
	// MissingCostUpperBytes is the estimate (not a bound; the key keeps its
	// name) of Downshift's own fixed context with no row while a check above says it is missing
	// (MissingCostUpper). Never subtracted from the measured net.
	MissingCostUpperBytes int64 `json:"missing_cost_upper_bytes,omitempty"`
	// MissingCostParts names what that bound covers.
	MissingCostParts []string `json:"missing_cost_parts,omitempty"`
	// MissingCostOlderBytes is the part of that estimate owed by sessions an
	// older Downshift logged: they can never get rows.
	MissingCostOlderBytes int64 `json:"missing_cost_older_bytes,omitempty"`
	// MissingCostUnsized names costs the estimate knows exist but cannot size.
	MissingCostUnsized []string `json:"missing_cost_unsized,omitempty"`
	// Notes are the lines a surface prints, the same words everywhere.
	Notes []string `json:"notes,omitempty"`
}

// DataQualityOf joins the honor state and the read stats. window is the
// scope label of the figures.
func DataQualityOf(h HonorState, st execwrap.ReadStats, window string) DataQuality {
	c := HonorCheck{State: h.StateName(), PostRunCuts: h.Total, Checked: h.Checked, Note: h.Note()}
	if !h.At.IsZero() {
		c.CheckedAt = h.At.UTC().Format(time.RFC3339)
	}
	q := DataQuality{Honor: c, LogRead: st, Window: window}
	if c.Note != "" {
		q.Notes = append(q.Notes, c.Note)
	}
	if note := ReadNote(st); note != "" {
		q.Notes = append(q.Notes, note)
	}
	return q
}

// Lines are the notes to print under a surface's totals: the honor state and,
// when the read was partial, the partial-totals line.
func (q DataQuality) Lines() []string { return q.Notes }

// TranscriptUnread is one harness whose transcripts the honor check could not
// read at all (missing or unreadable directory, no transcript file): its
// post-run cuts stay unchecked. The reason is a fixed phrase, never a path.
type TranscriptUnread struct {
	Harness string `json:"harness"`
	Reason  string `json:"reason"`
}

// AddTranscriptsUnread records the unread harnesses on q: the JSON field and
// one note line each, so a failed read is never shown as checked.
func (q *DataQuality) AddTranscriptsUnread(unread []TranscriptUnread) {
	for _, u := range unread {
		q.TranscriptsUnread = append(q.TranscriptsUnread, u)
		q.Notes = append(q.Notes, fmt.Sprintf("Transcripts not read for %s (%s): its post-run cuts are not checked.", u.Harness, u.Reason))
	}
}
