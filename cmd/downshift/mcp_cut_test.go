// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// The MCP edge writes one sizes-only exec row for a cut.
func TestRecordMCPCutWritesOneRow(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	recordMCPCut("collect", "", 20000, 16045)
	path, _ := execwrap.EventsPath()
	evs, err := execwrap.ReadEvents(path)
	if err != nil || len(evs) != 1 {
		t.Fatalf("rows = %d, err %v", len(evs), err)
	}
	ev := evs[0]
	if ev.Entry != execwrap.EntryMCPTool || ev.Family != execwrap.FamilyMCPServer || !ev.Compacted ||
		ev.RawBytes != 20000 || ev.EmittedBytes != 16045 || ev.Session != "" || ev.Kept != "" {
		t.Fatalf("row = %+v", ev)
	}
	n := accounting.Compute(nil, evs, accounting.Scope{Kind: accounting.ScopeAll})
	if n.Compactor.Commands != 1 || n.Direct.Commands != 1 || n.Direct.SavedBytes != 3955 {
		t.Fatalf("headline = %+v, direct = %+v", n.Compactor, n.Direct)
	}
}

// A cut of a known client carries its harness and session, like the added
// rows, and counts for that session; an unknown or probe client does not.
func TestRecordMCPCutOwner(t *testing.T) {
	cases := []struct {
		name, client, env string
		harness           string
		session           bool
		rows              int
	}{
		{"claude code with session", "claude-code", "sess-1", "claude-code", true, 1},
		{"unknown client", "mystery", "sess-1", "unknown", false, 1},
		{"no client", "", "sess-1", "unknown", false, 1},
		{"doctor probe", mcpDoctorClientName, "sess-1", "", false, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(paths.EnvStateDir, t.TempDir())
			t.Setenv("CLAUDE_CODE_SESSION_ID", c.env)
			recordMCPCut("collect", c.client, 20000, 16045)
			path, _ := execwrap.EventsPath()
			evs, _ := execwrap.ReadEvents(path)
			if len(evs) != c.rows {
				t.Fatalf("rows = %d, want %d", len(evs), c.rows)
			}
			if c.rows == 0 {
				return
			}
			if evs[0].Harness != c.harness || (evs[0].Session != "") != c.session {
				t.Fatalf("row harness %q session %q", evs[0].Harness, evs[0].Session)
			}
			n := accounting.Compute(nil, evs, accounting.Scope{Kind: accounting.ScopeAll})
			if wantDirect := map[bool]int64{true: 0, false: 1}[c.session]; n.Direct.Commands != wantDirect {
				t.Fatalf("direct = %+v", n.Direct)
			}
		})
	}
}
