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
	recordMCPCut("collect", 20000, 16045)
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
