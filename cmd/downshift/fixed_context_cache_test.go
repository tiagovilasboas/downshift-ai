// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// reportToolSteps runs the report's context-log read and Next steps facts once,
// with the given budget, and saves the per-log cache like runReport.
func reportToolSteps(t *testing.T, home string, budget time.Duration) accounting.NextStepsPlan {
	t.Helper()
	old := reportFixedContextBudget
	reportFixedContextBudget = budget
	t.Cleanup(func() { reportFixedContextBudget = old })
	now := time.Now()
	cache := newFixedSessionCache()
	var in accounting.NextStepsInput
	addFixedContextFacts(&in, home, func(h core.NamedCaps) fixedSessions { return cache.collect(h, home, 30, now) })
	cache.disk.save(now)
	return accounting.RankNextSteps(in)
}

// After one complete read, reports whose budget reads no log at all give the
// same steps: unchanged logs come from the per-log cache, which holds no path.
func TestNextStepsStableWhenTheBudgetRunsOut(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	seedUnusedSessions(t, home, 12)

	if cold := reportToolSteps(t, home, 0); len(cold.Steps) != 0 || !cold.Partial {
		t.Fatalf("with no cache and no budget nothing can be judged: %+v", cold)
	}
	full := reportToolSteps(t, home, time.Minute)
	if len(full.Steps) == 0 || full.Partial {
		t.Fatalf("a complete read must give the unused-tools step: %+v", full)
	}
	for run := 0; run < 2; run++ {
		got := reportToolSteps(t, home, 0)
		if !reflect.DeepEqual(got, full) {
			t.Fatalf("run %d with no budget = %+v, want %+v", run, got, full)
		}
	}

	path, err := fixedContextCachePath()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, leak := range []string{home, ".jsonl", "projects"} {
		if strings.Contains(string(raw), leak) || strings.Contains(string(raw), strings.ReplaceAll(leak, `\`, `\\`)) {
			t.Errorf("cache holds %q", leak)
		}
	}
}

// A changed log (new size) is read again, not served stale from the cache.
func TestFixedContextCacheMissesAChangedLog(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	home := t.TempDir()
	seedUnusedSessions(t, home, 1)
	reportToolSteps(t, home, time.Minute)
	writeToolSession(t, filepath.Join(home, ".claude", "projects", "p", "s0.jsonl"), []string{"Bash", "WebFetch"})
	cache := newFixedSessionCache()
	h, _ := core.CapsFor("claude-code")
	r := cache.collect(core.NamedCaps{Harness: "claude-code", Caps: h}, home, 30, time.Now())
	if r.fresh != 1 || r.cached != 0 {
		t.Errorf("fresh %d cached %d, want the changed log read again", r.fresh, r.cached)
	}
}
