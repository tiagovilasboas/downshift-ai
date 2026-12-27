// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
)

// A changed file read twice leaves sizes on the second row, nothing that names
// the file, and one report line.
func TestPostRun_ChangedRereadRowAndReportLine(t *testing.T) {
	state := postRunEnv(t, true)
	file := filepath.Join(t.TempDir(), "secretname.go")
	text := func(mark string) string {
		var b strings.Builder
		for i := 0; i < 100; i++ {
			fmt.Fprintf(&b, "func handler%03d() {}\n", i)
		}
		return b.String() + mark
	}
	for i, body := range []string{text("// one\n"), text("// two, longer\n")} {
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(time.Duration(i-10) * time.Minute)
		if err := os.Chtimes(file, at, at); err != nil {
			t.Fatal(err)
		}
		raw := postPayload(t, "Read", map[string]any{"file_path": file},
			map[string]any{"type": "text", "file": map[string]any{"filePath": file, "content": body}})
		_, commit := postRunAnswer(portFor("claude-code"), raw, map[string]any{})
		commit()
	}
	rows := execRows(t, state)
	if len(rows) != 2 || rows[0].RereadBytes != 0 {
		t.Fatalf("rows = %+v, want two, the first without a re-read", rows)
	}
	second := rows[1]
	if second.RereadBytes != second.EmittedBytes || second.RereadDiffBytes <= 0 || second.RereadDiffBytes >= second.RereadBytes {
		t.Fatalf("second row = %+v, want sizes of the re-read and a smaller diff", second)
	}
	logged, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(logged, []byte("secretname")) || bytes.Contains(logged, []byte("handler")) {
		t.Fatalf("rows carry a path or content: %s", logged)
	}

	// A row written before the fields still counts as a run, not a re-read.
	old := rows[0]
	old.RereadBytes, old.RereadDiffBytes = 0, 0
	detail := accounting.BuildCompactionDetail(append(rows, old), nil, accounting.Scope{}, time.Now())
	c := detail.Harnesses[0].ChangedRereads
	if c == nil || c.Reads != 1 || c.DiffReads != 1 || c.Unknown() != 0 || c.DiffBytes != second.RereadDiffBytes {
		t.Fatalf("changed re-reads = %+v", c)
	}
	other := second
	other.Harness = "other-harness"
	both := accounting.BuildCompactionDetail(append(rows, other), nil, accounting.Scope{}, time.Now()).Harnesses
	if len(both) != 2 || both[0].ChangedRereads == nil || both[1].ChangedRereads == nil || *both[0].ChangedRereads != *both[1].ChangedRereads {
		t.Fatalf("two harness names = %+v, want the same counts for each", both)
	}
	var md, txt bytes.Buffer
	printCompactionDetailMarkdown(&md, detail)
	printCompactionDetailText(&txt, detail)
	for _, out := range []string{md.String(), txt.String()} {
		if strings.Count(out, "Changed-file re-reads (observed only): 1,") != 1 {
			t.Fatalf("report lacks the one line:\n%s", out)
		}
	}
	none, err := json.Marshal(accounting.BuildCompactionDetail(rows[:1], nil, accounting.Scope{}, time.Now()))
	if err != nil || bytes.Contains(none, []byte("changed_rereads")) {
		t.Fatalf("json without a re-read = %s, %v", none, err)
	}
}
