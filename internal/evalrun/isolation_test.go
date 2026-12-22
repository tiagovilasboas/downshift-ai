// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package evalrun

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// The check sees the index as the agent left it, while new files, commits and
// force-added ignored files still count in the diff size.
func TestCheckSeesTheAgentsIndex(t *testing.T) {
	repo, sha := newRepo(t)
	for _, c := range []struct {
		name, agent, check string
		pass               bool
		files              int
	}{
		{"unstaged edit", "echo two > a.txt", "git diff --exit-code", false, 1},
		{"staged edit", "echo two > a.txt; git add a.txt", "git diff --exit-code && ! git diff --cached --quiet", true, 1},
		{"untracked file", "echo x > n.txt", `test "$(git status --porcelain)" = "?? n.txt"`, true, 1},
		{"forced ignored file", "echo '*.log' > .git/info/exclude; echo x > n.log; git add -f n.log", "true", true, 1},
		{"commit", "echo two > a.txt; git commit -qam c; echo x > n.txt", "git diff --exit-code", true, 2},
		{"locked index", "echo two > a.txt; touch .git/index.lock", "true", true, 1},
	} {
		res := RunOnce(context.Background(), task(repo, sha, "sh", "-c", c.check), sh("mkdir -p .git/info; "+c.agent), 1)
		if res.Pass != c.pass || res.FilesChanged != c.files || res.Error != "" {
			t.Errorf("%s: want pass=%t files=%d, got %+v", c.name, c.pass, c.files, res)
		}
	}
}

func TestDiffFailureIsReportedNotZero(t *testing.T) {
	repo, sha := newRepo(t)
	res := RunOnce(context.Background(), task(repo, sha, "true"), sh("echo two > a.txt; echo junk > .git/index"), 1)
	if !res.Pass || res.Error != "diff: git add: exit status 128" {
		t.Errorf("want a pass with the diff error, got %+v", res)
	}
}

// A cancel stops the loop. The run it cut short is not a fail, and the runs
// that never started have no result.
func TestCancelStopsTheLoop(t *testing.T) {
	repo, sha := newRepo(t)
	flag := filepath.Join(t.TempDir(), "second")
	cfg := sh(`if [ -e "` + flag + `" ]; then sleep 30; fi; touch "` + flag + `"`)
	cfg.Repeats = 5
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	results := Run(ctx, []Task{task(repo, sha, "true")}, cfg, func(Result) {
		time.AfterFunc(500*time.Millisecond, cancel) // in the middle of run 2
	})
	if len(results) != 2 || !results[0].Pass || !results[1].Cancelled || results[1].Error != "cancelled" || !results[1].WorktreeRemoved {
		t.Fatalf("results = %+v", results)
	}
	rep := NewReport(results, 5)
	if !rep.Interrupted || Finished(results) != 1 || rep.Summary[0].Runs != 1 || rep.Summary[0].Consistency != AllPass {
		t.Errorf("report = %+v", rep)
	}
	if NewReport(results[:1], 1).Interrupted {
		t.Error("a complete eval is not interrupted")
	}
}

// A git filter that outlives git and holds its output pipe must not delay a
// cancel.
func TestGitCallDoesNotWaitForAPipeHolder(t *testing.T) {
	repo, _ := newRepo(t)
	g := gitRunner{tmp: t.TempDir()}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	git(t, repo, "config", "alias.hold", "!sleep 20 & sleep 20")
	start := time.Now()
	if _, err := g.output(ctx, repo, "hold"); err == nil {
		t.Error("want the cancelled call to fail")
	}
	if el := time.Since(start); el > 10*time.Second {
		t.Errorf("cancelled git call took %v", el)
	}
	if _, err := exec.LookPath("perl"); err != nil {
		t.Skip("no perl: no portable setsid for the second half")
	}
	// This child leaves git's process group, so only WaitDelay ends the wait.
	git(t, repo, "config", "alias.escape", `!perl -e 'use POSIX; exit 0 if fork; setsid; sleep 20'`)
	start = time.Now()
	if _, err := g.output(context.Background(), repo, "escape"); err != nil {
		t.Errorf("git exited 0 but the call failed: %v", err)
	}
	if el := time.Since(start); el > 10*time.Second {
		t.Errorf("git call waited %v for an escaped child", el)
	}
}

func TestReadOnlyDirsAreRemoved(t *testing.T) {
	repo, sha := newRepo(t)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	res := RunOnce(context.Background(), task(repo, sha, "true"), sh("mkdir -p ro/in && touch ro/in/f && chmod 500 ro/in ro"), 1)
	left, _ := os.ReadDir(tmp)
	if !res.WorktreeRemoved || res.LeftDir != "" || len(left) != 0 {
		t.Errorf("temp dir left: %v, %+v", left, res)
	}
}
