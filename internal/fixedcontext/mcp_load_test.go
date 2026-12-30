// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import "testing"

func TestMCPLoads(t *testing.T) {
	s := func(calls map[string]int, tools ...ToolDef) Session { return Session{Tools: tools, Calls: calls} }
	full := ToolDef{Name: "mcp__big__a", MCP: true, Chars: 500}
	named := ToolDef{Name: "mcp__lazy__tool", MCP: true, Deferred: true}
	own := ToolDef{Name: "mcp__downshift__plan", MCP: true, Own: true, Chars: 900}
	builtin := ToolDef{Name: "Bash", Chars: 300}
	in := []Session{
		s(map[string]int{"mcp__big__a": 3}, full, named, own, builtin),
		s(nil, full, named, own, builtin),
		s(nil, builtin, ToolDef{Name: "mcp__once__x", MCP: true, Chars: 9000}),
	}
	got := MCPLoads(in, 2)
	want := []MCPLoad{{Name: "big", Chars: 500, Sessions: 2, Called: 1}, {Name: "lazy", Chars: 16, OnDemand: 1, Sessions: 2}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if got := MCPLoads(in, 4); got != nil {
		t.Fatalf("too few sessions must list nothing, got %+v", got)
	}
}
