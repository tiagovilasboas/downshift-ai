// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
	"testing"
	"time"
)

func TestModelNetsIsolateMeasurements(t *testing.T) {
	profiles := tokencalib.Profiles{}
	now := time.Now()
	for h, ratio := range map[string]int64{"first": 2, "second": 3} {
		sample := make([]tokencalib.Step, tokencalib.MinSteps)
		for i := range sample {
			sample[i] = tokencalib.Step{ToolBytes: 12000, Tokens: 12000 / ratio, Model: "shared"}
		}
		profiles.Add(h, "fixture", sample, now)
	}
	c := tokencalib.Calibration{Profiles: &profiles}
	var evs []execwrap.Event
	for _, k := range [][2]string{{"first", "shared"}, {"first", "unseen"}, {"second", "shared"}} {
		ev := exec("s", time.Hour, 1300, 100, true)
		ev.Model, ev.Harness, ev.Family = k[1], k[0], "go-test"
		evs = append(evs, ev)
	}
	evs = append(evs, execwrap.Event{TS: evs[0].TS, Harness: "first", Session: "s", Model: "shared", Passthrough: execwrap.PassthroughAdded, AddedBytes: 1400})
	scope := Scope{Kind: ScopeAll, Calibration: c}
	n := Compute(nil, evs, scope)
	if n.Compactor.Tokens != 600 || n.Compactor.AddedTokens != 700 || n.Ledger.TokenRatio.Source != "mixed" {
		t.Fatalf("net %+v", n.Compactor)
	}
	rows := n.Compactor.ByModel
	if len(rows) != 3 || rows[0].Tokens != -100 || rows[1].Tokens != 300 || rows[1].TokenRatio.Calibrated || rows[2].Tokens != 400 {
		t.Fatalf("models %+v", rows)
	}
	by := TokensByHarness(nil, evs, scope, nil)
	if len(by) != 2 || by[0].CompactorAvoided != 200 || by[1].CompactorAvoided != 400 {
		t.Fatalf("harness %+v", by)
	}
	detail := BuildCompactionDetail(evs, nil, scope, now)
	if got := detail.Harnesses[0].Families[0].AvoidedTokens; got != 900 {
		t.Errorf("gross %d", got)
	}
}
