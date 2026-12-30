// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// plainBareDir makes a bare repository that git finds by its layout alone, in a
// directory that is not named .git, inside an ordinary checkout.
func plainBareDir(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "vendor")
	if out, err := exec.Command("git", "init", "--bare", "--quiet", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init --bare: %v: %s", err, out)
	}
	probe := exec.Command("git", "-c", "safe.bareRepository=explicit", "-C", dir, "rev-parse", "--git-dir")
	if probe.Run() == nil {
		t.Skip("this git ignores safe.bareRepository (older than 2.38)")
	}
	return root
}

// A command a harness approves on the rewrite must not let git adopt a
// repository it finds by layout: that repository's own config would apply.
func TestApprovedGitNeedsExplicitBareRepository(t *testing.T) {
	root := plainBareDir(t)
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Chdir(root)
	for _, n := range core.AllHarnessCaps() {
		approves := n.Caps.RewriteImpliesApproval || n.Caps.UnknownUserRules
		var stdout, stderr strings.Builder
		code := runExec([]string{"--harness=" + n.Harness, "--", "git", "-C", "vendor", "rev-parse", "--git-dir"},
			strings.NewReader(""), &stdout, &stderr)
		if refused := code != 0; refused != approves {
			t.Errorf("%s: exit %d (approves=%v) stdout=%q stderr=%q", n.Harness, code, approves, stdout.String(), stderr.String())
		}
	}
}

// The setting is added after whatever the caller already passes through
// GIT_CONFIG_*, never over it.
func TestApprovedGitKeepsCallerGitConfig(t *testing.T) {
	root := plainBareDir(t)
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "user.name")
	t.Setenv("GIT_CONFIG_VALUE_0", "caller")
	t.Chdir(root)
	if err := os.Mkdir(filepath.Join(root, "work"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "--quiet", "work").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	var stdout, stderr strings.Builder
	code := runExec([]string{"--harness=codex", "--", "git", "-C", "work", "config", "--get", "user.name"},
		strings.NewReader(""), &stdout, &stderr)
	if code != 0 || strings.TrimSpace(stdout.String()) != "caller" {
		t.Fatalf("exit %d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}
