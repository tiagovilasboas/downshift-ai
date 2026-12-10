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
