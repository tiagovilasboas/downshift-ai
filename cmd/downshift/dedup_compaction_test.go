// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isRepeat reports whether the delivered output is a pointer to an earlier copy.
func isRepeat(answer string) bool { return strings.Contains(answer, "in this session") }

// The "you already have this" pointer is only true while the earlier copy is in
// the context. A compaction or /clear drops it, so the next read must arrive
// whole; without one, the pointer still saves the repeat.
func TestRepeatPointerIsForgottenWhenTheContextIsRebuilt(t *testing.T) {
	var b strings.Builder
	for i := range 60 {
		fmt.Fprintf(&b, "alpha%d: some setting number %d that differs\n", i, i*7)
	}
	text := b.String()
	port := portFor("claude-code")
	kinds := map[string]func(t *testing.T, dir string) []byte{
		"shell read": func(t *testing.T, _ string) []byte { return bashPost(t, "cat settings.txt | cat", text, "") },
		"shell any":  func(t *testing.T, _ string) []byte { return bashPost(t, "./show-config", text, "") },
		"read tool": func(t *testing.T, dir string) []byte {
			file := filepath.Join(dir, "settings.txt")
			if _, err := os.Stat(file); err != nil {
				if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			return postPayload(t, "Read", map[string]any{"file_path": file},
				map[string]any{"type": "text", "file": map[string]any{"filePath": file, "content": text, "numLines": 60, "startLine": 1, "totalLines": 60}})
		},
		"mcp docs": func(t *testing.T, _ string) []byte {
			return postPayload(t, "mcp__docs__read_docs", map[string]any{"id": "x"}, map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}})
		},
	}
	for name, payload := range kinds {
		for source, pointer := range map[string]bool{"": true, "resume": true, "compact": false, "clear": false} {
			t.Run(name+"/"+source, func(t *testing.T) {
				postRunEnv(t, false)
				raw := payload(t, t.TempDir())
				if answer, _ := honorAnswer(t, port, raw); isRepeat(answer) {
					t.Fatalf("the first read was a pointer: %.200s", answer)
				}
				if source != "" {
					runSessionStartFor(strings.NewReader(fmt.Sprintf(`{"session_id":%q,"source":%q}`, postSession, source)), io.Discard, "claude-code")
				}
				if answer, _ := honorAnswer(t, port, raw); isRepeat(answer) != pointer {
					t.Errorf("after %q the repeat was a pointer = %v, want %v: %.200s", source, isRepeat(answer), pointer, answer)
				}
				if source == "compact" { // the pointer works again on the new copy
					if answer, _ := honorAnswer(t, port, raw); !isRepeat(answer) {
						t.Error("the read after the compaction was not remembered")
					}
				}
			})
		}
	}
}
