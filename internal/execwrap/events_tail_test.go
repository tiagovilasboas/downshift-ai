// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func eventsTailRow(ts time.Time, h string) string {
	return fmt.Sprintf(`{"ts":%q,"harness":%q}`, ts.Format(time.RFC3339Nano), h) + "\n"
}

func TestReadEventsSince_StopsPastWindowAndKeepsOrder(t *testing.T) {
	now := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	var b strings.Builder
	for b.Len() < 3*eventsScanChunk {
		b.WriteString(eventsTailRow(now.Add(-60*24*time.Hour), "old"))
	}
	b.WriteString(eventsTailRow(now.Add(-20*24*time.Hour), "a"))
	b.WriteString(strings.Repeat("x", MaxLogLine+10) + "\n") // over-long row, skipped
	b.WriteString(eventsTailRow(now.Add(-40*24*time.Hour), "late-old"))
	b.WriteString(eventsTailRow(now.Add(-time.Hour), "b"))
	b.WriteString(`{"ts":"bad","harness":"c"}`) // no newline yet
	path := filepath.Join(t.TempDir(), "exec-events.jsonl")
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	got := ReadEventsSince(path, now.Add(-30*24*time.Hour), 0)
	var hs []string
	for _, ev := range got {
		hs = append(hs, ev.Harness)
	}
	if strings.Join(hs, ",") != "a,b,c" {
		t.Fatalf("harnesses = %v, want a,b,c", hs)
	}
}

func TestReadEventsSince_ByteBoundAndMissingFile(t *testing.T) {
	now := time.Now()
	var b strings.Builder
	b.WriteString(eventsTailRow(now, "far"))
	for b.Len() < 2*eventsScanChunk {
		b.WriteString(eventsTailRow(now, "near"))
	}
	path := filepath.Join(t.TempDir(), "exec-events.jsonl")
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, ev := range ReadEventsSince(path, now.Add(-time.Hour), eventsScanChunk) {
		if ev.Harness == "far" {
			t.Fatal("row past maxBytes was read")
		}
	}
	if got := ReadEventsSince(filepath.Join(t.TempDir(), "none"), now, 0); got != nil {
		t.Fatalf("missing file: %v", got)
	}
}
