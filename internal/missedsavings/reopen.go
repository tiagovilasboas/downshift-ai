// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Reopen counts the shell calls that read cut output back without `downshift
// retrieve`, found in the transcripts of any harness discover reads: the same
// command run again bare within execwrap.ReopenWindow of a cut with no file
// edit in between, and reads of a CCR store file. Counts and bytes only.
type Reopen struct {
	Reruns         int   `json:"reruns"`
	RerunBytes     int64 `json:"rerun_bytes"`
	StoreReads     int   `json:"store_reads"`
	StoreReadBytes int64 `json:"store_read_bytes"`
}

func (r *Reopen) addAll(o Reopen) {
	r.Reruns += o.Reruns
	r.RerunBytes += o.RerunBytes
	r.StoreReads += o.StoreReads
	r.StoreReadBytes += o.StoreReadBytes
}

// reopenTracker follows one transcript (one session): the key of each pending
// shell call, the cut commands and the last file edit. Hashes only.
type reopenTracker struct {
	keys  map[string]string
	store map[string]bool
	cuts  map[string]time.Time
	edit  time.Time
}

func newReopenTracker() *reopenTracker {
	return &reopenTracker{keys: map[string]string{}, store: map[string]bool{}, cuts: map[string]time.Time{}}
}

// call notes one tool call: an edit, or a shell command awaiting its result.
func (rt *reopenTracker) call(c call, at time.Time) {
	switch {
	case c.edit:
		rt.edit = at
	case c.nonBash || c.id == "" || len(rt.keys) >= maxPending:
	case len(execwrap.StoreIDs(c.command)) > 0:
		rt.store[c.id] = true
	default:
		if k := execwrap.RerunKey(c.command); k != "" {
			rt.keys[c.id] = k
		}
	}
}

// result pairs a result with its call and counts a read back into s.
func (rt *reopenTracker) result(r result, at time.Time, s *Reopen) {
	if rt.store[r.id] {
		delete(rt.store, r.id)
		s.StoreReads++
		s.StoreReadBytes += r.bytes
		return
	}
	k, ok := rt.keys[r.id]
	if !ok {
		return
	}
	delete(rt.keys, r.id)
	if r.compacted {
		rt.cuts[k] = at
		return
	}
	if cut, hit := rt.cuts[k]; hit && cut.After(rt.edit) && !at.Before(cut) && at.Sub(cut) <= execwrap.ReopenWindow {
		s.Reruns++
		s.RerunBytes += r.bytes
	}
}
