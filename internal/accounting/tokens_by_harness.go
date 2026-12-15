// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"sort"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// Quota statuses of a harness row.
const (
	QuotaNative  = "native"  // a native snapshot exists
	QuotaUnknown = "unknown" // no native snapshot
)

// UnknownHarness is the harness name given to exec events that carry none.
const UnknownHarness = "unknown"

// QuotaUsed is the quota a harness has used, from its native snapshot only.
// The caller reads the snapshot; accounting only carries it.
type QuotaUsed struct {
	Status string `json:"status"`
	// FiveHourPct and WeekPct are nil when the window is not reported.
	FiveHourPct *float64 `json:"five_hour_pct,omitempty"`
	WeekPct     *float64 `json:"week_pct,omitempty"`
	// ObservedAt is when the snapshot was read; Stale says it is past its expiry.
	ObservedAt time.Time `json:"observed_at,omitempty"`
	Stale      bool      `json:"stale,omitempty"`
}

// HarnessTokens is one line of the report, never summed across columns or
// rows: tokens the Compactor kept out of the context, the routing tokens (the
// billable tokens that ran below the session model) and the quota used.
// Routing does not remove tokens; it runs them on a lower tier.
type HarnessTokens struct {
	Harness string `json:"harness"`
	// CompactorAvoided is saved bytes / Scope.Calibration's ratio: an estimate. It
	// is left out of this row's JSON: `report --json` prints the Compactor
	// tokens once, under compaction_by_harness.
	CompactorAvoided int64 `json:"-"`
	// RoutingObserved is false when no spawn of this harness could be placed
	// against the session model nor, as a fallback, the requested model; the
	// column then reads "unobserved", never 0. Routing carries the session
	// and the fallback figures apart: they are different baselines and are
	// never added.
	RoutingObserved bool                `json:"routing_observed"`
	Routing         readout.RoutingRow  `json:"routing"`
	Quota           QuotaUsed           `json:"quota_used"`
	QuotaEstimate   *readout.QuotaUnits `json:"quota_estimate,omitempty"`
}

// TokensByHarness returns one HarnessTokens per harness that has a decision or
// an exec event in scope, sorted by name. quota maps a harness to its native
// snapshot reading; a harness missing there is QuotaUnknown. Day windows
// consult the retrieval log just as Compute does.
func TokensByHarness(events []telemetry.Event, execEvents []execwrap.Event, scope Scope, quota map[string]QuotaUsed) []HarnessTokens {
	scoped := scopeTelemetry(events, scope)
	rows := map[string]*HarnessTokens{}
	row := func(h string) *HarnessTokens {
		if rows[h] == nil {
			q, ok := quota[h]
			if !ok || q.Status == "" {
				q = QuotaUsed{Status: QuotaUnknown}
			}
			rows[h] = &HarnessTokens{Harness: h, Quota: q}
		}
		return rows[h]
	}
	byHarness := groupByHarness(scoped)
	var lookupByHarness map[string][]telemetry.Event
	if scope.Kind == ScopeDays {
		lookupByHarness = groupByHarness(events)
	}
	for h, evs := range byHarness {
		lookup := evs
		if scope.Kind == ScopeDays {
			lookup = lookupByHarness[h]
		}
		if !hasDecision(evs) && !hasLinkedDecision(evs, lookup) {
			continue
		}
		r := row(h)
		view := readout.RoutingTokensWithLookup(evs, lookup)
		routing := view.ByHarness[h]
		r.Routing = routing
		r.RoutingObserved = routing.Observed() || routing.FallbackObserved()
		if q := view.QuotaByHarness[h]; q.Observed() {
			r.QuotaEstimate = &q
		}
	}
	saved := map[string]modelBytes{}
	for _, ev := range scopedRunsWithReads(execEvents, nil, scope, time.Now()) {
		h := execHarness(ev) // direct runs stay in their own bucket
		row(h)
		if saved[h] == nil {
			saved[h] = modelBytes{}
		}
		saved[h][modelKeyOf(ev)] += ev.NetSavedBytes()
	}
	out := make([]HarnessTokens, 0, len(rows))
	for h, r := range rows {
		r.CompactorAvoided = saved[h].tokens(scope.Calibration)
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Harness < out[j].Harness })
	return out
}

func groupByHarness(evs []telemetry.Event) map[string][]telemetry.Event {
	out := map[string][]telemetry.Event{}
	for _, ev := range evs {
		if ev.Harness != "" {
			out[ev.Harness] = append(out[ev.Harness], ev)
		}
	}
	return out
}

func hasDecision(evs []telemetry.Event) bool {
	for _, ev := range evs {
		if telemetry.IsDecisionRow(ev) {
			return true
		}
	}
	return false
}

func hasLinkedDecision(scoped, lookup []telemetry.Event) bool {
	known := map[string]bool{}
	for _, ev := range lookup {
		if telemetry.IsDecisionRow(ev) {
			known[telemetry.DecisionKey(ev)] = true
		}
	}
	for _, ev := range scoped {
		if ev.Outcome == telemetry.OutcomeUsage && ev.LinkedDecision != "" && known[ev.LinkedDecision] {
			return true
		}
	}
	return false
}
