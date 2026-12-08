// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Each harness gets its own row, from its own hook runs only; direct calls
// carry no session and are one "direct" row of their own, whatever harness
// their row names. Read-back bytes are already subtracted.
func TestPaneRows_PerHarnessHookDirectAndReadBack(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339)
	hook := execwrap.Event{TS: now, Harness: "claude-code", Session: "s1", RawBytes: 4400, EmittedBytes: 400, Compacted: true, RetrievedBytes: 400}
	direct := execwrap.Event{TS: now, Harness: "claude-code", RawBytes: 1000, EmittedBytes: 1000}
	codex := execwrap.Event{TS: now, Harness: "codex", Session: "s2", RawBytes: 800, EmittedBytes: 0, Compacted: true}
	rows := buildPaneRows(nil, []execwrap.Event{hook, direct, codex}, accounting.Scope{Kind: accounting.ScopeDays, Days: 30})
	if len(rows) != 3 || rows[0].Harness != "claude-code" || rows[1].Harness != "codex" || rows[2].Harness != accounting.DirectHarness {
		t.Fatalf("rows = %+v", rows)
	}
	c := rows[0]
	if c.Commands != 1 || c.Compacted != 1 || c.HookCommands != 1 || c.DirectCommands != 0 {
		t.Errorf("claude-code runs = %+v", c)
	}
	if c.SavedBytes != 3600 || c.TokensSaved != 900 || c.RetrievedBytes != 400 || c.RawBytes != 4400 {
		t.Errorf("claude-code bytes = %+v, want 3600 net saved of 4400 raw", c)
	}
	if rows[1].TokensSaved != 200 || rows[1].CutPct != 100 {
		t.Errorf("codex = %+v", rows[1])
	}
	if d := rows[2]; d.Commands != 1 || d.HookCommands != 0 || d.DirectCommands != 1 || d.RawBytes != 1000 {
		t.Errorf("direct = %+v", d)
	}
}
