// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
)

// One honored, one not found and one unverified post-run row, read through a
// fake transcript reader: the report counts them per harness, and the bytes of
// the not-found cut are not saved, so net = gross - not honored.
func TestReportNetsPostRunCutsTheHarnessDidNotHonor(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339)
	row := func(harness, kept string, raw int64) execwrap.Event {
		return execwrap.Event{TS: now, Family: "other", RawBytes: raw, EmittedBytes: 100, Compacted: true,
			ExitClass: execwrap.ExitClassZero, Entry: postrun.Entry, Harness: harness, Kept: kept, Session: "s"}
	}
	evs := []execwrap.Event{
		row("claude-code", "idhonored", 1100), // the transcript has it at 100 bytes
		row("claude-code", "idmissing", 2100), // readable transcript, no such id
		row("claude-code", "", 3100),          // no kept id: nothing to join on
		row("cursor", "idcursor", 4100),       // no transcript reader for this harness
	}
	reads := 0
	readerFor := func(h string) hookport.ReadToolResultsFunc {
		if h != "claude-code" {
			return nil
		}
		return func(ids []string) hookport.ToolResults {
			reads++
			return hookport.ToolResults{Readable: true, Samples: []hookport.ToolResultSample{{ID: "idhonored", Bytes: 100}}}
		}
	}
	out := accounting.ApplyHonor(evs, postRunHonorClassifier(readerFor))
	if reads != 1 {
		t.Errorf("transcript reads = %d, want 1 for the harness, not one per row", reads)
	}
	by := accounting.ByHarness(nil, out, accounting.Scope{Kind: accounting.ScopeAll})

	c := by["claude-code"].Compactor
	if c.Honor == nil || *c.Honor != (execwrap.HonorCounts{Honored: 1, NotFound: 1, Unverified: 1}) {
		t.Fatalf("claude-code honor = %+v, want 1 honored, 1 not found, 1 unverified", c.Honor)
	}
	if c.GrossCutBytes != 6000 || c.NotHonoredBytes != 2000 || c.SavedBytes != 4000 {
		t.Errorf("gross %d, not honored %d, net %d, want 6000, 2000, 4000", c.GrossCutBytes, c.NotHonoredBytes, c.SavedBytes)
	}
	if line := accounting.HonorText(c); !strings.Contains(line, "1 honored · 1 not found · 1 unverified") {
		t.Errorf("honor text = %q", line)
	}

	cur := by["cursor"].Compactor
	if cur.Honor == nil || cur.Honor.Unverified != 1 || cur.Honor.Honored+cur.Honor.NotFound != 0 || cur.SavedBytes != 4000 {
		t.Errorf("cursor honor = %+v net %d, want one unverified row counted as saved", cur.Honor, cur.SavedBytes)
	}
}
