// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// The cut is logged only once the answer is out: postRunAnswer alone writes
// no row, and commit writes the compacted one.
func TestPostRun_RowWrittenOnCommitOnly(t *testing.T) {
	state := postRunEnv(t, true)
	_, commit := postRunAnswer(portFor("claude-code"), bashPost(t, "go test -v ./... 2>&1 | awk 'NF'", verboseGoTest(800), ""), map[string]any{})
	if n := len(execRows(t, state)); n != 0 {
		t.Fatalf("rows before commit = %d, want 0", n)
	}
	commit()
	rows := execRows(t, state)
	if len(rows) != 1 || !rows[0].Compacted || rows[0].EmittedBytes >= rows[0].RawBytes {
		t.Fatalf("rows after commit = %+v, want one compacted row", rows)
	}
}

// When the adapter cannot carry the replacement (it returns its answer
// unchanged), the row says nothing was cut: a phantom cut is never counted.
func TestPostRun_UndeliveredReplacementCountsNoCut(t *testing.T) {
	state := postRunEnv(t, true)
	port := portFor("claude-code")
	port.ReplaceToolOutput = func(prev any, _ hookport.ToolOutput) any { return prev }
	out, commit := postRunAnswer(port, bashPost(t, "go test -v ./... 2>&1 | awk 'NF'", verboseGoTest(800), ""), map[string]any{"k": "v"})
	if m, _ := out.(map[string]any); m["k"] != "v" {
		t.Fatalf("answer = %v, want the unchanged prev", out)
	}
	commit()
	rows := execRows(t, state)
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	if r := rows[0]; r.Compacted || r.EmittedBytes != r.RawBytes {
		t.Fatalf("row %+v: want emitted == raw and not compacted", r)
	}
}
