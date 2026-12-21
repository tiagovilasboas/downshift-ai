// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package execwrap

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// fakeRunner is the one executable every fake binary of this package links
// to. macOS scans each newly written executable on its first run (about
// 120 ms); one runner is scanned once, and each case's script is a plain data
// file the runner hands to /bin/sh, which is not scanned. This took the
// package's tests from about 118 s to a fraction of that on macOS.
var fakeRunner struct {
	once sync.Once
	dir  string
	path string
	err  error
}

// TestMain removes the shared runner after the package's tests.
func TestMain(m *testing.M) {
	code := m.Run()
	if fakeRunner.dir != "" {
		_ = os.RemoveAll(fakeRunner.dir)
	}
	os.Exit(code)
}

func fakeRunnerPath(t *testing.T) string {
	t.Helper()
	fakeRunner.once.Do(func() {
		fakeRunner.dir, fakeRunner.err = os.MkdirTemp("", "execwrap-fakebin-")
		if fakeRunner.err != nil {
			return
		}
		fakeRunner.path = filepath.Join(fakeRunner.dir, "runner")
		fakeRunner.err = os.WriteFile(fakeRunner.path, []byte("#!/bin/sh\nexec /bin/sh \"$0.sh\" \"$@\"\n"), 0o755)
	})
	if fakeRunner.err != nil {
		t.Fatal(fakeRunner.err)
	}
	return fakeRunner.path
}

// fakeBin puts a command named name, running script with /bin/sh, first on
// PATH in a fresh directory, so Run sees argv[0] == "go" or "git" without the
// real tools. Arguments, stdin and the exit status pass through.
func fakeBin(t *testing.T, name, script string) {
	t.Helper()
	runner := fakeRunnerPath(t)
	dir := t.TempDir()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p+".sh", []byte(script+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(runner, p); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}
