// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// A cost first logged inside the window, after runs that were logged without
// it, is named with its first date. One with no row at all, one logged from
// before the window, and one logged on the window's first day of runs are
// left out.
func TestAddedLoggedFrom(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration) time.Time { return now.Add(-d) }
	evs := []execwrap.Event{
		execwrap.AddedEvent(execwrap.EntryAddedSessionStart, "h", "s", 10, at(2*24*time.Hour)),
		execwrap.AddedEvent(execwrap.EntryAddedAdvice, "h", "s", 10, at(40*24*time.Hour)),
		execwrap.AddedEvent(execwrap.EntryAddedNudge, "h", "s", 10, at(3*24*time.Hour)),
		{TS: at(5 * 24 * time.Hour).Format(time.RFC3339), Family: "other", RawBytes: 10, AddedBytes: 30},
		{TS: at(20 * 24 * time.Hour).Format(time.RFC3339), Family: "other", RawBytes: 10},
	}
	got := AddedLoggedFrom(evs, Scope{Kind: ScopeDays, Days: 30}, now)
	want := map[string]string{
		execwrap.EntryAddedSessionStart:  "2026-12-08",
		execwrap.EntryAddedNudge:         "2026-12-07",
		execwrap.EntryAddedCompactorNote: "2026-12-05",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	note := AddedLoggedFromNote(got)
	for _, s := range []string{"added_session_start from 2026-12-08", "not subtracted"} {
		if !strings.Contains(note, s) {
			t.Errorf("note %q lacks %q", note, s)
		}
	}
	if AddedLoggedFrom(evs, Scope{Kind: ScopeSession, SessionHash: "s"}, now) != nil {
		t.Error("a session scope has no window start to compare")
	}
}

// A log with no run before the first added row says nothing: the window
// simply starts with the logging.
func TestAddedLoggedFromNeedsEarlierRuns(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	evs := []execwrap.Event{
		execwrap.AddedEvent(execwrap.EntryAddedSessionStart, "h", "s", 10, now.Add(-2*24*time.Hour)),
		{TS: now.Add(-time.Hour).Format(time.RFC3339), Family: "other", RawBytes: 10},
	}
	if got := AddedLoggedFrom(evs, Scope{Kind: ScopeDays, Days: 30}, now); got != nil {
		t.Errorf("got %v, want none", got)
	}
}
