// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// The family column is labelled gross (before read-back and unverified cuts),
// so it sums CutBytes: a run read back past its cut or not honored lowers the
// headline net, never the family figure, which is never negative.
func TestFamilyAvoidedIsGross(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	ts := now.Add(-time.Hour).Format(time.RFC3339)
	evs := []execwrap.Event{
		{TS: ts, Entry: execwrap.EntryHook, Session: "s", Harness: "h", Family: execwrap.FamilyGoTest, RawBytes: 1000, EmittedBytes: 100, Compacted: true, RetrievedBytes: 5000},
		{TS: ts, Entry: execwrap.EntryPostToolUse, Session: "s", Harness: "h", Family: execwrap.FamilyGoTest, RawBytes: 2000, EmittedBytes: 200, Compacted: true, Honor: execwrap.HonorNotFound},
	}
	scope := Scope{Kind: ScopeAll}
	if net := Compute(nil, evs, scope).Compactor.SavedBytes; net >= 0 {
		t.Fatalf("fixture: net %d should be negative", net)
	}
	for _, h := range BuildCompactionDetail(evs, nil, scope, now).Harnesses {
		for _, f := range h.Families {
			if f.CutBytes != 900+1800 || f.AvoidedTokens < 0 || f.AvoidedTokens != (900+1800)/4 {
				t.Errorf("family %s: cut %d avoided %d, want the gross 2700 B and 675 tokens", f.Family, f.CutBytes, f.AvoidedTokens)
			}
		}
	}
}
