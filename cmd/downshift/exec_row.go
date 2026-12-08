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
// stops anything, since the cut itself is already delivered.
func appendExecRow(res execwrap.Result, session, harness, entry string, extra func(*execwrap.Event)) error {
	path, err := execwrap.EventsPath()
	if err != nil {
		return err
	}
	ev := execwrap.EventFrom(res, time.Now())
	ev.Session, ev.Harness, ev.Entry, ev.Client = session, harness, entry, envClient()
	if extra != nil {
		extra(&ev)
	}
	return execwrap.Append(path, ev)
}
