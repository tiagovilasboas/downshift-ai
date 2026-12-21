// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quotamodel

import (
	"testing"
	"time"
)

func number(v float64) *float64 { return &v }

func fixture(now time.Time) Snapshot {
	return Snapshot{Version: 1, Harness: "codex", Source: "codex-transcript", ObservedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute), Windows: []Window{{ID: "shared", Scope: "harness", UsedPercent: number(40), ResetsAt: now.Add(time.Hour)}}}
}

func TestEvidenceStatesAndHarnessIsolation(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		name           string
		change         func(*Snapshot)
		harness, model string
		want           Status
	}{
		{"shared budget applies without inventing per-model amounts", func(*Snapshot) {}, "codex", "unknown-model", Available},
		{"wrong harness", func(*Snapshot) {}, "cursor", "unknown-model", Unknown},
		{"exhausted", func(s *Snapshot) { s.Windows[0].UsedPercent = number(100) }, "codex", "m", Exhausted},
		{"missing percentage", func(s *Snapshot) { s.Windows[0].UsedPercent = nil }, "codex", "m", Unknown},
		{"future observation", func(s *Snapshot) { s.ObservedAt = now.Add(time.Second) }, "codex", "m", Unknown},
		{"expired snapshot", func(s *Snapshot) { s.ExpiresAt = now }, "codex", "m", Stale},
		{"reset reached", func(s *Snapshot) { s.Windows[0].ResetsAt = now }, "codex", "m", Stale},
		{"missing reset", func(s *Snapshot) { s.Windows[0].ResetsAt = time.Time{} }, "codex", "m", Unknown},
		{"invalid percentage", func(s *Snapshot) { s.Windows[0].UsedPercent = number(101) }, "codex", "m", Unknown},
		{"unbounded TTL", func(s *Snapshot) { s.ExpiresAt = s.ObservedAt.Add(24 * time.Hour) }, "codex", "m", Unknown},
		{"model pool exact", func(s *Snapshot) { s.Windows[0].Scope = "models"; s.Windows[0].ModelIDs = []string{"m"} }, "codex", "m", Available},
		{"model pool cannot leak", func(s *Snapshot) { s.Windows[0].Scope = "models"; s.Windows[0].ModelIDs = []string{"m"} }, "codex", "m-new-version", Unknown},
		{"secondary exhausted vetoes primary", func(s *Snapshot) {
			s.Windows = append(s.Windows, Window{ID: "secondary", Scope: "harness", UsedPercent: number(100), ResetsAt: now.Add(time.Hour)})
		}, "codex", "m", Exhausted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := fixture(now)
			tc.change(&s)
			if got := s.Evaluate(tc.harness, tc.model, now); got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

func TestAbandonedBoundary(t *testing.T) {
	now := time.Now().UTC()
	s := Snapshot{Version: 1, Harness: "h", Source: "operator-normalized", ObservedAt: now.Add(-time.Hour - time.Minute), ExpiresAt: now.Add(-time.Hour)}
	if s.Abandoned(now) {
		t.Fatal("exactly one hour after expiry must still hold")
	}
	if !s.Abandoned(now.Add(time.Nanosecond)) {
		t.Fatal("past one hour after expiry must be abandoned")
	}
	if (Snapshot{Version: 1, Harness: "h", Source: "bogus"}).Abandoned(now) {
		t.Fatal("malformed snapshot must never be abandoned")
	}
}

func TestStaleAfterObserved(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		name string
		age  time.Duration
		want bool
	}{
		{"fresh", time.Minute, false},
		{"exactly at the limit", MaxTTL, false},
		{"just past the limit", MaxTTL + time.Second, true},
		{"nine days", 9 * 24 * time.Hour, true},
		{"observed in the future", -time.Minute, false},
	} {
		s := Snapshot{ObservedAt: now.Add(-tc.age)}
		if got := s.StaleAfterObserved(now); got != tc.want {
			t.Errorf("%s: StaleAfterObserved = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSourceNameKeepsKnownProvenance(t *testing.T) {
	if SourceName("cursor-usage") != "cursor-usage" || SourceName("invented") != "" {
		t.Fatal("source vocabulary changed")
	}
}

func TestEvaluateEmptyModelAggregatesModelScopedWindows(t *testing.T) {
	now := time.Now().UTC()
	base := func(ws ...Window) Snapshot {
		return Snapshot{
			Version:    1,
			Harness:    "antigravity",
			Source:     "antigravity-usage",
			ObservedAt: now.Add(-time.Minute),
			ExpiresAt:  now.Add(time.Minute),
			Windows:    ws,
		}
	}

	sAvail := base(
		Window{ID: "gemini-5h", Scope: "models", ModelIDs: []string{"gemini-a"}, UsedPercent: number(20), ResetsAt: now.Add(time.Hour)},
		Window{ID: "3p-5h", Scope: "models", ModelIDs: []string{"claude-a"}, UsedPercent: number(0), ResetsAt: now.Add(time.Hour)},
	)
	if got := sAvail.Evaluate("antigravity", "", now); got != Available {
		t.Fatalf("empty model with healthy model pools = %s, want %s", got, Available)
	}
	if got := sAvail.Evaluate("antigravity", "unlisted", now); got != Unknown {
		t.Fatalf("targeted unlisted model = %s, want %s", got, Unknown)
	}

	sExhausted := base(
		Window{ID: "gemini-5h", Scope: "models", ModelIDs: []string{"gemini-a"}, UsedPercent: number(20), ResetsAt: now.Add(time.Hour)},
		Window{ID: "3p-5h", Scope: "models", ModelIDs: []string{"claude-a"}, UsedPercent: number(100), ResetsAt: now.Add(time.Hour)},
	)
	if got := sExhausted.Evaluate("antigravity", "", now); got != Exhausted {
		t.Fatalf("empty model with exhausted pool = %s, want %s", got, Exhausted)
	}
	if got := sExhausted.Evaluate("antigravity", "gemini-a", now); got != Available {
		t.Fatalf("targeted gemini-a = %s, want %s", got, Available)
	}

	sStale := base(
		Window{ID: "gemini-5h", Scope: "models", ModelIDs: []string{"gemini-a"}, UsedPercent: number(20), ResetsAt: now},
	)
	if got := sStale.Evaluate("antigravity", "", now); got != Stale {
		t.Fatalf("empty model with elapsed reset = %s, want %s", got, Stale)
	}

	sUnknown := base(
		Window{ID: "gemini-5h", Scope: "models", ModelIDs: []string{"gemini-a"}, UsedPercent: number(20), ResetsAt: now.Add(time.Hour)},
		Window{ID: "3p-5h", Scope: "models", ModelIDs: []string{"claude-a"}, UsedPercent: number(50)},
	)
	if got := sUnknown.Evaluate("antigravity", "", now); got != Unknown {
		t.Fatalf("empty model with unknown window = %s, want %s", got, Unknown)
	}

	sMixed := Snapshot{
		Version:    1,
		Harness:    "codex",
		Source:     "codex-usage",
		ObservedAt: now.Add(-time.Minute),
		ExpiresAt:  now.Add(time.Minute),
		Windows: []Window{
			{ID: "codex/primary", Scope: "harness", UsedPercent: number(20), ResetsAt: now.Add(time.Hour)},
			{ID: "model/primary", Scope: "models", ModelIDs: []string{"exact-model"}, UsedPercent: number(100), ResetsAt: now.Add(time.Hour)},
		},
	}
	if got := sMixed.Evaluate("codex", "", now); got != Available {
		t.Fatalf("empty model with harness window = %s, want %s", got, Available)
	}
	if got := sMixed.Evaluate("codex", "exact-model", now); got != Exhausted {
		t.Fatalf("targeted exact-model = %s, want %s", got, Exhausted)
	}
}

func TestWindowModelPrefixesBoundaryAndValidation(t *testing.T) {
	now := time.Now().UTC()
	snap := func(w Window) Snapshot {
		return Snapshot{
			Version:    1,
			Harness:    "antigravity",
			Source:     "antigravity-usage",
			ObservedAt: now.Add(-time.Minute),
			ExpiresAt:  now.Add(time.Minute),
			Windows:    []Window{w},
		}
	}

	s := snap(Window{ID: "gemini-5h", Scope: "models", ModelPrefixes: []string{"gemini-"}, UsedPercent: number(20), ResetsAt: now.Add(time.Hour)})
	for _, m := range []string{"gemini-5-neon", "Gemini-Pro-Orchestrator-Neon", "gemini"} {
		if got := s.Evaluate("antigravity", m, now); got != Available {
			t.Errorf("Evaluate(%q) = %s, want %s", m, got, Available)
		}
	}
	for _, m := range []string{"geminix", "claude-sonnet-5-6"} {
		if got := s.Evaluate("antigravity", m, now); got != Unknown {
			t.Errorf("Evaluate(%q) = %s, want %s", m, got, Unknown)
		}
	}

	harnessWithPrefixes := snap(Window{ID: "h", Scope: "harness", ModelPrefixes: []string{"gemini-"}, UsedPercent: number(20), ResetsAt: now.Add(time.Hour)})
	if err := harnessWithPrefixes.Validate(); err == nil {
		t.Fatal("harness-scoped window with ModelPrefixes passed Validate")
	}
}
