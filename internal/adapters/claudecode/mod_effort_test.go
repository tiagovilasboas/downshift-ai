// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode_test

import (
	"encoding/json"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/core/decidertest"
)

// Owner rule 2026-12-09: with no requested effort the child inherits the
// session's. Neither entry picks an effort by tier.
func TestHandle_NoRequestedEffort_WritesNoEffort(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierSmall))
	for _, entry := range []string{"", "mod"} {
		ev := claudecode.Event{
			ToolName:  "Task",
			Model:     catID(core.TierFrontier),
			Entry:     entry,
			ToolInput: json.RawMessage(`{"prompt": "fix a typo in the readme"}`),
		}
		out, _, d := claudecode.Handle(withCatalogSession(ev), cat)
		m := decodeUpdated(t, out)
		if m == nil {
			t.Fatalf("entry %q: expected a model rewrite", entry)
		}
		for _, key := range []string{"effort", "reasoning_effort"} {
			if v, ok := m[key]; ok {
				t.Errorf("entry %q: %s = %v, want no effort written", entry, key, v)
			}
		}
		if d.FinalEffort != "inherit" {
			t.Errorf("entry %q: FinalEffort = %q, want inherit", entry, d.FinalEffort)
		}
	}
}

// A requested effort the target model runs is left as the orchestrator set
// it, even when the decision's tier would say lower; siblings survive.
func TestHandle_RequestedEffortKeptOnRewrite(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierSmall))
	ev := claudecode.Event{
		ToolName:  "Task",
		Model:     catID(core.TierFrontier),
		ToolInput: json.RawMessage(`{"prompt": "fix a typo in the readme", "description": "d", "subagent_type": "general-purpose", "run_in_background": true, "effort": "high"}`),
	}
	out, _, d := claudecode.Handle(withCatalogSession(ev), cat)
	m := decodeUpdated(t, out)
	if m == nil {
		t.Fatal("expected a model rewrite")
	}
	want := map[string]any{"prompt": "fix a typo in the readme", "description": "d", "subagent_type": "general-purpose", "run_in_background": true, "effort": "high", "model": nativeOf(core.TierSmall)}
	if len(m) != len(want) {
		t.Fatalf("updatedInput = %v, want %v", m, want)
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %v, want %v", k, m[k], v)
		}
	}
	if d.FinalEffort != "high" {
		t.Errorf("FinalEffort = %q, want high", d.FinalEffort)
	}
}

// noXHighCatalog is the embedded catalog with every model limited to
// low/medium/high, so a requested xhigh must be lowered on the target.
type noXHighCatalog struct{ *catalog.Catalog }

func (noXHighCatalog) AllowedEfforts(_, _ string) []string { return []string{"low", "medium", "high"} }

// The settings entry writes a lowered effort under `effort`, never under
// `reasoning_effort` (ignored there, probe 2026-12-09); the mod entry writes both.
func TestHandle_RequestedEffortClampedToTarget(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierSmall))
	for _, entry := range []string{"", "mod"} {
		ev := claudecode.Event{
			ToolName:  "Task",
			Model:     catID(core.TierFrontier),
			Entry:     entry,
			ToolInput: json.RawMessage(`{"prompt": "fix a typo in the readme", "effort": "xhigh"}`),
		}
		out, _, d := claudecode.Handle(withCatalogSession(ev), noXHighCatalog{cat})
		m := decodeUpdated(t, out)
		if m == nil || m["effort"] != "high" {
			t.Fatalf("entry %q: updatedInput = %v, want effort high", entry, m)
		}
		_, hasMod := m["reasoning_effort"]
		if hasMod != (entry == "mod") {
			t.Errorf("entry %q: reasoning_effort present = %v", entry, hasMod)
		}
		if d.FinalEffort != "high" {
			t.Errorf("entry %q: FinalEffort = %q, want high", entry, d.FinalEffort)
		}
	}
}

func TestHandle_ModEntry_NoEffortWhenHeld(t *testing.T) {
	midID := catID(core.TierMid)
	ev := claudecode.Event{
		ToolName:  "Task",
		Model:     midID,
		Entry:     "mod",
		ToolInput: json.RawMessage(`{"prompt": "look into why the build is slow"}`),
	}
	out, _, d := claudecode.Handle(withCatalogSession(ev), cat)
	if d.Checked && d.SafeVerdict != d.Verdict {
		m := decodeUpdated(t, out)
		if m != nil {
			if _, ok := m["reasoning_effort"]; ok {
				t.Fatalf("held decision must not emit reasoning_effort, input=%v", m)
			}
		}
	}
}
