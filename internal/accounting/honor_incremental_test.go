// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

func TestIncrementalHonor(t *testing.T) {
	now := time.Date(2026, 12, 27, 18, 0, 0, 0, time.UTC)
	lastFull := now.Add(-2 * time.Hour)
	row := func(use string, age time.Duration) execwrap.Event {
		return execwrap.Event{TS: now.Add(-age).Format(time.RFC3339), Entry: entryPostToolUse, Harness: "h", ToolUse: use, Compacted: true, EmittedBytes: 10}
	}
	oldHonored, oldLost, recent := row("a", 48*time.Hour), row("b", 48*time.Hour), row("c", time.Hour)
	outside := row("d", 40*24*time.Hour)
	cache := HonorVerdictCache{honorRowKey(oldHonored): {V: "h"}, honorRowKey(oldLost): {V: "n"}}
	mark := HonorFull{At: lastFull.Unix(), Days: 30, Roots: "r"}
	const H, N, U = execwrap.HonorHonored, execwrap.HonorNotFound, execwrap.HonorUnverified

	for name, c := range map[string]struct {
		rows  []execwrap.Event
		mark  HonorFull
		roots string
		days  int
		got   []string // what a partial read answers
		want  []string // nil: only a full read may answer
		reads int
	}{
		"nothing new reads nothing":        {rows: []execwrap.Event{oldHonored, oldLost, outside}, mark: mark, roots: "r", days: 30, want: []string{H, N, U}},
		"old rows keep the cached verdict": {rows: []execwrap.Event{oldHonored, oldLost, recent}, mark: mark, roots: "r", days: 7, got: []string{N, U, H}, want: []string{H, N, H}, reads: 1},
		"honored is proof for an old row":  {rows: []execwrap.Event{oldLost, recent}, mark: mark, roots: "r", days: 30, got: []string{H, N}, want: []string{H, N}, reads: 1},
		"changed files unreadable":         {rows: []execwrap.Event{oldHonored, recent}, mark: mark, roots: "r", days: 30, reads: 2},
		"old row never checked":            {rows: []execwrap.Event{row("x", 48*time.Hour)}, mark: mark, roots: "r", days: 30, reads: 1},
		"another transcript directory":     {rows: []execwrap.Event{oldHonored}, mark: mark, roots: "other", days: 30, reads: 1},
		"a longer window":                  {rows: []execwrap.Event{oldHonored}, mark: mark, roots: "r", days: 0, reads: 1},
		"a day later":                      {rows: []execwrap.Event{oldHonored}, mark: HonorFull{At: now.Add(-25 * time.Hour).Unix(), Days: 30, Roots: "r"}, roots: "r", days: 30, reads: 1},
		"never read in full":               {rows: []execwrap.Event{oldHonored}, roots: "r", days: 30, reads: 1},
	} {
		t.Run(name, func(t *testing.T) {
			full := []string{"full"}
			reads := 0
			read := func(_ string, _ []execwrap.Event, since time.Time) []string {
				reads++
				if since.IsZero() {
					return full
				}
				if !since.Before(lastFull) {
					t.Errorf("partial read from %v, want some overlap before %v", since, lastFull)
				}
				return c.got
			}
			want := c.want
			if want == nil {
				want = full
			}
			got := IncrementalHonor(read, cache, map[string]HonorFull{"h": c.mark}, func(string) string { return c.roots }, c.days, now)("h", c.rows)
			if !slices.Equal(got, want) || reads != c.reads {
				t.Errorf("got %v in %d reads, want %v in %d", got, reads, want, c.reads)
			}
		})
	}
}

// Saving verdicts keeps the mark of the last full read, and the mark keeps the
// verdicts.
func TestHonorFullSurvivesASave(t *testing.T) {
	path := filepath.Join(t.TempDir(), HonorCacheFile)
	ev := execwrap.Event{TS: "2026-12-27T10:00:00Z", Entry: entryPostToolUse, Harness: "h", ToolUse: "a", Compacted: true, Honor: execwrap.HonorHonored}
	mark := HonorFull{At: 5, Days: 30, Roots: "r"}
	if err := writeHonorCacheFile(path, honorCacheFile{Full: map[string]HonorFull{"h": mark}}); err != nil {
		t.Fatal(err)
	}
	evs := []execwrap.Event{ev}
	if err := saveHonorCacheAt(path, HonorVerdictsOf(evs, time.Time{}, time.Unix(9, 0)), evs); err != nil {
		t.Fatal(err)
	}
	if f := readHonorCacheFile(path); f.Full["h"] != mark || len(f.Rows) != 1 {
		t.Errorf("cache after save = %+v", f)
	}
}
