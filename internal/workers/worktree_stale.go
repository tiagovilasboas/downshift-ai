// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package workers

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// StaleWorktreeAge is when a worker worktree is listed as forgotten.
const StaleWorktreeAge = 14 * 24 * time.Hour

// mergedMinAge keeps a just-created worktree, whose worker may still be
// running with nothing written yet, from reading as merged.
const mergedMinAge = time.Hour

// workerBranchRef is the branch prefix WorktreeLauncher gives every worktree.
const workerBranchRef = "refs/heads/downshift/"

// StaleWorktree is a worker worktree that can likely be removed. Downshift
// never removes one itself: it may hold work nobody has merged yet.
type StaleWorktree struct {
	Path   string
	Branch string
	Reason string // "merged" or "older than 14 days"
}

// WorktreeRemoveCommand is the exact command that removes a worker worktree.
// git refuses it while the worktree has uncommitted changes, so it never
// discards work.
func WorktreeRemoveCommand(path string) string {
	return `git worktree remove "` + path + `"`
}

// StaleWorktrees lists the worker worktrees of the repository at dir whose
// branch is merged into HEAD with nothing uncommitted (and is over an hour
// old), or that were created
// more than StaleWorktreeAge ago. Outside a repository, or on any git error,
// it returns nothing.
func StaleWorktrees(dir string, now time.Time) []StaleWorktree {
	out, err := gitOut(dir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil
	}
	var stale []StaleWorktree
	for _, block := range strings.Split(out, "\n\n") {
		path, branch := worktreeFields(block)
		if path == "" || !strings.HasPrefix(branch, workerBranchRef) || !isWorkerWorktreePath(path) {
			continue
		}
		name, age := strings.TrimPrefix(branch, "refs/heads/"), worktreeAge(path, now)
		switch {
		case age > mergedMinAge && worktreeMerged(dir, path, name):
			stale = append(stale, StaleWorktree{Path: path, Branch: name, Reason: "merged"})
		case age > StaleWorktreeAge:
			stale = append(stale, StaleWorktree{Path: path, Branch: name, Reason: "older than 14 days"})
		}
	}
	return stale
}

// worktreeFields reads the path and branch ref of one porcelain block.
func worktreeFields(block string) (path, branch string) {
	for _, line := range strings.Split(block, "\n") {
		if v, ok := strings.CutPrefix(line, "worktree "); ok {
			path = strings.TrimSpace(v)
		} else if v, ok := strings.CutPrefix(line, "branch "); ok {
			branch = strings.TrimSpace(v)
		}
	}
	return path, branch
}

// isWorkerWorktreePath reports whether path is <repo>/.downshift/worktrees/<id>.
func isWorkerWorktreePath(path string) bool {
	parent := filepath.Dir(filepath.FromSlash(path))
	return filepath.Base(parent) == "worktrees" && filepath.Base(filepath.Dir(parent)) == ".downshift"
}

// worktreeMerged reports whether branch is in HEAD's history and the worktree
// has no uncommitted change, so removing it loses nothing.
func worktreeMerged(dir, path, branch string) bool {
	if _, err := gitOut(dir, "merge-base", "--is-ancestor", branch, "HEAD"); err != nil {
		return false
	}
	status, err := gitOut(path, "status", "--porcelain")
	return err == nil && strings.TrimSpace(status) == ""
}

// worktreeAge is the age of the worktree's .git link file, written when the
// worktree was created; 0 when it cannot be read.
func worktreeAge(path string, now time.Time) time.Duration {
	info, err := os.Lstat(filepath.Join(path, ".git"))
	if err != nil {
		return 0
	}
	return now.Sub(info.ModTime())
}
