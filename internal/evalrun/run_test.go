// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package evalrun

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newRepo makes a real git repo with one commit, isolated from the user's
// git config, and returns its path and the commit sha. The identity comes from
// a temp HOME, since the runner drops GIT_* variables.
func newRepo(t *testing.T) (string, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	writeFile(t, filepath.Join(home, ".gitconfig"), "[user]\n\tname = t\n\temail = t@example.com\n[init]\n\tdefaultBranch = main\n")
	repo := t.TempDir()
	git(t, repo, "init", "-q")
	if err := os.WriteFile(filepath.Join(repo, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "add", "a.txt")
	git(t, repo, "commit", "-q", "-m", "init")
	return repo, git(t, repo, "rev-parse", "HEAD")
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = processEnv(dir, filepath.Dir(dir)) // a git hook running the tests exports GIT_DIR
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func assertRemoved(t *testing.T, repo string, results []Result) {
	t.Helper()
	for _, r := range results {
		if !r.WorktreeRemoved {
			t.Errorf("%s #%d: checkout not removed", r.TaskID, r.Repeat)
		}
	}
	if n := strings.Count(git(t, repo, "worktree", "list", "--porcelain"), "worktree "); n != 1 {
		t.Errorf("repo lists %d worktrees after the runs, want 1", n)
	}
}

func task(repo, sha string, check ...string) Task {
	return Task{ID: "t", Repo: repo, Commit: sha, PromptFile: filepath.Join(repo, "prompt.md"), Check: check, TimeoutS: 20}
}

// The agent edits a file and adds one; the check sees the agent's work.
func TestRunAgentEditsAndCheckPasses(t *testing.T) {
	repo, sha := newRepo(t)
	cfg := Config{AgentCmd: []string{"sh", "-c", `printf 'two\nthree\n' > a.txt && echo new > b.txt && test "$1" = "$PWD"`, "agent", "{workdir}"}}
	res := RunOnce(context.Background(), task(repo, sha, "sh", "-c", "test -f b.txt && grep -q three a.txt"), cfg, 1)
	if !res.Pass || res.AgentExit != 0 || res.CheckExit != 0 || res.Error != "" {
		t.Fatalf("want pass, got %+v", res)
	}
	if res.FilesChanged != 2 || res.Insertions != 3 || res.Deletions != 1 {
		t.Errorf("diff = %d files +%d -%d, want 2 files +3 -1", res.FilesChanged, res.Insertions, res.Deletions)
	}
	if got := git(t, repo, "status", "--porcelain"); got != "" {
		t.Errorf("source repo changed: %q", got)
	}
	assertRemoved(t, repo, []Result{res})
}

func TestRunCheckFails(t *testing.T) {
	repo, sha := newRepo(t)
	cfg := Config{AgentCmd: []string{"sh", "-c", "exit 0"}}
	res := RunOnce(context.Background(), task(repo, sha, "sh", "-c", "exit 3"), cfg, 1)
	if res.Pass || res.CheckExit != 3 || res.AgentExit != 0 {
		t.Fatalf("want check fail with exit 3, got %+v", res)
	}
	assertRemoved(t, repo, []Result{res})
}

// A hung agent (and the child it spawned) is killed at the deadline, the run
// is a recorded fail with the check skipped, and the checkout is removed.
func TestRunTimeoutKillsAgent(t *testing.T) {
	repo, sha := newRepo(t)
	tk := task(repo, sha, "sh", "-c", "exit 0")
	tk.TimeoutS = 1
	cfg := Config{AgentCmd: []string{"sh", "-c", "sleep 30 & wait"}}
	start := time.Now()
	res := RunOnce(context.Background(), tk, cfg, 1)
	if el := time.Since(start); el > 10*time.Second {
		t.Fatalf("timeout not enforced: took %v", el)
	}
	if !res.AgentTimedOut || res.AgentExit != -1 || res.Pass || res.CheckExit != -1 {
		t.Fatalf("want recorded timeout, got %+v", res)
	}
	assertRemoved(t, repo, []Result{res})
}

// A missing agent binary and an unknown commit are recorded, not fatal, and
// leave no checkout behind.
func TestRunRecordsStartAndCommitErrors(t *testing.T) {
	repo, sha := newRepo(t)
	cfg := Config{AgentCmd: []string{filepath.Join(t.TempDir(), "no-such-agent")}}
	res := RunOnce(context.Background(), task(repo, sha, "sh", "-c", "exit 0"), cfg, 1)
	if res.AgentExit != -1 || !strings.HasPrefix(res.Error, "agent:") || res.Pass || res.CheckExit != -1 {
		t.Errorf("missing agent: want a fail with the check skipped, got %+v", res)
	}
	bad := RunOnce(context.Background(), task(repo, "0000000000000000000000000000000000000000", "true"), cfg, 1)
	if bad.Pass || !strings.HasPrefix(bad.Error, "resolve commit:") {
		t.Errorf("bad commit: got %+v", bad)
	}
	assertRemoved(t, repo, []Result{res})
}

// Repeats are classified: an agent that succeeds every other run is flaky.
func TestRunRepeatsConsistency(t *testing.T) {
	repo, sha := newRepo(t)
	counter := filepath.Join(t.TempDir(), "n")
	flaky := Config{Repeats: 4, AgentCmd: []string{"sh", "-c",
		`n=$(cat "$1" 2>/dev/null || echo 0); n=$((n+1)); echo $n > "$1"; if [ $((n%2)) -eq 1 ]; then touch ok; fi`, "agent", counter}}
	results := Run(context.Background(), []Task{task(repo, sha, "test", "-f", "ok")}, flaky, nil)
	sum := Summarize(results)
	if len(results) != 4 || len(sum) != 1 || sum[0].Passes != 2 || sum[0].Consistency != Flaky {
		t.Fatalf("want 2/4 flaky, got %+v", sum)
	}
	steady := Config{Repeats: 2, AgentCmd: []string{"true"}}
	pass := Summarize(Run(context.Background(), []Task{task(repo, sha, "true")}, steady, nil))
	fail := Summarize(Run(context.Background(), []Task{task(repo, sha, "false")}, steady, nil))
	if pass[0].Consistency != AllPass || fail[0].Consistency != AllFail {
		t.Errorf("want all-pass and all-fail, got %s and %s", pass[0].Consistency, fail[0].Consistency)
	}
	assertRemoved(t, repo, results)
}

func TestRunStepCancelledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	marker := filepath.Join(t.TempDir(), "ran")
	s := runStep(ctx, t.TempDir(), nil, []string{"sh", "-c", "touch " + marker}, 5*time.Second)
	if !s.Cancelled || s.Exit != -1 || s.Err != nil {
		t.Fatalf("want cancelled step, got %+v", s)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("cancelled command ran anyway: %v", err)
	}
}

func TestRunOnceCancelledSkipsDiffAndCheck(t *testing.T) {
	repo, sha := newRepo(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	marker := filepath.Join(t.TempDir(), "checked")
	tk := task(repo, sha, "sh", "-c", "touch "+marker)
	cfg := Config{AgentCmd: []string{"true"}}
	res := RunOnce(ctx, tk, cfg, 1)
	if !res.Cancelled || res.Pass || res.CheckExit != -1 {
		t.Fatalf("want cancelled run, got %+v", res)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("check ran after cancel: %v", err)
	}
	assertRemoved(t, repo, []Result{res})
}
