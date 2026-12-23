// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func TestWebTokenSurvivesARestartOnlyWithAPort(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	token := func(fixed bool) string {
		t.Helper()
		got, err := webToken(fixed)
		if err != nil || got == "" {
			t.Fatalf("token %q, %v", got, err)
		}
		return got
	}
	if first, second := token(false), token(false); first == second {
		t.Error("a run without a port reused a token")
	}
	kept := token(true)
	if token(true) != kept {
		t.Error("the token changed on restart")
	}
	dir, err := paths.StateDir()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, webTokenFile)
	if err := os.WriteFile(file, []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := token(true); got == "short" || got == kept {
		t.Error("a broken token was used")
	}
	if runtime.GOOS != "windows" {
		open := token(true)
		if err := os.Chmod(file, 0o644); err != nil {
			t.Fatal(err)
		}
		if token(true) == open {
			t.Error("a token others can read was reused")
		}
	}
}
