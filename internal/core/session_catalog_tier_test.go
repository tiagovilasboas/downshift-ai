// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core_test

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/core/decidertest"
	"github.com/tiagovilasboas/downshift-ai/internal/quotamodel"
)

const (
	tHaiku  = "claude-haiku-4-5"  // catalog: small (native 'haiku' alias)
	tHaiku5 = "claude-haiku-5-5"  // catalog: small, but no native name: never written
	tSonnet = "claude-sonnet-5-5" // catalog: mid
	tOpus   = "claude-opus-5-5"   // catalog: frontier
	tFable  = "claude-fable-5-1"  // catalog: frontier
)

// A confident MEDIUM task on an opus parent must land on the mid-tier model
// whenever the catalog says one is mid, wherever it sits in the list.
func TestPlanForSession_MidTaskPicksCatalogMidNotListPosition(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierMid))
	d := core.Route("implement the feature flag integration in the billing module", "claude-code", tOpus, cat)
	// The state the cases below need: a checked mid-tier downshift from the opus
	// parent. The stub sets the tier, so this confirms the stub reached the
	// decision with that baseline.
	if d.Tier != core.TierMid || d.Verdict != core.VerdictDownshift || !d.Checked || d.Baseline.CurrentModel.ID != tOpus {
		t.Fatalf("precondition: tier=%s verdict=%s checked=%v baseline=%q, want a checked mid downshift from %s", d.Tier, d.Verdict, d.Checked, d.Baseline.CurrentModel.ID, tOpus)
	}
	cases := []struct {
		name    string
		session []string
		want    string
	}{
		{"four models with fable", []string{tHaiku, tSonnet, tOpus, tFable}, tSonnet},
		{"two models haiku+opus", []string{tHaiku, tOpus}, tOpus},
		{"two models sonnet+opus", []string{tSonnet, tOpus}, tSonnet},
		{"sonnet only", []string{tSonnet}, tSonnet},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan := d.PlanForSession(core.ClaudeCodeCaps, cat, core.KnownSession(tc.session))
			if plan.Model.ID != tc.want {
				t.Fatalf("got %q, want %q", plan.Model.ID, tc.want)
			}
		})
	}
}

// selector drives the downshift path with a hand-built decision so every tier
// is reachable without depending on the classifier.
func selectorPlan(harness string, caps core.HarnessCapabilities, tier core.Tier, s core.SessionList) core.RewritePlan {
	d := core.Decision{Harness: harness, Tier: tier, Verdict: core.VerdictDownshift}
	return d.PlanForSession(caps, cat, s)
}

func TestSessionSelect_ByCatalogTier(t *testing.T) {
	cases := []struct {
		name    string
		tier    core.Tier
		session []string
		want    string // "" means no rewrite
	}{
		{"small, four models", core.TierSmall, []string{tHaiku5, tSonnet, tOpus, tFable}, tHaiku5},
		// The selector picks the lowest tier at or above the floor, regardless
		// of list order (KiroCrew may list opus before haiku).
		{"small, opus+haiku order: picks lowest tier at or above floor", core.TierSmall, []string{tOpus, tHaiku5}, tHaiku5},
		{"mid, four models", core.TierMid, []string{tHaiku, tSonnet, tOpus, tFable}, tSonnet},
		{"mid, haiku+opus", core.TierMid, []string{tHaiku, tOpus}, tOpus},
		{"mid, sonnet+opus", core.TierMid, []string{tSonnet, tOpus}, tSonnet},
		{"mid, sonnet only", core.TierMid, []string{tSonnet}, tSonnet},
		{"frontier, four models", core.TierFrontier, []string{tHaiku, tSonnet, tOpus, tFable}, tOpus},
		{"frontier, sonnet only: hold, never below the floor", core.TierFrontier, []string{tHaiku, tSonnet}, ""},
		{"mid, haiku only: hold, never below the floor", core.TierMid, []string{tHaiku}, ""},
		{"small, haiku 5.5 listed: the newest haiku is written by its native alias", core.TierSmall, []string{tHaiku5, tSonnet}, tHaiku5},
		{"small, only haiku 4.5 listed: hold, it has no native name", core.TierSmall, []string{tHaiku, tSonnet}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan := selectorPlan("claude-code", core.ClaudeCodeCaps, tc.tier, core.KnownSession(tc.session))
			if tc.want == "" {
				if plan.RewriteModel {
					t.Fatalf("rewrite to %q, want hold", plan.Model.ID)
				}
				return
			}
			if !plan.RewriteModel || plan.Model.ID != tc.want {
				t.Fatalf("got %q (rewrite %v), want %q", plan.Model.ID, plan.RewriteModel, tc.want)
			}
		})
	}
}

// Ids the catalog does not know cannot be ranked by tier: the index mapping
// (first / midpoint / last) stays as the fallback. One unknown id is enough.
func TestSessionSelect_UnknownIDsFallBackToIndexMapping(t *testing.T) {
	cases := []struct {
		name    string
		tier    core.Tier
		session []string
		want    string
	}{
		{"all unknown, small", core.TierSmall, []string{"op-a", "op-b", "op-c"}, "op-a"},
		{"all unknown, mid", core.TierMid, []string{"op-a", "op-b", "op-c"}, "op-b"},
		{"all unknown, frontier", core.TierFrontier, []string{"op-a", "op-b", "op-c"}, "op-c"},
		{"mixed known and unknown, mid", core.TierMid, []string{tHaiku, "op-b", tOpus}, "op-b"},
		{"mixed, frontier", core.TierFrontier, []string{tSonnet, "op-b"}, "op-b"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Strict-name harnesses refuse to write ids without a native name, so
			// assert the selection (plan.Model), not the wire rewrite.
			plan := selectorPlan("claude-code", core.ClaudeCodeCaps, tc.tier, core.KnownSession(tc.session))
			if plan.Model.ID != tc.want {
				t.Fatalf("got %q, want %q", plan.Model.ID, tc.want)
			}
		})
	}
}

// An exhausted id never lowers the floor: a mid task with the only mid-or-above
// ids exhausted must not fall to the small model, and an exhausted mid id lets
// the next id at or above mid win.
func TestSessionSelect_ExhaustedDoesNotLowerFloor(t *testing.T) {
	t.Run("exhausted mid skips to next at or above", func(t *testing.T) {
		s := core.KnownSession([]string{tHaiku, tSonnet, tOpus})
		s.Exhausted = []string{tSonnet}
		plan := selectorPlan("claude-code", core.ClaudeCodeCaps, core.TierMid, s)
		if !plan.RewriteModel || plan.Model.ID != tOpus {
			t.Fatalf("got %q (rewrite %v), want %q", plan.Model.ID, plan.RewriteModel, tOpus)
		}
	})
	t.Run("everything at or above exhausted holds", func(t *testing.T) {
		s := core.KnownSession([]string{tHaiku, tSonnet, tOpus})
		s.Exhausted = []string{tSonnet, tOpus}
		plan := selectorPlan("claude-code", core.ClaudeCodeCaps, core.TierMid, s)
		if plan.RewriteModel || plan.Model.ID == tHaiku {
			t.Fatalf("got %q (rewrite %v), want hold", plan.Model.ID, plan.RewriteModel)
		}
	})
	t.Run("exhausted frontier does not make small the floor", func(t *testing.T) {
		s := core.KnownSession([]string{tHaiku, tSonnet, tOpus})
		s.Exhausted = []string{tOpus}
		plan := selectorPlan("claude-code", core.ClaudeCodeCaps, core.TierFrontier, s)
		if plan.RewriteModel {
			t.Fatalf("rewrite to %q, want hold", plan.Model.ID)
		}
	})
}

// explicit_only ids are skipped by ordinary tier selection (cursor catalog).
func TestSessionSelect_ExplicitOnlySkipped(t *testing.T) {
	t.Setenv("DOWNSHIFT_SESSION_MODELS", "")
	const explicit = "claude-fable-5-1-thinking-high"
	if !cat.IsExplicitOnly("cursor", explicit) {
		t.Fatalf("precondition: %s must be explicit_only on cursor", explicit)
	}
	const sonnet = "claude-sonnet-5-5-high"
	s := core.KnownSession([]string{sonnet, explicit})
	if plan := selectorPlan("cursor", core.CursorCaps, core.TierMid, s); plan.Model.ID != sonnet {
		t.Fatalf("mid: got %q, want %q", plan.Model.ID, sonnet)
	}
	if plan := selectorPlan("cursor", core.CursorCaps, core.TierFrontier, s); plan.RewriteModel {
		t.Fatalf("frontier: explicit_only %q must not be chosen automatically", plan.Model.ID)
	}
}

// A downshift must move to a strictly lower tier than the current model. A
// TierMid parent like gemini-4-hydrogen must never swap sideways to another
// TierMid model like claude-sonnet-5-5 when no TierSmall model is usable.
func TestSessionSelect_DownshiftNeverSwapsSidewaysOrUpwards(t *testing.T) {
	t.Run("mid parent without small model holds instead of swapping sideways", func(t *testing.T) {
		s := core.KnownSession([]string{"claude-sonnet-5-5", "gemini-4-hydrogen", "gemini-4-neon"})
		d := core.Decision{
			Harness:   "antigravity",
			Tier:      core.TierSmall,
			Verdict:   core.VerdictDownshift,
			Confident: true,
			Baseline: core.Baseline{
				RequestedID:  "gemini-4-hydrogen",
				CurrentModel: core.Model{ID: "gemini-4-hydrogen", Harness: "antigravity", Tier: core.TierMid},
			},
		}
		plan := d.PlanForSession(core.AntigravityCaps, cat, s)
		if plan.RewriteModel {
			t.Fatalf("sideways downshift rewrote %s to %q (%s), want hold", d.Baseline.RequestedID, plan.Model.ID, plan.Model.Tier)
		}
	})

	t.Run("mid parent with exhausted small model holds instead of swapping sideways", func(t *testing.T) {
		s := core.KnownSession([]string{"flash_lite", "claude-sonnet-5-5", "gemini-4-hydrogen"})
		s.Exhausted = []string{"flash_lite"}
		d := core.Decision{
			Harness:   "antigravity",
			Tier:      core.TierSmall,
			Verdict:   core.VerdictDownshift,
			Confident: true,
			Baseline: core.Baseline{
				RequestedID:  "gemini-4-hydrogen",
				CurrentModel: core.Model{ID: "gemini-4-hydrogen", Harness: "antigravity", Tier: core.TierMid},
			},
		}
		plan := d.PlanForSession(core.AntigravityCaps, cat, s)
		if plan.RewriteModel {
			t.Fatalf("plan = %+v, want hold (no sideways swap to claude-sonnet-5-5)", plan)
		}
	})

	t.Run("mid parent with quota-refused small model holds with creditHeld instead of swapping sideways", func(t *testing.T) {
		now := time.Now()
		full := 100.0
		zero := 0.0
		s := core.KnownSession([]string{"flash_lite", "claude-sonnet-5-5", "gemini-4-hydrogen"}).
			WithUsageQuota("antigravity", &quotamodel.Snapshot{
				Version:    1,
				Harness:    "antigravity",
				Source:     "antigravity-usage",
				ObservedAt: now.Add(-time.Second),
				ExpiresAt:  now.Add(time.Minute),
				Windows: []quotamodel.Window{
					{ID: "gemini-5h", Scope: "models", ModelIDs: []string{"flash_lite", "gemini-4-hydrogen"}, UsedPercent: &full, ResetsAt: now.Add(time.Hour)},
					{ID: "claude-5h", Scope: "models", ModelIDs: []string{"claude-sonnet-5-5"}, UsedPercent: &zero, ResetsAt: now.Add(time.Hour)},
				},
			})
		d := core.Decision{
			Harness:   "antigravity",
			Tier:      core.TierSmall,
			Verdict:   core.VerdictDownshift,
			Confident: true,
			Baseline: core.Baseline{
				RequestedID:  "gemini-4-hydrogen",
				CurrentModel: core.Model{ID: "gemini-4-hydrogen", Harness: "antigravity", Tier: core.TierMid},
			},
		}
		plan := d.PlanForSession(core.AntigravityCaps, cat, s)
		if plan.RewriteModel || !plan.CreditHeld {
			t.Fatalf("plan = %+v, want hold with CreditHeld=true (no sideways swap to claude-sonnet-5-5)", plan)
		}
	})

	t.Run("mid parent with available small model downshifts to small", func(t *testing.T) {
		s := core.KnownSession([]string{"flash_lite", "claude-sonnet-5-5", "gemini-4-hydrogen"})
		d := core.Decision{
			Harness:   "antigravity",
			Tier:      core.TierSmall,
			Verdict:   core.VerdictDownshift,
			Confident: true,
			Baseline: core.Baseline{
				RequestedID:  "gemini-4-hydrogen",
				CurrentModel: core.Model{ID: "gemini-4-hydrogen", Harness: "antigravity", Tier: core.TierMid},
			},
		}
		plan := d.PlanForSession(core.AntigravityCaps, cat, s)
		if !plan.RewriteModel || plan.Model.ID != "flash_lite" {
			t.Fatalf("plan = %+v, want rewrite to flash_lite", plan)
		}
	})

	t.Run("frontier parent with exhausted mid models does not swap sideways to frontier", func(t *testing.T) {
		s := core.KnownSession([]string{"claude-sonnet-5-5", "claude-opus-5-5", "gemini-4-neon"})
		s.Exhausted = []string{"claude-sonnet-5-5"}
		d := core.Decision{
			Harness:   "antigravity",
			Tier:      core.TierMid,
			Verdict:   core.VerdictDownshift,
			Confident: true,
			Baseline: core.Baseline{
				RequestedID:  "gemini-4-neon",
				CurrentModel: core.Model{ID: "gemini-4-neon", Harness: "antigravity", Tier: core.TierFrontier},
			},
		}
		plan := d.PlanForSession(core.AntigravityCaps, cat, s)
		if plan.RewriteModel {
			t.Fatalf("plan = %+v, want hold (no sideways swap to claude-opus-5-5)", plan)
		}
	})

	t.Run("mixed known and unknown session never swaps sideways or upwards on downshift", func(t *testing.T) {
		now := time.Now()
		full := 100.0
		zero := 0.0
		s := core.KnownSession([]string{"unknown-small", "claude-sonnet-5-5", "unknown-mid-parent", "claude-opus-5-5"}).
			WithUsageQuota("antigravity", &quotamodel.Snapshot{
				Version:    1,
				Harness:    "antigravity",
				Source:     "antigravity-usage",
				ObservedAt: now.Add(-time.Second),
				ExpiresAt:  now.Add(time.Minute),
				Windows: []quotamodel.Window{
					{ID: "small-5h", Scope: "models", ModelIDs: []string{"unknown-small", "unknown-mid-parent"}, UsedPercent: &full, ResetsAt: now.Add(time.Hour)},
					{ID: "claude-5h", Scope: "models", ModelIDs: []string{"claude-sonnet-5-5", "claude-opus-5-5"}, UsedPercent: &zero, ResetsAt: now.Add(time.Hour)},
				},
			})
		d := core.Decision{
			Harness:   "antigravity",
			Tier:      core.TierSmall,
			Verdict:   core.VerdictDownshift,
			Confident: true,
			Baseline: core.Baseline{
				RequestedID:  "unknown-mid-parent",
				CurrentModel: core.Model{ID: "unknown-mid-parent", Harness: "antigravity", Tier: core.TierMid},
			},
		}
		plan := d.PlanForSession(core.AntigravityCaps, cat, s)
		if plan.HoldForeign || plan.RewriteModel || !plan.CreditHeld {
			t.Fatalf("plan = %+v, want hold with CreditHeld=true (no sideways/upwards swap to sonnet/opus)", plan)
		}
	})

	t.Run("nil resolver respects baseline current tier ceiling in positional fallback", func(t *testing.T) {
		now := time.Now()
		full := 100.0
		zero := 0.0
		s := core.KnownSession([]string{"op-a", "op-b", "op-c"}).
			WithUsageQuota("claude-code", &quotamodel.Snapshot{
				Version:    1,
				Harness:    "claude-code",
				Source:     "operator-normalized",
				ObservedAt: now.Add(-time.Second),
				ExpiresAt:  now.Add(time.Minute),
				Windows: []quotamodel.Window{
					{ID: "small-5h", Scope: "models", ModelIDs: []string{"op-a"}, UsedPercent: &full, ResetsAt: now.Add(time.Hour)},
					{ID: "rest-5h", Scope: "models", ModelIDs: []string{"op-b", "op-c"}, UsedPercent: &zero, ResetsAt: now.Add(time.Hour)},
				},
			})
		dMid := core.Decision{
			Harness:   "claude-code",
			Tier:      core.TierSmall,
			Verdict:   core.VerdictDownshift,
			Confident: true,
			Baseline: core.Baseline{
				RequestedID:  "op-b",
				CurrentModel: core.Model{ID: "op-b", Harness: "claude-code", Tier: core.TierMid},
			},
		}
		if plan := dMid.PlanForSession(core.ClaudeCodeCaps, nil, s); plan.RewriteModel || !plan.CreditHeld {
			t.Fatalf("mid parent with op-a quota-refused = %+v, want hold with CreditHeld=true", plan)
		}

		sFrontier := core.KnownSession([]string{"op-a", "op-b", "op-c"}).
			WithUsageQuota("claude-code", &quotamodel.Snapshot{
				Version:    1,
				Harness:    "claude-code",
				Source:     "operator-normalized",
				ObservedAt: now.Add(-time.Second),
				ExpiresAt:  now.Add(time.Minute),
				Windows: []quotamodel.Window{
					{ID: "lower-5h", Scope: "models", ModelIDs: []string{"op-a", "op-b"}, UsedPercent: &full, ResetsAt: now.Add(time.Hour)},
					{ID: "top-5h", Scope: "models", ModelIDs: []string{"op-c"}, UsedPercent: &zero, ResetsAt: now.Add(time.Hour)},
				},
			})
		dFrontier := core.Decision{
			Harness:   "claude-code",
			Tier:      core.TierSmall,
			Verdict:   core.VerdictDownshift,
			Confident: true,
			Baseline: core.Baseline{
				RequestedID:  "op-c",
				CurrentModel: core.Model{ID: "op-c", Harness: "claude-code", Tier: core.TierFrontier},
			},
		}
		if plan := dFrontier.PlanForSession(core.ClaudeCodeCaps, nil, sFrontier); plan.RewriteModel || !plan.CreditHeld {
			t.Fatalf("frontier parent with op-a/op-b quota-refused = %+v, want hold with CreditHeld=true", plan)
		}
	})
}
