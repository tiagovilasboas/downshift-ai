// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func rowLine(ts string) string {
	return `{"ts":"` + ts + `","entry":"hook","raw_bytes":10,"emitted_bytes":5,"compacted":true}`
}

// A long line, a malformed line or an unreadable generation never hides the
// rows around it, and the read says what it lost.
func TestReadEventsStats(t *testing.T) {
	long := `{"ts":"x","family":"` + strings.Repeat("a", 200<<10) + `"}`  // valid JSON, 200 KiB, under the bound
	tooLong := `{"ts":"x","family":"` + strings.Repeat("a", 2<<20) + `"}` // over MaxLogLine
	cases := []struct {
		name        string
		files       map[string][]string // name under the dir -> lines
		unreadable  string              // a generation turned into a directory
		wantRows    int
		wantSkipped int
		wantFailed  int
	}{
		{"200 KiB line between rows is read as a row", map[string][]string{"exec-events.jsonl": {rowLine("2026-01-01T00:00:00Z"), long, rowLine("2026-01-02T00:00:00Z")}}, "", 3, 0, 0},
		{"over-long line is skipped and counted", map[string][]string{"exec-events.jsonl": {rowLine("2026-01-01T00:00:00Z"), tooLong, rowLine("2026-01-02T00:00:00Z")}}, "", 2, 1, 0},
		{"malformed line is counted", map[string][]string{"exec-events.jsonl": {rowLine("2026-01-01T00:00:00Z"), "not json", rowLine("2026-01-02T00:00:00Z")}}, "", 2, 1, 0},
		{"unreadable middle generation keeps the newer rows", map[string][]string{
			"exec-events.jsonl.3": {rowLine("2026-01-01T00:00:00Z")},
			"exec-events.jsonl.1": {rowLine("2026-01-03T00:00:00Z")},
			"exec-events.jsonl":   {rowLine("2026-01-04T00:00:00Z")},
		}, "exec-events.jsonl.2", 3, 0, 1},
		{"clean log", map[string][]string{"exec-events.jsonl": {rowLine("2026-01-01T00:00:00Z")}}, "", 1, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, lines := range tc.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.unreadable != "" {
				// A directory where a log file should be: opening it succeeds, reading fails.
				if err := os.Mkdir(filepath.Join(dir, tc.unreadable), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			evs, st, _ := ReadEventsStats(filepath.Join(dir, "exec-events.jsonl"))
			if len(evs) != tc.wantRows || st.SkippedLines != tc.wantSkipped || st.FailedFiles != tc.wantFailed {
				t.Fatalf("rows=%d skipped=%d failed=%d, want %d/%d/%d", len(evs), st.SkippedLines, st.FailedFiles, tc.wantRows, tc.wantSkipped, tc.wantFailed)
			}
			if st.Partial() != (tc.wantSkipped+tc.wantFailed > 0) {
				t.Fatalf("Partial() = %v for %+v", st.Partial(), st)
			}
		})
	}
}
