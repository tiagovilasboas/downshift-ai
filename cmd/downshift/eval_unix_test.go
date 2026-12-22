// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/workers"
)

// evalFiles writes a one-task eval over a temp repository and returns the
// flags. The identity comes from a temp HOME.
func evalFiles(t *testing.T, agent, check string, repeats int) []string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("DOWNSHIFT_STATE_DIR", filepath.Join(dir, "state"))
	repo := filepath.Join(dir, "repo")
	for _, args := range [][]string{{"init", "-q", repo}, {"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "init"}} {
		cmd := exec.Command("git", args...)
		cmd.Env = workers.GitEnv(os.Environ())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	tasks, cfg := filepath.Join(dir, "tasks.json"), filepath.Join(dir, "config.json")
	for path, body := range map[string]string{
		tasks: fmt.Sprintf(`[{"id":"t","repo":"repo","commit":"HEAD","prompt_file":"p.md","check":["sh","-c",%q],"timeout_s":60}]`, check),
		cfg:   fmt.Sprintf(`{"agent_cmd":["sh","-c",%q],"repeats":%d}`, agent, repeats),
	} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return []string{"--tasks=" + tasks, "--config=" + cfg}
}

// An unwritable --out is refused before the agent runs.
func TestRunEvalChecksOutFirst(t *testing.T) {
	ran := filepath.Join(t.TempDir(), "ran")
	args := evalFiles(t, "touch "+ran, "true", 1)
	var out, errb bytes.Buffer
	if code := runEval(append(args, "--out="+filepath.Join(t.TempDir(), "no", "out.json")), &out, &errb); code != 2 || !strings.Contains(errb.String(), "--out") {
		t.Errorf("exit %d, stderr %q", code, errb.String())
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("the agent ran before --out was checked")
	}
}

func TestCheckWritableKeepsFiles(t *testing.T) {
	dir := t.TempDir()
	old, fresh := filepath.Join(dir, "old.json"), filepath.Join(dir, "new.json")
	if err := os.WriteFile(old, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkWritable(old); err != nil {
		t.Error(err)
	}
	if b, _ := os.ReadFile(old); string(b) != "keep" {
		t.Errorf("existing file is now %q", b)
	}
	if err := checkWritable(fresh); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(fresh); err == nil {
		t.Error("the check left an empty file")
	}
	if checkWritable(dir) == nil {
		t.Error("a directory is not writable as a file")
	}
}

// The summary prints even when the results file cannot be written at the end.
func TestRunEvalPrintsSummaryWhenWriteFails(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "d")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	args := evalFiles(t, "rm -rf "+dir, "true", 1)
	var out, errb bytes.Buffer
	if code := runEval(append(args, "--out="+filepath.Join(dir, "out.json")), &out, &errb); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(out.String(), "total: 1/1") || !strings.Contains(errb.String(), "write results") {
		t.Errorf("stdout %q stderr %q", out.String(), errb.String())
	}
}

// SIGINT in the first of three runs: the report says interrupted, counts no
// failure, and the exit code is the shell's 130.
func TestRunEvalInterrupted(t *testing.T) {
	args := evalFiles(t, "kill -INT $PPID; sleep 30", "true", 3)
	res := filepath.Join(t.TempDir(), "out.json")
	var out, errb bytes.Buffer
	if code := runEval(append(args, "--out="+res), &out, &errb); code != evalInterrupted {
		t.Errorf("exit %d, want %d", code, evalInterrupted)
	}
	if !strings.Contains(out.String(), "interrupted: 0 of 3 runs finished") || strings.Contains(out.String(), "all-fail") {
		t.Errorf("stdout %q", out.String())
	}
	b, err := os.ReadFile(res)
	if err != nil || !strings.Contains(string(b), `"interrupted": true`) || strings.Count(string(b), `"task_id"`) != 1 {
		t.Errorf("results %s, %v", b, err)
	}
}
