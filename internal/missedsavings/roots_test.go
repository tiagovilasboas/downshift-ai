// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestClaudeRoots(t *testing.T) {
	home := filepath.FromSlash("/h")
	def := filepath.Join(home, ".claude", "projects")
	own := filepath.Join(filepath.FromSlash("/acct"), "projects")
	cases := []struct {
		name, dir string
		want      []string
	}{
		{"unset", "", []string{def}},
		{"default dir", filepath.Join(home, ".claude"), []string{def}},
		{"own dir", filepath.FromSlash("/acct"), []string{own, def}},
	}
	for _, c := range cases {
		if got := claudeRoots(home, c.dir); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestScanReadsClaudeConfigDir(t *testing.T) {
	home, acct := t.TempDir(), t.TempDir()
	h := time.Hour
	writeLines(t, filepath.Join(home, ".claude", "projects", "p", "a.jsonl"), claudeUse(h, "a", "go test ./..."))
	writeLines(t, filepath.Join(acct, "projects", "p", "b.jsonl"), claudeUse(h, "b", "go test ./..."))
	r, err := Scan(Options{Home: home, ClaudeConfigDir: acct, Harness: HarnessClaudeCode, Since: 24 * h, Label: "x", Top: 10, Now: testNow})
	if err != nil {
		t.Fatal(err)
	}
	if r.Files != 2 {
		t.Fatalf("files = %d, want 2 (both roots)", r.Files)
	}
}
