// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package hookutil

import "github.com/tiagovilasboas/downshift-ai/internal/core"

// effortLevels is the effort vocabulary in EffortRank order.
var effortLevels = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"}

// EffortChoice is the effort a hook writes for one spawn. Write false means
// the hook leaves the effort as the spawn has it.
type EffortChoice struct {
	Value string
	Write bool
}

// ChooseEffort applies the owner rule "respect the orchestrator"
// (2026-12-09) for a spawn whose child will run on modelID. A requested
// effort (a level EffortRank knows) is never raised. Where the harness does
// not declare EffortByTier, it is lowered only to the highest level modelID
// runs, when it cannot run the requested one, and with none requested nothing
// is written: the child inherits the session's. Where it does, the tier's
// effort is written as before, capped at the requested level.
//
// Nothing is written unless plan.ApplyEffort. d gets the correction for an
// unsupported effort and FinalEffort for telemetry.
func ChooseEffort(c core.HarnessCapabilities, plan core.RewritePlan, d *core.Decision, res core.Resolver, modelID, requested string, modelRewritten bool) EffortChoice {
	asked := EffortRank(requested) >= 0
	if asked || !c.EffortByTier {
		d.FinalEffort = requested
	}
	if !plan.ApplyEffort {
		return EffortChoice{}
	}
	if !c.EffortByTier {
		value, ok := clampEffort(res, d.Harness, modelID, requested)
		if !asked || !ok || value == requested {
			return EffortChoice{}
		}
		d.Corrections = append(d.Corrections, core.RuleEffortUnsupported)
		d.FinalEffort = value
		return EffortChoice{Value: value, Write: true}
	}
	effort, ok, changed := core.ConstrainEffort(res, d.Harness, modelID, d.Effort)
	value := effort.String()
	if res != nil {
		value = res.EffortFor(d.Harness, modelID, effort)
	}
	write := ok && EffortAllowed(*d, requested, value, modelRewritten) && value != requested
	if asked && EffortRank(effort.String()) > EffortRank(requested) {
		write = false
	}
	if changed {
		d.Corrections = append(d.Corrections, core.RuleEffortUnsupported)
	}
	if !write {
		return EffortChoice{}
	}
	d.FinalEffort = value
	return EffortChoice{Value: value, Write: true}
}

// clampEffort returns the highest level at or below requested that modelID
// accepts. With no effort list for the model, requested is returned as is.
// ok is false when the list holds no level at or below requested.
func clampEffort(res core.Resolver, harness, modelID, requested string) (string, bool) {
	lister, isLister := res.(core.EffortLister)
	if !isLister {
		return requested, true
	}
	allowed := lister.AllowedEfforts(harness, modelID)
	if len(allowed) == 0 {
		return requested, true
	}
	for r := EffortRank(requested); r >= 0; r-- {
		for _, a := range allowed {
			if a == effortLevels[r] {
				return a, true
			}
		}
	}
	return "", false
}
