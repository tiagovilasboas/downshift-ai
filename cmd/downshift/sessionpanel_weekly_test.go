// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"maps"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/quota"
)

func TestWeeklyUsed(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path, err := quota.Path()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if got := weeklyUsed(now); got != nil {
		t.Fatalf("no data = %v, want nil", got)
	}
	used, short := 41.5, 90.0
	store := func(harness string, reset time.Time, ids ...string) {
		t.Helper()
		s := quota.Snapshot{Version: 1, Harness: harness, Source: "operator-normalized", ObservedAt: now, ExpiresAt: now.Add(time.Minute)}
		for i, id := range ids {
			v := &used
			if i > 0 {
				v = &short
			}
			s.Windows = append(s.Windows, quota.Window{ID: id, Scope: "harness", UsedPercent: v, ResetsAt: reset})
		}
		if err := quota.Store(path, s); err != nil {
			t.Fatal(err)
		}
	}
	store("claude-code", now.Add(time.Hour), "seven_day", "five_hour")
	store("codex", now.Add(time.Hour), "codex/secondary", "codex/primary")
	want := map[string]float64{"claude-code": used, "codex": used}
	if got := weeklyUsed(now); !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := weeklyUsed(now.Add(2 * time.Hour)); got != nil {
		t.Errorf("after the reset = %v, want nil", got)
	}
}
