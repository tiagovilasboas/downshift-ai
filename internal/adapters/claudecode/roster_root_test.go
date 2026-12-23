// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Large records after the last assistant turn must not cost the orchestrator
// its model: the reader looks further back once, then remembers it.
func TestScanParentKeepsTheModelPastLargeRecords(t *testing.T) {
	const turn = `{"type":"assistant","effort":"high","message":{"model":"claude-root-1"}}` + "\n"
	big := `{"type":"user","message":{"content":"` + strings.Repeat("x", 700<<10) + `"}}` + "\n"
	path := filepath.Join(t.TempDir(), "parent.jsonl")
	grow := func(s string) {
		t.Helper()
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err := f.WriteString(s); err != nil {
			t.Fatal(err)
		}
	}
	check := func(when, model string) {
		t.Helper()
		if got := scanParent(path); got.model != model || got.effort != "high" {
			t.Fatalf("%s: model %q effort %q, want %q high", when, got.model, got.effort, model)
		}
	}
	grow(turn + big + big)
	check("turn behind the tail, never read before", "claude-root-1")
	grow(strings.Repeat(big, 26)) // past how far back the reader looks
	check("turn out of reach, read before", "claude-root-1")
	grow(strings.Replace(turn, "root-1", "root-2", 1))
	check("a newer turn", "claude-root-2")
}
