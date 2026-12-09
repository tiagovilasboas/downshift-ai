// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// checkLedgerWrites warns when an exec-ledger append failed: that cut reached
// the model but no row counts it, so the savings figures run low. A zero
// count adds no row.
func checkLedgerWrites(rep *doctorReport) {
	f, err := execwrap.ReadLedgerFailures()
	if err != nil || f.Count == 0 {
		return
	}
	dir := paths.DisplayStateDir()
	rep.add(doctorCheck{
		ID:     "ledger writes",
		Status: doctorWarn,
		Detail: fmt.Sprintf("%d exec-ledger writes failed (last %s): those cuts are not counted in stats", f.Count, f.Last),
		Fix: fmt.Sprintf("make %s writable and not full, then delete %s/%s to reset the count",
			dir, dir, execwrap.LedgerFailuresFileName),
	})
}
