// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package readout

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// A routed child that called the advisor: its advisor tokens are the spawn's
// tokens, never below the session model, and weigh the same on both sides of
// the quota estimate, so the estimated saving does not move.
func TestRoutingTokens_AdvisorCallsCountButNeverBelow(t *testing.T) {
	plain := RoutingTokens(routingSpawn("claude-code", "d", "claude-opus-4-8", "claude-opus-4-8", "claude-sonnet-4-6", 0))
	evs := routingSpawn("claude-code", "d", "claude-opus-4-8", "claude-opus-4-8", "claude-sonnet-4-6", 0)
	evs[1].Advisor = []telemetry.AdvisorUsage{{Model: "claude-opus-4-8", Calls: 1, InputTokens: 1000, OutputTokens: 100, CachedTokens: 500}}
	// A later stop whose only growth is another advisor call: same spawn.
	evs = append(evs, telemetry.Event{CorrelationID: "du2", Harness: "claude-code", Outcome: telemetry.OutcomeUsage, LinkedDecision: "d",
		FromModel: "claude-opus-4-8", ToModel: "claude-sonnet-4-6",
		Advisor: []telemetry.AdvisorUsage{{Model: "claude-opus-4-8", Calls: 1, InputTokens: 900}}})
	v := RoutingTokens(evs)

	got := v.ByHarness["claude-code"]
	want := RoutingRow{Spawns: 1, BelowSpawns: 1, Billable: 1700 + 1100 + 900, BelowBillable: 1700,
		CacheRead: 500, CacheWrite: 200, Input: 2900, AdvisorCalls: 2, AdvisorBillable: 2000}
	if got != want {
		t.Fatalf("row = %+v\nwant  %+v", got, want)
	}
	q, q0 := v.QuotaByHarness["claude-code"], plain.QuotaByHarness["claude-code"]
	if q.Session <= q0.Session || q.Ran <= q0.Ran {
		t.Fatalf("advisor tokens not weighted: %+v vs %+v without", q, q0)
	}
	if q.Session-q.Ran != q0.Session-q0.Ran {
		t.Fatalf("advisor tokens moved the estimated saving: %+v vs %+v without", q, q0)
	}
}

func TestRoutingNotes_NameAdvisorCalls(t *testing.T) {
	r := RoutingRow{Spawns: 1, Billable: 2800, AdvisorCalls: 1, AdvisorBillable: 1100}
	notes := r.routingNotes()
	if len(notes) == 0 || notes[0] != "1 advisor call by these agents: 1.1k tokens on the advisor model, inside the tokens above and never below the session model" {
		t.Fatalf("notes = %q", notes)
	}
}
