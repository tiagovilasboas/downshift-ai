// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestJoinValueFlags(t *testing.T) {
	cases := []struct{ in, want []string }{
		{[]string{"--days", "7", "--json"}, []string{"--days=7", "--json"}},
		{[]string{"--days=7"}, []string{"--days=7"}},
		{[]string{"--since", "2w"}, []string{"--since=2w"}},
		{[]string{"--json", "--days"}, []string{"--json", "--days"}},
	}
	for _, c := range cases {
		if got := joinValueFlags(c.in, "--days", "--since"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("joinValueFlags(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestReportAcceptsSpaceDays(t *testing.T) {
	reportGoldenFixture(t)
	spaced := runReportOut(t, "--days", "0", "--json")
	eq := runReportOut(t, "--days=0", "--json")
	if spaced == "" || !strings.Contains(spaced, `"headline"`) {
		t.Fatalf("space form produced no report: %q", spaced)
	}
	if len(spaced) != len(eq) {
		t.Errorf("space and = forms differ in length: %d vs %d", len(spaced), len(eq))
	}
}

func TestReportHeadlineLine(t *testing.T) {
	share := 0.92
	h := &reportHeadline{Window: "last 7 days", NetTokens: 4400000, NetBytes: 18 << 20, VerifiedShare: &share, MissingCostEstimateByte: 3 << 20}
	got := h.Line()
	for _, want := range []string{"Net saved, last 7 days: 4.4M tokens", "92% of post-run cuts (by runs) verified", "~3.0 MiB (estimate, not subtracted)"} {
		if !strings.Contains(got, want) {
			t.Errorf("line %q lacks %q", got, want)
		}
	}
	bare := (&reportHeadline{Window: "retained log", NetTokens: 10}).Line()
	if strings.Contains(bare, "verified") || strings.Contains(bare, "estimate") {
		t.Errorf("clauses must be omitted: %q", bare)
	}
}
