// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
)

type shellCall string

func (s shellCall) ShellCommand() (string, bool) { return string(s), true }

// keptStoreFile writes a CCR store file of n bytes under a fresh state dir.
func keptStoreFile(t *testing.T, id string, n int) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(paths.EnvStateDir, dir)
	if err := os.MkdirAll(filepath.Join(dir, "ccr"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ccr", id+".txt"), make([]byte, n), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func storeReads(dir string) map[string]int64 {
	got := map[string]int64{}
	for _, r := range execwrap.ReadRetrievalEntries(filepath.Join(dir, "exec.jsonl")) {
		got[r.Tool+"/"+r.Kept] += r.Bytes
	}
	return got
}

// Every harness that sends its shell calls to the pre-run hook gets a store
// read netted there, through the shared runner.
func TestPreRun_StoreReadIsNettedThroughSharedRunner(t *testing.T) {
	dir := keptStoreFile(t, "0123456789ab", 5000)
	rc, _ := runCursorHook(t, cursorShellPayload(t, "Shell", "cat ~/.downshift/ccr/0123456789ab.txt | head -50"))
	if rc != 0 {
		t.Fatalf("rc = %d", rc)
	}
	if got := storeReads(dir); got[toolStoreUnseen+"/0123456789ab"] != 5000 || len(got) != 1 {
		t.Fatalf("retrievals = %v", got)
	}
}

func TestPreRun_StoreRead(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	cases := []struct {
		name, harness, command string
		want                   int
	}{
		{"harness without post-run output", "codex", "sed -n 1,40p ~/.downshift/ccr/0123456789ab.txt", 1},
		{"Claude Code nets the exact bytes after the run", "claude-code", "cat ~/.downshift/ccr/0123456789ab.txt", 0},
		{"a missing store file", "codex", "cat ~/.downshift/ccr/ffffffffffff.txt", 0},
		{"no store file named", "codex", "cat README.md", 0},
		{"ls only names the store file", "codex", "ls -l ~/.downshift/ccr/0123456789ab.txt", 0},
		{"rm only names the store file", "codex", "rm ~/.downshift/ccr/0123456789ab.txt", 0},
		{"wc -c only names the store file", "codex", "wc -c ~/.downshift/ccr/0123456789ab.txt", 0},
		{"test -f only names the store file", "codex", "test -f ~/.downshift/ccr/0123456789ab.txt", 0},
		{"a commit message naming the store file", "codex", `git commit -m "see ccr/0123456789ab.txt"`, 0},
		{"a grep pattern naming the store file", "codex", "grep -rn ccr/0123456789ab.txt docs/", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := keptStoreFile(t, "0123456789ab", 700)
			netStoreReadsBeforeRun(tc.harness, shellCall(tc.command), "s", now)
			if got := storeReads(dir); len(got) != tc.want {
				t.Fatalf("retrievals = %v, want %d", got, tc.want)
			}
		})
	}
}

// A store file named twice in one command is read back once.
func TestPreRun_StoreReadTwiceInOneCommandCountsOnce(t *testing.T) {
	dir := keptStoreFile(t, "0123456789ab", 700)
	p := "~/.downshift/ccr/0123456789ab.txt"
	netStoreReadsBeforeRun("codex", shellCall("cat "+p+"; wc -c "+p+"; head "+p), "s", time.Unix(1_800_000_000, 0))
	if got := storeReads(dir); got[toolStoreUnseen+"/0123456789ab"] != 700 || len(got) != 1 {
		t.Fatalf("retrievals = %v, want one read of 700 bytes", got)
	}
}

// Pre-run and post-run share one rule (postrun.StoreReadsAfterRun), so a store
// read seen by both hooks is netted exactly once on every capability shape,
// including a harness whose post-run payload is read but never replaced.
func TestStoreRead_NettedOnceAcrossPreAndPostRun(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	command := "cat ~/.downshift/ccr/0123456789ab.txt"
	shapes := map[string]core.HarnessCapabilities{
		"post-run read only":   {},
		"post-run replaceable": {ReplacesToolOutput: []core.ToolCategory{core.CategoryShell}},
	}
	for name, caps := range shapes {
		t.Run(name, func(t *testing.T) {
			dir := keptStoreFile(t, "0123456789ab", 700)
			netStoreReadsWithCaps(caps, shellCall(command), "s", now)
			out := hookport.ToolOutput{Category: core.CategoryShell, Session: "raw", Command: command, Stdout: "x\n", HasStdout: true}
			postrun.NoteReopenFor(caps, out, out, postrun.Options{Session: "s"}, now)
			if got := storeReads(dir); len(got) != 1 {
				t.Fatalf("retrievals = %v, want exactly one", got)
			}
		})
	}
}

func TestPreRun_StoreReadSkippedWhenPostRunOffOrAdvised(t *testing.T) {
	t.Run("DOWNSHIFT_POST_COMPACT=0", func(t *testing.T) {
		dir := keptStoreFile(t, "0123456789ab", 700)
		t.Setenv(postrun.Env, "0")
		netStoreReadsBeforeRun("codex", shellCall("cat ~/.downshift/ccr/0123456789ab.txt"), "s", time.Unix(1_800_000_000, 0))
		if got := storeReads(dir); len(got) != 0 {
			t.Fatalf("retrievals = %v, want none when post-run is off", got)
		}
	})
	t.Run("advised command not rewritten", func(t *testing.T) {
		dir := keptStoreFile(t, "0123456789ab", 700)
		rc, out := runCursorShellExec(t, cursorShellExecPayload(t, "go test ./... && grep error .downshift/ccr/0123456789ab.txt"), nil)
		if rc != 0 || !strings.Contains(out, "agent_message") {
			t.Fatalf("rc=%d out=%q, want agent_message advise", rc, out)
		}
		if got := storeReads(dir); len(got) != 0 {
			t.Fatalf("retrievals = %v, want none when command was advised (not executed)", got)
		}
	})
}

// Cursor sends both preToolUse (Shell) and beforeShellExecution for the same
// shell call; the store read must be netted once (on preToolUse), never twice
// by the duplicate advise pass.
func TestPreRun_CursorDoesNotDoubleCountStoreRead(t *testing.T) {
	dir := keptStoreFile(t, "0123456789ab", 5000)
	cmd := "cat ~/.downshift/ccr/0123456789ab.txt | head -50"
	rc1, _ := runCursorHook(t, cursorShellPayload(t, "Shell", cmd))
	rc2, out2 := runCursorShellExec(t, cursorShellExecPayload(t, cmd), nil)
	if rc1 != 0 || rc2 != 0 || out2 != `{}` {
		t.Fatalf("rc1=%d rc2=%d out2=%q", rc1, rc2, out2)
	}
	if got := storeReads(dir); got[toolStoreUnseen+"/0123456789ab"] != 5000 || len(got) != 1 {
		t.Fatalf("retrievals = %v, want exactly one 5000-byte entry", got)
	}
}

func TestPostRunOnUsesHookGetenv(t *testing.T) {
	prev := hookGetenv
	t.Cleanup(func() { hookGetenv = prev })
	t.Setenv(postrun.Env, "1")
	t.Setenv(execEnvKillSwitch, "1")
	hookGetenv = func(k string) string {
		if k == postrun.Env {
			return "0"
		}
		return ""
	}
	if postRunOn() {
		t.Fatal("postRunOn() = true when hookGetenv sets DOWNSHIFT_POST_COMPACT=0")
	}
}
