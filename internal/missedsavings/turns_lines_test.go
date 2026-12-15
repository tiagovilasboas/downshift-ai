// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func claudeTool(ago time.Duration, id, tool string, input any) string {
	in, _ := json.Marshal(input)
	return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"message":{"content":[{"type":"tool_use","id":%q,"name":%q,"input":%s}]}}`, stamp(ago), id, tool, in)
}

func TestTurnLinesAdded(t *testing.T) {
	home := t.TempDir()
	h := time.Hour
	writeLines(t, filepath.Join(home, ".claude", "projects", "p", "s.jsonl"),
		// 1 line: one of the two new lines was already there
		claudeUserText(h, "a"),
		claudeTool(h, "e1", "Edit", map[string]any{"file_path": "/r/a.go", "old_string": "x\ny", "new_string": "x\nz\ny\n"}),
		// 3 + 2 lines across a Write and a MultiEdit; the README edit is not code
		claudeUserText(h, "b"),
		claudeTool(h, "e2", "Write", map[string]any{"file_path": "/r/b.go", "content": "p\nq\nr\n"}),
		claudeTool(h, "e3", "MultiEdit", map[string]any{"file_path": "/r/c.go", "edits": []map[string]string{{"old_string": "o", "new_string": "n"}, {"old_string": "", "new_string": "m"}}}),
		claudeTool(h, "e4", "Write", map[string]any{"file_path": "/r/README.md", "content": "1\n2\n3\n4\n"}),
		// 40 lines
		claudeUserText(h, "c"),
		claudeTool(h, "e5", "NotebookEdit", map[string]any{"notebook_path": "/r/n.ipynb", "new_source": repeatLines(40)}),
	)
	got := scan(t, home, HarnessClaudeCode, 24*h).Harnesses[0].Turns
	if got.Edit != 3 || got.LinesP50 != 5 || got.LinesP90 != 40 {
		t.Fatalf("turns = %+v, want 3 edit turns, p50 5, p90 40", got)
	}
}

func repeatLines(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		s += fmt.Sprintf("line %d\n", i)
	}
	return s
}

func TestPatchCode(t *testing.T) {
	cases := []struct {
		src   string
		code  bool
		added int
	}{
		{"*** Begin Patch\n*** Update File: a.go\n@@\n-x\n+y\n+z\n*** End Patch", true, 2},
		{`"*** Begin Patch\n*** Add File: a.go\n+y\n*** Add File: docs/b.md\n+1\n+2\n*** End Patch"`, true, 1},
		{`"*** Begin Patch\n*** Update File: README.md\n+1\n*** End Patch"`, false, 0},
		{"*** Begin Patch\n*** Delete File: old.go\n*** End Patch", true, 0},
		{"+a\n+b", true, 1},
	}
	for _, c := range cases {
		code, added := patchCode(c.src)
		if code != c.code || added != c.added {
			t.Errorf("patchCode(%q) = %v, %d, want %v, %d", c.src, code, added, c.code, c.added)
		}
	}
}

func TestAddedLines(t *testing.T) {
	cases := []struct {
		prev, next string
		want       int
	}{
		{"", "", 0},
		{"", "a\n", 1},
		{"a\nb", "a\nb", 0},
		{"a\nb", "b\na\nc", 1},
		{"a", "a\na\n", 1},
	}
	for _, c := range cases {
		if got := addedLines(c.prev, c.next); got != c.want {
			t.Errorf("addedLines(%q, %q) = %d, want %d", c.prev, c.next, got, c.want)
		}
	}
}

func TestPercentile(t *testing.T) {
	s := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if got := percentile(s, 50); got != 5 {
		t.Errorf("p50 = %d, want 5", got)
	}
	if got := percentile(s, 90); got != 9 {
		t.Errorf("p90 = %d, want 9", got)
	}
	if got := percentile([]int{7}, 90); got != 7 {
		t.Errorf("p90 of one = %d, want 7", got)
	}
	if got := percentile(nil, 50); got != 0 {
		t.Errorf("p50 of none = %d, want 0", got)
	}
}
