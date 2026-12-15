// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package readout

import "github.com/tiagovilasboas/downshift-ai/internal/telemetry"

// addAdvisor folds a usage record's advisor calls (telemetry.AdvisorUsage)
// into its spawn. They are the spawn's tokens too: billable and cache read
// count with the spawn's own, so a below-session share is not overstated. They
// never count as below: they ran on the advisor model, which the routing
// decision did not choose, so the quota estimate weighs them at the advisor's
// tier on both the session side and the ran side.
func (p *spawnPlacement) addAdvisor(ev, decision telemetry.Event, found bool) {
	for _, a := range ev.Advisor {
		c := telemetry.ClassesOf(telemetry.TokenUsage{InputTokens: a.InputTokens, OutputTokens: a.OutputTokens, CachedTokens: a.CachedTokens})
		p.advisorCalls += a.Calls
		p.advisorBillable += c.Billable()
		p.billable += c.Billable()
		p.cacheRead += c.CacheRead
		p.input += c.Input
		if !found || decision.ParentModel == "" {
			continue
		}
		if _, got, ok := telemetry.TiersVs(ev.Harness, decision.ParentModel, a.Model); ok {
			if q, ok := quotaUnitsAt(got, c); ok {
				p.quota.add(QuotaUnits{Session: q, Ran: q})
			}
		}
	}
}
