// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"

	"github.com/tiagovilasboas/downshift-ai/internal/missedsavings"
)

// renderReopen prints, per harness, the cut output the agent read back by a
// road other than `downshift retrieve`: a bare rerun of the cut command with no
// file edit in between, or a read of the CCR store file. These bytes came back
// into context, so that part of the cut saved nothing.
func renderReopen(w io.Writer, r missedsavings.Report) {
	t := r.Total.Reopen
	if t.Reruns+t.StoreReads == 0 {
		return
	}
	fmt.Fprintf(w, "\nCut output read back without retrieve (bytes back in context):\n")
	for _, h := range r.Harnesses {
		o := h.Reopen
		if o.Reruns+o.StoreReads == 0 {
			continue
		}
		fmt.Fprintf(w, "  %-12s %s (%s), %s (%s)\n", h.Harness,
			plural(o.Reruns, "bare rerun"), humanBytes(o.RerunBytes), plural(o.StoreReads, "store read"), humanBytes(o.StoreReadBytes))
	}
}
