// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// The refreshed view reads the session tail on every redraw but builds the
// 30-day report (whole logs, exec view, update notice) at most once per
// panelReportTTL, and still shows the report's compactor.
func TestPanelSnapshot_ReportBuiltOncePerTTL(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	clock := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	var full, light int
	oldWrite, oldNow := panelWrite, panelNow
	t.Cleanup(func() {
		panelWrite, panelNow = oldWrite, oldNow
		reportMu.Lock()
		reportAt, reportHash, reportRaw = time.Time{}, "", nil
		reportMu.Unlock()
	})
	panelNow = func() time.Time { return clock }
	panelWrite = func(_ []telemetry.Event, _ string, opt panelOptions, out, _ io.Writer) int {
		if opt.NoReport {
			light++
			fmt.Fprintf(out, `{"version":"fresh-%d"}`, light)
			return 0
		}
		full++
		fmt.Fprint(out, `{"version":"stale","compactor":{"commands":7}}`)
		return 0
	}
	sp := agentpanel.Speaker{Lang: "en"}
	for i := 0; i < 3; i++ {
		snap, reason := panelSnapshot("h1", sp)
		if snap == nil {
			t.Fatalf("no snapshot: %s", reason)
		}
		if snap.Version != fmt.Sprintf("fresh-%d", i+1) || snap.Compactor == nil || snap.Compactor.Commands != 7 {
			t.Fatalf("redraw %d: version %q compactor %+v", i, snap.Version, snap.Compactor)
		}
	}
	if full != 1 || light != 3 {
		t.Fatalf("full=%d light=%d, want 1 and 3", full, light)
	}
	clock = clock.Add(panelReportTTL)
	panelSnapshot("h1", sp)
	if full != 2 {
		t.Fatalf("report not rebuilt after the TTL: full=%d", full)
	}
}

// A stdin line over bufio.Scanner's 64 KiB limit is one redraw, and the
// stream goes on to the next line instead of ending.
func TestPanelStream_LongLineKeepsStreaming(t *testing.T) {
	src := rosterSource{
		latest: func(time.Time) string { return "" },
		read:   func(string, time.Time) (agentpanel.Roster, bool) { return agentpanel.Roster{}, false },
	}
	in := strings.Repeat("x", 200<<10) + "\n\nlast"
	var out bytes.Buffer
	if code := panelStream(panelFlags{harness: "codex"}, src, nil, strings.NewReader(in), &out); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if n := strings.Count(out.String(), "\n"); n != 3 {
		t.Fatalf("got %d views, want 3", n)
	}
}
