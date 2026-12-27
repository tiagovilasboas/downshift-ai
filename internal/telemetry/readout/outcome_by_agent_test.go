// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package readout

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// A squad agent is reported under its own name in every per-agent view; a
// user's own agent stays "custom".
func TestPerAgentViews_UseTheSquadAgentName(t *testing.T) {
	const opus, sonnet = "claude-opus-4-8", "claude-sonnet-4-6"
	ev := matrixSpawn("a", telemetry.OutcomeAllow, "custom", opus, sonnet, sonnet, "passed")
	ev[0].AgentName = "coder"
	ev = append(ev, matrixSpawn("bb", telemetry.OutcomeAllow, "custom", opus, sonnet, sonnet, "none")...)

	view := RoutingTokens(ev)
	if view.ByAgentType["coder"].Spawns != 1 || view.ByAgentType["custom"].Spawns != 1 {
		t.Errorf("routing by agent = %+v, want one coder and one custom", view.ByAgentType)
	}
	matrix := BuildOutcomeMatrix(ev, BuildTasks(ev), view)
	got := map[string]int{}
	for _, r := range matrix {
		got[r.AgentType] += r.N
	}
	if got["coder"] != 1 || got["custom"] != 1 {
		t.Errorf("matrix by agent = %v, want one coder and one custom", got)
	}
	if n := Aggregate(ev).ByAgentType["coder"].Decisions; n != 1 {
		t.Errorf("stats decisions for coder = %d, want 1", n)
	}
}

func TestOutcomesByAgent_SumsTiersAndOutcomes(t *testing.T) {
	rows := []OutcomeMatrixRow{
		{AgentType: "coder", Tier: RanMid, N: 3, Outcomes: OutcomeCounts{AcceptedChecked: 2, CheckFailed: 1}},
		{AgentType: "coder", Tier: RanFrontier, N: 1, Outcomes: OutcomeCounts{AcceptedUnchecked: 1}},
		{AgentType: "coder", Tier: RanUnknown, N: 1, Outcomes: OutcomeCounts{Unknown: 1}},
		{AgentType: "researcher", Tier: RanSmall, N: 5, Outcomes: OutcomeCounts{AcceptedNotMeasurable: 4, Reworked: 1}},
		{AgentType: "tester", Tier: RanSmall, N: 5, Outcomes: OutcomeCounts{AcceptedUnchecked: 5}},
		{AgentType: "empty", Tier: RanSmall},
	}
	got := OutcomesByAgent(rows)
	if len(got) != 3 || got[0].Agent != "coder" || got[1].Agent != "researcher" || got[2].Agent != "tester" {
		t.Fatalf("order = %+v, want coder, researcher, tester", got)
	}
	c := got[0]
	if c.N != 5 || c.Small != 0 || c.Mid != 3 || c.Frontier != 1 || c.Accepted() != 3 || c.Outcomes.CheckFailed != 1 || c.Outcomes.Unknown != 1 {
		t.Errorf("coder = %+v", c)
	}
	if share, ok := c.CheckedShare(); !ok || share < 0.66 || share > 0.67 {
		t.Errorf("coder checked share = %v %v, want 2 of 3", share, ok)
	}
	if r := got[1]; r.Small != 5 || r.Accepted() != 4 || r.ReworkedOrErrored() != 1 {
		t.Errorf("researcher = %+v", r)
	}
}
