// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"reflect"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/sensor"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// The sensor's context-compactions.jsonl holds potential bytes, nothing is cut
// there. Adding a record to it must leave the accounting totals unchanged, and
// its summary must say its bytes are potential.
func TestSensorLogNeverReachesAccountingTotals(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	ep, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := execwrap.Append(ep, exec("", time.Hour, 4100, 100, true)); err != nil {
		t.Fatal(err)
	}
	compute := func() Numbers {
		evs, err := execwrap.ReadEvents(ep)
		if err != nil {
			t.Fatal(err)
		}
		return Compute(nil, evs, Scope{Kind: ScopeAll})
	}
	before := compute()
	if before.TokensSavedEstimate == 0 {
		t.Fatalf("setup: expected compactor savings, got %+v", before)
	}

	sp, err := paths.Join("context-compactions.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	rec := sensor.CompactionRecord{Timestamp: time.Now().UTC().Format(time.RFC3339Nano), Harness: "claude-code",
		OutputBytes: 100000, ReducedBytes: 90000, Applied: true}
	if err := sensor.AppendCompaction(sp, rec); err != nil {
		t.Fatal(err)
	}
	if after := compute(); !reflect.DeepEqual(before, after) {
		t.Errorf("a sensor record changed the accounting totals:\nbefore %+v\nafter  %+v", before, after)
	}

	rows, err := sensor.SummarizeCompactionLog(sp)
	if err != nil {
		t.Fatal(err)
	}
	if got := rows["claude-code"].Basis; got != sensor.BasisPotential {
		t.Errorf("sensor bytes basis = %q, want %q", got, sensor.BasisPotential)
	}
}
