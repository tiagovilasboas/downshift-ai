// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSkipsCarryTheirUncutOutputSize(t *testing.T) {
	home := t.TempDir()
	h := time.Hour
	cut := strings.Repeat("c", 300) + "\n[downshift compact: 4000 to 300 bytes; original not kept]\n"
	writeLines(t, filepath.Join(home, ".claude", "projects", "p", "s.jsonl"),
		claudeUse(h, "a", "go test ./... > out.txt"),
		claudeResult(h, "a", strings.Repeat("r", 100)),
		claudeUse(h, "b", "lsof -i | grep FAIL"),
		claudeResult(h, "b", strings.Repeat("n", 40)),
		claudeUse(h, "c", "go test ./... > b.txt"),
		claudeResult(h, "c", cut),
	)
	r := scan(t, home, HarnessAll, 7*24*time.Hour)
	if r.Total.SkippedBytes != 140 {
		t.Fatalf("skipped_bytes = %d, want 140 (the cut result is not counted)", r.Total.SkippedBytes)
	}
	if got := r.Total.SkipReasonBytes["metachar"]; got != 140 {
		t.Fatalf("skipped_by_reason_bytes = %v, want metachar 140", r.Total.SkipReasonBytes)
	}
	if r.Total.SkipStageBytes["redirect"] != 100 || r.Total.SkipStageBytes["not_allowlisted"] != 40 {
		t.Fatalf("skipped_by_stage_bytes = %v, want redirect 100 and not_allowlisted 40", r.Total.SkipStageBytes)
	}
	if r.Total.SkipStage["redirect"] != 2 {
		t.Fatalf("skipped_by_stage = %v, want both redirects counted", r.Total.SkipStage)
	}
	if h := r.Harnesses[0]; h.SkippedBytes != 140 {
		t.Fatalf("harness skipped_bytes = %d, want 140", h.SkippedBytes)
	}
}
