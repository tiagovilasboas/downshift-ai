// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"testing"
	"time"
)

func TestMissingCostUpperProvidersPart(t *testing.T) {
	sz := FixedSizes{
		ProvidersResult: func(string) int { return 700 },
		MCPInstructions: func(string) int { return 900 },
		Spawns:          map[string]int{"claude-code": 3},
	}
	got := MissingCostUpper(nil, Scope{Kind: ScopeDays, Days: 7}, time.Now(), true, sz)
	if got.UpperBytes != 2100 || len(got.Parts) != 1 || got.Parts[0] != partProviders {
		t.Errorf("got %d %v", got.UpperBytes, got.Parts)
	}
}

func TestProvidersOwed(t *testing.T) {
	mcp := func(h string) int { return map[string]int{"claude-code": 900}[h] }
	res := func(h string) int { return map[string]int{"claude-code": 700, "codex": 500}[h] }
	cases := []struct {
		name string
		sz   FixedSizes
		h    string
		want int64
		ok   bool
	}{
		{"spawns x result", FixedSizes{ProvidersResult: res, MCPInstructions: mcp, Spawns: map[string]int{"claude-code": 4}}, "claude-code", 2800, true},
		{"no stamp: server did not run", FixedSizes{ProvidersResult: res, MCPInstructions: mcp, Spawns: map[string]int{"codex": 4}}, "codex", 0, false},
		{"no spawns", FixedSizes{ProvidersResult: res, MCPInstructions: mcp}, "claude-code", 0, false},
		{"unknown size", FixedSizes{MCPInstructions: mcp, Spawns: map[string]int{"claude-code": 4}}, "claude-code", 0, false},
	}
	for _, c := range cases {
		got, ok := providersOwed(c.sz, c.h)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: got %d,%v want %d,%v", c.name, got, ok, c.want, c.ok)
		}
	}
}
