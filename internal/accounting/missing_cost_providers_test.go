// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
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

func providersRow(h, part string, day time.Time) execwrap.Event {
	return execwrap.Event{
		TS: day.UTC().Format(time.RFC3339), Passthrough: execwrap.PassthroughAdded,
		Entry: execwrap.EntryAddedMCP, Part: part, Harness: h, AddedBytes: 700,
	}
}

func TestProvidersOwed(t *testing.T) {
	now := time.Now()
	scope := Scope{Kind: ScopeDays, Days: 7}
	mcp := func(h string) int { return map[string]int{"claude-code": 900}[h] }
	res := func(h string) int { return map[string]int{"claude-code": 700, "codex": 500}[h] }
	pr := func(n int, h string) []execwrap.Event {
		var out []execwrap.Event
		for i := 0; i < n; i++ {
			out = append(out, providersRow(h, execwrap.PartProviders, now))
		}
		return out
	}
	cases := []struct {
		name string
		evs  []execwrap.Event
		sz   FixedSizes
		h    string
		want int64
		ok   bool
	}{
		{"no measured rows: estimate all", nil, FixedSizes{ProvidersResult: res, MCPInstructions: mcp, Spawns: map[string]int{"claude-code": 4}}, "claude-code", 2800, true},
		{"measured covers some spawns", pr(3, "claude-code"), FixedSizes{ProvidersResult: res, MCPInstructions: mcp, Spawns: map[string]int{"claude-code": 4}}, "claude-code", 700, true},
		{"measured covers all spawns", pr(4, "claude-code"), FixedSizes{ProvidersResult: res, MCPInstructions: mcp, Spawns: map[string]int{"claude-code": 4}}, "claude-code", 0, false},
		{"more calls than spawns", pr(6, "claude-code"), FixedSizes{ProvidersResult: res, MCPInstructions: mcp, Spawns: map[string]int{"claude-code": 4}}, "claude-code", 0, false},
		{"other harness rows do not count", pr(4, "codex"), FixedSizes{ProvidersResult: res, MCPInstructions: mcp, Spawns: map[string]int{"claude-code": 4}}, "claude-code", 2800, true},
		{"other added_mcp parts do not count", []execwrap.Event{providersRow("claude-code", "", now)}, FixedSizes{ProvidersResult: res, MCPInstructions: mcp, Spawns: map[string]int{"claude-code": 2}}, "claude-code", 1400, true},
		{"row out of scope", []execwrap.Event{providersRow("claude-code", execwrap.PartProviders, now.Add(-30*24*time.Hour))}, FixedSizes{ProvidersResult: res, MCPInstructions: mcp, Spawns: map[string]int{"claude-code": 2}}, "claude-code", 1400, true},
		{"no stamp: server did not run", nil, FixedSizes{ProvidersResult: res, MCPInstructions: mcp, Spawns: map[string]int{"codex": 4}}, "codex", 0, false},
		{"no spawns", nil, FixedSizes{ProvidersResult: res, MCPInstructions: mcp}, "claude-code", 0, false},
		{"unknown size", nil, FixedSizes{MCPInstructions: mcp, Spawns: map[string]int{"claude-code": 4}}, "claude-code", 0, false},
	}
	for _, c := range cases {
		got, ok := providersOwed(c.evs, scope, now, c.sz, c.h)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: got %d,%v want %d,%v", c.name, got, ok, c.want, c.ok)
		}
	}
}
