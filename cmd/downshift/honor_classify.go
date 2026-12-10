// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"math"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// portReaderFor is the transcript reader of a harness's port: nil for a
// harness that exposes none, whose post-run rows then stay unverified. It is
// the one place the honor check reaches an adapter.
func portReaderFor(harness string) hookport.ReadToolResultsFunc {
	return hashSessions(portFor(harness).ReadToolResults.Bind(hookport.ReadOptions{HashID: telemetry.HashToolUseID}))
}

// hashSessions hashes the session ids a read covered the way exec rows store
// them, so the honor check can match a row to a transcript it read.
func hashSessions(read hookport.ReadToolResultsFunc) hookport.ReadToolResultsFunc {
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

// reportReadTimeout is the deadline of the transcript read behind `report`: a
// report is run by hand, so it can wait where a hook cannot.
const reportReadTimeout = 30 * time.Second

// reportReadOptions are the limits of the report's transcript read: no file,
// size or total cap, only the files modified inside the report window (days <= 0
// is all time) and a generous deadline. The adapter only applies them.
func reportReadOptions(days int, now time.Time) hookport.ReadOptions {
	opts := hookport.ReadOptions{
		MaxFiles:      math.MaxInt,
		MaxFileBytes:  math.MaxInt64,
		MaxTotalBytes: math.MaxInt64,
		Timeout:       reportReadTimeout,
		HashID:        telemetry.HashToolUseID,
	}
	if days > 0 {
		opts.ModifiedSince = now.Add(-time.Duration(days) * 24 * time.Hour)
	}
	return opts
}

// honorReadNote collects how many transcript files the report's reads left
// unread, and the first reason, across harnesses; and each harness whose
// transcripts could not be read at all (unread), whose rows stay unchecked.
type honorReadNote struct {
	files  int
	reason string
	unread []accounting.TranscriptUnread
}

// reportReaderFor is portReaderFor with the report's limits; every read feeds
// note.
func reportReaderFor(days int, now time.Time, note *honorReadNote) func(string) hookport.ReadToolResultsFunc {
	opts := reportReadOptions(days, now)
	return func(harness string) hookport.ReadToolResultsFunc {
		read := hashSessions(portFor(harness).ReadToolResults.Bind(opts))
		if read == nil {
			return nil
		}
		return func(ids []string) hookport.ToolResults {
			res := read(ids)
			if !res.Readable {
				note.unread = append(note.unread, accounting.TranscriptUnread{Harness: harness, Reason: unreadReason(res)})
				return res
			}
			note.files += res.FilesUnread
			if note.reason == "" {
				note.reason = res.UnreadReason
			}
			return res
		}
	}
}

// unreadReason is why a read saw nothing, as the adapter said it.
func unreadReason(res hookport.ToolResults) string {
	if res.UnreadReason != "" {
		return res.UnreadReason
	}
	return "no transcript read"
}

// print says, on w, that some transcript files were not read and why, so the
// unverified rows are explained, and names each harness whose transcripts
// could not be read at all. Silent when every file was read.
func (n honorReadNote) print(w io.Writer) {
	for _, u := range n.unread {
		fmt.Fprintf(w, "post-run honor check: %s transcripts could not be read (%s); its post-run cuts are not checked and no verdict is saved\n", u.Harness, u.Reason)
	}
	if n.files == 0 {
		return
	}
	fmt.Fprintf(w, "post-run honor check: %d transcript file(s) left unread (%s); rows only they hold stay unverified\n", n.files, n.reason)
}

// applyTo adds the unread harnesses to a surface's data quality (JSON
// transcripts_unread and one note line each).
func (n honorReadNote) applyTo(q *accounting.DataQuality) {
	q.AddTranscriptsUnread(n.unread)
}

// honorRowsOf is the join key of each post-run exec row (kept id, emitted
// bytes, when it was logged), the input of postrun.ClassifyHonor.
func honorRowsOf(rows []execwrap.Event) []postrun.HonorRow {
	out := make([]postrun.HonorRow, 0, len(rows))
	for _, ev := range rows {
		at, _ := time.Parse(time.RFC3339, ev.TS) // zero when unparsable: unverified
		out = append(out, postrun.HonorRow{KeptID: ev.Kept, ToolUse: ev.ToolUse, EmittedBytes: ev.EmittedBytes, RawBytes: ev.RawBytes, BaselineBytes: ev.BaselineBytes(), Session: ev.Session, At: at})
	}
	return out
}

// postRunHonorClassifier is the accounting port backed by the harness
// transcripts: one read per harness (the reader is bounded and scans each
// transcript file once), whatever the number of rows. When the read saw no
// transcript at all (missing or unreadable directory, no file), it answers
// nil: the rows stay unchecked, never judged against an empty read.
func postRunHonorClassifier(readerFor func(string) hookport.ReadToolResultsFunc) accounting.HonorClassifier {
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
		verdicts := postrun.HonorVerdicts(honorRowsOf(rows), read)
		if unread {
			return nil
		}
		return verdicts
	}
}
