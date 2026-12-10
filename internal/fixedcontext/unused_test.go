// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import (
	"reflect"
	"testing"
)

func tools() []ToolDef {
	return []ToolDef{
		{Name: "Bash", Chars: 900},
		{Name: "NotebookEdit", Chars: 500},
		{Name: "WebFetch", Chars: 300},
		{Name: "CronCreate", Chars: 300, Deferred: true},
		{Name: "mcp__s__t", Chars: 700, MCP: true},
	}
}

func sess(n int, calls map[string]int) []Session {
	var out []Session
	for i := 0; i < n; i++ {
		out = append(out, Session{Tools: tools(), Calls: map[string]int{}})
	}
	if calls != nil {
		out[0].Calls = calls
	}
	return out
}

func TestUnused(t *testing.T) {
	sub := sess(10, map[string]int{"WebFetch": 1})
	sub[0].Subagent = true
	tests := []struct {
		name      string
		sessions  []Session
		protected []string
		min       int
		want      []Candidate
	}{
		{"excludes deferred and MCP, protected kept out", sess(10, nil), []string{"Bash"}, 10,
			[]Candidate{{"NotebookEdit", 500, 10}, {"WebFetch", 300, 10}}},
		{"called in a subagent only is not a candidate", sub, []string{"Bash"}, 10,
			[]Candidate{{"NotebookEdit", 500, 10}}},
		{"called tool is not a candidate", sess(10, map[string]int{"NotebookEdit": 2}), []string{"Bash"}, 10,
			[]Candidate{{"WebFetch", 300, 10}}},
		{"below minSessions", sess(9, nil), nil, 10, nil},
		{"sessions without a tool list do not count", append(sess(9, nil), Session{}), nil, 10, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Unused(tc.sessions, tc.protected, tc.min); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v want %+v", got, tc.want)
			}
		})
	}
}
