// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package hookutil_test

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookutil"
)

// effortStub is a resolver whose models declare their allowed efforts.
type effortStub struct{ efforts map[string][]string }

func (effortStub) ModelFor(h string, t core.Tier) core.Model    { return core.Model{} }
func (effortStub) LookupByID(h, id string) (core.Model, bool)   { return core.Model{}, false }
func (effortStub) EffortFor(h, id string, e core.Effort) string { return e.String() }
func (effortStub) IsExplicitOnly(h, id string) bool             { return false }
func (s effortStub) AllowedEfforts(h, id string) []string       { return s.efforts[id] }

func TestChooseEffort(t *testing.T) {
	res := effortStub{efforts: map[string][]string{
		"full":     {"low", "medium", "high", "xhigh", "max"},
		"no-xhigh": {"low", "medium", "high"},
		"only-max": {"max"},
	}}
	claude := core.HarnessCapabilities{CanApplyEffort: true}
	codex := core.HarnessCapabilities{CanApplyEffort: true, EffortByTier: true}
	apply := core.RewritePlan{ApplyEffort: true}
	confident := func(e core.Effort) core.Decision {
		return core.Decision{Harness: "h", Effort: e, Confident: true}
	}
	tests := []struct {
		name      string
		caps      core.HarnessCapabilities
		plan      core.RewritePlan
		d         core.Decision
		model     string
		requested string
		rewritten bool
		want      hookutil.EffortChoice
		wantFinal string
		wantClamp bool
	}{
		{"requested high, model runs it: untouched", claude, apply, confident(core.EffortLow), "full", "high", false, hookutil.EffortChoice{}, "high", false},
		{"requested xhigh, rewrite to a model without xhigh: clamped", claude, apply, confident(core.EffortLow), "no-xhigh", "xhigh", true, hookutil.EffortChoice{Value: "high", Write: true}, "high", true},
		{"requested low, decision says high: never raised", claude, apply, confident(core.EffortHigh), "full", "low", true, hookutil.EffortChoice{}, "low", false},
		{"requested high, decision says low: never lowered by tier", claude, apply, confident(core.EffortLow), "full", "high", true, hookutil.EffortChoice{}, "high", false},
		{"inherit on a no-default harness: nothing written", claude, apply, confident(core.EffortLow), "full", "inherit", true, hookutil.EffortChoice{}, "inherit", false},
		{"no level at or below the request: untouched", claude, apply, confident(core.EffortLow), "only-max", "high", true, hookutil.EffortChoice{}, "high", false},
		{"plan does not apply effort: nothing written", claude, core.RewritePlan{}, confident(core.EffortLow), "no-xhigh", "xhigh", true, hookutil.EffortChoice{}, "xhigh", false},
		{"tier harness, nothing requested: tier default (unchanged)", codex, apply, confident(core.EffortLow), "full", "", true, hookutil.EffortChoice{Value: "low", Write: true}, "low", false},
		{"tier harness, requested high, decision low: tier lowers it (unchanged)", codex, apply, confident(core.EffortLow), "full", "high", true, hookutil.EffortChoice{Value: "low", Write: true}, "low", false},
		{"tier harness, requested low, decision high: never raised", codex, apply, confident(core.EffortHigh), "full", "low", true, hookutil.EffortChoice{}, "low", false},
		{"tier harness, held decision: nothing written", codex, apply, core.Decision{Harness: "h", Effort: core.EffortLow, Checked: true, Verdict: core.VerdictDownshift, SafeVerdict: core.VerdictOK}, "full", "", true, hookutil.EffortChoice{}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := tt.d
			got := hookutil.ChooseEffort(tt.caps, tt.plan, &d, res, tt.model, tt.requested, tt.rewritten)
			if got != tt.want {
				t.Errorf("choice = %+v, want %+v", got, tt.want)
			}
			if d.FinalEffort != tt.wantFinal {
				t.Errorf("FinalEffort = %q, want %q", d.FinalEffort, tt.wantFinal)
			}
			clamped := len(d.Corrections) > 0 && d.Corrections[len(d.Corrections)-1] == core.RuleEffortUnsupported
			if clamped != tt.wantClamp {
				t.Errorf("effort_unsupported correction = %v, want %v (%v)", clamped, tt.wantClamp, d.Corrections)
			}
		})
	}
}
