// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// writeOnly writes a session-models.json whose only key keeps patterns on
// harness, and points the loaders at it for the test.
func writeOnly(t *testing.T, harness string, patterns []string) {
	t.Helper()
	data, err := json.Marshal(map[string]any{"only": map[string][]string{harness: patterns}})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "session-models.json")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOWNSHIFT_SESSION_MODELS", p)
}

// The user's only.<harness> filter is applied in the shared plan, so on every
// harness a model it leaves out is never written, whatever source listed it.
func TestPlanSession_OnlyFilterKeepsUserModels(t *testing.T) {
	for _, n := range core.AllHarnessCaps() {
		t.Run(n.Harness, func(t *testing.T) {
			small := cat.ModelFor(n.Harness, core.TierSmall).ID
			current := cat.ModelFor(n.Harness, core.TierFrontier).ID
			if small == "" || current == "" || small == current {
				t.Skipf("catalog has no small and frontier pair for %s", n.Harness)
			}
			session := core.KnownSession([]string{small, current})
			fd := downDecision(n.Harness, current)
			free := fd.PlanSession(n.Caps, cat, session, current)
			if !free.RewriteModel || free.Model.ID != small {
				t.Skipf("%s does not move this task to %s without a filter", n.Harness, small)
			}

			writeOnly(t, n.Harness, []string{current})
			d := downDecision(n.Harness, current)
			plan := d.PlanSession(n.Caps, cat, session, current)
			if plan.RewriteModel && plan.Model.ID == small {
				t.Fatalf("wrote %q, which only.%s leaves out", small, n.Harness)
			}

			writeOnly(t, n.Harness, []string{small[:len(small)-1] + "*", current})
			pd := downDecision(n.Harness, current)
			plan = pd.PlanSession(n.Caps, cat, session, current)
			if !plan.RewriteModel || plan.Model.ID != small {
				t.Fatalf("a pattern matching %q must keep it, got %+v", small, plan)
			}
		})
	}
}

// An only list that matches nothing the session offers holds the spawn.
func TestPlanSession_OnlyFilterWithNoMatchHolds(t *testing.T) {
	current := cat.ModelFor("codex", core.TierFrontier).ID
	small := cat.ModelFor("codex", core.TierSmall).ID
	writeOnly(t, "codex", []string{"not-offered-*"})
	d := downDecision("codex", current)
	plan := d.PlanSession(core.CodexCaps, cat, core.KnownSession([]string{small, current}), current)
	if plan.RewriteModel {
		t.Fatalf("no kept model must hold, got %+v", plan)
	}
}

// Another harness's only list does not touch this one.
func TestPlanSession_OnlyFilterIsPerHarness(t *testing.T) {
	current := cat.ModelFor("codex", core.TierFrontier).ID
	small := cat.ModelFor("codex", core.TierSmall).ID
	writeOnly(t, "cursor", []string{"nothing"})
	cd := downDecision("codex", current)
	plan := cd.PlanSession(core.CodexCaps, cat, core.KnownSession([]string{small, current}), current)
	if !plan.RewriteModel || plan.Model.ID != small {
		t.Fatalf("cursor's filter must not change codex, got %+v", plan)
	}
}

// downDecision is a confident move of the spawn from current to the small tier.
func downDecision(harness, current string) *core.Decision {
	return &core.Decision{
		Harness:   harness,
		Verdict:   core.VerdictDownshift,
		Confident: true,
		Tier:      core.TierSmall,
		Model:     core.Model{ID: current, Harness: harness},
		Baseline: core.Baseline{
			RequestedID:  current,
			CurrentModel: core.Model{ID: current, Harness: harness},
		},
	}
}
