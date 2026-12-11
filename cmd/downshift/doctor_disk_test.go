// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func TestCheckDiskUse(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.json"), strings.Repeat("x", 2048))
	writeFile(t, filepath.Join(dir, "sub", "b.log"), "y")
	rep := &doctorReport{}
	checkDiskUse(rep, dir)
	c := rep.Checks[0]
	if c.Status != doctorOK || !strings.Contains(c.Detail, "in 2 files") || strings.Contains(c.Detail, "a.json") || c.Fix != "" {
		t.Fatalf("unexpected check %+v", c)
	}
}

func TestCheckDiskUse_WarnsAboveThreshold(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "big"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(doctorDiskWarnBytes + 1); err != nil {
		t.Fatal(err)
	}
	f.Close()
	rep := &doctorReport{}
	checkDiskUse(rep, dir)
	c := rep.Checks[0]
	if c.Status != doctorWarn || c.Fix != doctorDiskFix {
		t.Fatalf("want warn with fix, got %+v", c)
	}
}

// The doctor's own MCP probe must leave no added row and no stamp.
func TestDoctorProbeWritesNothing(t *testing.T) {
	state := t.TempDir()
	t.Setenv(paths.EnvStateDir, state)
	recordMCPAdded("tool", mcpDoctorClientName, 1000)
	recordMCPFixed(mcpDoctorClientName, 1000)
	stampMCPInstructions(mcpDoctorClientName, 1000)
	entries, _ := os.ReadDir(state)
	if len(entries) != 0 {
		t.Fatalf("doctor probe wrote %d entries to the state dir", len(entries))
	}
	// Control: another client does write.
	recordMCPAdded("tool", "someone-else", 1000)
	if _, err := os.Stat(filepath.Join(state, execwrap.EventsFileName)); err != nil {
		t.Fatalf("control client wrote no row: %v", err)
	}
}
