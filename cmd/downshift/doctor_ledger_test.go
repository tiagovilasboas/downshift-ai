// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// A ledger that cannot be written never fails the caller, but it is counted,
// and doctor warns with a fix.
func TestLedgerWriteFailureIsCountedAndDoctorWarns(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	rep := &doctorReport{}
	checkLedgerWrites(rep)
	if len(rep.Checks) != 0 {
		t.Fatalf("clean state must add no row: %+v", rep.Checks)
	}

	// events.jsonl is a directory: the append cannot open it, on every OS.
	ep, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(ep, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	res := execwrap.Result{Family: "go", RawBytes: 10, EmittedBytes: 5, Compacted: true}
	if err := appendExecRow(res, "s", "claude-code", "hook", nil); err == nil {
		t.Fatal("append into an unwritable ledger must report the error")
	}
	_ = appendExecRow(res, "s", "claude-code", "hook", nil)

	f, err := execwrap.ReadLedgerFailures()
	if err != nil || f.Count != 2 || f.Last == "" {
		t.Fatalf("counter = %+v, %v; want count 2 and a time", f, err)
	}
	raw, _ := os.ReadFile(filepath.Join(filepath.Dir(ep), execwrap.LedgerFailuresFileName))
	if strings.Contains(string(raw), ep) {
		t.Errorf("counter file holds a path: %s", raw)
	}

	checkLedgerWrites(rep)
	if len(rep.Checks) != 1 || rep.Checks[0].Status != doctorWarn {
		t.Fatalf("want one warn row, got %+v", rep.Checks)
	}
	c := rep.Checks[0]
	if !strings.Contains(c.Detail, "2 exec-ledger writes failed") || !strings.Contains(c.Fix, execwrap.LedgerFailuresFileName) {
		t.Errorf("row = %+v", c)
	}
}
