// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"path/filepath"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// A providers result is an added_mcp row labelled Part providers; any other
// tool's row carries no Part. Byte counts only.
func TestRecordMCPAddedLabelsProviders(t *testing.T) {
	state := t.TempDir()
	t.Setenv(paths.EnvStateDir, state)
	cases := []struct {
		tool, part string
		n          int
	}{
		{"providers", execwrap.PartProviders, 700},
		{"plan", "", 300},
		{"status", "", 120},
	}
	for _, c := range cases {
		recordMCPAdded(c.tool, "someone-else", c.n)
	}
	evs, err := execwrap.ReadEvents(filepath.Join(state, execwrap.EventsFileName))
	if err != nil || len(evs) != len(cases) {
		t.Fatalf("rows %d err %v", len(evs), err)
	}
	for i, c := range cases {
		if evs[i].Entry != execwrap.EntryAddedMCP || evs[i].Part != c.part || evs[i].AddedBytes != int64(c.n) {
			t.Errorf("%s: got entry %q part %q bytes %d", c.tool, evs[i].Entry, evs[i].Part, evs[i].AddedBytes)
		}
	}
}
