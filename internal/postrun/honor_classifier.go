// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"math"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// HashSessions hashes the session ids a read covered the way exec rows store
// them, so the honor check can match a row to a transcript it read.
func HashSessions(read hookport.ReadToolResultsFunc) hookport.ReadToolResultsFunc {
	if read == nil {
		return nil
	}
	return func(ids []string) hookport.ToolResults {
		res := read(ids)
		hashed := res.Sessions[:0:0]
		for _, s := range res.Sessions {
			if h := telemetry.HashSessionID(s); h != "" {
				hashed = append(hashed, h)
			}
		}
		res.Sessions = hashed
		return res
	}
}

// ReportReadTimeout is the deadline of the transcript read behind `report`: a
// report is run by hand, so it can wait where a hook cannot.
const ReportReadTimeout = 30 * time.Second

// ReportReadOptions are the limits of the report's transcript read: no file,
// size or total cap, only the files modified inside the report window (days <= 0
// is all time) and a generous deadline. The adapter only applies them.
func ReportReadOptions(days int, now time.Time) hookport.ReadOptions {
	opts := hookport.ReadOptions{
		MaxFiles:      math.MaxInt,
		MaxFileBytes:  math.MaxInt64,
		MaxTotalBytes: math.MaxInt64,
		Timeout:       ReportReadTimeout,
		HashID:        telemetry.HashToolUseID,
	}
	if days > 0 {
		opts.ModifiedSince = now.Add(-time.Duration(days) * 24 * time.Hour)
	}
	return opts
}

// HonorRowsOf is the join key of each post-run exec row (kept id, emitted
// bytes, when it was logged), the input of ClassifyHonor.
func HonorRowsOf(rows []execwrap.Event) []HonorRow {
	out := make([]HonorRow, 0, len(rows))
	for _, ev := range rows {
		at, _ := time.Parse(time.RFC3339, ev.TS) // zero when unparsable: unverified
		out = append(out, HonorRow{KeptID: ev.Kept, ToolUse: ev.ToolUse, EmittedBytes: ev.EmittedBytes, RawBytes: ev.RawBytes, BaselineBytes: ev.BaselineBytes(), Session: ev.Session, At: at})
	}
	return out
}

// HonorClassifier is the accounting port (accounting.HonorClassifier) backed by the harness
// transcripts: one read per harness (the reader is bounded and scans each
// transcript file once), whatever the number of rows. When the read saw no
// transcript at all (missing or unreadable directory, no file), it answers
// nil: the rows stay unchecked, never judged against an empty read.
func HonorClassifier(readerFor func(string) hookport.ReadToolResultsFunc) func(harness string, rows []execwrap.Event) []string {
	return func(harness string, rows []execwrap.Event) []string {
		read := readerFor(harness)
		unread := false
		if read != nil {
			inner := read
			read = func(ids []string) hookport.ToolResults {
				res := inner(ids)
				unread = !res.Readable
				return res
			}
		}
		verdicts := HonorVerdicts(HonorRowsOf(rows), read)
		if unread {
			return nil
		}
		return verdicts
	}
}
