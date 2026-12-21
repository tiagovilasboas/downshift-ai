// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"path"
	"strings"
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
	keys  map[string][]string
	store map[string]bool
	cuts  map[string]time.Time
	edit  time.Time
}

func newReopenTracker() *reopenTracker {
	return &reopenTracker{keys: map[string][]string{}, store: map[string]bool{}, cuts: map[string]time.Time{}}
}

// call notes one tool call: an edit, or a shell command awaiting its result.
func (rt *reopenTracker) call(c call, at time.Time) {
	switch {
	case c.edit || isApplyPatchCommand(c.command):
		rt.edit = at
	case c.nonBash || c.id == "" || len(rt.keys) >= maxPending:
	case len(execwrap.StoreReads(c.command)) > 0:
		rt.store[c.id] = true
	default:
		if k := execwrap.RerunKey(c.command); k != "" {
			rt.keys[c.id] = append(rt.keys[c.id], k)
		}
	}
}

func isApplyPatchCommand(command string) bool {
	for _, seg := range strings.FieldsFunc(command, func(r rune) bool { return r == ';' || r == '&' || r == '|' }) {
		words := strings.Fields(seg)
		for len(words) > 0 && strings.Contains(words[0], "=") {
			words = words[1:]
		}
		if len(words) > 0 && path.Base(strings.ReplaceAll(words[0], "\\", "/")) == "apply_patch" {
			return true
		}
	}
	return false
}

// result pairs a result with its call and counts a read back into s.
func (rt *reopenTracker) result(r result, at time.Time, s *Reopen) {
	if rt.store[r.id] {
		delete(rt.store, r.id)
		delete(rt.keys, r.id)
		s.StoreReads++
		s.StoreReadBytes += r.bytes
		return
	}
	ks := rt.keys[r.id]
	if len(ks) == 0 {
		return
	}
	delete(rt.keys, r.id)
	if r.compacted {
		for _, k := range ks {
			rt.cuts[k] = at
		}
		return
	}
	for _, k := range ks {
		if cut, hit := rt.cuts[k]; hit && cut.After(rt.edit) && !at.Before(cut) && at.Sub(cut) <= execwrap.ReopenWindow {
			s.Reruns++
			s.RerunBytes += r.bytes
			return
		}
	}
}
