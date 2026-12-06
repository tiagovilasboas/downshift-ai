// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// An MCP result is cut by the balanced cut only above MCPBalanceThreshold,
// unless the user configured a threshold; fetch results keep the 4 KiB rule.
func TestCompact_MCPBalanceThreshold(t *testing.T) {
	caps := core.HarnessCapabilities{ReplacesToolOutput: []core.ToolCategory{core.CategoryOther}}
	keep := func([]byte) (string, bool) { return "ccrmcpthr001", true }
	mid := verboseLogLines(150, "mcp-mid") // well over 4 KiB, under 64 KiB
	big := verboseLogLines(1200, "mcp-big")
	if len(mid) <= PostRunBalanceThreshold || len(mid) >= MCPBalanceThreshold || len(big) <= MCPBalanceThreshold {
		t.Fatalf("fixtures: mid=%d big=%d", len(mid), len(big))
	}
	cases := []struct {
		name        string
		kind        string
		content     string
		threshold   int
		wantReplace bool
	}{
		{"mcp between 4 KiB and 64 KiB stays whole", VerboseKindMCP, mid, 0, false},
		{"mcp over 64 KiB is cut", VerboseKindMCP, big, 0, true},
		{"mcp with a configured threshold uses it", VerboseKindMCP, mid, PostRunBalanceThreshold, true},
		{"fetch over 4 KiB is still cut", VerboseKindFetch, mid, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := Compact(caps, hookport.ToolOutput{
				Category: core.CategoryOther, VerboseKind: tc.kind,
				Content: tc.content, HasContent: true, ExitCode: -1,
			}, Options{Keep: keep, Balanced: true, BalanceThreshold: tc.threshold})
			if res.Replaced != tc.wantReplace {
				t.Fatalf("Replaced = %v, want %v (raw=%d emitted=%d)", res.Replaced, tc.wantReplace, res.RawBytes, res.EmittedBytes)
			}
		})
	}
}
