// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

func TestStepWording(t *testing.T) {
	tools, _ := unusedToolsStep(UnusedToolsFact{Harness: "claude-code", Tools: 3, Sessions: 12, Tokens: 900})
	mcp, _ := unusedMCPStep(UnusedMCPFact{Harness: "claude-code", Server: "srv", Chars: 100, Sessions: 7})
	main, _ := mainWorkStep(MainWorkFact{Harness: "claude-code", Frontier: minCountStep})
	cases := []struct {
		name  string
		title string
		want  []string
	}{
		{"deny tools", tools.Title, []string{"12 sessions observed", "re-allow it", "deny list"}},
		{"unused mcp", mcp.Title, []string{"7 sessions", "enable it again"}},
		{"delegation", main.Title, []string{"quota (rate-limit units), not tokens"}},
	}
	for _, c := range cases {
		for _, w := range c.want {
			if !strings.Contains(c.title, w) {
				t.Errorf("%s: title %q lacks %q", c.name, c.title, w)
			}
		}
	}
}

func TestMissingCostNoteOlderWriter(t *testing.T) {
	cases := []struct {
		name         string
		upper, older int64
		want, absent string
	}{
		{"none older", 1000, 0, "", "older Downshift"},
		{"minority", 1000, 400, "Part of it is from sessions logged by an older Downshift", "Most of it"},
		{"majority", 1000, 900, "Most of it is from sessions logged by an older Downshift", "Part of it"},
	}
	for _, c := range cases {
		n := MissingCostNote(MissingCost{UpperBytes: c.upper, Parts: []string{"steering"}, OlderBytes: c.older})
		if c.want != "" && !strings.Contains(n, c.want) || strings.Contains(n, c.absent) {
			t.Errorf("%s: note %q, want %q and no %q", c.name, n, c.want, c.absent)
		}
		if !strings.Contains(n, "an estimate, not subtracted") {
			t.Errorf("%s: note lost the estimate qualifier: %q", c.name, n)
		}
	}
}

func TestOlderSessions(t *testing.T) {
	at := func(h int) string { return time.Date(2026, 12, 10, h, 0, 0, 0, time.UTC).Format(time.RFC3339) }
	evs := []execwrap.Event{
		{TS: at(1), Entry: execwrap.EntryHook, Harness: "codex", Session: "old"},
		{TS: at(5), Passthrough: execwrap.PassthroughAdded, Entry: execwrap.EntryAddedFixedContext, Harness: "codex", Session: "new", AddedBytes: 10},
		{TS: at(6), Entry: execwrap.EntryHook, Harness: "codex", Session: "new"},
		{TS: at(1), Entry: execwrap.EntryHook, Harness: "other", Session: "x"},
	}
	got := olderSessions(evs)
	if !got[sessionKey{"codex", "old"}] || got[sessionKey{"codex", "new"}] || got[sessionKey{"other", "x"}] {
		t.Errorf("olderSessions = %v", got)
	}
	sz := FixedSizes{Steering: func(string) int { return 100 }}
	m := MissingCostUpper(evs, Scope{Kind: ScopeAll}, time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC), true, sz)
	if m.OlderBytes <= 0 || m.OlderBytes > m.UpperBytes {
		t.Errorf("MissingCostUpper = %+v, want OlderBytes within UpperBytes", m)
	}
}
