// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// The command and the wizard both look at the directory the variable names: here
// only that one exists, so the default would not be found.
func TestSetupCommandReadsTheConfigDirVariable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	work := filepath.Join(home, ".claude-work")
	if err := os.Mkdir(work, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", work)

	var out, errw bytes.Buffer
	args := []string{"claude-code", "--dry-run", "--no-plugin", "--no-mcp", "--no-policy", "--keep-binaries", "--no-count", "--allow-unsafe-binary"}
	if code := runSetup(args, strings.NewReader(""), &out, &errw); code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out.String(), errw.String())
	}
	if !strings.Contains(out.String(), "~/.claude-work/settings.json would change") {
		t.Errorf("setup did not plan the named directory:\n%s", out.String())
	}

	o := defaultSetupOptions(strings.NewReader(""), &out, &errw)
	o.Home, o.Names = home, []string{"claude-code"}
	if hs := wizardHarnesses(o); len(hs) != 1 || !hs[0].Detected {
		t.Errorf("the wizard did not detect it: %+v", hs)
	}
	o.Getenv = nil
	if targets, code := setup.Select(o); code == 0 {
		t.Errorf("the default directory does not exist, got %v", targets)
	}
}
