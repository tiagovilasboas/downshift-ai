// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/cascade"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// A diff that finds differences exits 1 and is no failure to learn from; a
// diff that could not compare (exit 2) is.
func TestRunExec_DiffThatDiffersIsNoDeadEnd(t *testing.T) {
	for exit, want := range map[string]bool{"1": false, "2": true} {
		t.Setenv(paths.EnvStateDir, t.TempDir())
		t.Setenv(execwrap.DepthEnv, "")
		bin := t.TempDir()
		if err := os.WriteFile(filepath.Join(bin, "diff"), []byte("#!/bin/sh\necho out\nexit "+exit+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		session := "aaaaaaaaaaaaaaaa"
		var out, errb bytes.Buffer
		rc := runExec([]string{"--session=" + session, "--", "diff", "-u", "a", "b"}, strings.NewReader(""), &out, &errb)
		if got := string(rune('0' + rc)); got != exit {
			t.Fatalf("rc=%d, want %s; stderr=%q", rc, exit, errb.String())
		}
		if _, got := cascade.HasRecentFailure(session, "diff -u a b", time.Hour); got != want {
			t.Errorf("exit %s: recorded=%v, want %v", exit, got, want)
		}
	}
}
