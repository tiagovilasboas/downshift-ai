// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// The headline is gross cut minus read-back minus the context Downshift added,
// the same on every surface that totals exec rows. It may go negative.
func TestNetIsGrossMinusRetrievedMinusAdded(t *testing.T) {
	now := time.Now()
	run := execwrap.Event{TS: now.UTC().Format(time.RFC3339), Family: "go-test", RawBytes: 10000, EmittedBytes: 1000,
		ExitClass: execwrap.ExitClassZero, Compacted: true, Entry: "hook", Session: "s1", Harness: "claude-code", RetrievedBytes: 2000}
	added := []execwrap.Event{
		execwrap.AddedEvent(execwrap.EntryAddedAdvice, "claude-code", "s1", 300, now),
		execwrap.AddedEvent(execwrap.EntryAddedSessionStart, "claude-code", "", 200, now),
	}
	evs := append([]execwrap.Event{run}, added...)
	n := Compute(nil, evs, Scope{Kind: ScopeAll})
	c := n.Compactor
	if c.GrossCutBytes != 9000 || c.RetrievedBytes != 2000 || c.AddedBytes != 500 {
		t.Fatalf("gross %d retrieved %d added %d, want 9000 2000 500", c.GrossCutBytes, c.RetrievedBytes, c.AddedBytes)
	}
	if want := c.GrossCutBytes - c.RetrievedBytes - c.AddedBytes; c.SavedBytes != want || want != 6500 {
		t.Fatalf("net = %d, want gross - retrieved - added = %d (6500)", c.SavedBytes, want)
	}
	if c.Commands != 1 {
		t.Errorf("added rows counted as commands: %d", c.Commands)
	}
	if c.AddedTokens != 125 || c.Tokens != 1625 {
		t.Errorf("added tokens %d, net tokens %d, want 125 and 1625 at 4 bytes/token", c.AddedTokens, c.Tokens)
	}
	if !strings.Contains(n.Display.Compactor, "Added context: 500 bytes") {
		t.Errorf("compactor line lacks the added context: %q", n.Display.Compactor)
	}
	if got := ByHarness(nil, evs, Scope{Kind: ScopeAll})["claude-code"].Compactor.SavedBytes; got != 6500 {
		t.Errorf("per-harness net = %d, want 6500", got)
	}
	if got := Compute(nil, evs, Scope{Kind: ScopeSession, SessionHash: "s1"}).Compactor.SavedBytes; got != 6700 {
		t.Errorf("session net = %d, want 6700 (the session-start row has no session)", got)
	}
	neg := Compute(nil, added, Scope{Kind: ScopeAll})
	if neg.Compactor.SavedBytes != -500 || neg.TokensSavedEstimate != -125 {
		t.Errorf("net = %d bytes, %d tokens, want -500 and -125", neg.Compactor.SavedBytes, neg.TokensSavedEstimate)
	}
}

// An advised skip row is netted once, as shell-advise context, never twice.
func TestAdvisedSkipIsNettedOnce(t *testing.T) {
	ts := time.Now().UTC().Format(time.RFC3339)
	skips := []execwrap.SkipEvent{
		{TS: ts, Reason: execwrap.SkipAdvised, Harness: "cursor", Bytes: 400},
		{TS: ts, Reason: execwrap.SkipMetachar, Harness: "cursor"},
	}
	evs := advisedAsAdded(skips)
	if len(evs) != 1 || evs[0].AddedBytes != 400 || evs[0].Entry != execwrap.EntryAddedShellAdvise || evs[0].Harness != "cursor" {
		t.Fatalf("advised conversion = %+v", evs)
	}
	if got := Compute(nil, evs, Scope{Kind: ScopeAll}).Compactor.AddedBytes; got != 400 {
		t.Errorf("added = %d, want 400", got)
	}
}

// An advised skip keeps its hashed session, so a session-scoped report nets it.
func TestAdvisedSkipKeepsItsSessionForTheSessionScope(t *testing.T) {
	ts := time.Now().UTC().Format(time.RFC3339)
	evs := advisedAsAdded([]execwrap.SkipEvent{
		{TS: ts, Reason: execwrap.SkipAdvised, Harness: "cursor", Bytes: 400, Session: "hash-a"},
		{TS: ts, Reason: execwrap.SkipAdvised, Harness: "cursor", Bytes: 50},
	})
	if got := Compute(nil, evs, Scope{Kind: ScopeSession, SessionHash: "hash-a"}).Compactor.AddedBytes; got != 400 {
		t.Errorf("session-scoped added = %d, want 400", got)
	}
}
