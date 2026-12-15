// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/mcp/tools"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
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
// With no client name the row belongs to no harness and no session.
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
			if ev.Entry != execwrap.EntryAddedMCP || ev.Passthrough != execwrap.PassthroughAdded || ev.AddedBytes != int64(c.wantN) || ev.Session != "" || ev.Harness != "unknown" {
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

// The row names the harness from clientInfo.name (data in HarnessCapabilities)
// and the session only where that harness declares an MCP session variable.
func TestMCPAddedRowNamesHarnessAndSession(t *testing.T) {
	const sid = "0f4c2a1e-5b6d-4e7f-8a9b-0c1d2e3f4a5b"
	env := map[string]string{"CLAUDE_CODE_SESSION_ID": sid, "CODEX_THREAD_ID": "t-1"}
	getenv := func(k string) string { return env[k] }
	cases := []struct {
		client, harness, session string
	}{
		{"claude-code", "claude-code", telemetry.HashSessionID(sid)},
		{"Claude-Code", "claude-code", telemetry.HashSessionID(sid)},
		{"codex-mcp-client", "codex", ""},
		{"some-other-client", "unknown", ""},
		{"", "unknown", ""},
	}
	for _, c := range cases {
		h, s := mcpAddedOwner(c.client, getenv)
		if h != c.harness || s != c.session {
			t.Errorf("%q: harness=%q session=%q, want %q %q", c.client, h, s, c.harness, c.session)
		}
	}
	if _, s := mcpAddedOwner("claude-code", func(string) string { return "" }); s != "" {
		t.Errorf("unset session variable must leave the session empty, got %q", s)
	}
}

// End to end through the wrapper: the client name in the call context reaches
// the ledger row as its harness and session.
func TestMCPAddedRowCarriesHarnessFromCallContext(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	const sid = "1a2b3c4d-0000-4000-8000-123456789abc"
	t.Setenv("CLAUDE_CODE_SESSION_ID", sid)
	ts := tools.WithAdded([]tools.Tool{{Name: "providers", Handler: func(context.Context, json.RawMessage) (tools.Result, error) {
		return tools.Result{Text: "xyz"}, nil
	}}}, recordMCPAdded)
	if _, err := ts[0].Handler(tools.WithClient(context.Background(), "claude-code"), nil); err != nil {
		t.Fatal(err)
	}
	evs := readRows(t)
	if len(evs) != 1 || evs[0].Harness != "claude-code" || evs[0].Session != telemetry.HashSessionID(sid) || evs[0].AddedBytes != 3 {
		t.Fatalf("rows = %+v", evs)
	}
}

func TestMCPFixedCharge(t *testing.T) {
	names := []string{"providers", "apply"}
	deferred := 100 + (len("providers") + mcpToolNameOverhead) + (len("apply") + mcpToolNameOverhead)
	cases := []struct {
		name, client string
		full, instr  int
		want         int
	}{
		{"deferring harness", "claude-code", 15157, 100, deferred},
		{"deferring harness, case", "Claude-Code", 15157, 100, deferred},
		{"never above full", "claude-code", 50, 100, 50},
		{"non-deferring harness", "codex-mcp-client", 15157, 100, 15157},
		{"unknown client", "other", 15157, 100, 15157},
		{"empty client", "", 15157, 100, 15157},
	}
	for _, c := range cases {
		if got := mcpFixedCharge(c.client, c.full, c.instr, names); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestRecordMCPFixedSkipsUnattributable(t *testing.T) {
	const sid = "1a2b3c4d-0000-4000-8000-123456789abc"
	cases := []struct {
		name, client, sid string
		rows              int
	}{
		{"known with session", "claude-code", sid, 1},
		{"known, no session", "claude-code", "", 1},
		{"codex, no session env", "codex-mcp-client", "", 1},
		{"unknown client", "other", sid, 0},
		{"empty client", "", sid, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(paths.EnvStateDir, t.TempDir())
			t.Setenv("CLAUDE_CODE_SESSION_ID", c.sid)
			recordMCPFixed(c.client, 1000)
			if got := len(readRows(t)); got != c.rows {
				t.Errorf("rows = %d, want %d", got, c.rows)
			}
		})
	}
}

func TestMCPFixedReconnectPerSession(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	for _, sid := range []string{"session-a", "session-b", "", ""} {
		t.Setenv("CLAUDE_CODE_SESSION_ID", sid)
		recordMCPFixed("claude-code", 1000)
		if sid != "" {
			recordMCPFixed("Claude-Code", 1000)
		}
	}
	if rows := readRows(t); len(rows) != 4 {
		t.Fatalf("got %d charges, want 2 unique sessions and 2 unscoped clients", len(rows))
	}
}

func TestMCPFixedConcurrentReconnect(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	t.Setenv("CLAUDE_CODE_SESSION_ID", "shared-session")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { recordMCPFixed("claude-code", 1000) })
	}
	wg.Wait()
	rows := readRows(t)
	if len(rows) != 1 || rows[0].AddedBytes != 1000 || rows[0].Session != telemetry.HashSessionID("shared-session") {
		t.Fatalf("concurrent reconnects charged %+v", rows)
	}
}
