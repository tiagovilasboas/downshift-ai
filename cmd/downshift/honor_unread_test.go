// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// With no transcript directory (HOME has no ~/.claude/projects), the report's
// check reads nothing: the post-run cuts stay unchecked (no verdict, state
// not_checked, never "checked"), nothing goes to the honor cache, a stderr line
// names the harness, and the JSON data quality lists it.
func TestReportHonorCheckWithNoTranscriptsIsNotChecked(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	now := time.Now()
	evs := []execwrap.Event{{TS: now.UTC().Format(time.RFC3339), Family: "other", RawBytes: 9000, EmittedBytes: 100,
		Compacted: true, ExitClass: execwrap.ExitClassZero, Entry: postrun.Entry, Harness: "claude-code", Kept: "0123456789ab", Session: "s"}}

	var note honorReadNote
	out := accounting.ApplyHonor(evs, postrun.HonorClassifier(reportReaderFor(30, now, &note)))
	if out[0].Honor != "" {
		t.Fatalf("honor = %q, want no verdict (unchecked)", out[0].Honor)
	}
	view := execView{scope: accounting.Scope{Kind: accounting.ScopeDays, Days: 30}, now: now}.withHonorChecked(out, 30)
	if got := view.Honor.StateName(); got != accounting.HonorStateNotChecked {
		t.Errorf("honor state = %q, want %q", got, accounting.HonorStateNotChecked)
	}
	if cache := accounting.LoadHonorCache(); len(cache) != 0 {
		t.Errorf("verdicts cached from an unread run: %v", cache)
	}
	var sb strings.Builder
	note.print(&sb)
	if !strings.Contains(sb.String(), "claude-code transcripts could not be read (no transcript directory)") {
		t.Errorf("stderr note = %q", sb.String())
	}
	q := view.Quality("last 30 days")
	note.applyTo(&q)
	if len(q.TranscriptsUnread) != 1 || q.TranscriptsUnread[0].Harness != "claude-code" || q.TranscriptsUnread[0].Reason != "no transcript directory" {
		t.Errorf("transcripts_unread = %+v", q.TranscriptsUnread)
	}
}
