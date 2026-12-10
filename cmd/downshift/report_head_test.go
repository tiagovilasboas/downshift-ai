// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
)

func headCompactorOnly() reportOut {
	var o reportOut
	o.Numbers.Compactor = accounting.Compactor{Commands: 10, Compacted: 8, RawBytes: 4000, SavedBytes: 3000, Tokens: 750}
	return o
}

func TestReportHeadLines(t *testing.T) {
	full := headCompactorOnly()
	full.CompactionDetail.Harnesses = []accounting.HarnessCompaction{
		{Harness: "a", Families: []accounting.FamilyCompaction{{Family: "go test", AvoidedTokens: 500}, {Family: "git", AvoidedTokens: 100}}},
		{Harness: "b", Families: []accounting.FamilyCompaction{{Family: "git", AvoidedTokens: 450}, {Family: "make", AvoidedTokens: 20}, {Family: "ls", AvoidedTokens: 10}, {Family: "zero"}}},
		{Harness: accounting.DirectHarness, Families: []accounting.FamilyCompaction{{Family: "curl", AvoidedTokens: 9000}}},
	}
	full.Report.Routing = readout.RoutingView{
		ByHarness: map[string]readout.RoutingRow{
			"claude-code": {Spawns: 806, BelowSpawns: 595, Billable: 1000, BelowBillable: 630, RewrittenSpawns: 3, RewrittenBillable: 2000},
			"codex":       {},
		},
		QuotaByHarness: map[string]readout.QuotaUnits{"claude-code": {Session: 100, Ran: 68.6}},
	}
	full.Efficiency.Harnesses = []accounting.HarnessEfficiency{
		{Harness: "claude-code", Ended: 20, Completed: 19, Reworked: 1, ReworkRatio: 0.05, PremiumObserved: true, PremiumPreservedPct: 75, NonFrontier: 3, TierKnown: 4},
		{Harness: "codex"},
	}
	unobs := headCompactorOnly()
	unobs.Report.Routing = readout.RoutingView{ByHarness: map[string]readout.RoutingRow{"codex": {UnobservedSpawns: 2}}}
	unobs.Efficiency.Harnesses = []accounting.HarnessEfficiency{{Harness: "codex", Ended: 2, Completed: 2}}

	tests := []struct {
		name string
		in   reportOut
		want []string
		none []string
	}{
		{"full", full, []string{
			"Compactor, across harnesses: 750 tokens saved, 75% of what the harnesses show by default cut", "10 runs, 8 compacted",
			"Top command families by gross tokens avoided (before read-back and unverified cuts, hook runs only): git 550, go test 500, make 20.",
			"claude-code 63% of tokens (630 of 1.0k); 595 of 806 agents", "tokens moved by Downshift: claude-code 2.0k",
			"Quota estimate, claude-code: 31.4% lower", "premium preserved 75% (3 of 4)", "completed 19 of 20 ended", "rework 5% (1 of 20 ended)",
			"Details below: per harness, per family, routing, efficiency, rework, quota.",
		}, []string{"codex", "curl"}},
		{"compactor only", headCompactorOnly(), []string{"Compactor, across harnesses", "Details below"}, []string{"Routing", "Quota", "Efficiency", "families"}},
		{"unobserved routing", unobs, []string{"Compactor", "Efficiency, codex: premium preserved unobserved; completed 2 of 2 ended"}, []string{"Routing", "Quota"}},
		{"empty", reportOut{}, nil, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := reportHeadLines(tc.in)
			joined := strings.Join(got, "\n")
			if tc.want == nil && got != nil {
				t.Fatalf("want no lines, got %v", got)
			}
			for _, w := range tc.want {
				if !strings.Contains(joined, w) {
					t.Errorf("lacks %q:\n%s", w, joined)
				}
			}
			for _, n := range tc.none {
				if strings.Contains(joined, n) {
					t.Errorf("must not contain %q:\n%s", n, joined)
				}
			}
			if strings.Contains(joined, "$") {
				t.Errorf("no money:\n%s", joined)
			}
		})
	}
}

func TestPrintReportHeadEmptyPrintsNothing(t *testing.T) {
	var b bytes.Buffer
	printReportHead(&b, reportOut{})
	if b.Len() != 0 {
		t.Errorf("empty report printed %q", b.String())
	}
	printReportHead(&b, headCompactorOnly())
	if !strings.HasPrefix(b.String(), "## Summary\n\n- Compactor") {
		t.Errorf("summary = %q", b.String())
	}
}
