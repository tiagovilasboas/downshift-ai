// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// The session note has its own store and expiry: what prints it is never copied
// into the output store, and comes back whole however often it is read.
func TestSessionNoteOutputIsNeverStoredOrDeduped(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	text := "Downshift note:\n" + strings.Repeat("> do not touch folder X, ask before any push\n", 200)
	for command, want := range map[string]bool{
		"downshift note":                          false,
		"/usr/local/bin/downshift capsule":        false,
		"cd /tmp && downshift note | cat":         false,
		`bash -c "downshift note"`:                false,
		"DOWNSHIFT_SESSION_NOTE=1 downshift note": false,
		"cat notes-about-a-note.txt | sort":       true, // control: ordinary output is stored
	} {
		stored := false
		o := Options{Balanced: true, Session: strings.Repeat("a", 64), Keep: func([]byte) (string, bool) { stored = true; return "0123456789ab", true }}
		in := hookport.ToolOutput{Category: core.CategoryShell, Command: command, Stdout: text, HasStdout: true, ExitCode: 0, Session: "s1"}
		for range 3 {
			res := Compact(core.ClaudeCodeCaps, in, o)
			if !want && res.Replaced {
				t.Errorf("%q: output replaced: %.80q", command, res.Output.Stdout)
			}
		}
		if stored != want {
			t.Errorf("%q: stored = %v, want %v", command, stored, want)
		}
	}
}
