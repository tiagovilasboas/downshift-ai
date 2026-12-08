// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package readout

import "testing"

// A resumed child is one spawn, but its billable counts as below only for the
// records that ran below: a later record on the session tier stays out of
// BelowBillable (and out of the fallback below figure).
func TestRoutingTokens_ResumedChildBelowPerRecord(t *testing.T) {
	cases := []struct {
		name          string
		parent        string
		first, second string
		want          RoutingRow
	}{
		{"below then on the session tier", "claude-opus-4-8", "claude-sonnet-4-6", "claude-opus-4-8",
			RoutingRow{Spawns: 1, BelowSpawns: 1, Billable: 3400, BelowBillable: 1700, CacheWrite: 400, Input: 2000}},
		{"on the session tier then below", "claude-opus-4-8", "claude-opus-4-8", "claude-haiku-4-5",
			RoutingRow{Spawns: 1, BelowSpawns: 1, Billable: 3400, BelowBillable: 1700, CacheWrite: 400, Input: 2000}},
		{"both below", "claude-opus-4-8", "claude-sonnet-4-6", "claude-haiku-4-5",
			RoutingRow{Spawns: 1, BelowSpawns: 1, Billable: 3400, BelowBillable: 3400, CacheWrite: 400, Input: 2000}},
		{"fallback: below then requested tier", "", "claude-sonnet-4-6", "claude-opus-4-8",
			RoutingRow{FallbackSpawns: 1, FallbackBillable: 3400, FallbackBelowBillable: 1700, CacheWrite: 400, Input: 2000}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := routingSpawn("claude-code", "d", tc.parent, "claude-opus-4-8", tc.first, 0)
			second := ev[1]
			second.CorrelationID, second.ToModel = "u2", tc.second
			got := RoutingTokens(append(ev, second)).ByHarness["claude-code"]
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
