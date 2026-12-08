// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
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
	out := captureStdout(func() { rc = runStats([]string{"--days=7"}) })
	if rc != 0 {
		t.Fatalf("rc=%d", rc)
	}
	lines := strings.Split(out, "\n")
	first := lines[0]
	want := "Token ledger (last 7 days): 1.0k cut by the compactor (estimate: saved bytes / 4)"
	if first != want {
		t.Fatalf("headline = %q, want %q", first, want)
	}
	if !strings.Contains(out, "Compactor (last 7 days, all harnesses): 98% (3.9 KiB of 4.0 KiB) net cut") {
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
		} `json:"token_ledger"`
	}
	if err := json.Unmarshal([]byte(out), &exp); err != nil {
		t.Fatalf("--export is not JSON: %v\n%s", err, out)
	}
	if exp.Total == nil || exp.Ledger.CompactorSaved != 1000 || exp.Ledger.Estimate != "estimate: saved bytes / 4" {
		t.Errorf("--export = %s, want the summary keys plus token_ledger", out)
	}
}
