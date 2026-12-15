// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

const calibratedLabel = "calibrated: 2.0 bytes/token on 40 of your steps, measured today"

func saveTestCalibration(t *testing.T) { saveTestCalibrationAt(t, time.Now().UTC()) }

func saveTestCalibrationAt(t *testing.T, at time.Time) {
	t.Helper()
	p, err := paths.Join(tokencalib.FileName)
	if err != nil {
		t.Fatal(err)
	}
	c := tokencalib.Calibration{BytesPerToken: 2, Steps: 40, Sessions: 7, WindowDays: tokencalib.WindowDays, Source: "claude-jsonl", At: at}
	if err := tokencalib.Save(p, c); err != nil {
		t.Fatal(err)
	}
}

// TestReportStaleRatio: a ratio measured past the window is still used, and
// report --text and --json say it is stale, with its age and sample.
func TestReportStaleRatio(t *testing.T) {
	reportGoldenFixture(t)
	saveTestCalibrationAt(t, time.Now().UTC().Add(-45*24*time.Hour))
	const stale = "calibrated: 2.0 bytes/token on 40 of your steps, stale: measured 45 days ago"
	if text := runReportOut(t, "--days=0", "--text"); !strings.Contains(text, stale) {
		t.Errorf("text report lacks %q:\n%s", stale, text)
	}
	js := runReportOut(t, "--days=0", "--json")
	for _, want := range []string{`"compactor_estimate": "` + stale + `"`, `"compactor_saved": 2000`, `"age_days": 45`,
		`"freshness": "stale"`, `"sessions": 7`, `"window_days": 30`, `"measured_at": "`} {
		if !strings.Contains(js, want) {
			t.Errorf("json report lacks %s", want)
		}
	}
}

// TestReportUsesCalibratedRatio: with a calibrated cache, report --text and
// --json name the ratio and the 4000 saved bytes are 2.0k tokens, not 1.0k.
func TestReportUsesCalibratedRatio(t *testing.T) {
	reportGoldenFixture(t)
	saveTestCalibration(t)
	text := runReportOut(t, "--days=0", "--text")
	if !strings.Contains(text, "Tokens saved are the Compactor's ("+calibratedLabel) || strings.Contains(text, "saved bytes / 4") {
		t.Errorf("text report label:\n%s", text)
	}
	js := runReportOut(t, "--days=0", "--json")
	for _, want := range []string{`"compactor_estimate": "` + calibratedLabel + `"`, `"compactor_saved": 2000`,
		`"bytes_per_token": 2`, `"calibrated": true`, `"steps": 40`, `"source": "claude-jsonl"`, `"age_days": 0`, `"freshness": "fresh"`} {
		if !strings.Contains(js, want) {
			t.Errorf("json report lacks %s", want)
		}
	}
}

// TestPanelTokenRatio: session --panel carries the ratio and labels the
// session's Compactor block with it.
func TestPanelTokenRatio(t *testing.T) {
	endEnv(t)
	ev := execwrap.Event{TS: time.Now().UTC().Format(time.RFC3339), Session: "h1", Harness: "claude-code", Entry: "hook", RawBytes: 4100, EmittedBytes: 100, Compacted: true}
	out := panelWithReport(readout.PanelView{}, "h1", nil, []execwrap.Event{ev})
	if out.TokenRatio.Calibrated || out.TokenRatio.BytesPerToken != 4 || out.Compactor == nil ||
		out.Compactor.TokenEstimate != "estimate: saved bytes / 4, not calibrated" || out.TokensSavedEstimate != 1000 {
		t.Fatalf("uncalibrated panel: %+v %+v", out.TokenRatio, out.Compactor)
	}
	saveTestCalibration(t)
	out = panelWithReport(readout.PanelView{}, "h1", nil, []execwrap.Event{ev})
	if !out.TokenRatio.Calibrated || out.TokenRatio.BytesPerToken != 2 || out.Compactor.TokenEstimate != calibratedLabel ||
		out.TokensSavedEstimate != 2000 || out.Compactor.EstimatedTokensSaved != 2000 {
		t.Fatalf("calibrated panel: %+v %+v %d", out.TokenRatio, out.Compactor, out.TokensSavedEstimate)
	}
}
