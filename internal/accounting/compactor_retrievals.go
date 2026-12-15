// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// scopedRunsWithReads pairs runs and reads inside the same time window.
// Split sessions only after allocating reads so a shared id is charged once.
// When retrievals is nil and scope is
// ScopeDays with Days > 0, it reads exec-retrievals.jsonl from the state dir;
// if no retrievals exist on disk, scopedExec is returned unchanged (preserving
// in-memory RetrievedBytes set by tests).
func scopedRunsWithReads(execEvents []execwrap.Event, retrievals []execwrap.Retrieval, scope Scope, now time.Time) []execwrap.Event {
	if retrievals == nil && scope.Kind == ScopeDays && scope.Days > 0 {
		if p, err := execwrap.EventsPath(); err == nil {
			retrievals = execwrap.ReadRetrievalEntries(p)
		}
	}
	if len(retrievals) == 0 {
		return scopeExec(execEvents, scope, now)
	}
	scopedExec := execEvents
	var filtered []execwrap.Retrieval
	if scope.Kind == ScopeDays && scope.Days > 0 {
		scopedExec = scopeExec(execEvents, scope, now)
		cutoff := now.Add(-time.Duration(scope.Days) * 24 * time.Hour)
		for _, r := range retrievals {
			if t, err := time.Parse(time.RFC3339, r.TS); err == nil && t.After(cutoff) {
				filtered = append(filtered, r)
			}
		}
	} else {
		filtered = retrievals
	}
	out := make([]execwrap.Event, len(scopedExec))
	copy(out, scopedExec)
	for i := range out {
		out[i].RetrievedBytes = 0
	}
	execwrap.ApplyRetrievalEntries(out, filtered)
	if scope.Kind == ScopeSession {
		return scopeExec(out, scope, now)
	}
	return out
}

// compactorTotals sums the scoped exec events with execwrap's own aggregation,
// so the savings arithmetic exists once.
func compactorTotals(evs []execwrap.Event, cal tokencalib.Calibration) Compactor {
	sum := execwrap.SummarizeEvents(evs)
	rows, tokens, added := modelTotals(evs, cal)
	return Compactor{ByModel: rows,
		Commands:        sum.Commands,
		Compacted:       sum.Compacted,
		RawBytes:        sum.RawBytes,
		SavedBytes:      sum.SavedBytes,
		Tokens:          tokens,
		RetrievedBytes:  sum.RetrievedBytes,
		RetrievedPct:    sum.RetrievedPct,
		AddedBytes:      sum.AddedBytes,
		AddedTokens:     added,
		AddedByKind:     sum.AddedByKind,
		GrossCutBytes:   sum.GrossCutBytes,
		Honor:           sum.Honor,
		NotHonoredBytes: sum.NotHonoredBytes,
		UnverifiedBytes: sum.UnverifiedBytes,
		Refused:         sum.Refused,
		Retrieves:       sum.Retrieves,
		BaselineTotals:  sum.BaselineTotals,
	}
}

// compactorText is the Commands line. When the agent read output back with
// `downshift retrieve`, it adds the bytes read back, so a saving that was
// taken back is visible beside the net figure.
func compactorText(c Compactor) string {
	text := fmt.Sprintf("Commands: %d · Compacted: %d", c.Commands, c.Compacted)
	if c.RetrievedBytes > 0 {
		if c.RetrievedPct > 0 {
			text += fmt.Sprintf(" · Read back with retrieve: %d bytes (%.1f%% of cut)", c.RetrievedBytes, c.RetrievedPct)
		} else {
			text += fmt.Sprintf(" · Read back with retrieve: %d bytes", c.RetrievedBytes)
		}
		text += ReadBackApartText(c)
	}
	if c.AddedBytes > 0 {
		text += fmt.Sprintf(" · Added context: %d bytes%s", c.AddedBytes, addedKindsText(c.AddedByKind))
	}
	if h := HonorText(c); h != "" {
		text += " · " + h
	}
	return text + prefixed(BaselineText(c))
}

// ReadBackApartText is " (of which 581.8 KiB past the runs' own cuts,
// already subtracted; 33.0 KiB the harness default hid anyway, not charged)":
// the two parts of the read-back a reader cannot see from the net. Bytes past
// a run's own cut took it below zero (RetrievedPastCutBytes, inside the
// subtraction); bytes the harness's cap would have hidden too are not charged
// (RetrievedPastCapBytes). "" when neither.
func ReadBackApartText(c Compactor) string {
	var parts []string
	if c.RetrievedPastCutBytes > 0 {
		parts = append(parts, fmt.Sprintf("of which %s past the runs' own cuts, already subtracted", FormatBytes(c.RetrievedPastCutBytes)))
	}
	if c.RetrievedPastCapBytes > 0 {
		parts = append(parts, fmt.Sprintf("%s the harness default hid anyway, not charged", FormatBytes(c.RetrievedPastCapBytes)))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, "; ") + ")"
}

// addedKindsText is " (added_advice 300, added_mcp 1200)": the added bytes by
// the entry that wrote them, sorted by name; "" when there is none.
// AddedKindsText is addedKindsText for the report surfaces.
func AddedKindsText(kinds map[string]int64) string { return addedKindsText(kinds) }

func addedKindsText(kinds map[string]int64) string {
	names := make([]string, 0, len(kinds))
	for k := range kinds {
		names = append(names, k)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, k := range names {
		parts = append(parts, fmt.Sprintf("%s %d", k, kinds[k]))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}
