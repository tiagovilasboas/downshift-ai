// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func fcCall(id, tool string) fcObj {
	content := []fcObj{
		fcObj{"type": "text", "text": fcMarker},
		fcObj{"type": "tool_use", "name": tool, "input": fcObj{"command": fcMarker, "file_path": "/x/PATH-MARKER-9"}},
	}
	usage := fcObj{"input_tokens": 10}
	return fcObj{"type": "assistant", "message": fcObj{"id": id, "content": content, "usage": usage}}
}

func TestReadFixedContextToolsAndCalls(t *testing.T) {
	dir := t.TempDir()
	shape := fcShapeLine()
	lines := []fcObj{shape, fcObj{"type": "api-request", "shapeHash": "h1"}, fcCall("m1", "Bash"), fcCall("m2", "Bash"), fcCall("m3", "mcp__srvA__t1")}
	main := filepath.Join(dir, "p", "main.jsonl")
	sub := filepath.Join(dir, "p", "main", "subagents", "agent-1.jsonl")
	fcWrite(t, main, lines, false)
	fcWrite(t, sub, []fcObj{shape, fcObj{"type": "api-request", "shapeHash": "h1"}, fcCall("s1", "WebFetch")}, false)

	tests := []struct {
		name  string
		path  string
		calls map[string]int
		sub   bool
	}{
		{"main", main, map[string]int{"Bash": 2, "mcp__srvA__t1": 1}, false},
		{"subagent", sub, map[string]int{"WebFetch": 1}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ReadFixedContext(tc.path)
			if !ok || got.Subagent != tc.sub {
				t.Fatalf("ok=%v subagent=%v", ok, got.Subagent)
			}
			if fmt.Sprint(got.Calls) != fmt.Sprint(tc.calls) {
				t.Fatalf("calls = %v want %v", got.Calls, tc.calls)
			}
			want := map[string][2]bool{"Bash": {false, false}, "mcp__srvA__t1": {false, true}, "mcp__srvB__t2": {true, true}}
			if len(got.Tools) != 4 {
				t.Fatalf("tools = %+v", got.Tools)
			}
			for _, td := range got.Tools {
				if w, found := want[td.Name]; found && (td.Deferred != w[0] || td.MCP != w[1]) {
					t.Fatalf("tool %+v want deferred/mcp %v", td, w)
				}
				if td.Chars <= 0 {
					t.Fatalf("tool %+v has no length", td)
				}
			}
			if dump := fmt.Sprintf("%+v", got); strings.Contains(dump, fcMarker) || strings.Contains(dump, "PATH-MARKER") {
				t.Fatalf("session retains text: %s", dump)
			}
		})
	}
}

// The working directory is the first cwd the log carries; a log without one
// leaves it empty.
func TestReadFixedContextDir(t *testing.T) {
	dir := t.TempDir()
	shape := fcShapeLine()
	req := fcObj{"type": "api-request", "shapeHash": "h1"}
	tests := []struct {
		name  string
		lines []fcObj
		want  string
	}{
		{"first cwd wins", []fcObj{shape, req, fcObj{"type": "user", "cwd": "/work/proj"}, fcCall("m1", "Bash"), fcObj{"type": "user", "cwd": "/work/other"}}, "/work/proj"},
		{"no cwd", []fcObj{shape, req, fcCall("m1", "Bash")}, ""},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, fmt.Sprintf("s%d.jsonl", i))
			fcWrite(t, path, tc.lines, false)
			got, ok := ReadFixedContext(path)
			if !ok || got.Dir != tc.want {
				t.Fatalf("ok=%v dir=%q want %q", ok, got.Dir, tc.want)
			}
		})
	}
}
