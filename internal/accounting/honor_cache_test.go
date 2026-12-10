// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

func cutRow(now time.Time, ago time.Duration, kept string) execwrap.Event {
	return execwrap.Event{TS: now.Add(-ago).UTC().Format(time.RFC3339), Entry: entryPostToolUse, Compacted: true,
		Harness: "claude-code", Session: "s", Kept: kept, RawBytes: 5000, EmittedBytes: 1000}
}

// The cache gives each surface the report's verdicts: the same rows count as
// not saved, and the state says how many rows have a verdict.
func TestApplyCachedHonor(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	rows := []execwrap.Event{cutRow(now, time.Hour, "a"), cutRow(now, 2*time.Hour, "b"), cutRow(now, 3*time.Hour, "c")}
	checkedAt := now.Add(-10 * time.Minute)
	scope := Scope{Kind: ScopeDays, Days: 7}
	cases := []struct {
		name      string
		verdicts  map[int]string // row index -> honor verdict in the report run
		wantState string
		wantNet   int64 // saved bytes after netting
	}{
		{"no cache", nil, HonorStateNotChecked, 12000},
		{"partly checked", map[int]string{0: execwrap.HonorNotFound}, HonorStatePartial, 8000},
		{"all checked", map[int]string{0: execwrap.HonorNotFound, 1: execwrap.HonorUnverified, 2: execwrap.HonorHonored}, HonorStateChecked, 4000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ran := make([]execwrap.Event, len(rows))
			copy(ran, rows)
			for i, v := range tc.verdicts {
				ran[i].Honor = v
			}
			cache := HonorVerdictsOf(ran, time.Time{}, checkedAt)
			out, st := ApplyCachedHonor(rows, cache, scope, now)
			if st.StateName() != tc.wantState {
				t.Fatalf("state = %s, want %s (%+v)", st.StateName(), tc.wantState, st)
			}
			var net int64
			for _, ev := range out {
				net += ev.NetSavedBytes()
			}
			if net != tc.wantNet {
				t.Fatalf("net = %d, want %d", net, tc.wantNet)
			}
			if rows[0].Honor != "" {
				t.Fatal("ApplyCachedHonor changed its input")
			}
			if tc.wantState == HonorStateChecked && !strings.Contains(st.Note(), "checked against the transcripts") {
				t.Fatalf("note = %q", st.Note())
			}
			if tc.wantState == HonorStateNotChecked && st.Note() != HonorUncheckedNote {
				t.Fatalf("note = %q", st.Note())
			}
		})
	}
}

func TestSaveHonorCacheMergesAndPrunes(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	a, b, gone := cutRow(now, time.Hour, "a"), cutRow(now, 2*time.Hour, "b"), cutRow(now, 3*time.Hour, "gone")
	a.Honor, b.Honor, gone.Honor = execwrap.HonorHonored, execwrap.HonorNotFound, execwrap.HonorHonored
	path := filepath.Join(t.TempDir(), "state", HonorCacheFile)

	if err := saveHonorCacheAt(path, HonorVerdictsOf([]execwrap.Event{a, gone}, time.Time{}, now), []execwrap.Event{a, gone}); err != nil {
		t.Fatal(err)
	}
	// A later run on a narrower log adds b and drops the row that left the log.
	if err := saveHonorCacheAt(path, HonorVerdictsOf([]execwrap.Event{b}, time.Time{}, now), []execwrap.Event{a, b}); err != nil {
		t.Fatal(err)
	}
	got := loadHonorCacheAt(path)
	if len(got) != 2 || got[honorRowKey(a)].V != "h" || got[honorRowKey(b)].V != "n" {
		t.Fatalf("cache = %+v", got)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "claude-code") || strings.Contains(string(raw), `"s"`) {
		t.Fatalf("cache holds more than hashed keys, verdicts and times: %s", raw)
	}
	if matches, _ := filepath.Glob(path + "*.tmp"); len(matches) != 0 {
		t.Fatalf("temp files left: %v", matches)
	}
	if loadHonorCacheAt(filepath.Join(t.TempDir(), "none.json")) != nil {
		t.Fatal("a missing cache must load empty")
	}
}

func TestHonorVerdictsOfOnlyKeepsTheWindow(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	in, old := cutRow(now, time.Hour, "in"), cutRow(now, 40*24*time.Hour, "old")
	in.Honor, old.Honor = execwrap.HonorHonored, execwrap.HonorUnverified
	got := HonorVerdictsOf([]execwrap.Event{in, old}, now.Add(-7*24*time.Hour), now)
	if len(got) != 1 || got[honorRowKey(in)].V != "h" {
		t.Fatalf("verdicts = %+v", got)
	}
}

func TestScopeLabelNamesTheRetainedLog(t *testing.T) {
	events := []telemetry.Event{{Timestamp: "2026-08-03T10:00:00Z"}, {Timestamp: "2026-09-01T10:00:00Z"}}
	cases := []struct {
		scope Scope
		want  string
	}{
		{Scope{Kind: ScopeAll}, "retained log, since 2026-08-03"},
		{Scope{Kind: ScopeDays, Days: 0}, "retained log, since 2026-08-03"},
		{Scope{Kind: ScopeDays, Days: 30}, "last 30 days"},
	}
	for _, tc := range cases {
		if got := Compute(events, nil, tc.scope).Scope.Label(); got != tc.want {
			t.Errorf("%+v label = %q, want %q", tc.scope, got, tc.want)
		}
	}
}

func TestReadNoteNamesWhatWasLost(t *testing.T) {
	if ReadNote(execwrap.ReadStats{}) != "" {
		t.Fatal("a complete read needs no note")
	}
	if got := ReadNote(execwrap.ReadStats{SkippedLines: 2, FailedFiles: 1}); !strings.Contains(got, "2 log line(s) skipped") || !strings.Contains(got, "1 log file(s) unreadable") {
		t.Fatalf("note = %q", got)
	}
}
