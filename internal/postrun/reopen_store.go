// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"encoding/json"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// StoreReadsAfterRun is the one rule that decides which hook nets a direct
// read of a CCR store file on a harness: the post-run hook when the harness
// declares ReplacesToolOutput (its post-run payload carries the finished call,
// so the exact bytes seen are known), else the pre-run hook, with the whole
// store file size. Both hooks ask this, so one read is netted exactly once.
func StoreReadsAfterRun(caps core.HarnessCapabilities) bool {
	return len(caps.ReplacesToolOutput) > 0
}

// NoteReopenFor records reruns and store reads of cut output on a harness with
// caps: a store read is netted here only when StoreReadsAfterRun(caps); the
// pre-run hook nets it otherwise.
func NoteReopenFor(caps core.HarnessCapabilities, in, delivered hookport.ToolOutput, o Options, now time.Time) {
	noteReopen(in, delivered, o, now, StoreReadsAfterRun(caps))
}

// storeReadIDs returns the CCR ids whose store file content the call read: a
// shell command by execwrap.StoreReads, a read or search tool whose path field
// is a store file. A call that only names the path (ls, rm, a pattern, a
// commit message, an edit) reads nothing back.
func storeReadIDs(in hookport.ToolOutput) []string {
	switch in.Category {
	case core.CategoryShell:
		return execwrap.StoreReads(in.Command)
	case core.CategoryRead, core.CategorySearch:
		var fields map[string]any
		if json.Unmarshal(in.ToolInput, &fields) != nil {
			return nil
		}
		var ids []string
		seen := map[string]bool{}
		for _, v := range fields {
			if s, ok := v.(string); ok {
				if id, ok := execwrap.StorePathID(s); ok && !seen[id] {
					seen[id] = true
					ids = append(ids, id)
				}
			}
		}
		return ids
	}
	return nil
}
