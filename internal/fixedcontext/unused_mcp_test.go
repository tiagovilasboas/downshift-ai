// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import "testing"

func mcpSession(parts map[string]int, calls map[string]int) Session {
	s := Session{Tools: []ToolDef{{Name: "Bash"}}, Calls: calls}
	for owner, n := range parts {
		s.Parts = append(s.Parts, Part{Kind: KindMCPTools, Owner: owner, Chars: n})
	}
	return s
}

func TestUnusedMCP(t *testing.T) {
	many := func(n int, s Session) []Session {
		out := make([]Session, n)
		for i := range out {
			out[i] = s
		}
		return out
	}
	tests := []struct {
		name     string
		sessions []Session
		min      int
		want     []string
	}{
		{"called server kept, uncalled listed largest first", append(
			many(3, mcpSession(map[string]int{"big": 900, "small": 100, "used": 500}, nil)),
			mcpSession(map[string]int{"big": 900, "small": 100, "used": 500}, map[string]int{"mcp__used__q": 2})),
			2, []string{"big", "small"}},
		{"a server carried by too few sessions is not judged", append(
			many(3, mcpSession(nil, nil)), mcpSession(map[string]int{"rare": 9000}, nil)), 2, nil},
		{"too few sessions lists nothing", many(1, mcpSession(map[string]int{"big": 900}, nil)), 2, nil},
		{"a session without tools is not evidence", append(many(1, mcpSession(map[string]int{"big": 900}, nil)), Session{}), 2, nil},
		{"own tools are not an MCP server", many(3, Session{Tools: []ToolDef{{Name: "x"}}, Parts: []Part{{Kind: KindOwnTools, Owner: "downshift", Chars: 50}}}), 2, nil},
		{"a zero call count is not a call", many(3, mcpSession(map[string]int{"s": 10}, map[string]int{"mcp__s__t": 0})), 2, []string{"s"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := UnusedMCP(tc.sessions, tc.min)
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %v", got, tc.want)
			}
			for i, w := range tc.want {
				if got[i].Name != w {
					t.Errorf("[%d] = %s, want %s", i, got[i].Name, w)
				}
			}
		})
	}
}
