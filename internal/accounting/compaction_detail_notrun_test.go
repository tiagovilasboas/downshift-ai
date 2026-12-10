// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Regression: the detail counted refused and retrieve rows as commands of a
// family while the headline (SummarizeEvents) left them out, so on real data
// the hook families summed 40,937 runs against a headline of 40,860 (77
// retrieves) and the direct ones 2,033 against 1,923 (110 refused). Now the
// headline Compactor and Direct counts equal the sum of the families, and the
// rows that ran no program are named apart in NotRuns.
func TestBuildCompactionDetail_HeadlineEqualsFamiliesPlusNotRuns(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	ts := now.Add(-time.Hour).Format(time.RFC3339)
	hook := func(fam execwrap.Family, compacted bool, pass string) execwrap.Event {
		return execwrap.Event{TS: ts, Entry: "hook", Session: "s", Harness: "claude-code", Family: fam,
			RawBytes: 4000, EmittedBytes: 400, Compacted: compacted, Passthrough: pass}
	}
	direct := func(pass string) execwrap.Event {
		return execwrap.Event{TS: ts, Entry: "direct", Harness: "claude-code", Family: "curl", RawBytes: 10, EmittedBytes: 10, Passthrough: pass}
	}
	evs := []execwrap.Event{
		hook("curl", true, ""),
		hook("go-test", false, execwrap.PassthroughSmallOutput),
		hook("", false, execwrap.PassthroughRetrieve), // a retrieve through the hook
		hook("", false, execwrap.PassthroughRefused),
		{TS: ts, Entry: execwrap.EntryAddedNudge, Session: "s", Harness: "claude-code", Passthrough: execwrap.PassthroughAdded, AddedBytes: 50},
		direct(""),
		direct(execwrap.PassthroughRefused),
		direct(execwrap.PassthroughRefused),
	}
	scope := Scope{Kind: ScopeAll}
	n := computeAt(nil, evs, nil, scope, now)
	byName := map[string]HarnessCompaction{}
	for _, h := range BuildCompactionDetail(evs, nil, scope, now).Harnesses {
		byName[h.Harness] = h
	}
	check := func(name string, h HarnessCompaction, headline, compacted int64, notRuns map[string]int64) {
		t.Helper()
		var fams, famCompacted int64
		for _, f := range h.Families {
			fams += f.Commands
			famCompacted += f.Compacted
		}
		if h.Commands != headline || fams != headline || h.Compacted != compacted || famCompacted != compacted {
			t.Errorf("%s: commands %d, families %d, compacted %d/%d; headline %d runs, %d compacted",
				name, h.Commands, fams, h.Compacted, famCompacted, headline, compacted)
		}
		for _, r := range h.NotCompacted {
			if r.Reason == execwrap.PassthroughRefused || r.Reason == execwrap.PassthroughRetrieve {
				t.Errorf("%s: %q counted as a run not compacted", name, r.Reason)
			}
		}
		got := map[string]int64{}
		for _, r := range h.NotRuns {
			got[r.Reason] = r.Count
		}
		if len(got) != len(notRuns) {
			t.Errorf("%s: not runs %v, want %v", name, got, notRuns)
		}
		for k, v := range notRuns {
			if got[k] != v {
				t.Errorf("%s: not runs %v, want %v", name, got, notRuns)
			}
		}
	}
	// The headline is every run; the direct runs are an "of which" of it.
	check("claude-code", byName["claude-code"], n.Compactor.Commands-n.Direct.Commands, n.Compactor.Compacted-n.Direct.Compacted,
		map[string]int64{execwrap.PassthroughRetrieve: 1, execwrap.PassthroughRefused: 1})
	if got := n.Compactor.Retrieves + n.Compactor.Refused - n.Direct.Retrieves - n.Direct.Refused; got != 2 {
		t.Errorf("headline less direct names %d retrieves and refused, want 2 in all", got)
	}
	check(DirectHarness, byName[DirectHarness], n.Direct.Commands, n.Direct.Compacted,
		map[string]int64{execwrap.PassthroughRefused: int64(n.Direct.Refused)})
}
