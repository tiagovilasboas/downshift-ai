// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"github.com/tiagovilasboas/downshift-ai/internal/sessionnote"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUninstall_HelpFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	rc := runUninstall([]string{"--help"}, strings.NewReader(""), &stdout, &stderr)
	if rc != 0 {
		t.Fatalf("runUninstall(--help) = %d, want 0", rc)
	}
	if !strings.Contains(stdout.String(), "usage: downshift uninstall") {
		t.Errorf("expected usage message, got %q", stdout.String())
	}
}

func TestUninstall_RestoresBackupWhenPresent(t *testing.T) {
	tempHome := t.TempDir()
	testenv.SetHome(t, tempHome)
	stateDir := filepath.Join(tempHome, ".downshift")
	t.Setenv("DOWNSHIFT_STATE_DIR", stateDir)
	_ = os.MkdirAll(filepath.Join(stateDir, "bin"), 0o755)

	claudeDir := filepath.Join(tempHome, ".claude")
	_ = os.MkdirAll(claudeDir, 0o755)
	settingsFile := filepath.Join(claudeDir, "settings.json")
	_ = os.WriteFile(settingsFile, []byte(`{"hooks":{"PreToolUse":[{"command":"downshift claude-code"}]}}`), 0o644)
	backupFile := settingsFile + setup.BackupInfix + "20261028T000000.000000"
	_ = os.WriteFile(backupFile, []byte(`{"original":true}`), 0o644)

	var stdout, stderr bytes.Buffer
	rc := runUninstall([]string{"--yes"}, strings.NewReader(""), &stdout, &stderr)
	if rc != 0 {
		t.Fatalf("runUninstall(--yes) = %d; stderr: %s", rc, stderr.String())
	}

	restored, err := os.ReadFile(settingsFile)
	if err != nil {
		t.Fatalf("cannot read settings.json: %v", err)
	}
	if !strings.Contains(string(restored), `"original":true`) {
		t.Errorf("settings.json content = %q; want original backup content", string(restored))
	}

	// Verify generated bin dir in stateDir was removed
	if _, err := os.Stat(filepath.Join(stateDir, "bin")); !os.IsNotExist(err) {
		t.Errorf("stateDir/bin was not cleaned up during uninstall")
	}
}

func TestUninstall_PurgeCleansEverything(t *testing.T) {
	tempHome := t.TempDir()
	testenv.SetHome(t, tempHome)
	stateDir := filepath.Join(tempHome, ".downshift")
	t.Setenv("DOWNSHIFT_STATE_DIR", stateDir)
	_ = os.MkdirAll(stateDir, 0o755)
	_ = os.WriteFile(filepath.Join(stateDir, "session-models.json"), []byte("{}"), 0o644)

	claudeDir := filepath.Join(tempHome, ".claude")
	_ = os.MkdirAll(claudeDir, 0o755)
	settingsFile := filepath.Join(claudeDir, "settings.json")
	_ = os.WriteFile(settingsFile, []byte(`{"hooks":{}}`), 0o644)
	backupFile := settingsFile + setup.BackupInfix + "20261028T000000.000000"
	_ = os.WriteFile(backupFile, []byte(`{"clean":true}`), 0o644)

	var stdout, stderr bytes.Buffer
	rc := runUninstall([]string{"--yes", "--purge"}, strings.NewReader(""), &stdout, &stderr)
	if rc != 0 {
		t.Fatalf("runUninstall(--yes, --purge) = %d; stderr: %s", rc, stderr.String())
	}

	// 1. Verify stateDir was completely removed
	if _, err := os.Stat(stateDir); !os.IsNotExist(err) {
		t.Errorf("expected stateDir ~/.downshift to be completely purged, but it still exists")
	}

	// 2. Verify backup file was removed
	if _, err := os.Stat(backupFile); !os.IsNotExist(err) {
		t.Errorf("expected backup file %s to be purged, but it still exists", backupFile)
	}
}

// With every hook gone nothing expires the notes, so a plain uninstall deletes
// them. A dry run, a refusal and the uninstall of one harness keep them.
func TestUninstall_SessionNotes(t *testing.T) {
	for name, c := range map[string]struct {
		args  []string
		stdin string
		keep  bool
	}{
		"everything":  {[]string{"--yes"}, "", false},
		"purge":       {[]string{"--yes", "--purge"}, "", false},
		"dry run":     {[]string{"--dry-run"}, "", true},
		"refused":     {nil, "n\n", true},
		"one harness": {[]string{"claude-code", "--yes"}, "", true},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			testenv.SetHome(t, home)
			state := filepath.Join(home, ".downshift")
			t.Setenv("DOWNSHIFT_STATE_DIR", state)
			settings := filepath.Join(home, ".claude", "settings.json")
			if err := os.MkdirAll(filepath.Dir(settings), 0o755); err != nil {
				t.Fatal(err)
			}
			for path, body := range map[string]string{settings: `{"changed":true}`, settings + setup.BackupInfix + "20260101T000000": `{"original":true}`} {
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			store := sessionnote.Store{Dir: filepath.Join(state, "session-notes")}
			if _, err := store.Save(strings.Repeat("a", 64), "keep"); err != nil {
				t.Fatal(err)
			}
			var out, errw bytes.Buffer
			rc := runUninstall(c.args, strings.NewReader(c.stdin), &out, &errw)
			if refused := name == "refused"; refused != (rc != 0) {
				t.Fatalf("rc = %d: %s%s", rc, out.String(), errw.String())
			}
			if kept := len(store.Sessions()) == 1; kept != c.keep {
				t.Errorf("rc %d, kept = %v, want %v\n%s%s", rc, kept, c.keep, out.String(), errw.String())
			}
		})
	}
}
