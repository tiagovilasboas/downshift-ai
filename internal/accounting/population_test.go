// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

func entryExec(entry, session, harness string, raw, emitted int64) execwrap.Event {
	ev := exec(session, time.Hour, raw, emitted, true)
	ev.Entry, ev.Harness = entry, harness
	return ev
}

// The headline (Compactor, ledger, tokens saved) counts every run: hook,
// post-run and direct. Direct (entry direct, or a legacy row with no entry and
// no session) is the "of which" from direct runs, already in the headline.
func TestComputeHeadlineIncludesDirectRuns(t *testing.T) {
	hook := entryExec("hook", "s1", "claude-code", 1000, 100)
	post := entryExec("post_tool_use", "s1", "claude-code", 2000, 200)
	legacySession := entryExec("", "s1", "", 400, 0)
	direct := entryExec("direct", "", "claude-code", 100000, 1000)
	legacyDirect := entryExec("", "", "", 8000, 0)
	cases := []struct {
		name                      string
		execs                     []execwrap.Event
		scope                     Scope
		commands, saved           int64
		directCommands, directCut int64
	}{
		{"hook rows only", []execwrap.Event{hook, post, legacySession}, Scope{Kind: ScopeDays, Days: 30}, 3, 3100, 0, 0},
		{"direct inside", []execwrap.Event{hook, direct, legacyDirect}, Scope{Kind: ScopeDays, Days: 30}, 3, 900 + 107000, 2, 107000},
		{"all time", []execwrap.Event{direct, post}, Scope{Kind: ScopeAll}, 2, 1800 + 99000, 1, 99000},
		{"session has no direct run", []execwrap.Event{hook, direct}, Scope{Kind: ScopeSession, SessionHash: "s1"}, 1, 900, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := ComputeWithRetrievals(nil, c.execs, []execwrap.Retrieval{}, c.scope)
			if n.Compactor.Commands != c.commands || n.Compactor.SavedBytes != c.saved {
				t.Fatalf("headline = %+v, want %d commands, %d saved", n.Compactor, c.commands, c.saved)
			}
			if n.Direct.Commands != c.directCommands || n.Direct.SavedBytes != c.directCut {
				t.Fatalf("direct = %+v, want %d commands, %d saved", n.Direct, c.directCommands, c.directCut)
			}
			if n.Ledger.CompactorSaved != c.saved/execwrap.BytesPerToken || n.TokensSavedEstimate != c.saved/execwrap.BytesPerToken {
				t.Fatalf("ledger %d, tokens %d, want %d", n.Ledger.CompactorSaved, n.TokensSavedEstimate, c.saved/execwrap.BytesPerToken)
			}
			if n.Ledger.DirectSaved != c.directCut/execwrap.BytesPerToken {
				t.Fatalf("ledger direct %d, want %d", n.Ledger.DirectSaved, c.directCut/execwrap.BytesPerToken)
			}
		})
	}
}

// The direct runs get their own printed line, never silently dropped.
func TestDirectScopeLine(t *testing.T) {
	scope := Scope{Kind: ScopeDays, Days: 30}
	if got := DirectScopeLine(Compactor{}, scope); got != "" {
		t.Fatalf("no direct run: %q, want empty", got)
	}
	got := DirectScopeLine(Compactor{Commands: 3, Compacted: 2, RawBytes: 4 << 20, SavedBytes: 2 << 20, Tokens: 524288}, scope)
	for _, want := range []string{"Of which direct runs", "last 30 days", "already in the figures above", "50%", "2.0 MiB of 4.0 MiB", "3 runs, 2 compacted", "524k"} {
		if !strings.Contains(got, want) {
			t.Errorf("line %q lacks %q", got, want)
		}
	}
}

// Byte figures divide by 1024 and say so.
func TestCompactorScopeLineBinaryUnits(t *testing.T) {
	got := CompactorScopeLine(Compactor{Commands: 1, Compacted: 1, RawBytes: 3 << 20, SavedBytes: 1536, RetrievedBytes: 1 << 20}, Scope{Kind: ScopeDays, Days: 30})
	for _, want := range []string{"1.5 KiB of 3.0 MiB", "1.0 MiB read back"} {
		if !strings.Contains(got, want) {
			t.Errorf("line %q lacks %q", got, want)
		}
	}
	if strings.Contains(got, " MB") || strings.Contains(got, " KB") {
		t.Errorf("line %q keeps a decimal unit label on binary figures", got)
	}
}

// Per-harness figures apply the retrieval log once over the whole window: an
// id kept by runs in two harnesses is charged once, not once per harness.
func TestByHarnessAppliesReadBackOnce(t *testing.T) {
	const id = "cccccccccccc"
	a := entryExec("hook", "s1", "claude-code", 1000, 100)
	b := entryExec("hook", "s2", "codex", 1000, 100)
	a.Kept, b.Kept = id, id
	d := entryExec("direct", "", "claude-code", 500, 50)
	reads := []execwrap.Retrieval{{TS: time.Now().UTC().Format(time.RFC3339), Kept: id, Bytes: 600}}
	rows := byHarnessAt(nil, []execwrap.Event{a, b, d}, reads, Scope{Kind: ScopeDays, Days: 30}, time.Now())
	var retrieved, saved int64
	for _, n := range rows {
		retrieved += n.Compactor.RetrievedBytes
		saved += n.Compactor.SavedBytes
	}
	// The direct row's Compactor is its direct run (450 saved): every row's
	// headline is all its runs, so the rows sum to every cut once.
	if retrieved != 600 || saved != 1800-600+450 {
		t.Fatalf("read back %d, saved %d over harnesses, want 600 and 1650", retrieved, saved)
	}
	dr, ok := rows[DirectHarness]
	if !ok || dr.Direct.Commands != 1 || dr.Compactor.Commands != 1 {
		t.Fatalf("direct row = %+v, want the direct run apart from claude-code", dr)
	}
	if rows["claude-code"].Compactor.Commands != 1 || rows["claude-code"].Direct.Commands != 0 {
		t.Fatalf("claude-code row = %+v, want only its hook run", rows["claude-code"].Compactor)
	}
}

// A context-compress row has no session: it is a direct run, filed under the
// no-harness reason. With a session it would belong to that session.
func TestContextCompressRowIsDirect(t *testing.T) {
	if !isDirectExec(entryExec(execwrap.EntryContextCompress, "", "unknown", 100, 10)) {
		t.Fatal("sessionless context_compress row must be direct")
	}
	if isDirectExec(entryExec(execwrap.EntryContextCompress, "s1", "unknown", 100, 10)) {
		t.Fatal("a context_compress row with a session is not direct")
	}
	if UnknownHarnessReason(execwrap.EntryContextCompress) != UnknownNoHarnessEnv {
		t.Fatal("context_compress must file under no_harness_env")
	}
}

// An MCP tool cut row has no session: Compute counts it as a direct run, apart
// from the headline, and it files under the no-harness reason.
func TestMCPToolRowCountsAsDirect(t *testing.T) {
	row := entryExec(execwrap.EntryMCPTool, "", "unknown", 20000, 16045)
	row.Family = execwrap.FamilyMCPServer
	hook := entryExec("hook", "s1", "claude-code", 1000, 100)
	n := ComputeWithRetrievals(nil, []execwrap.Event{hook, row}, []execwrap.Retrieval{}, Scope{Kind: ScopeDays, Days: 30})
	if n.Direct.Commands != 1 || n.Direct.SavedBytes != 3955 {
		t.Fatalf("direct = %+v, want the mcp_tool row (3955 bytes saved)", n.Direct)
	}
	if n.Compactor.Commands != 2 || n.Compactor.SavedBytes != 900+3955 {
		t.Fatalf("headline = %+v, want the hook run and the mcp_tool row", n.Compactor)
	}
	if UnknownHarnessReason(execwrap.EntryMCPTool) != UnknownNoHarnessEnv {
		t.Fatal("mcp_tool must file under no_harness_env")
	}
}

// A legacy row with entry "unknown" and no session is a direct run, as a row
// with no entry is, so the strictest-cap rule and the direct split agree.
func TestUnknownEntryWithoutSessionIsDirect(t *testing.T) {
	if !isDirectExec(entryExec("unknown", "", "", 100, 10)) || isDirectExec(entryExec("unknown", "s1", "", 100, 10)) {
		t.Fatal("entry unknown: direct without a session, hook side with one")
	}
}

// A direct run that named its harness and took that harness's session belongs
// to the session: it is not in the direct split, and a session scope sees it.
func TestDirectRunWithSessionIsNotDirect(t *testing.T) {
	if isDirectExec(entryExec(execwrap.EntryDirect, "s1", "codex", 100, 10)) {
		t.Fatal("a direct run with a session must count for its session")
	}
	if !isDirectExec(entryExec(execwrap.EntryDirect, "", "codex", 100, 10)) {
		t.Fatal("a direct run with no session stays direct")
	}
}
