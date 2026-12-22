// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package codex

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestContextTokensRejectsNonRegularAndNonJSONL(t *testing.T) {
	dir := t.TempDir()
	root := record(t, "2026-12-15T14:00:00Z", "session_meta", meta(rootID, "", "", "", 0))
	big := tokenCount(t, "2026-12-15T14:00:02Z", 50_000, 0)
	realPath := writeRollout(t, dir, rootID, root, big)

	nonJSONL := filepath.Join(dir, "rollout.txt")
	if err := os.WriteFile(nonJSONL, []byte(root+"\n"+big+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	symPath := filepath.Join(dir, "sym.jsonl")
	if err := os.Symlink(realPath, symPath); err != nil {
		t.Fatal(err)
	}
	fifoPath := filepath.Join(dir, "pipe.jsonl")
	if err := syscall.Mkfifo(fifoPath, 0o600); err != nil {
		t.Fatal(err)
	}

	for name, path := range map[string]string{
		"non-jsonl": nonJSONL,
		"symlink":   symPath,
		"fifo":      fifoPath,
	} {
		t.Run(name, func(t *testing.T) {
			if _, ok := readMeta(path); ok {
				t.Fatalf("readMeta(%s) succeeded, want false", name)
			}
			if got, ok := (Event{TranscriptPath: path}).ContextTokens(); ok || got != 0 {
				t.Fatalf("ContextTokens(%s) = (%d, %v), want (0, false)", name, got, ok)
			}
		})
	}
}
