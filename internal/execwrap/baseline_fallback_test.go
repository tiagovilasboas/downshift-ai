// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// TestApplyOutputCapsFallback: a row whose harness declares no limits gets the
// strictest limit any harness declares for its delivery kind; a declared
// harness keeps its own, including a kind it leaves out.
func TestApplyOutputCapsFallback(t *testing.T) {
	both := func(n int64) OutputCapSet {
		return OutputCapSet{Success: OutputLimit{n, n}, Failure: OutputLimit{n, n}}
	}
	caps := OutputCaps{
		"cc":    {DeliveryShell: {Success: OutputLimit{30000, 2000}, Failure: OutputLimit{10000, 10000}}},
		"codex": {DeliveryShell: both(40000), DeliveryOther: both(48000)},
		"oc":    {DeliveryShell: both(51200), DeliveryOther: both(51200), DeliveryRead: both(51200)},
	}
	ok := ExitClassZero
	cases := []struct {
		name string
		ev   Event
		want OutputLimit
	}{
		{"named harness with no caps, shell", Event{Harness: "cursor", Entry: EntryHook, ExitClass: ok}, OutputLimit{30000, 2000}},
		{"named harness with no caps, failure", Event{Harness: "kiro", Entry: EntryHook, ExitClass: ExitClassNonZero}, OutputLimit{10000, 10000}},
		{"unnamed direct", Event{Entry: EntryDirect, ExitClass: ok}, OutputLimit{30000, 2000}},
		{"unknown direct", Event{Harness: HarnessUnknown, Entry: EntryDirect, ExitClass: ok}, OutputLimit{30000, 2000}},
		{"declared harness keeps its own", Event{Harness: "codex", Entry: EntryHook, ExitClass: ok}, OutputLimit{40000, 40000}},
		{"declared harness, kind left out stays unadjusted", Event{Harness: "cc", Entry: EntryPostToolUse, Family: FamilyReadTool, ExitClass: ok}, OutputLimit{}},
		{"mcp_tool, named no caps: strictest MCP cap", Event{Harness: "cursor", Entry: EntryPostToolUse, Family: FamilyMCPTool, ExitClass: ok}, OutputLimit{48000, 48000}},
		{"mcp_tool, declared harness without it", Event{Harness: "cc", Entry: EntryPostToolUse, Family: FamilyMCPTool, ExitClass: ok}, OutputLimit{}},
		{"read tool, no caps: only one harness declares it", Event{Harness: "kiro", Entry: EntryPostToolUse, Family: FamilyReadTool, ExitClass: ok}, OutputLimit{51200, 51200}},
		{"no run delivered: none", Event{Harness: "kiro", Entry: EntryContextCompress, ExitClass: ok}, OutputLimit{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ApplyOutputCaps([]Event{c.ev}, caps)[0].Limit; got != c.want {
				t.Errorf("Limit = %+v, want %+v", got, c.want)
			}
		})
	}
}
