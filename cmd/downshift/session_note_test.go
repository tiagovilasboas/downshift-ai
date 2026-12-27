// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// noteEnv isolates the state directory and sets the switch; the runner's own
// session ids are cleared so no real session is read.
func noteEnv(t *testing.T, value string) string {
	t.Helper()
	dir := t.TempDir()
	testenv.SetHome(t, t.TempDir())
	t.Setenv("DOWNSHIFT_STATE_DIR", dir)
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	t.Setenv(sessionNoteEnv, value)
	return dir
}

func onlySwitch(k string) string {
	if k == sessionNoteEnv {
		return os.Getenv(k)
	}
	return ""
}

func note(t *testing.T, in string, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = runNote(args, strings.NewReader(in), &o, &e, onlySwitch)
	return code, o.String(), e.String()
}

func startAnswer(t *testing.T, harness, session, source string) string {
	t.Helper()
	var out bytes.Buffer
	in := strings.NewReader(fmt.Sprintf(`{"hook_event_name":"SessionStart","session_id":%q,"source":%q}`, session, source))
	runSessionStartFor(in, &out, harness)
	var got struct {
		HookSpecificOutput struct{ AdditionalContext string }
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("answer %q: %v", out.String(), err)
	}
	return got.HookSpecificOutput.AdditionalContext
}

// Every harness gets the note back: by itself after a compaction where its
// capabilities say so, through the capsule command everywhere.
func TestNoteComesBackOnEveryHarness(t *testing.T) {
	automatic := 0
	for _, h := range core.AllHarnessCaps() {
		t.Run(h.Harness, func(t *testing.T) {
			noteEnv(t, "1")
			if code, _, errOut := note(t, "", "--session=s1", "do not touch folder X"); code != 0 {
				t.Fatal(errOut)
			}
			var out, errOut bytes.Buffer
			if code := runCapsuleEnv([]string{"--session=" + telemetry.HashSessionID("s1")}, &out, &errOut, onlySwitch); code != 0 || !strings.Contains(out.String(), "> do not touch folder X") {
				t.Errorf("capsule: %d %q %q", code, out.String(), errOut.String())
			}
			auto := h.Caps.CapsuleAfterCompaction()
			if auto {
				automatic++
			}
			if got := startAnswer(t, h.Harness, "s1", "compact"); strings.Contains(got, "> do not touch folder X") != auto {
				t.Errorf("after a compaction, automatic = %v: %q", auto, got)
			}
			for _, c := range [][2]string{{"s1", "startup"}, {"other", "compact"}} {
				if got := startAnswer(t, h.Harness, c[0], c[1]); strings.Contains(got, "folder X") {
					t.Errorf("session %s, source %s got the note", c[0], c[1])
				}
			}
		})
	}
	if automatic == 0 {
		t.Error("no harness gets the note automatically")
	}
}

func TestNoteIsOffByDefaultAndWritesNothing(t *testing.T) {
	for _, value := range []string{"", "0"} {
		dir := noteEnv(t, value)
		if code, _, errOut := note(t, "", "--session=s1", "x"); code != 2 || !strings.Contains(errOut, "off by default") {
			t.Errorf("%q: %d %q", value, code, errOut)
		}
		if _, err := os.Stat(filepath.Join(dir, "session-notes")); !os.IsNotExist(err) {
			t.Errorf("%q: wrote to disk: %v", value, err)
		}
		if got := startAnswer(t, "claude-code", "s1", "startup"); strings.Contains(got, "downshift note") {
			t.Errorf("%q: the hint reached the session: %q", value, got)
		}
	}
	noteEnv(t, "1")
	if got := startAnswer(t, "claude-code", "s1", "startup"); !strings.Contains(got, "downshift note") {
		t.Errorf("on: no hint: %q", got)
	}
}

// Turning the feature off stops delivery at once and still lets the user delete.
func TestNoteTurnedOffStopsDeliveryAndCanBeCleared(t *testing.T) {
	dir := noteEnv(t, "1")
	if code, _, errOut := note(t, "", "--session=s1", "keep me"); code != 0 {
		t.Fatal(errOut)
	}
	t.Setenv(sessionNoteEnv, "0")
	if got := startAnswer(t, "claude-code", "s1", "compact"); strings.Contains(got, "keep me") {
		t.Errorf("delivered while off: %q", got)
	}
	if code, _, errOut := note(t, "", "--session=s1", "--clear"); code != 0 {
		t.Fatal(errOut)
	}
	if left, _ := os.ReadDir(filepath.Join(dir, "session-notes")); len(left) != 0 {
		t.Errorf("%d files left", len(left))
	}
}

func TestNoteCommandInputs(t *testing.T) {
	noteEnv(t, "1")
	if code, _, errOut := note(t, "", "text"); code != 2 || !strings.Contains(errOut, "--session") {
		t.Errorf("unknown session must be refused, not guessed: %d %q", code, errOut)
	}
	if code, _, _ := note(t, "", "--session=s1", "--clear", "text"); code != 2 {
		t.Errorf("--clear with text: %d", code)
	}
	if code, out, _ := note(t, "", "--session=s1"); code != 0 || !strings.Contains(out, "No note") {
		t.Errorf("empty read: %d %q", code, out)
	}
	if code, out, _ := note(t, "from stdin\nTOKEN=abc123secret\n", "--session=s1", "-"); code != 0 || !strings.Contains(out, "withheld") {
		t.Errorf("stdin: %d %q", code, out)
	}
	if _, out, _ := note(t, "", "--session=s1"); !strings.Contains(out, "> from stdin") || strings.Contains(out, "abc123secret") {
		t.Errorf("read back: %q", out)
	}
	if code, _, errOut := note(t, strings.Repeat("x", 5000), "--session=s1", "-"); code != 1 || !strings.Contains(errOut, "2000") {
		t.Errorf("too long: %d %q", code, errOut)
	}
	if _, out, _ := note(t, "", "--session=s1"); !strings.Contains(out, "from stdin") {
		t.Error("a refused save lost the previous note")
	}
}

// Flags work on either side of the text, as cli.md writes them, and nothing the
// user meant as a flag ends up inside the note.
func TestNoteFlagsAroundTheText(t *testing.T) {
	noteEnv(t, "1")
	for _, args := range [][]string{
		{"do not touch X", "--session=s1"}, {"--session", "s1", "do not touch X"}, {"do not touch X", "--session", "s1"},
	} {
		if code, _, errOut := note(t, "", args...); code != 0 {
			t.Fatalf("%v: %s", args, errOut)
		}
		if _, out, _ := note(t, "", "--session=s1"); !strings.HasSuffix(strings.TrimSpace(out), "> do not touch X") {
			t.Errorf("%v stored %q", args, out)
		}
	}
	list := "- do not touch X\n- next: login"
	if code, _, errOut := note(t, "", list, "--session=s1"); code != 0 {
		t.Errorf("a list was refused: %s", errOut)
	}
	for _, args := range [][]string{
		{"do", "not", "--session=s1"}, {"x", "--clear", "--session=s1"}, {"--claer", "--session=s1"}, {"x", "--session"}, {"x", "--session="},
	} {
		if code, _, _ := note(t, "", args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
	if _, out, _ := note(t, "", "--session=s1"); !strings.Contains(out, "> - next: login") {
		t.Errorf("a refused call changed the note: %q", out)
	}
}

// The short hash printed by a cut output's marker names the real session.
func TestNoteShortSessionHash(t *testing.T) {
	dir := noteEnv(t, "1")
	hash := telemetry.HashSessionID("s1")
	if code, _, _ := note(t, "", "x", "--session="+hash[:12]); code != 2 {
		t.Errorf("an unknown short hash was accepted: %d", code)
	}
	if code, _, errOut := note(t, "", "real", "--session=s1"); code != 0 {
		t.Fatal(errOut)
	}
	if code, out, errOut := note(t, "", "--session="+hash[:12]); code != 0 || !strings.Contains(out, "> real") {
		t.Errorf("read by short hash: %d %q %q", code, out, errOut)
	}
	if code, _, _ := note(t, "", "--clear", "--session="+hash[:12]); code != 0 {
		t.Errorf("clear by short hash: %d", code)
	}
	if left, _ := os.ReadDir(filepath.Join(dir, "session-notes")); len(left) != 0 {
		t.Errorf("%d files left", len(left))
	}
}

func TestNoteHintPromisesOnlyWhatHappens(t *testing.T) {
	for _, h := range core.AllHarnessCaps() {
		noteEnv(t, "1")
		got := startAnswer(t, h.Harness, "s1", "startup")
		if strings.Contains(got, "gives it back after a compaction") != h.Caps.CapsuleAfterCompaction() {
			t.Errorf("%s: %q", h.Harness, got)
		}
	}
}

// Inside a harness that exports the session, the agent passes no --session.
func TestNoteFindsTheSessionEveryHarnessExports(t *testing.T) {
	for _, h := range core.AllHarnessCaps() {
		envs := h.Caps.ConversationEnvs()
		if len(envs) == 0 {
			continue
		}
		t.Run(h.Harness, func(t *testing.T) {
			getenv := func(k string) string { return map[string]string{envs[0]: "ses_abc"}[k] }
			if got, err := noteSession("", getenv); err != nil || got != sessionHashOf("ses_abc") {
				t.Errorf("noteSession with %s = %q, %v", envs[0], got, err)
			}
		})
	}
	if len(core.OpenCodeCaps.ConversationEnvs()) == 0 {
		t.Error("OpenCode exports OPENCODE_SESSION_ID but declares no conversation variable")
	}
}
