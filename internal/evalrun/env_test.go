// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package evalrun

import (
	"context"
	"path/filepath"
	"testing"
)

// Run from a git hook, GIT_DIR names the repository being pushed. The runner,
// the agent and the check must still act on the throwaway worktree, and the
// named repository must stay untouched (a stray `git init` there turns it bare).
func TestRunIgnoresInheritedGitDir(t *testing.T) {
	decoy := t.TempDir()
	git(t, decoy, "init", "-q")
	t.Setenv("GIT_DIR", filepath.Join(decoy, ".git"))
	t.Setenv("GIT_WORK_TREE", decoy)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(decoy, ".git", "index"))

	repo, sha := newRepo(t)
	cfg := Config{AgentCmd: []string{"sh", "-c", "echo new > b.txt && git add b.txt"}}
	res := RunOnce(context.Background(), task(repo, sha, "sh", "-c", "test -f b.txt && git diff --cached --quiet HEAD -- a.txt"), cfg, 1)
	if !res.Pass || res.FilesChanged != 1 || !res.WorktreeRemoved {
		t.Fatalf("want a pass on the worktree, got %+v", res)
	}
	if bare := git(t, decoy, "config", "--bool", "core.bare"); bare != "false" {
		t.Fatalf("decoy repository core.bare = %s, want false", bare)
	}
	if out := git(t, decoy, "status", "--porcelain"); out != "" {
		t.Fatalf("decoy repository changed:\n%s", out)
	}
}

func TestCleanEnvDropsGitLocationVars(t *testing.T) {
	got := cleanEnv([]string{"PATH=/bin", "GIT_DIR=/x/.git", "git_work_tree=/x", "GIT_AUTHOR_NAME=t", "HOME=/h"})
	want := []string{"PATH=/bin", "GIT_AUTHOR_NAME=t", "HOME=/h"}
	if len(got) != len(want) {
		t.Fatalf("cleanEnv = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cleanEnv = %v, want %v", got, want)
		}
	}
}
