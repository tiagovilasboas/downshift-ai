// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "github.com/tiagovilasboas/downshift-ai/internal/compressor"

// capturedTable is the compaction of unclassified output that is a delimited
// table: work (data after the lossless pass) whole, or its first rows when it
// is large and keep stored data. No later pass may fold or drop a row.
func capturedTable(data, work []byte, lossless bool, keep func([]byte) (string, bool), kept *string) Captured {
	if cut, ok := compressor.CutDelimitedTable(work); ok && keep != nil {
		if id, stored := keep(data); stored {
			out := append(cut, MarkerWithID(len(data), len(cut), id)...)
			return Captured{Output: out, Compacted: true, Folded: true, KeptID: *kept}
		}
	}
	if lossless {
		return Captured{Output: work, Compacted: true}
	}
	return Captured{Output: data, Passthrough: PassthroughUnrecognized, Detail: DetailTable}
}
