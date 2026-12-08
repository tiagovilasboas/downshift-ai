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

const calibratedLabel = "calibrated: 2.0 bytes/token on 40 of your steps"

func saveTestCalibration(t *testing.T) {
	t.Helper()
	p, err := paths.Join(tokencalib.FileName)
	if err != nil {
		t.Fatal(err)
	}
	c := tokencalib.Calibration{BytesPerToken: 2, Steps: 40, Source: "claude-jsonl", At: time.Now().UTC()}
	if err := tokencalib.Save(p, c); err != nil {
		t.Fatal(err)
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
		`"bytes_per_token": 2`, `"calibrated": true`, `"steps": 40`, `"source": "claude-jsonl"`} {
		if !strings.Contains(js, want) {
			t.Errorf("json report lacks %s", want)
		}
	}
}

// TestPanelTokenRatio: session --panel carries the ratio and labels the
// session's Compactor block with it.
func TestPanelTokenRatio(t *testing.T) {
	endEnv(t)
	ev := execwrap.Event{TS: time.Now().UTC().Format(time.RFC3339), Session: "h1", Entry: "hook", RawBytes: 4100, EmittedBytes: 100, Compacted: true}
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
