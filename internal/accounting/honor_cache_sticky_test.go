// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// A final verdict (honored, not found) is sticky: a later check that could not
// read the transcript, or reached another verdict, never replaces it. A cached
// unverified or no-transcript verdict takes whatever the later check found.
func TestSaveHonorCacheKeepsFinalVerdicts(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	h, n, u, nt := execwrap.HonorHonored, execwrap.HonorNotFound, execwrap.HonorUnverified, execwrap.HonorNoTranscript
	cases := []struct{ cached, fresh, want string }{
		{h, nt, "h"}, {h, u, "h"}, {n, nt, "n"}, {n, u, "n"},
		{h, n, "h"}, // first final verdict wins...
		{n, h, "h"}, // ...except honored, which is direct proof
		{u, h, "h"}, {u, n, "n"}, {nt, h, "h"}, {nt, n, "n"}, {u, nt, "t"}, {nt, u, "u"},
		{"", h, "h"}, {"", nt, "t"},
	}
	for _, c := range cases {
		t.Run(c.cached+"_then_"+c.fresh, func(t *testing.T) {
			row := cutRow(now, time.Hour, "k")
			path := filepath.Join(t.TempDir(), HonorCacheFile)
			if c.cached != "" {
				row.Honor = c.cached
				if err := saveHonorCacheAt(path, HonorVerdictsOf([]execwrap.Event{row}, time.Time{}, now), []execwrap.Event{row}); err != nil {
					t.Fatal(err)
				}
			}
			row.Honor = c.fresh
			if err := saveHonorCacheAt(path, HonorVerdictsOf([]execwrap.Event{row}, time.Time{}, now.Add(time.Hour)), []execwrap.Event{row}); err != nil {
				t.Fatal(err)
			}
			if got := loadHonorCacheAt(path)[honorRowKey(row)].V; got != c.want {
				t.Errorf("cached %q then %q: verdict %q, want %q", c.cached, c.fresh, got, c.want)
			}
		})
	}
}

// The report keeps a cached final verdict over any fresh one (the first final
// verdict wins, as in the cache), and a fresh verdict stands where the cache
// has no final one.
func TestKeepFinalVerdicts(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	a, b, c := cutRow(now, time.Hour, "a"), cutRow(now, 2*time.Hour, "b"), cutRow(now, 3*time.Hour, "c")
	a.Honor, b.Honor = execwrap.HonorHonored, execwrap.HonorNotFound
	cache := HonorVerdictsOf([]execwrap.Event{a, b}, time.Time{}, now)
	a.Honor, b.Honor, c.Honor = execwrap.HonorNoTranscript, execwrap.HonorHonored, execwrap.HonorUnverified
	got := KeepFinalVerdicts([]execwrap.Event{a, b, c}, cache)
	// b: a fresh honored replaces a cached not found (mergeVerdict).
	if got[0].Honor != execwrap.HonorHonored || got[1].Honor != execwrap.HonorHonored || got[2].Honor != execwrap.HonorUnverified {
		t.Fatalf("verdicts = %q %q %q", got[0].Honor, got[1].Honor, got[2].Honor)
	}
	if a.Honor != execwrap.HonorNoTranscript {
		t.Fatal("input changed")
	}
}

// The date every surface prints is the time the verdict was computed: a final
// verdict the report kept from an earlier check keeps that check's time, and
// only a verdict the report really recomputed carries the report's time.
func TestMergedHonorStateDate(t *testing.T) {
	old := time.Date(2026, 12, 10, 10, 19, 0, 0, time.UTC)
	now := time.Date(2026, 12, 12, 10, 46, 0, 0, time.UTC)
	h, u, nt := execwrap.HonorHonored, execwrap.HonorUnverified, execwrap.HonorNoTranscript
	cases := []struct {
		name          string
		cached, fresh string
		wantAt        time.Time
	}{
		{"reuses a final verdict", h, nt, old},
		{"final verdict stands over another", h, u, old},
		{"recomputes an unverified one", u, h, now},
		{"first check", "", h, now},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row := cutRow(now, time.Hour, "k")
			cache := HonorVerdictCache{}
			if c.cached != "" {
				row.Honor = c.cached
				cache = HonorVerdictsOf([]execwrap.Event{row}, time.Time{}, old)
			}
			row.Honor = c.fresh
			rows := []execwrap.Event{row}
			merged := mergeHonorCache(cache, HonorVerdictsOf(rows, time.Time{}, now), rows)
			// The report shows the verdict the cache keeps; the fast surfaces read it back.
			rows = KeepFinalVerdicts(rows, cache)
			report := HonorStateOf(rows, merged)
			_, fast := ApplyCachedHonor([]execwrap.Event{cutRow(now, time.Hour, "k")}, merged, Scope{}, now)
			if !report.At.Equal(c.wantAt) || !fast.At.Equal(c.wantAt) {
				t.Errorf("report At %v, fast At %v, want %v", report.At, fast.At, c.wantAt)
			}
		})
	}
}
