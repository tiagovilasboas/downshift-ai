// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// TestCodexRealRollout reads the tool calls kept from three real Codex CLI
// 0.163 sessions (2026-12-15) on a scratch Go repo: a fix followed by a passing
// go test, a test added and then failing, and an edit with no check after it.
// The fixture keeps only task_started and the exec calls and their outputs.
func TestCodexRealRollout(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "codex-rollout-0.163.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	path := filepath.Join(home, ".codex", "sessions", "2026", "12", "15", "rollout.jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, now, now); err != nil {
		t.Fatal(err)
	}
	r, err := Scan(Options{Home: home, Harness: HarnessCodex, Since: 24 * time.Hour, Label: "x", Top: 10, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	want := Turns{Total: 3, Edit: 3, Verified: 1, Failed: 1, Unchecked: 1, VerifiedPct: 33.3, LinesP50: 1, LinesP90: 6}
	if got := r.Total.Turns; !reflect.DeepEqual(got, want) {
		t.Fatalf("turns = %+v, want %+v", got, want)
	}
}
