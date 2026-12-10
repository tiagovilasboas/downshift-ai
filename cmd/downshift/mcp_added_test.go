// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/mcp/tools"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func readRows(t *testing.T) []execwrap.Event {
	t.Helper()
	path, _ := execwrap.EventsPath()
	evs, err := execwrap.ReadEvents(path)
	if err != nil {
		t.Fatal(err)
	}
	return evs
}

// An MCP result of N bytes yields one added row of N bytes; retrieve yields none.
func TestMCPResultsAreLoggedAsAddedContext(t *testing.T) {
	cases := []struct {
		tool  string
		n     int
		wantN int
	}{
		{"providers", 4096, 4096},
		{"status", 10, 10},
		{tools.RetrieveTool, 9000, 0},
	}
	for _, c := range cases {
		t.Run(c.tool, func(t *testing.T) {
			t.Setenv(paths.EnvStateDir, t.TempDir())
			ts := tools.WithAdded([]tools.Tool{{Name: c.tool, Handler: func(context.Context, json.RawMessage) (tools.Result, error) {
				return tools.Result{Text: strings.Repeat("a", c.n)}, nil
			}}}, recordMCPAdded)
			if _, err := ts[0].Handler(context.Background(), nil); err != nil {
				t.Fatal(err)
			}
			evs := readRows(t)
			if c.wantN == 0 {
				if len(evs) != 0 {
					t.Fatalf("rows = %+v, want none", evs)
				}
				return
			}
			if len(evs) != 1 {
				t.Fatalf("rows = %d, want 1", len(evs))
			}
			ev := evs[0]
			if ev.Entry != execwrap.EntryAddedMCP || ev.Passthrough != execwrap.PassthroughAdded || ev.AddedBytes != int64(c.wantN) || ev.Session != "" {
				t.Fatalf("row = %+v", ev)
			}
		})
	}
}

// One hook cut plus one added_mcp row: net = cut - added, and the added bytes
// stay in the headline bucket (never the direct one), named by kind.
func TestAddedMCPNetsAgainstTheHeadline(t *testing.T) {
	now := time.Now()
	cut := execwrap.Event{TS: now.UTC().Format(time.RFC3339), Family: "go-test", RawBytes: 10000, EmittedBytes: 1000,
		ExitClass: execwrap.ExitClassZero, Compacted: true, Entry: "hook", Session: "s1", Harness: "claude-code"}
	added := execwrap.AddedEvent(execwrap.EntryAddedMCP, "unknown", "", 1500, now)
	n := accounting.Compute(nil, []execwrap.Event{cut, added}, accounting.Scope{Kind: accounting.ScopeAll})
	c := n.Compactor
	if c.GrossCutBytes != 9000 || c.AddedBytes != 1500 || c.SavedBytes != 7500 {
		t.Fatalf("gross %d added %d net %d, want 9000 1500 7500", c.GrossCutBytes, c.AddedBytes, c.SavedBytes)
	}
	if n.Direct.AddedBytes != 0 || n.Direct.SavedBytes != 0 {
		t.Fatalf("added_mcp leaked into direct: %+v", n.Direct)
	}
	if c.AddedByKind[execwrap.EntryAddedMCP] != 1500 || !strings.Contains(n.Display.Compactor, "Added context: 1500 bytes (added_mcp 1500)") {
		t.Fatalf("kind not named: %v / %q", c.AddedByKind, n.Display.Compactor)
	}
	by := accounting.ByHarness(nil, []execwrap.Event{cut, added}, accounting.Scope{Kind: accounting.ScopeAll})
	if by["unknown"].Compactor.AddedBytes != 1500 || by["unknown"].Compactor.SavedBytes != -1500 || by["claude-code"].Compactor.SavedBytes != 9000 {
		t.Fatalf("by harness = %+v", by)
	}
}
