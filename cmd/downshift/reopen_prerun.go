// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/ccr"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
)

// toolStoreUnseen is the retrieval tool of a store read netted before it ran.
const toolStoreUnseen = "ccr-direct-unseen"

// netStoreReadsBeforeRun nets a shell command that reads a CCR store file's
// content (`cat ~/.downshift/ccr/<id>.txt`, see execwrap.StoreReads),
// bypassing `downshift retrieve`, on a harness whose store reads are not
// netted after the run (postrun.StoreReadsAfterRun false): the pre-run hook
// is the only place the read is seen. Its size is unknown there, so the whole
// kept output counts as read back; the accounting caps it at what the cut
// saved. The other harnesses net the exact bytes in postrun.NoteReopenFor,
// under the same rule, so no read counts twice.
func netStoreReadsBeforeRun[E any](harness string, ev E, session string, now time.Time) {
	defer func() { _ = recover() }()
	if caps, ok := core.CapsFor(harness); ok {
		netStoreReadsWithCaps(caps, ev, session, now)
	}
}

func netStoreReadsWithCaps[E any](caps core.HarnessCapabilities, ev E, session string, now time.Time) {
	if !postRunOn() || postrun.StoreReadsAfterRun(caps) {
		return
	}
	sc, ok := any(ev).(interface{ ShellCommand() (string, bool) })
	if !ok {
		return
	}
	command, isShell := sc.ShellCommand()
	if !isShell {
		return
	}
	ids := execwrap.StoreReads(command)
	if len(ids) == 0 {
		return
	}
	store, err := ccr.Default()
	if err != nil {
		return
	}
	for _, id := range ids {
		info, err := os.Stat(filepath.Join(store.Dir, id+".txt"))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		execwrap.RecordRetrievalMeta(id, session, int(info.Size()), execwrap.RetrievalMeta{Tool: toolStoreUnseen}, now)
	}
}
