// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"os"
	"path/filepath"
	"testing"
)

func TestCodexChildUsesThreadModel(t *testing.T) {
	const id = "00000000-0000-7000-8000-0123456789ab"
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	t.Setenv("CODEX_THREAD_ID", id)
	dir := filepath.Join(home, "sessions", "1970", "01", "01")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rollout-session-"+id+".jsonl"), []byte(`{"type":"turn_context","payload":{"model":"child-model"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{"root", ""} {
		t.Setenv("CODEX_SESSION_ID", root)
		if root == "" {
			root = id
		}
		if got := execSessionModel("codex", telemetry.HashSessionID(root)); got != "child-model" {
			t.Errorf("got %q", got)
		}
		if got := execSessionModel("codex", telemetry.HashSessionID("other")); got != "" {
			t.Errorf("leaked %q", got)
		}
	}
}
func TestPanelDoesNotApplyLegacyClaudeToCodex(t *testing.T) {
	endEnv(t)
	saveTestCalibration(t)
	ev := execwrap.Event{Harness: "codex", Session: "s", Passthrough: execwrap.PassthroughAdded, AddedBytes: 400}
	out := panelWithReport(readout.PanelView{}, "s", nil, []execwrap.Event{ev})
	if out.Compactor == nil || out.Compactor.EstimatedTokensSaved != -100 || out.Compactor.AddedBytes != 400 || out.TokenRatio.Calibrated {
		t.Fatalf("panel %+v", out.Compactor)
	}
}
