// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package readout

import (
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"strings"
)

// QuotaUnknownNote explains why the quota gate had no reading to act on.
const QuotaUnknownNote = "no fresh quota snapshot observed (claude-statusline only updates in an interactive `claude` terminal session, not Claude Desktop Code tab or `claude -p`); run `downshift doctor` or `downshift quota import`"

// quotaUnknownDiagnostic returns QuotaUnknownNote when all quota decisions in
// the window are unknown (zero available and zero held).
func quotaUnknownDiagnostic(available, held, unknown int) string {
	if available == 0 && held == 0 && unknown > 0 {
		return QuotaUnknownNote
	}
	return ""
}

// tallyEventSurface counts observed honor and usage from linked port records,
// and quota from one decision's own status. It does not treat a later spawn
// or rewrite_emitted as honor.
func tallyEventSurface(ev telemetry.Event, s *Stats, honorObserved, usageObserved, isRefuted bool) {
	surface := SurfaceFor(ev, honorObserved, usageObserved)
	// Honor is asked of a rewrite only: a spawn the hook left alone has no
	// written model to confirm, so counting it "unobserved" buried the few
	// real rewrites under every unchanged spawn.
	if telemetry.IsAppliedShift(ev) {
		switch {
		case surface.Honor == HonorObserved:
			s.HonorObserved++
		case isRefuted:
			s.HonorRefuted++
		default:
			s.HonorUnobserved++
		}
	}
	switch surface.Usage {
	case UsageObserved:
		s.UsageObserved++
	default:
		s.UsageUnobserved++
	}
	switch surface.Quota {
	case QuotaAvailable:
		s.QuotaAvailable++
	case QuotaHeld:
		s.QuotaHeld++
	default:
		s.QuotaUnknown++
	}
}

// spentOnDoubt reports whether a frontier decision actually wrote the model on
// an unconfident classification with no deterministic lift. A decision a
// guardrail held, or one that left the spawn unchanged, spent nothing and is not
// counted: the alarm must only fire for money that was really spent.
func spentOnDoubt(ev telemetry.Event) bool {
	return strings.EqualFold(ev.Tier, telemetry.TierFrontier) &&
		ev.Outcome == telemetry.OutcomeRewriteEmitted && telemetry.AppliedRewrite(ev.Outcome, ev.Corrections) &&
		frontierOnDoubt(ev.ReasonCodes)
}

// frontierOnDoubt reports whether a decision's reason codes show an unconfident
// classification that no deterministic rule lifted.
func frontierOnDoubt(codes []string) bool {
	unconfident := false
	for _, c := range codes {
		switch c {
		case telemetry.ReasonClassifierUnconfident:
			unconfident = true
		case telemetry.ReasonRiskFloor, telemetry.ReasonNBUpshiftApplied, telemetry.ReasonTierFloor:
			return false
		}
	}
	return unconfident
}
