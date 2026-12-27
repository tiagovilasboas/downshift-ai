// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// Cursor and Antigravity export no session id to the shell. The hook names it,
// so a note saved in one conversation is read back there and nowhere else.
func TestNoteFindsTheSessionThroughTheShellHook(t *testing.T) {
	noEnv := func(k string) string {
		if k == sessionNoteEnv {
			return "1"
		}
		return ""
	}
	for name, c := range map[string]struct {
		run     func(*testing.T, string) (int, string)
		payload string
	}{
		"cursor":              {runCursorHook, `{"session_id":"ID","tool_name":"Shell","tool_input":{"command":"downshift note"}}`},
		"cursor, old payload": {runCursorHook, `{"conversation_id":"ID","tool_name":"Shell","tool_input":{"command":"downshift note"}}`},
		"antigravity":         {runAntigravityHook, `{"conversationId":"ID","toolCall":{"name":"run_command","args":{"CommandLine":"downshift note"}}}`},
	} {
		t.Run(name, func(t *testing.T) {
			withExec(t, true, nil, true)
			flag := func(id string) string {
				_, out := c.run(t, strings.Replace(c.payload, "ID", id, 1))
				want := "--session=" + telemetry.HashSessionID(id)
				if !strings.Contains(out, `"downshift note `+want+`"`) {
					t.Fatalf("hook answered %s, want the note command with %s", out, want)
				}
				return want
			}
			mine, other := flag("one"), flag("two")
			t.Setenv(paths.EnvStateDir, t.TempDir())
			note := func(args ...string) string {
				var out strings.Builder
				if rc := runNote(args, strings.NewReader(""), &out, io.Discard, noEnv); rc != 0 {
					t.Fatalf("note %v: rc %d", args, rc)
				}
				return out.String()
			}
			note(mine, "keep folder X")
			if got := note(mine); !strings.Contains(got, "keep folder X") {
				t.Errorf("the conversation cannot read its note: %q", got)
			}
			if got := note(other); strings.Contains(got, "keep folder X") {
				t.Error("another conversation reads the note")
			}
		})
	}
}
