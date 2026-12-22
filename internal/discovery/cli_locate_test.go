// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
)

// emptyPathHome gives the test a home of its own and nothing on PATH.
func emptyPathHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", t.TempDir())
	prev := trustedBinaryFn
	trustedBinaryFn = func(string) bool { return true }
	t.Cleanup(func() { trustedBinaryFn = prev })
	return home
}

func writeCLI(t *testing.T, path, script string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestInstalledCLIIsFoundOffPath(t *testing.T) {
	home := emptyPathHome(t)
	if p, ok := installedCLI("tool", ".tool/bin/tool"); ok {
		t.Fatalf("found %s before it was installed", p)
	}
	want := filepath.Join(home, ".tool", "bin", "tool")
	if runtime.GOOS == "windows" {
		want += ".exe"
	}
	writeCLI(t, want, "")
	if p, ok := installedCLI("tool", ".tool/bin/tool"); !ok || p != want {
		t.Fatalf("got %q %v, want %q", p, ok, want)
	}
	trustedBinaryFn = func(string) bool { return false }
	if p, ok := installedCLI("tool", ".tool/bin/tool"); ok {
		t.Fatalf("untrusted %s accepted", p)
	}
}

func TestOpenCodeInTheDesktopAppIsListedWithoutLeavingAServer(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the app bundle exists on macOS only")
	}
	if _, err := os.Stat("/Applications/OpenCode.app"); err == nil {
		t.Skip("the installed app comes first")
	}
	home := emptyPathHome(t)
	writeCLI(t, filepath.Join(home, "Applications/OpenCode.app/Contents/Resources/opencode-cli"), standaloneOnly)
	assertOneModel(t, OpenCodeCLI{})
}

// standaloneOnly refuses to list without the flag, as a run that would start
// a background server.
const standaloneOnly = `case "$*" in
"models --help") echo "  --standalone  private server" ;;
"models --standalone") echo opencode/big-pickle ;;
*) exit 9 ;;
esac
`

func TestOpenCodeListsWithAPrivateServer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake executables are shell scripts")
	}
	home := emptyPathHome(t)
	writeCLI(t, filepath.Join(home, ".opencode", "bin", "opencode"), standaloneOnly)
	assertOneModel(t, OpenCodeCLI{})
}

func assertOneModel(t *testing.T, s Source) {
	t.Helper()
	got, err := s.Discover(t.Context())
	if err != nil || len(got) != 1 {
		t.Fatalf("Discover = %v, %v", got, err)
	}
}

func TestCodexCacheFollowsCodexHome(t *testing.T) {
	emptyPathHome(t)
	dir := t.TempDir()
	t.Setenv("CODEX_HOME", dir)
	cache := `{"models":[{"slug":"gpt-9.9-sol","visibility":"list"}]}`
	if err := os.WriteFile(filepath.Join(dir, "models_cache.json"), []byte(cache), 0o600); err != nil {
		t.Fatal(err)
	}
	assertOneModel(t, CodexCache{})
}

func TestProcessExeIsThisProcess(t *testing.T) {
	want, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	got := processExe(strconv.Itoa(os.Getpid()))
	if filepath.Base(got) != filepath.Base(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
