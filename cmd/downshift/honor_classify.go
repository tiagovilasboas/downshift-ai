// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/transcriptroots"
	"io"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// portReaderFor is the transcript reader of a harness's port: nil for a
// harness that exposes none, whose post-run rows then stay unverified. It is
// the one place the honor check reaches an adapter.
func portReaderFor(harness string) hookport.ReadToolResultsFunc {
	return postrun.HashSessions(portFor(harness).ReadToolResults.Bind(hookport.ReadOptions{HashID: telemetry.HashToolUseID, Roots: transcriptroots.Known(harness)}))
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
	return func(harness string) hookport.ReadToolResultsFunc {
		opts := postrun.ReportReadOptions(days, now)
		opts.Roots = transcriptroots.Known(harness)
		read := postrun.HashSessions(portFor(harness).ReadToolResults.Bind(opts))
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
