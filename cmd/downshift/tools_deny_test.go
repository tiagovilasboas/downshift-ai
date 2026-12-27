// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

// denyFixture is a temp HOME with n Claude Code sessions that ran in cwd, and
// a temp project directory.
type denyFixture struct{ home, proj string }

func newDenyFixture(t *testing.T, n int, inProject bool) denyFixture {
	t.Helper()
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	f := denyFixture{home: t.TempDir(), proj: t.TempDir()}
	cwd := f.proj
	if !inProject {
		cwd = t.TempDir()
	}
	dir := filepath.Join(f.home, ".claude", "projects", "p")
	cwdLine, _ := json.Marshal(map[string]string{"type": "user", "cwd": cwd})
	for i := 0; i < n; i++ {
		path := filepath.Join(dir, fmt.Sprintf("s%d.jsonl", i))
		writeToolSession(t, path, []string{"Bash"})
		b, _ := os.ReadFile(path)
		if err := os.WriteFile(path, append(b, append(cwdLine, '\n')...), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f denyFixture) local() string {
	return filepath.Join(f.proj, ".claude", "settings.local.json")
}

func (f denyFixture) run(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errw bytes.Buffer
	o := toolsDenyOptions{Scope: "local", Dir: f.proj, Home: f.home, In: strings.NewReader(stdin), Out: &out, Err: &errw,
		Now: func() time.Time { return time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC) }, Budget: 10 * time.Second}
	if code, ok := parseToolsDeny(&o, args); !ok {
		return code, out.String(), errw.String()
	}
	return executeToolsDeny(o), out.String(), errw.String()
}

func denyList(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := configfile.ParseObject(b)
	if err != nil {
		t.Fatalf("written file does not parse: %v", err)
	}
	perms, _ := doc.Get("permissions")
	po, _ := configfile.AsObject(perms)
	deny, _ := po.Get("deny")
	var names []string
	for _, v := range deny.([]any) {
		names = append(names, v.(string))
	}
	return names
}

func TestToolsDenyCommand(t *testing.T) {
	want := []string{"NotebookEdit", "WebFetch"}
	tests := []struct {
		name      string
		sessions  int
		inProject bool
		existing  string // settings.local.json before the run; "" means none
		stdin     string
		args      []string
		code      int
		out, err  string
		written   []string // deny list after the run; nil means the file is as before
	}{
		{name: "dry run writes nothing", sessions: 10, inProject: true, args: []string{"--dry-run"}, out: "would update"},
		{name: "empty answer writes nothing", sessions: 10, inProject: true, code: 1, out: "Not applied"},
		{name: "no writes nothing", sessions: 10, inProject: true, stdin: "n\n", code: 1, out: "Not applied"},
		{name: "yes answer writes", sessions: 10, inProject: true, stdin: "y\n", out: "To undo, delete it", written: want},
		{name: "yes flag keeps other entries", sessions: 10, inProject: true, existing: `{"model":"x","permissions":{"deny":["WebFetch"],"allow":["Read"]}}`,
			args: []string{"--yes"}, out: "already denied", written: []string{"WebFetch", "NotebookEdit"}},
		{name: "under 10 sessions", sessions: 9, inProject: true, args: []string{"--yes"}, out: "fewer than 10; nothing to deny"},
		{name: "local scope counts only this directory", sessions: 10, args: []string{"--yes"}, out: "0 sessions"},
		{name: "local scope hints at user scope", sessions: 10, args: []string{"--yes"}, out: "--scope user looks at the sessions of every directory"},
		{name: "user scope has no such hint", sessions: 9, inProject: true, args: []string{"--scope", "user", "--dry-run"}, out: "fewer than 10; nothing to deny"},
		{name: "invalid JSON is refused", sessions: 10, inProject: true, existing: `{"permissions":`, args: []string{"--yes"}, code: 1, err: "not a valid JSON object"},
		{name: "deny of the wrong type is refused", sessions: 10, inProject: true, existing: `{"permissions":{"deny":{}}}`, args: []string{"--yes"}, code: 1, err: "is not an array"},
		{name: "unsupported harness", sessions: 10, inProject: true, args: []string{"--harness", "cursor"}, code: 2, err: "not supported on cursor"},
		{name: "unknown harness", sessions: 10, inProject: true, args: []string{"--harness=nope"}, code: 2, err: "unknown harness"},
		{name: "bad scope", args: []string{"--scope", "team"}, code: 2, err: "--scope must be local or user"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newDenyFixture(t, tc.sessions, tc.inProject)
			if tc.existing != "" {
				if err := os.MkdirAll(filepath.Dir(f.local()), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(f.local(), []byte(tc.existing), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			code, out, errw := f.run(t, tc.stdin, tc.args...)
			if code != tc.code || !strings.Contains(out, tc.out) || !strings.Contains(errw, tc.err) {
				t.Fatalf("code %d (want %d)\nstdout: %s\nstderr: %s", code, tc.code, out, errw)
			}
			if tc.written == nil {
				got, err := os.ReadFile(f.local())
				if (tc.existing == "" && err == nil) || (tc.existing != "" && string(got) != tc.existing) {
					t.Fatalf("file changed: %q (err %v)", got, err)
				}
				return
			}
			if got := denyList(t, f.local()); !slices.Equal(got, tc.written) {
				t.Fatalf("deny = %v, want %v", got, tc.written)
			}
			if !strings.Contains(out, "Start a new claude-code session") {
				t.Errorf("no new-session note: %s", out)
			}
			again, out2, _ := f.run(t, "", "--yes")
			if again != 0 || !strings.Contains(out2, "already denied; nothing to change") {
				t.Errorf("second run: code %d\n%s", again, out2)
			}
		})
	}
}

func TestToolsDenyBackupAndUserScope(t *testing.T) {
	f := newDenyFixture(t, 10, false)
	user := filepath.Join(f.home, ".claude", "settings.json")
	before := `{"env":{"A":"1"}}`
	if err := os.MkdirAll(filepath.Dir(user), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(user, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errw := f.run(t, "", "--scope", "user", "--yes", "--json")
	if code != 0 {
		t.Fatalf("code %d: %s", code, errw)
	}
	var res struct {
		Results []struct {
			Harness, Scope, Target, Backup string
			Written                        bool
			Candidates                     []struct {
				Name          string
				Chars         int
				AlreadyDenied bool `json:"already_denied"`
			}
		}
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || len(res.Results) != 1 {
		t.Fatalf("json: %v\n%s", err, out)
	}
	r := res.Results[0]
	if r.Harness != "claude-code" || r.Scope != "user" || r.Target != user || !r.Written || len(r.Candidates) != 2 || r.Candidates[0].Chars == 0 {
		t.Fatalf("result = %+v", r)
	}
	if b, err := os.ReadFile(r.Backup); err != nil || string(b) != before {
		t.Fatalf("backup %q = %q (%v)", r.Backup, b, err)
	}
	if got := denyList(t, user); len(got) != 2 {
		t.Fatalf("deny = %v", got)
	}
	if _, err := os.Stat(f.local()); err == nil {
		t.Fatal("user scope wrote the project file")
	}
}

func TestToolsDenyJSONWithoutYesWritesNothing(t *testing.T) {
	f := newDenyFixture(t, 10, true)
	code, out, _ := f.run(t, "y\n", "--json")
	if code != 0 || !strings.Contains(out, `"written": false`) || !strings.Contains(out, `"name": "NotebookEdit"`) {
		t.Fatalf("code %d\n%s", code, out)
	}
	if _, err := os.Stat(f.local()); err == nil {
		t.Fatal("--json without --yes wrote the file")
	}
}

func TestToolsDenyRefusesLinkedTarget(t *testing.T) {
	f := newDenyFixture(t, 10, true)
	real := filepath.Join(t.TempDir(), "real.json")
	if err := os.WriteFile(real, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(f.local()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, f.local()); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	code, _, errw := f.run(t, "", "--yes")
	if code != 1 || !strings.Contains(errw, "is a link") {
		t.Fatalf("code %d: %s", code, errw)
	}
	if b, _ := os.ReadFile(real); string(b) != `{}` {
		t.Fatalf("link target changed: %q", b)
	}
}

func TestToolsDispatch(t *testing.T) {
	var out, errw bytes.Buffer
	if code := runTools(nil, nil, &out, &errw); code != 2 || !strings.Contains(errw.String(), "deny-unused") {
		t.Fatalf("bare tools: code %d %q", code, errw.String())
	}
}
