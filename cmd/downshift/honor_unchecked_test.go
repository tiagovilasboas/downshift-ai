// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
)

func postRunRow(entry string) execwrap.Event {
	return execwrap.Event{TS: time.Now().UTC().Add(-time.Hour).Format(time.RFC3339), Entry: entry, RawBytes: 4100,
		EmittedBytes: 100, Compacted: true, Harness: "claude-code", Kept: "0123456789ab"}
}

// stats skips the honor check; with post-run cuts in the log it says so and
// points at report, and without them it stays quiet.
func TestStatsSaysItSkipsTheHonorCheck(t *testing.T) {
	for entry, wantNote := range map[string]bool{postrun.Entry: true, "hook": false} {
		endEnv(t)
		path, err := execwrap.EventsPath()
		if err != nil {
			t.Fatal(err)
		}
		if err := execwrap.Append(path, postRunRow(entry)); err != nil {
			t.Fatal(err)
		}
		var rc int
		out := captureStdout(func() { rc = runStats([]string{"--days=7"}) })
		if rc != 0 {
			t.Fatalf("rc=%d", rc)
		}
		if got := strings.Contains(strings.Join(strings.Fields(out), " "), accounting.HonorUncheckedNote); got != wantNote {
			t.Errorf("entry %q: note present = %v, want %v\n%s", entry, got, wantNote, out)
		}
	}
}

// The panel JSON states honor_checked false with the hint, whatever the log.
func TestPanelJSONStatesTheHonorCheckIsSkipped(t *testing.T) {
	endEnv(t)
	raw, err := json.Marshal(panelWithReport(readout.PanelView{}, "mine", nil, []execwrap.Event{postRunRow(postrun.Entry)}))
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Checked *bool  `json:"honor_checked"`
		Hint    string `json:"honor_hint"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Checked == nil || *got.Checked || !strings.Contains(got.Hint, "downshift report") {
		t.Fatalf("honor_checked/hint = %v / %q", got.Checked, got.Hint)
	}
}
