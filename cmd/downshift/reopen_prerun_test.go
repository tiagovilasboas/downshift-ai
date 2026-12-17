// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

type shellCall string

func (s shellCall) ShellCommand() (string, bool) { return string(s), true }

// keptStoreFile writes a CCR store file of n bytes under a fresh state dir.
func keptStoreFile(t *testing.T, id string, n int) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(paths.EnvStateDir, dir)
	if err := os.MkdirAll(filepath.Join(dir, "ccr"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ccr", id+".txt"), make([]byte, n), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func storeReads(dir string) map[string]int64 {
	got := map[string]int64{}
	for _, r := range execwrap.ReadRetrievalEntries(filepath.Join(dir, "exec.jsonl")) {
		got[r.Tool+"/"+r.Kept] += r.Bytes
	}
	return got
}

// Every harness that sends its shell calls to the pre-run hook gets a store
// read netted there, through the shared runner.
func TestPreRun_StoreReadIsNettedThroughSharedRunner(t *testing.T) {
	dir := keptStoreFile(t, "0123456789ab", 5000)
	rc, _ := runCursorHook(t, cursorShellPayload(t, "Shell", "cat ~/.downshift/ccr/0123456789ab.txt | head -50"))
	if rc != 0 {
		t.Fatalf("rc = %d", rc)
	}
	if got := storeReads(dir); got[toolStoreUnseen+"/0123456789ab"] != 5000 || len(got) != 1 {
		t.Fatalf("retrievals = %v", got)
	}
}

func TestPreRun_StoreRead(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	cases := []struct {
		name, harness, command string
		want                   int
	}{
		{"harness without post-run output", "codex", "sed -n 1,40p ~/.downshift/ccr/0123456789ab.txt", 1},
		{"Claude Code nets the exact bytes after the run", "claude-code", "cat ~/.downshift/ccr/0123456789ab.txt", 0},
		{"a missing store file", "codex", "cat ~/.downshift/ccr/ffffffffffff.txt", 0},
		{"no store file named", "codex", "cat README.md", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := keptStoreFile(t, "0123456789ab", 700)
			netStoreReadsBeforeRun(tc.harness, shellCall(tc.command), "s", now)
			if got := storeReads(dir); len(got) != tc.want {
				t.Fatalf("retrievals = %v, want %d", got, tc.want)
			}
		})
	}
}
