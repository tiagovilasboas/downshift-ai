// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/transcriptroots"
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
	full   map[string]accounting.HonorFull // harnesses read whole, for the next report
}

// checkPostRunCuts gives every post-run row its verdict, reading only the
// transcripts changed since the last full read when there is a recent one.
func checkPostRunCuts(evs []execwrap.Event, days int, now time.Time, note *honorReadNote) []execwrap.Event {
	read := func(harness string, rows []execwrap.Event, since time.Time) []string {
		if since.IsZero() && ttyColumns(os.Stderr) > 0 {
			fmt.Fprintf(os.Stderr, "checking %s post-run cuts against all its transcripts; the next reports today read only what changed\n", harness)
		}
		return postrun.HonorClassifier(reportReaderFor(days, now, since, note))(harness, rows)
	}
	return accounting.ApplyHonor(evs, accounting.IncrementalHonor(read, accounting.LoadHonorCache(), accounting.LoadHonorFull(), rootsFingerprint, days, now))
}

// rootsFingerprint changes when a harness gets another transcript directory,
// whose older files no read has seen.
func rootsFingerprint(harness string) string {
	sum := sha256.Sum256([]byte(strings.Join(transcriptroots.Known(harness), "\x00")))
	return hex.EncodeToString(sum[:8])
}

// reportReaderFor is portReaderFor with the report's limits; every read feeds
// note. A since other than zero narrows it to the files modified from then on.
func reportReaderFor(days int, now, since time.Time, note *honorReadNote) func(string) hookport.ReadToolResultsFunc {
	return func(harness string) hookport.ReadToolResultsFunc {
		opts := postrun.ReportReadOptions(days, now)
		if !since.IsZero() {
			opts.ModifiedSince = since
		}
		opts.Roots = transcriptroots.Known(harness)
		read := postrun.HashSessions(portFor(harness).ReadToolResults.Bind(opts))
		if read == nil {
			return nil
		}
		return func(ids []string) hookport.ToolResults {
			res := read(ids)
			if !res.Readable && !since.IsZero() {
				return res // nothing changed since: a full read follows, and it reports
			}
			if !res.Readable {
				note.unread = append(note.unread, accounting.TranscriptUnread{Harness: harness, Reason: unreadReason(res)})
				return res
			}
			if since.IsZero() && !res.Truncated && res.FilesUnread == 0 {
				if note.full == nil {
					note.full = map[string]accounting.HonorFull{}
				}
				note.full[harness] = accounting.HonorFull{At: now.Unix(), Days: days, Roots: rootsFingerprint(harness)}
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
