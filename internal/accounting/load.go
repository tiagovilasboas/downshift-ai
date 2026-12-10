// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// ReadExecEvents reads the exec log of the state directory and sets on each row
// its harness's default output limit (caps, built by the caller from the
// harness capabilities), so every figure is measured against what the harness
// would have shown. A missing log is an empty slice, not an error.
func ReadExecEvents(caps execwrap.OutputCaps) ([]execwrap.Event, error) {
	path, err := execwrap.EventsPath()
	if err != nil {
		return nil, err
	}
	evs, err := execwrap.ReadEvents(path)
	skips, _ := ReadSkipEvents()
	return execwrap.ApplyOutputCaps(append(evs, advisedAsAdded(skips)...), caps), err
}

// advisedAsAdded turns each advised skip row (the shell advise text Downshift
// added when it blocked a call) into an added-context row, so it is netted
// once from the skips log and never written a second time. The row keeps the
// skip's hashed session (empty when the harness sends none, then it belongs to
// the harness scope only).
func advisedAsAdded(skips []execwrap.SkipEvent) []execwrap.Event {
	var out []execwrap.Event
	for _, sk := range skips {
		if sk.Reason != execwrap.SkipAdvised || sk.Bytes <= 0 {
			continue
		}
		t, err := time.Parse(time.RFC3339, sk.TS)
		if err != nil {
			t = time.Time{}
		}
		ev := execwrap.AddedEvent(execwrap.EntryAddedShellAdvise, sk.Harness, sk.Session, sk.Bytes, t)
		if err != nil {
			ev.TS = sk.TS
		}
		out = append(out, ev)
	}
	return out
}

// ReadSkipEvents reads the skip log of the state directory: the Bash calls the
// hook declined to wrap. A missing log is an empty slice, not an error.
func ReadSkipEvents() ([]execwrap.SkipEvent, error) {
	path, err := execwrap.SkipsPath()
	if err != nil {
		return nil, err
	}
	return execwrap.ReadSkips(path)
}
