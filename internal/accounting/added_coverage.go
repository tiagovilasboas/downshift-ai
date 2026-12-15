// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// addedKindsTracked are the costs Downshift adds on every harness that a
// release started logging at some date: before its first row in the log, that
// cost happened and is missing from the net.
var addedKindsTracked = []string{
	execwrap.EntryAddedMCP,
	execwrap.EntryAddedFixedContext,
	execwrap.EntryAddedSessionStart,
	execwrap.EntryAddedAdvice,
	execwrap.EntryAddedNudge,
	execwrap.EntryAddedCompactorNote,
}

// AddedLoggedFrom is, for each tracked added-context kind, the date of its
// first row in the log when that date is inside the day window and the log
// holds runs from before it: the start of the window ran without that cost
// being logged. A kind with no row at all is left out (it may simply not have
// happened), as is one logged from before the window. The all-time window
// (Days <= 0) starts at the log's first run. Nil for a session or whole-log
// scope, whose start is the log's own.
func AddedLoggedFrom(evs []execwrap.Event, scope Scope, now time.Time) map[string]string {
	if scope.Kind != ScopeDays {
		return nil
	}
	var start time.Time // all time (Days <= 0): the window starts with the log
	if scope.Days > 0 {
		start = now.Add(-time.Duration(scope.Days) * 24 * time.Hour)
	}
	first := map[string]time.Time{}
	var firstRun time.Time
	for _, ev := range evs {
		t, err := time.Parse(time.RFC3339, ev.TS)
		if err != nil || !t.After(start) {
			continue
		}
		if !ev.NotARun() && (firstRun.IsZero() || t.Before(firstRun)) {
			firstRun = t
		}
		if kind := addedKindOf(ev); kind != "" {
			if f, ok := first[kind]; !ok || t.Before(f) {
				first[kind] = t
			}
		}
	}
	out := map[string]string{}
	for _, kind := range addedKindsTracked {
		if f, ok := first[kind]; ok && !firstRun.IsZero() && firstRun.Before(f) && f.Sub(firstRun) >= 24*time.Hour {
			out[kind] = f.UTC().Format("2006-01-02")
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// addedKindOf is the tracked kind a row logs, "" for none: an added row by
// its entry, a run row carrying compactor notes as added context.
func addedKindOf(ev execwrap.Event) string {
	if ev.Passthrough == execwrap.PassthroughAdded {
		return ev.Entry
	}
	if ev.AddedBytes > 0 {
		return execwrap.EntryAddedCompactorNote
	}
	return ""
}

// AddedLoggedFromNote is the one line for AddedLoggedFrom: which costs
// Downshift adds are missing from the start of the window because they were
// not logged yet. "" when every tracked kind covers the whole window.
func AddedLoggedFromNote(from map[string]string) string {
	if len(from) == 0 {
		return ""
	}
	kinds := make([]string, 0, len(from))
	for k := range from {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	parts := make([]string, 0, len(kinds))
	for _, k := range kinds {
		parts = append(parts, k+" from "+from[k])
	}
	return fmt.Sprintf("Costs Downshift adds are in the net only from when they were logged (an older binary logs fewer): %s. Before those dates they happened and are not subtracted.", strings.Join(parts, ", "))
}
