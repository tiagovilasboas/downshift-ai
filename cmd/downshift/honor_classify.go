// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
)

// portReaderFor is the transcript reader of a harness's port: nil for a
// harness that exposes none, whose post-run rows then stay unverified. It is
// the one place the honor check reaches an adapter.
func portReaderFor(harness string) hookport.ReadToolResultsFunc {
	return portFor(harness).ReadToolResults
}

// honorRowsOf is the join key of each post-run exec row (kept id, emitted
// bytes, when it was logged), the input of postrun.ClassifyHonor.
func honorRowsOf(rows []execwrap.Event) []postrun.HonorRow {
	out := make([]postrun.HonorRow, 0, len(rows))
	for _, ev := range rows {
		at, _ := time.Parse(time.RFC3339, ev.TS) // zero when unparsable: unverified
		out = append(out, postrun.HonorRow{KeptID: ev.Kept, EmittedBytes: ev.EmittedBytes, At: at})
	}
	return out
}

// postRunHonorClassifier is the accounting port backed by the harness
// transcripts: one read per harness (the reader is bounded and scans each
// transcript file once), whatever the number of rows.
func postRunHonorClassifier(readerFor func(string) hookport.ReadToolResultsFunc) accounting.HonorClassifier {
	return func(harness string, rows []execwrap.Event) []string {
		return postrun.HonorVerdicts(honorRowsOf(rows), readerFor(harness))
	}
}
