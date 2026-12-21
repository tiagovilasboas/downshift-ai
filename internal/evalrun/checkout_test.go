// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package evalrun

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoState is everything an agent's git could change in the source: config,
// refs, HEAD, worktrees, index state and object count.
func repoState(t *testing.T, repo string) string {
	t.Helper()
	cfg, err := os.ReadFile(filepath.Join(repo, ".git", "config"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join([]string{string(cfg), git(t, repo, "for-each-ref"), git(t, repo, "rev-parse", "HEAD"),
		git(t, repo, "worktree", "list", "--porcelain"), git(t, repo, "count-objects", "-v")}, "\n--\n")
}

func sh(script string) Config { return Config{Repeats: 1, AgentCmd: []string{"sh", "-c", script}} }

// The agent's config, branches and commits stay in the throwaway checkout, so
// the source is unchanged and the second repeat starts clean.
func TestAgentGitNeverReachesTheSource(t *testing.T) {
	repo, sha := newRepo(t)
	git(t, repo, "worktree", "add", "-q", "-b", "other", filepath.Join(t.TempDir(), "gone"))
	if err := os.RemoveAll(strings.TrimPrefix(lastWorktree(t, repo), "worktree ")); err != nil { // an unmounted disk
		t.Fatal(err)
	}
	before := repoState(t, repo)
	cfg := sh("git checkout -q -b fix && echo two > a.txt && git commit -qam work && git stash list && git config core.bare true")
	cfg.Repeats = 2
	for _, r := range Run(context.Background(), []Task{task(repo, sha, "grep", "-q", "two", "a.txt")}, cfg, nil) {
		if !r.Pass || r.AgentExit != 0 || r.FilesChanged != 1 || r.Error != "" || !r.WorktreeRemoved {
			t.Errorf("run = %+v", r)
		}
	}
	if after := repoState(t, repo); after != before {
		t.Errorf("source repository changed\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func lastWorktree(t *testing.T, repo string) string {
	t.Helper()
	last := ""
	for _, l := range strings.Split(git(t, repo, "worktree", "list", "--porcelain"), "\n") {
		if strings.HasPrefix(l, "worktree ") {
			last = l
		}
	}
	return last
}

// A commit no ref names, a linked worktree or a subdirectory as the source,
// and the source's tags all work.
func TestCheckoutSources(t *testing.T) {
	repo, _ := newRepo(t)
	git(t, repo, "tag", "v1")
	writeFile(t, filepath.Join(repo, "a.txt"), "orphaned\n")
	git(t, repo, "commit", "-qam", "lost")
	lost := git(t, repo, "rev-parse", "HEAD")
	git(t, repo, "reset", "-q", "--hard", "v1")
	linked := filepath.Join(t.TempDir(), "linked")
	git(t, repo, "worktree", "add", "-q", "--detach", linked)
	sub := filepath.Join(repo, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{repo, linked, sub} {
		check := `grep -q orphaned a.txt && test "$(git describe --tags)" != "" && test -z "$(git remote)$(git branch --format='%(refname:short)' | grep -v '(')"`
		res := RunOnce(context.Background(), task(src, lost, "sh", "-c", check), sh("true"), 1)
		if !res.Pass || res.Error != "" {
			t.Errorf("%s: %+v", src, res)
		}
	}
}

// A shallow clone works, and says so when the commit is older than it. A
// partial clone without the commit's files fails instead of running the agent
// on an incomplete tree, and is not made to fetch them.
func TestCheckoutIncompleteClones(t *testing.T) {
	repo, old := newRepo(t)
	writeFile(t, filepath.Join(repo, "a.txt"), "second\n")
	git(t, repo, "commit", "-qam", "second")
	head := git(t, repo, "rev-parse", "HEAD")
	git(t, repo, "config", "uploadpack.allowFilter", "true")
	dir := t.TempDir()
	shallow, partial := filepath.Join(dir, "shallow"), filepath.Join(dir, "partial")
	git(t, dir, "clone", "-q", "--depth=1", "file://"+repo, shallow)
	git(t, dir, "clone", "-q", "--no-checkout", "--filter=blob:none", "file://"+repo, partial)

	if r := RunOnce(context.Background(), task(shallow, head, "git", "log", "--oneline"), sh("true"), 1); !r.Pass || r.Error != "" {
		t.Errorf("shallow: %+v", r)
	}
	if r := RunOnce(context.Background(), task(shallow, old, "true"), sh("true"), 1); r.Pass || !strings.Contains(r.Error, "shallow clone") {
		t.Errorf("shallow, older commit: %+v", r)
	}
	before := repoState(t, partial)
	if r := RunOnce(context.Background(), task(partial, head, "true"), sh("true"), 1); r.Pass || !strings.Contains(r.Error, "partial clone") || !r.WorktreeRemoved {
		t.Errorf("partial: %+v", r)
	}
	if repoState(t, partial) != before {
		t.Error("the partial clone fetched objects")
	}
}

// Neither the user's hooks nor template hooks run in the runner's git calls.
func TestRunnerGitRunsNoHooks(t *testing.T) {
	repo, sha := newRepo(t)
	dir := t.TempDir()
	mark, hooks := filepath.Join(dir, "ran"), filepath.Join(dir, "tpl", "hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"post-checkout", "reference-transaction", "post-index-change", "fsmonitor"} {
		if err := os.WriteFile(filepath.Join(hooks, h), []byte("#!/bin/sh\necho "+h+" >> '"+mark+"'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range map[string]string{"core.hooksPath": hooks, "init.templateDir": filepath.Dir(hooks), "core.fsmonitor": filepath.Join(hooks, "fsmonitor")} {
		git(t, repo, "config", "--global", k, v)
	}
	_ = os.Remove(mark)
	res := RunOnce(context.Background(), task(repo, sha, "test", "!", "-e", ".git/hooks"), sh("echo x > n.txt"), 1)
	if !res.Pass || res.FilesChanged != 1 {
		t.Errorf("run = %+v", res)
	}
	if b, err := os.ReadFile(mark); err == nil {
		t.Errorf("hooks ran:\n%s", b)
	}
}

// With the temp dir inside another repository, a checkout whose .git the agent
// deleted must not resolve to that repository.
func TestDeletedGitDirDoesNotResolveOutside(t *testing.T) {
	repo, sha := newRepo(t)
	outer := t.TempDir()
	git(t, outer, "init", "-q")
	t.Setenv("TMPDIR", outer)
	res := RunOnce(context.Background(), task(repo, sha, "sh", "-c", "! git rev-parse --git-dir"), sh("rm -rf .git; echo x > n.txt; git add -A; true"), 1)
	if !res.Pass || !strings.HasPrefix(res.Error, "diff:") {
		t.Errorf("want a pass with the diff failure reported, got %+v", res)
	}
	if out := git(t, outer, "ls-files"); out != "" {
		t.Errorf("staged into the enclosing repository: %s", out)
	}
}
