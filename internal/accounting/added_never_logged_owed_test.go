// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// A log with fixed-context rows for claude-code but hooked opencode sessions
// must name opencode, so the claude-code reader is not told the kind is gone.
func TestFixedContextOwedByNamesHarness(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	ts := now.Add(-time.Hour).Format(time.RFC3339)
	hook := func(h string) execwrap.Event {
		return execwrap.Event{TS: ts, Entry: execwrap.EntryHook, Harness: h, Session: "s-" + h, Family: "other"}
	}
	evs := []execwrap.Event{hook("claude-code"), hook("opencode"), hook("codex"),
		execwrap.AddedEvent(execwrap.EntryAddedFixedContext, "claude-code", "s-claude-code", 5, now)}
	all := func(string) bool { return true }
	days := Scope{Kind: ScopeDays, Days: 7}
	got := FixedContextOwedBy(evs, days, now, all)
	if want := []string{"codex", "opencode"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("owed by %v, want %v", got, want)
	}
	if got := FixedContextOwedBy(evs, days, now, nil); got != nil {
		t.Fatalf("unknown steering: %v, want nil", got)
	}
	q := DataQuality{AddedNeverLogged: []string{execwrap.EntryAddedFixedContext}, FixedContextOwedBy: got}
	note := strings.Join(q.AddedNotes(), "\n")
	if !strings.Contains(note, "fixed context (codex, opencode)") {
		t.Fatalf("note %q does not name the harnesses", note)
	}
	q.FixedContextOwedBy = nil
	if note := strings.Join(q.AddedNotes(), "\n"); !strings.Contains(note, "fixed context;") {
		t.Fatalf("note without harnesses changed: %q", note)
	}
}
