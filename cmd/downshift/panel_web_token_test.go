// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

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
	for _, c := range []struct {
		age  time.Duration
		same bool
	}{{webTokenMaxAge - time.Hour, true}, {webTokenMaxAge + time.Hour, false}, {-time.Hour, false}} {
		before, made := token(true), time.Now().Add(-c.age)
		if err := os.Chtimes(file, made, made); err != nil {
			t.Fatal(err)
		}
		if same := token(true) == before; same != c.same {
			t.Errorf("token made %v ago: reused = %v, want %v", c.age, same, c.same)
		}
	}
	kept = token(true)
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
