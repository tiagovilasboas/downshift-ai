// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// tcWriteSession writes an invented main log of n clean steps of 6000 bytes
// that cost 3000 tokens each (2.0 bytes per token).
func tcWriteSession(t *testing.T, home string, n int) {
	t.Helper()
	var b strings.Builder
	parent, in := "", 1000
	for i := 0; i <= n; i++ {
		fmt.Fprintf(&b, `{"type":"assistant","uuid":"a%d","parentUuid":%q,"message":{"id":"m%d","usage":{"input_tokens":%d,"output_tokens":0}}}`+"\n", i, parent, i, in)
		fmt.Fprintf(&b, `{"type":"user","uuid":"r%d","parentUuid":"a%d","message":{"content":[{"type":"tool_result","content":%q}]}}`+"\n", i, i, strings.Repeat("y", 6000))
		parent, in = fmt.Sprintf("r%d", i), in+3000
	}
	dir := filepath.Join(home, ".claude", "projects", "p")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "s.jsonl"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func tcRow(t *testing.T, home string) string {
	t.Helper()
	rep := &doctorReport{}
	checkTokenCalibration(rep, doctorEnv{Home: home})
	for _, c := range rep.Checks {
		if c.ID == "token ratio" {
			return c.Detail
		}
	}
	t.Fatalf("no token ratio row: %+v", rep.Checks)
	return ""
}

func TestCheckTokenCalibration(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	empty := t.TempDir()
	if got := tcRow(t, empty); !strings.Contains(got, "not calibrated: 0 usable steps") || !strings.Contains(got, "saved bytes / 4") {
		t.Fatalf("empty home: %q", got)
	}
	home := t.TempDir()
	tcWriteSession(t, home, tokencalib.MinSteps)
	if got := tcRow(t, home); !strings.Contains(got, "not calibrated") {
		t.Fatalf("a fresh cache must not be measured again: %q", got)
	}
	got := tokenCalibrationText(refreshTokenCalibration(home, true))
	if !strings.Contains(got, "2.0 bytes per token over 30 steps") || !strings.Contains(got, "was assumed 4") {
		t.Fatalf("recalibrate: %q", got)
	}
	if c := loadTokenCalibration(); !c.Calibrated() || c.Source != "claude-jsonl" {
		t.Fatalf("cache: %+v", c)
	}
	if got := tcRow(t, empty); !strings.Contains(got, "2.0 bytes per token") {
		t.Fatalf("doctor reads the fresh cache: %q", got)
	}
}
