// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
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
		{"a store file read twice in one command is netted once",
			[]hookport.ToolOutput{shellOut("cat ~/.downshift/ccr/0123456789ab.txt; wc -c ~/.downshift/ccr/0123456789ab.txt", raw)},
			nil, map[string]int64{"ccr-direct/0123456789ab": int64(len(raw))}},
		{"ls of the store file only names it",
			[]hookport.ToolOutput{shellOut("ls -l ~/.downshift/ccr/0123456789ab.txt", raw)},
			nil, map[string]int64{}},
		{"a commit message naming the store file is not a read",
			[]hookport.ToolOutput{shellOut(`git commit -m "cut ccr/0123456789ab.txt"`, raw)},
			nil, map[string]int64{}},
		{"a search whose pattern names the store file is not a read",
			[]hookport.ToolOutput{{Category: core.CategorySearch, Session: "s1",
				ToolInput: json.RawMessage(`{"pattern":"ccr/0123456789ab.txt is big","path":"docs"}`), Content: raw, HasContent: true}},
			nil, map[string]int64{}},
		{"a search inside the store file is a read back",
			[]hookport.ToolOutput{{Category: core.CategorySearch, Session: "s1",
				ToolInput: json.RawMessage(`{"pattern":"FAIL","path":"/h/.downshift/ccr/0123456789ab.txt"}`), Content: raw, HasContent: true}},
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
				NoteReopenFor(core.ClaudeCodeCaps, c, c, Options{Session: "hashed-s1"}, at)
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
	NoteReopenFor(core.ClaudeCodeCaps, shellOut("git show HEAD", cutText), shellOut("git show HEAD", cutText), Options{Session: "a"}, now)
	other := shellOut("git show HEAD | head", "x\n")
	NoteReopenFor(core.ClaudeCodeCaps, other, other, Options{Session: "b"}, now.Add(time.Second))
	if got := reopenRetrievals(t, dir); len(got) != 0 {
		t.Fatalf("another session's rerun was netted: %v", got)
	}
}

func TestNoteReopen_SubagentAndMutatingShellClearRerun(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	raw := "FAIL\n"
	cases := []struct {
		name  string
		calls []hookport.ToolOutput
		want  map[string]int64
	}{
		{
			name: "test rerun after Agent subagent completes is not discounted",
			calls: []hookport.ToolOutput{
				shellOut("go test ./...", cutText),
				{Category: core.CategoryOther, ToolName: "Agent", Session: "s1", Content: "fixed", HasContent: true},
				shellOut("go test ./... | tail -5", raw),
			},
			want: map[string]int64{},
		},
		{
			name: "test rerun after Task subagent completes is not discounted",
			calls: []hookport.ToolOutput{
				shellOut("go test ./...", cutText),
				{Category: core.CategoryOther, ToolName: "Task", Session: "s1"},
				shellOut("go test ./...", raw),
			},
			want: map[string]int64{},
		},
		{
			name: "test rerun after invoke_subagent completes is not discounted",
			calls: []hookport.ToolOutput{
				shellOut("go test ./...", cutText),
				{Category: core.CategoryOther, ToolName: "invoke_subagent", Session: "s1"},
				shellOut("go test ./...", raw),
			},
			want: map[string]int64{},
		},
		{
			name: "test rerun after sed -i with empty output is not discounted",
			calls: []hookport.ToolOutput{
				shellOut("go test ./...", cutText),
				shellOut("sed -i 's/foo/bar/' main.go", ""),
				shellOut("go test ./...", raw),
			},
			want: map[string]int64{},
		},
		{
			name: "test rerun after go fmt is not discounted",
			calls: []hookport.ToolOutput{
				shellOut("go test ./...", cutText),
				shellOut("go fmt ./...", "main.go\n"),
				shellOut("go test ./...", raw),
			},
			want: map[string]int64{},
		},
		{
			name: "back-to-back identical test rerun with no edit is still discounted",
			calls: []hookport.ToolOutput{
				shellOut("go test ./...", cutText),
				shellOut("go test ./...", raw),
			},
			want: map[string]int64{"rerun/0123456789ab": int64(len(raw))},
		},
		{
			name: "read-only shell command between cut and rerun still discounts",
			calls: []hookport.ToolOutput{
				shellOut("go test ./...", cutText),
				shellOut("git status", "clean\n"),
				shellOut("go test ./... | tail -5", raw),
			},
			want: map[string]int64{"rerun/0123456789ab": int64(len(raw))},
		},
		{
			name: "other checks between cut and rerun still discount",
			calls: []hookport.ToolOutput{
				shellOut("go test ./...", cutText),
				shellOut("go vet ./...", "ok\n"),
				shellOut("go test ./pkg 2>&1 | tail -3", "ok\n"),
				shellOut("make check", "ok\n"),
				shellOut("go test ./... | tail -5", raw),
			},
			want: map[string]int64{"rerun/0123456789ab": int64(len(raw))},
		},
		{
			name: "check chained with sed -i is not discounted",
			calls: []hookport.ToolOutput{
				shellOut("go test ./...", cutText),
				shellOut("sed -i 's/a/b/' x.go && go vet ./...", "ok\n"),
				shellOut("go test ./...", raw),
			},
			want: map[string]int64{},
		},
		{
			name: "lint with --fix is not discounted",
			calls: []hookport.ToolOutput{
				shellOut("go test ./...", cutText),
				shellOut("eslint --fix .", ""),
				shellOut("go test ./...", raw),
			},
			want: map[string]int64{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv(paths.EnvStateDir, dir)
			at := now
			for _, c := range tc.calls {
				at = at.Add(time.Second)
				NoteReopenFor(core.ClaudeCodeCaps, c, c, Options{Session: "hashed-s1"}, at)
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

func TestMayEditFiles(t *testing.T) {
	for cmd, want := range map[string]bool{
		"go vet ./...":                        false,
		"make check":                          false,
		"go test ./pkg 2>&1 | tail -3":        false,
		"go test ./... | grep FAIL | head":    false,
		"git diff | sed -n 1,5p":              false,
		"cat x | sort | uniq -c":              false,
		"git status":                          false,
		"go test ./... | tee out.txt":         true,
		"go test ./... || sed -i s/a/b/ x.go": true,
		"go fmt ./...":                        true,
		"ruff format .":                       true,
		"eslint --fix .":                      true,
		"git checkout -- x.go":                true,
		"go build ./...":                      true,
		"sed -i 's/a/b/' x.go && '/bin/downshift' compact -- go test ./...":                   true,
		"cat /h/.downshift/ccr/0123456789ab.txt && '/bin/downshift' compact -- go test ./...": false,
		"'/bin/downshift' compact -- sed -i 's/a/b/' x.go":                                    true,
	} {
		if got := mayEditFiles(cmd); got != want {
			t.Errorf("mayEditFiles(%q) = %v, want %v", cmd, got, want)
		}
	}
}

func TestNoteReopen_ConcurrentUpdatesNotLost(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(paths.EnvStateDir, dir)
	const n = 55
	now := time.Unix(1_800_000_000, 0)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			cmd := fmt.Sprintf("go test ./pkg%02d", i)
			c := shellOut(cmd, cutText)
			NoteReopenFor(core.ClaudeCodeCaps, c, c, Options{Session: "concurrent-s1"}, now.Add(time.Duration(i)*time.Millisecond))
		}(i)
	}
	close(start)
	wg.Wait()

	rec, ok := loadReopen("concurrent-s1", "")
	if !ok {
		t.Fatal("loadReopen returned ok=false after concurrent updates")
	}
	if len(rec.Cuts) != n {
		t.Fatalf("cuts recorded = %d, want %d (lost updates under concurrency)", len(rec.Cuts), n)
	}

	// Parallel edits and cuts on the same session must never drop edits or corrupt state.
	start2 := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start2
			if i%2 == 0 {
				NoteReopenFor(core.ClaudeCodeCaps, hookport.ToolOutput{Category: core.CategoryEdit, Session: "s2"}, hookport.ToolOutput{}, Options{Session: "concurrent-s2"}, now.Add(time.Duration(i)*time.Millisecond))
			} else {
				c := shellOut(fmt.Sprintf("git show HEAD~%d", i), cutText)
				NoteReopenFor(core.ClaudeCodeCaps, c, c, Options{Session: "concurrent-s2"}, now.Add(time.Duration(i)*time.Millisecond))
			}
		}(i)
	}
	close(start2)
	wg.Wait()

	rec2, ok := loadReopen("concurrent-s2", "")
	if !ok {
		t.Fatal("loadReopen returned ok=false after concurrent edit/cut updates")
	}
	if rec2.Edit == 0 || len(rec2.Cuts) != n/2 {
		t.Fatalf("edit=%d cuts=%d, want Edit>0 and %d cuts", rec2.Edit, len(rec2.Cuts), n/2)
	}
}
