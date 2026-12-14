// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"path/filepath"
	"testing"
	"time"
)

func TestScanReadsEveryClaudeRoot(t *testing.T) {
	home, acct := t.TempDir(), t.TempDir()
	h := time.Hour
	def := filepath.Join(home, ".claude", "projects")
	own := filepath.Join(acct, "projects")
	writeLines(t, filepath.Join(def, "p", "a.jsonl"), claudeUse(h, "a", "go test ./..."))
	writeLines(t, filepath.Join(own, "p", "b.jsonl"), claudeUse(h, "b", "go test ./..."))
	r, err := Scan(Options{Home: home, ClaudeRoots: []string{own, def}, Harness: HarnessClaudeCode, Since: 24 * h, Label: "x", Top: 10, Now: testNow})
	if err != nil {
		t.Fatal(err)
	}
	if r.Files != 2 {
		t.Fatalf("files = %d, want 2 (both roots)", r.Files)
	}
}
