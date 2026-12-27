// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import "github.com/tiagovilasboas/downshift-ai/internal/execwrap"

// ChangedRereads counts, for one harness, the reads of a file that changed
// since the session's previous read of it. An observation: nothing was cut or
// sent differently. Reads, Bytes, DiffReads and DiffReadBytes are measured;
// DiffBytes is estimated.
type ChangedRereads struct {
	Reads int64 `json:"reads"`
	// Bytes is what those reads delivered to the model.
	Bytes int64 `json:"bytes"`
	// DiffReads are the reads a diff size could be computed for, DiffReadBytes
	// what they delivered and DiffBytes what a diff would have taken.
	DiffReads     int64 `json:"diff_reads"`
	DiffReadBytes int64 `json:"diff_read_bytes"`
	DiffBytes     int64 `json:"diff_bytes_estimated"`
}

// Unknown is the reads with no diff size.
func (c ChangedRereads) Unknown() int64 { return c.Reads - c.DiffReads }

func (a *detailAcc) addReread(ev execwrap.Event) {
	if ev.RereadBytes <= 0 {
		return
	}
	if a.rereads == nil {
		a.rereads = &ChangedRereads{}
	}
	c := a.rereads
	c.Reads++
	c.Bytes += ev.RereadBytes
	if ev.RereadDiffBytes > 0 {
		c.DiffReads++
		c.DiffReadBytes += ev.RereadBytes
		c.DiffBytes += ev.RereadDiffBytes
	}
}
