// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func reopenRetrievals(t *testing.T, dir string) map[string]int64 {
	t.Helper()
	got := map[string]int64{}
	for _, r := range execwrap.ReadRetrievalEntries(filepath.Join(dir, "exec.jsonl")) {
		got[r.Tool+"/"+r.Kept] += r.Bytes
	}
	return got
}

func shellOut(cmd, stdout string) hookport.ToolOutput {
	return hookport.ToolOutput{Category: core.CategoryShell, Session: "s1", Command: cmd, Stdout: stdout, HasStdout: true}
}

const cutText = "ok\n[downshift compact: 9000 to 40 bytes; downshift retrieve 0123456789ab]\n"

func TestNoteReopen(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	raw := "line\nline\nline\n"
	edit := hookport.ToolOutput{Category: core.CategoryEdit, Session: "s1"}
	cases := []struct {
		name  string
		calls []hookport.ToolOutput
		gaps  []time.Duration
		want  map[string]int64
	}{
		{"bare rerun with a pipe after a wrapped cut is a read back",
			[]hookport.ToolOutput{shellOut("cd /r && '/bin/downshift' compact --session=x -- git show HEAD", cutText), shellOut("git show HEAD 2>&1 | sed -n 1,3p", raw)},
			nil, map[string]int64{"rerun/0123456789ab": int64(len(raw))}},
		{"an edit in between makes the rerun new information",
			[]hookport.ToolOutput{shellOut("go test ./...", cutText), edit, shellOut("go test ./... | tail -5", raw)},
			nil, map[string]int64{}},
		{"a rerun past the window is not netted",
			[]hookport.ToolOutput{shellOut("grep -rn foo .", cutText), shellOut("grep -rn foo . | head", raw)},
			[]time.Duration{0, execwrap.ReopenWindow + time.Minute}, map[string]int64{}},
		{"a different command is not a rerun",
			[]hookport.ToolOutput{shellOut("git show HEAD", cutText), shellOut("git show HEAD --stat", raw)},
			nil, map[string]int64{}},
		{"a rerun that was cut again is not a read back",
			[]hookport.ToolOutput{shellOut("git show HEAD", cutText), shellOut("git show HEAD", cutText)},
			nil, map[string]int64{}},
		{"cat of the store file is a read back",
			[]hookport.ToolOutput{shellOut("cat ~/.downshift/ccr/0123456789ab.txt | head -40", raw)},
			nil, map[string]int64{"ccr-direct/0123456789ab": int64(len(raw))}},
		{"Read of the store file on Windows is a read back",
			[]hookport.ToolOutput{{Category: core.CategoryRead, Session: "s1",
				ToolInput: json.RawMessage(`{"file_path":"C:\\Users\\u\\.downshift\\ccr\\0123456789ab.txt"}`), Content: raw, HasContent: true}},
			nil, map[string]int64{"ccr-direct/0123456789ab": int64(len(raw))}},
		{"downshift retrieve is netted by retrieve itself",
			[]hookport.ToolOutput{shellOut("git show HEAD", cutText), shellOut("downshift retrieve 0123456789ab | head", raw)},
			nil, map[string]int64{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv(paths.EnvStateDir, dir)
			at := now
			for i, c := range tc.calls {
				if i < len(tc.gaps) {
					at = at.Add(tc.gaps[i])
				} else {
					at = at.Add(time.Second)
				}
				NoteReopen(c, c, Options{Session: "hashed-s1"}, at)
			}
			got := reopenRetrievals(t, dir)
			if len(got) != len(tc.want) {
				t.Fatalf("retrievals = %v, want %v", got, tc.want)
			}
			for k, v := range tc.want {
				if got[k] != v {
					t.Fatalf("retrievals = %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestNoteReopen_ScopedBySession(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(paths.EnvStateDir, dir)
	now := time.Unix(1_800_000_000, 0)
	NoteReopen(shellOut("git show HEAD", cutText), shellOut("git show HEAD", cutText), Options{Session: "a"}, now)
	other := shellOut("git show HEAD | head", "x\n")
	NoteReopen(other, other, Options{Session: "b"}, now.Add(time.Second))
	if got := reopenRetrievals(t, dir); len(got) != 0 {
		t.Fatalf("another session's rerun was netted: %v", got)
	}
}
