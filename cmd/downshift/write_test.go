// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

const fakeWrote = `echo '{"type":"result","subtype":"success","is_error":false,"result":"package b","usage":{"input_tokens":70,"output_tokens":9}}'`

func write(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := runWrite(append([]string{"--harness", "claude-code", "--task", "mirror it"}, args...), &out, &errOut, catalog.Load())
	return code, out.String(), errOut.String()
}

func TestWriteSavesTheFileAndPrintsNoBody(t *testing.T) {
	bin := fakeAskCLI(t, "claude", fakeWrote)
	like := askFile(t, "a.go", "package a\n")
	t.Chdir(t.TempDir())
	code, out, errOut := write(t, like, "--to", "new dir/b.go")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if b, err := os.ReadFile(filepath.Join("new dir", "b.go")); err != nil || string(b) != "package b\n" {
		t.Errorf("file = %q, err = %v", b, err)
	}
	if strings.Contains(out, "package b") || !strings.Contains(out, "wrote new dir/b.go: 1 lines, 10 bytes") {
		t.Errorf("stdout = %q", out)
	}
	if !strings.Contains(errOut, "spent 70 input and 9 output tokens") {
		t.Errorf("stderr = %q", errOut)
	}
	args, _ := os.ReadFile(filepath.Join(bin, "args"))
	if small := catalog.Load().ModelFor("claude-code", core.TierSmall).ID; small == "" || !strings.Contains(string(args), small) {
		t.Errorf("args lack the small model %q: %s", small, args)
	}
}

func TestWriteLeavesNothingWhenTheModelFails(t *testing.T) {
	fakeAskCLI(t, "claude", `echo limit >&2; exit 1`)
	like := askFile(t, "a.go", "package a\n")
	t.Chdir(t.TempDir())
	code, out, errOut := write(t, like, "--to", "b.go")
	if _, err := os.Stat("b.go"); code != 1 || out != "" || !strings.Contains(errOut, "limit") || !os.IsNotExist(err) {
		t.Errorf("exit %d, stdout %q, stderr %q, stat %v", code, out, errOut, err)
	}
}

// A file that appears while the model answers belongs to someone else.
func TestWriteKeepsAFileCreatedDuringTheCall(t *testing.T) {
	like := askFile(t, "a.go", "package a\n")
	dir := t.TempDir()
	fakeAskCLI(t, "claude", "echo theirs > '"+filepath.Join(dir, "b.go")+"'\n"+fakeWrote)
	t.Chdir(dir)
	code, _, _ := write(t, like, "--to", "b.go")
	if b, _ := os.ReadFile("b.go"); code != 1 || string(b) != "theirs\n" {
		t.Errorf("exit %d, file = %q", code, b)
	}
}

func TestWriteRefusesTheTargetBeforeSpending(t *testing.T) {
	clearAskEnv(t)
	t.Setenv("PATH", t.TempDir()) // a call would fail with exit 1
	like := askFile(t, "a.go", "package a\n")
	outside := t.TempDir()
	t.Chdir(t.TempDir())
	if err := os.WriteFile("here.go", []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	targets := map[string]string{
		"":                             "--to is required",
		"here.go":                      "already exists",
		"../b.go":                      "outside the working directory",
		filepath.Join(outside, "b.go"): "outside the working directory",
		".":                            "outside the working directory",
		".git/hooks/pre-commit":        "inside a .git directory",
		"newdir/":                      "names a directory",
		"sub/.GIT/config":              "inside a .git directory",
		".env":                         "secrets file",
	}
	if err := os.Symlink(outside, "link"); err == nil {
		targets["link/b.go"] = "cannot be created"
	}
	for target, want := range targets {
		if code, _, errOut := write(t, like, "--to", target); code != 2 || !strings.Contains(errOut, want) {
			t.Errorf("--to %q: exit %d, stderr %q, want 2 and %q", target, code, errOut, want)
		}
	}
	if code, _, errOut := write(t, "--to", "b.go"); code != 2 || !strings.Contains(errOut, "at least one file") {
		t.Errorf("no reference: exit %d, stderr %q", code, errOut)
	}
	if left, _ := os.ReadDir(outside); len(left) != 0 {
		t.Errorf("wrote outside: %v", left)
	}
}
