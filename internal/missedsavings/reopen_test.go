// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"path/filepath"
	"testing"
	"time"
)

func TestScanCountsReadsBackOfCutOutput(t *testing.T) {
	home := t.TempDir()
	m := time.Minute
	cut := "head\n[downshift compact: 9000 to 40 bytes; downshift retrieve 0123456789ab]"
	writeLines(t, filepath.Join(home, ".claude", "projects", "p1", "s.jsonl"),
		// a cut, then the same command bare with a pipe: a read back
		claudeUse(60*m, "a", "'/usr/local/bin/downshift' compact -- git show HEAD"),
		claudeResult(60*m, "a", cut),
		claudeUse(59*m, "b", "git show HEAD 2>&1 | sed -n 1,40p"),
		claudeResult(59*m, "b", "0123456789"),
		// a cut, an edit, then the rerun: new information, not counted
		claudeUse(50*m, "c", "go test ./..."),
		claudeResult(50*m, "c", cut),
		claudeNonBashUse(49*m, "d", "Edit"),
		claudeUse(48*m, "e", "go test ./... | tail -5"),
		claudeResult(48*m, "e", "FAIL"),
		// past the window: not counted
		claudeUse(45*m, "f", "grep -rn foo ."),
		claudeResult(45*m, "f", cut),
		claudeUse(5*m, "g", "grep -rn foo . | head"),
		claudeResult(5*m, "g", "hit"),
		// a read of the store file
		claudeUse(4*m, "h", "cat ~/.downshift/ccr/0123456789ab.txt | head -20"),
		claudeResult(4*m, "h", "abcdefgh"),
	)
	got := scan(t, home, HarnessClaudeCode, 24*time.Hour).Total.Reopen
	want := Reopen{Reruns: 1, RerunBytes: 10, StoreReads: 1, StoreReadBytes: 8}
	if got != want {
		t.Fatalf("reopen = %+v, want %+v", got, want)
	}
}
