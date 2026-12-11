// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

func TestAddedNeverLogged(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	ts := func(d time.Duration) string { return now.Add(-d).Format(time.RFC3339) }
	mcp := func(d time.Duration, sess string) execwrap.Event {
		return execwrap.Event{TS: ts(d), Entry: execwrap.EntryMCPTool, Family: execwrap.FamilyMCPServer, Session: sess}
	}
	hook := execwrap.Event{TS: ts(time.Hour), Entry: execwrap.EntryHook, Session: "s", Family: "other", RawBytes: 10}
	days := Scope{Kind: ScopeDays, Days: 7}
	both := []string{execwrap.EntryAddedMCP, execwrap.EntryAddedFixedContext}
	cases := []struct {
		name  string
		evs   []execwrap.Event
		scope Scope
		want  []string
	}{
		{"mcp used, nothing logged", []execwrap.Event{mcp(time.Hour, "s")}, days, both},
		{"hook sessions alone are no evidence", []execwrap.Event{hook}, days, nil},
		{"mcp row outside the window", []execwrap.Event{mcp(30*24*time.Hour, "s")}, days, nil},
		{"mcp logged, fixed context missing", []execwrap.Event{mcp(time.Hour, "s"),
			execwrap.AddedEvent(execwrap.EntryAddedMCP, "h", "s", 5, now.Add(-time.Hour))}, days, []string{execwrap.EntryAddedFixedContext}},
		{"both logged", []execwrap.Event{mcp(time.Hour, "s"),
			execwrap.AddedEvent(execwrap.EntryAddedMCP, "h", "s", 5, now.Add(-time.Hour)),
			execwrap.AddedEvent(execwrap.EntryAddedFixedContext, "h", "s", 5, now.Add(-time.Hour))}, days, nil},
		{"rows from before the window count as logged", []execwrap.Event{mcp(time.Hour, "s"),
			execwrap.AddedEvent(execwrap.EntryAddedMCP, "h", "s", 5, now.Add(-40*24*time.Hour)),
			execwrap.AddedEvent(execwrap.EntryAddedFixedContext, "h", "s", 5, now.Add(-40*24*time.Hour))}, days, nil},
		{"session scope with its mcp row", []execwrap.Event{mcp(time.Hour, "s")}, Scope{Kind: ScopeSession, SessionHash: "s"}, both},
		{"session scope, other session's mcp row", []execwrap.Event{mcp(time.Hour, "o")}, Scope{Kind: ScopeSession, SessionHash: "s"}, nil},
		{"whole log", []execwrap.Event{mcp(90*24*time.Hour, "s")}, Scope{Kind: ScopeAll}, both},
		{"empty log", nil, days, nil},
	}
	for _, c := range cases {
		if got := AddedNeverLogged(c.evs, c.scope, now); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	note := AddedNeverLoggedNote(both)
	for _, s := range []string{"MCP results, fixed context", "not subtracted"} {
		if !strings.Contains(note, s) {
			t.Errorf("note %q lacks %q", note, s)
		}
	}
	if AddedNeverLoggedNote(nil) != "" {
		t.Error("no kinds, no note")
	}
	q := DataQuality{AddedLoggedFrom: map[string]string{"added_nudge": "2026-12-01"}, AddedNeverLogged: both}
	if len(q.AddedNotes()) != 2 {
		t.Errorf("AddedNotes = %v, want both lines", q.AddedNotes())
	}
}
