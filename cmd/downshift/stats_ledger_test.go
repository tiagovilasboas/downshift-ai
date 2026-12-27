// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// The stats headline opens with the token ledger: spent, on a lower tier and
// saved by the compactor (labelled as an estimate), over the --days window.
// A compactor run alone is enough to print it.
func TestStats_HeadlineIsTheTokenLedger(t *testing.T) {
	endEnv(t)
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	ev := execwrap.Event{TS: time.Now().UTC().Add(-time.Hour).Format(time.RFC3339), Entry: "hook", RawBytes: 4100, EmittedBytes: 100, Compacted: true}
	if err := execwrap.Append(path, ev); err != nil {
		t.Fatal(err)
	}

	var rc int
	out := captureStdout(func() { rc = runStats([]string{"--days=7", "--detail"}) })
	if rc != 0 {
		t.Fatalf("rc=%d", rc)
	}
	lines := strings.Split(out, "\n")
	first := lines[0]
	want := "Token ledger (last 7 days): 1.0k cut by the compactor, all harnesses and direct runs (estimate: saved bytes / 4, not calibrated)"
	if first != want {
		t.Fatalf("headline = %q, want %q", first, want)
	}
	if !strings.Contains(out, "Compactor (last 7 days, all harnesses, direct runs included): 98% (3.9 KiB of 4.0 KiB) net cut") {
		t.Fatalf("stats output missing byte-basis net cut and scope:\n%s", out)
	}

	out = captureStdout(func() { rc = runStats([]string{"--days=7", "--export"}) })
	if rc != 0 {
		t.Fatalf("--export rc=%d", rc)
	}
	var exp struct {
		Total  *int `json:"total"`
		Ledger struct {
			CompactorSaved int64  `json:"compactor_saved"`
			Estimate       string `json:"compactor_estimate"`
			Ratio          struct {
				BytesPerToken float64 `json:"bytes_per_token"`
				Calibrated    bool    `json:"calibrated"`
				Steps         int     `json:"steps"`
				Source        string  `json:"source"`
			} `json:"token_ratio"`
		} `json:"token_ledger"`
	}
	if err := json.Unmarshal([]byte(out), &exp); err != nil {
		t.Fatalf("--export is not JSON: %v\n%s", err, out)
	}
	if exp.Total == nil || exp.Ledger.CompactorSaved != 1000 || exp.Ledger.Estimate != "estimate: saved bytes / 4, not calibrated" || exp.Ledger.Ratio.BytesPerToken != 4 || exp.Ledger.Ratio.Calibrated {
		t.Errorf("--export = %s, want the summary keys plus token_ledger", out)
	}

	// A calibrated cache in the state dir changes the figure and its label.
	cachePath, err := paths.Join(tokencalib.FileName)
	if err != nil {
		t.Fatal(err)
	}
	cal := tokencalib.Calibration{BytesPerToken: 2, Steps: 40, Source: "claude-jsonl", At: time.Now().UTC()}
	if err := tokencalib.Save(cachePath, cal); err != nil {
		t.Fatal(err)
	}
	// The legacy cache came from Claude Code logs, so it applies only to Claude
	// Code rows; the unattributed row above stays at 4 bytes/token.
	ev.Harness = "claude-code"
	if err := execwrap.Append(path, ev); err != nil {
		t.Fatal(err)
	}
	out = captureStdout(func() { rc = runStats([]string{"--days=7", "--detail"}) })
	if first := strings.Split(out, "\n")[0]; first != "Token ledger (last 7 days): 3.0k cut by the compactor, all harnesses and direct runs (estimate by harness and model (see by_model))" {
		t.Fatalf("calibrated headline = %q", first)
	}
	out = captureStdout(func() { rc = runStats([]string{"--days=7", "--export"}) })
	if err := json.Unmarshal([]byte(out), &exp); err != nil {
		t.Fatal(err)
	}
	if r := exp.Ledger.Ratio; exp.Ledger.CompactorSaved != 3000 || r.Calibrated || r.Source != "mixed" {
		t.Errorf("calibrated --export = %s", out)
	}
}
