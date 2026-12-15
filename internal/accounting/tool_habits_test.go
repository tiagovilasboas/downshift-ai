// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

func TestToolHabits(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	row := func(harness, entry string, family execwrap.Family, prog, gh string, n int64) execwrap.Event {
		return execwrap.Event{TS: now.Add(-time.Hour).Format(time.RFC3339), Harness: harness, Entry: entry, Family: family, Prog: prog, GhJSON: gh, RawBytes: n, EmittedBytes: n}
	}
	const post, hook = execwrap.EntryPostToolUse, execwrap.EntryHook
	old := row("a", post, execwrap.FamilyReadTool, "", "", 9999)
	old.TS = now.AddDate(0, 0, -40).Format(time.RFC3339)
	evs := []execwrap.Event{
		row("a", post, execwrap.FamilyReadTool, "", "", 1000),
		row("a", hook, execwrap.FamilyFileRead, "", "", 100),
		row("a", post, "other", "sed", "", 200),
		row("a", post, "other", "python", "", 50),
		row("a", execwrap.EntryDirect, execwrap.FamilyFileRead, "", "", 7000), // no harness call
		row("b", hook, execwrap.FamilyFileRead, "", "", 300),                  // its read tool is never logged
		row("a", post, "other", "gh", execwrap.GhJSONRaw, 400),
		row("b", hook, "gh-pr", "", execwrap.GhJSONFiltered, 10),
		old,
	}
	got := BuildToolHabits(evs, Scope{Kind: ScopeDays, Days: 30}, now)
	want := ToolHabits{ShellReads: 2, ShellReadBytes: 300, ToolReads: 1, ToolReadBytes: 1000, GhJSONRaw: 1, GhJSONRawBytes: 400, GhJSONFiltered: 1}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	line := ToolHabitsLine(got)
	for _, part := range []string{"File reads: 2 of 3 through the shell (66%", "read tool 1", "gh --json without a filter: 1 of 2"} {
		if !strings.Contains(line, part) {
			t.Errorf("line %q lacks %q", line, part)
		}
	}
	if line := ToolHabitsLine(ToolHabits{}); line != "" {
		t.Errorf("an empty log prints %q", line)
	}
}
