// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"os"
	"path/filepath"
	"testing"
)

// The size counts only the block setup owns in a managed file, markers
// included; a file without the block, or a harness without steering, is zero.
func TestInstalledSteeringBytes(t *testing.T) {
	home := t.TempDir()
	block := AgentsBlockBegin + "\ntriggers\n" + AgentsBlockEnd
	path := filepath.Join(home, ".claude", "CLAUDE.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# mine\n\n"+block+"\n\nmore of mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := InstalledSteeringBytes(home, "claude-code"); got != len(block) {
		t.Errorf("got %d, want %d", got, len(block))
	}
	if err := os.WriteFile(path, []byte("# mine only\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := InstalledSteeringBytes(home, "claude-code"); got != 0 {
		t.Errorf("no block: got %d", got)
	}
	if got := InstalledSteeringBytes(home, "no-such-harness"); got != 0 {
		t.Errorf("unknown harness: got %d", got)
	}
}
