// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// appendExecRow appends the exec-events row of one cut: the shared tail of
// every path that shortens text (compact, post-run, context compress). The
// caller sets session, harness and entry, and may add fields through extra
// (nil for none). It returns the append error; the callers decide whether it
// stops anything, since the cut itself is already delivered. A failed append is
// counted in the ledger-write-failures file, which `doctor` reads.
func appendExecRow(res execwrap.Result, session, harness, entry string, extra func(*execwrap.Event)) error {
	now := time.Now()
	path, err := execwrap.EventsPath()
	if err != nil {
		execwrap.RecordLedgerFailure(now)
		return err
	}
	ev := execwrap.EventFrom(res, now)
	ev.Session, ev.Harness, ev.Entry, ev.Client = session, harness, entry, envClient()
	ev.Writer = writerVersion()
	if extra != nil {
		extra(&ev)
	}
	if ev.Model == "" {
		ev.Model = execSessionModel(harness, session)
	}
	if err := execwrap.Append(path, ev); err != nil {
		execwrap.RecordLedgerFailure(now)
		return err
	}
	return nil
}

// writerVersion is the version stamped on a row: the one `downshift version`
// prints, empty for a dev build so a row never carries a made-up number.
func writerVersion() string {
	if v := telemetryVersion(); v != "dev" {
		return v
	}
	return ""
}
