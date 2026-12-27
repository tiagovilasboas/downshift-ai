// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hooktrust"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/fromcore"
)

// TestMain isolates HOME before any test runs. Several tests drive the real
// hook runners, which append telemetry under the state directory derived from
// HOME; one that forgets t.Setenv would otherwise write fake decisions into the
// developer's own events.jsonl and skew `downshift stats`. Only HOME is set so
// tests that choose their own HOME or DOWNSHIFT_* variables keep working.
func TestMain(m *testing.M) {
	wireRuntime()
	// Tests run hooks; the background refresh must never start a real harness CLI.
	discoverRefreshSpawn = func(string) error { return nil }
	// No test starts a real harness server.
	listHarnessHooks = func(context.Context, string, string) ([]hooktrust.Hook, error) {
		return nil, errors.New("disabled in tests")
	}
	trustHarnessHooks = func(context.Context, string, map[string]string) error {
		return errors.New("disabled in tests")
	}
	fromcore.Install(catalog.Load())
	pinGoCaches()
	root, err := os.MkdirTemp("", "downshift-cmd-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "TestMain: temp dir:", err)
		os.Exit(1)
	}
	for _, k := range []string{"DOWNSHIFT_STATE_DIR", "DOWNSHIFT_EVENT_LOG"} {
		os.Unsetenv(k)
	}
	// The suite also runs inside a harness, whose session must not reach a test.
	for _, h := range core.AllHarnessCaps() {
		os.Unsetenv(h.Caps.SessionEnv)
		os.Unsetenv(h.Caps.ShellEnv)
	}
	// Nor may a real config directory: setup would write into it.
	for _, tg := range setup.Targets {
		if tg.ConfigDirEnv != "" {
			os.Unsetenv(tg.ConfigDirEnv)
		}
	}
	os.Setenv("HOME", root)
	// No real harness CLI (grok, claude, codex...) may run from a test: PATH is
	// an empty dir plus the system dirs, so discovery finds nothing and does not
	// shell out (grok models, system_profiler). A test that needs a CLI puts a
	// fake binary first on PATH itself.
	empty := filepath.Join(root, "empty-bin")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "TestMain: empty bin dir:", err)
		os.Exit(1)
	}
	os.Setenv("PATH", strings.Join(append([]string{empty}, systemPathDirs()...), string(os.PathListSeparator)))
	os.Setenv("USERPROFILE", root) // Windows: os.UserHomeDir reads this
	code := m.Run()
	if binDir != "" { // TestPlainGolden's binary
		removeTree(binDir)
	}
	removeTree(root)
	os.Exit(code)
}

// pinGoCaches exports the real Go module, build and GOPATH locations before
// HOME is redirected, so child go build/run commands never populate a
// read-only module cache under the throwaway HOME. -modcacherw is a backstop.
func pinGoCaches() {
	for _, k := range []string{"GOMODCACHE", "GOPATH", "GOCACHE"} {
		if os.Getenv(k) != "" {
			continue
		}
		if out, err := exec.Command("go", "env", k).Output(); err == nil {
			if v := strings.TrimSpace(string(out)); v != "" {
				os.Setenv(k, v)
			}
		}
	}
	flags := os.Getenv("GOFLAGS")
	if !strings.Contains(flags, "-modcacherw") {
		os.Setenv("GOFLAGS", strings.TrimSpace(flags+" -modcacherw"))
	}
}

// removeTree deletes root; on failure it makes every entry writable and
// retries, and reports a residual error on stderr without failing the suite.
func removeTree(root string) {
	if os.RemoveAll(root) == nil {
		return
	}
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			os.Chmod(p, 0o700)
		}
		return nil
	})
	var err error
	for i := 0; i < 5; i++ { // a straggler child may recreate a file mid-removal
		if err = os.RemoveAll(root); err == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "TestMain: cleanup left", root+":", err)
	}
}
