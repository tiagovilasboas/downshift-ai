// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestTranscriptRoots(t *testing.T) {
	home := filepath.FromSlash("/h")
	def := filepath.Join(home, ".claude", "projects")
	other := filepath.FromSlash("/h/.claude-accounts/work/code")
	cases := map[string]struct {
		env  string
		want []string
	}{
		"no config dir":         {"", []string{def}},
		"own config dir first":  {other, []string{filepath.Join(other, "projects"), def}},
		"config dir is default": {filepath.Join(home, ".claude"), []string{def}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := TranscriptRoots(home, func(string) string { return tc.env })
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("roots = %v, want %v", got, tc.want)
			}
		})
	}
}

// A session kept under a second Claude config directory is found, and a
// missing default root does not make the read unreadable.
func TestReadToolResultsInReadsEveryRoot(t *testing.T) {
	second := t.TempDir()
	plain := "out\n" + marker(trID)
	writeResultTranscript(t, second, "p1", "a.jsonl", trBase, resultLine(t, "user", "t1", trBase, plain))
	missing := filepath.Join(t.TempDir(), "absent")
	res := readToolResultsIn([]string{second, missing}, []string{trID}, testLimits)
	if !res.Readable || countFor(res, trID, len(plain)) != 1 {
		t.Fatalf("second root not read: %+v", res)
	}
	if res := readToolResultsIn([]string{missing}, []string{trID}, testLimits); res.Readable {
		t.Fatalf("only a missing root read as readable: %+v", res)
	}
}

func TestEventTranscriptRoot(t *testing.T) {
	cfg := filepath.FromSlash("/h/.claude-accounts/work/code")
	cases := map[string]struct{ path, want string }{
		"session log":  {filepath.Join(cfg, "projects", "-p", "s.jsonl"), filepath.Join(cfg, "projects")},
		"subagent log": {filepath.Join(cfg, "projects", "-p", "s", "subagents", "a.jsonl"), filepath.Join(cfg, "projects")},
		"no projects":  {filepath.FromSlash("/tmp/x/s.jsonl"), ""},
		"no path":      {"", ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := (Event{TranscriptPath: tc.path}).TranscriptRoot(); got != tc.want {
				t.Fatalf("TranscriptRoot = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWithRoots(t *testing.T) {
	a, b := filepath.FromSlash("/a/projects"), filepath.FromSlash("/b/projects")
	got := WithRoots([]string{a}, []string{b, a + string(filepath.Separator)})
	if want := []string{a, b}; !reflect.DeepEqual(got, want) {
		t.Fatalf("WithRoots = %v, want %v", got, want)
	}
}
