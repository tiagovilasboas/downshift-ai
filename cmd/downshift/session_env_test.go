// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/ccr"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

const capsuleNewerID = "ba9876543210"

// addNewerSession stores a second, newer cut output for raw session sess.
func addNewerSession(t *testing.T, sess string) {
	t.Helper()
	store, err := ccr.Default()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.Dir, capsuleNewerID+".txt"), []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	ev := execwrap.Event{TS: time.Now().Add(time.Minute).UTC().Format(time.RFC3339), Family: "go-test", ExitClass: execwrap.ExitClassNonZero,
		Compacted: true, Session: telemetry.HashSessionID(sess), Kept: capsuleNewerID}
	if err := execwrap.Append(path, ev); err != nil {
		t.Fatal(err)
	}
}

// clearSessionEnv empties every session variable a harness declares, so a test
// does not depend on the shell it runs in.
func clearSessionEnv(t *testing.T) {
	t.Helper()
	for _, n := range core.AllHarnessCaps() {
		for _, name := range []string{n.Caps.SessionEnv, n.Caps.ShellEnv} {
			if name != "" {
				t.Setenv(name, "")
			}
		}
	}
}

func TestEnvSessionHash(t *testing.T) {
	mine, other := telemetry.HashSessionID("mine"), telemetry.HashSessionID("other")
	cases := []struct {
		name, want string
		env        map[string]string
		ambiguous  bool
	}{
		{"none", "", nil, false},
		{"one", mine, map[string]string{"CLAUDE_CODE_SESSION_ID": "mine"}, false},
		{"thread id alone", mine, map[string]string{"CODEX_THREAD_ID": "mine"}, false},
		{"session id before thread id", mine, map[string]string{"CODEX_SESSION_ID": "mine", "CODEX_THREAD_ID": "other"}, false},
		{"entrypoint is no session", other, map[string]string{"CLAUDE_CODE_ENTRYPOINT": "cli", "CODEX_THREAD_ID": "other"}, false},
		{"same id twice", mine, map[string]string{"CLAUDE_CODE_SESSION_ID": "mine", "CODEX_SESSION_ID": mine}, false},
		{"two sessions", "", map[string]string{"CLAUDE_CODE_SESSION_ID": "mine", "CODEX_SESSION_ID": "other"}, true},
		{"two sessions, thread id", "", map[string]string{"CLAUDE_CODE_SESSION_ID": "mine", "CODEX_THREAD_ID": "other"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := envSessionHash(func(k string) string { return tc.env[k] })
			if got != tc.want || (err != nil) != tc.ambiguous {
				t.Fatalf("got %q, %v; want %q, ambiguous %v", got, err, tc.want, tc.ambiguous)
			}
			if err != nil && (!strings.Contains(err.Error(), "claude-code, codex") || !strings.Contains(err.Error(), "--session")) {
				t.Fatalf("error does not name the harnesses and the flag: %v", err)
			}
		})
	}
}

// A value that is already a hash is used as it is, logged or not.
func TestSessionHashIsNotHashedAgain(t *testing.T) {
	hash := telemetry.HashSessionID("mine")
	if got := sessionHashOf(hash); got != hash {
		t.Fatalf("sessionHashOf = %q, want %q", got, hash)
	}
	if got, err := selectSession(hash, nil); err != nil || got != hash {
		t.Fatalf("--session=<hash> = %q, %v; want %q", got, err, hash)
	}
}

func TestCapsuleRefusesAMalformedSession(t *testing.T) {
	capsuleState(t, "mine")
	var out, errOut bytes.Buffer
	code := runCapsuleEnv([]string{"--session", "../not an id"}, &out, &errOut, func(string) string { return "" })
	if code != 2 || out.Len() > 0 || !strings.Contains(errOut.String(), "invalid session id") {
		t.Fatalf("exit %d, out %q, stderr %q", code, out.String(), errOut.String())
	}
}

// Two harnesses' sessions in one environment: no command may act on either.
func TestAmbiguousSessionIsRefused(t *testing.T) {
	capsuleState(t, "mine")
	clearSessionEnv(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "mine")
	t.Setenv("CODEX_SESSION_ID", "other")
	run := map[string]func(args []string, out, errOut *bytes.Buffer) int{
		"capsule": func(a []string, out, errOut *bytes.Buffer) int { return runCapsule(a, out, errOut) },
		"session": func(a []string, out, errOut *bytes.Buffer) int { return runSession(a, out, errOut, nil) },
		"pause": func(a []string, out, errOut *bytes.Buffer) int {
			return runSession(append(a, "--pause"), out, errOut, nil)
		},
		"watch": func(a []string, out, errOut *bytes.Buffer) int {
			return runWatch(append(a, "--once"), out, errOut, nil)
		},
	}
	for name, cmd := range run {
		t.Run(name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := cmd(nil, &out, &errOut); code != 2 || out.Len() > 0 || !strings.Contains(errOut.String(), "claude-code, codex") {
				t.Fatalf("exit %d, out %q, stderr %q", code, out.String(), errOut.String())
			}
			for _, id := range []string{"mine", "other"} {
				if telemetry.SessionPaused(telemetry.HashSessionID(id)) {
					t.Fatalf("session %q was paused", id)
				}
			}
			if code := cmd([]string{"--session=third"}, &out, &errOut); code != 0 {
				t.Fatalf("explicit session: exit %d, stderr %q", code, errOut.String())
			}
		})
	}
}

func TestRunCapsuleResolvesTheSessionFromTheEnvironment(t *testing.T) {
	const envName = "CLAUDE_CODE_SESSION_ID"
	cases := []struct {
		name      string
		args      []string
		env       map[string]string
		want      string
		notWant   string
		wantNotic bool
	}{
		{"raw env id, newer foreign session ignored", nil, map[string]string{envName: "mine"}, capsuleID, capsuleNewerID, false},
		{"hashed env id", nil, map[string]string{envName: telemetry.HashSessionID("mine")}, capsuleID, capsuleNewerID, false},
		{"hash prefix, as the cut marker prints it", []string{"--session", telemetry.HashSessionID("mine")[:12]}, nil, capsuleID, capsuleNewerID, false},
		{"explicit session wins over env", []string{"--session", "other"}, map[string]string{envName: "mine"}, capsuleNewerID, capsuleID, false},
		{"empty env falls back with notice", nil, map[string]string{envName: ""}, capsuleNewerID, capsuleID, true},
		{"unset env falls back with notice", nil, nil, capsuleNewerID, capsuleID, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			capsuleState(t, "mine")
			addNewerSession(t, "other")
			var out, errOut bytes.Buffer
			code := runCapsuleEnv(tc.args, &out, &errOut, func(k string) string { return tc.env[k] })
			got := out.String()
			if code != 0 || !strings.Contains(got, tc.want) || strings.Contains(got, tc.notWant) {
				t.Fatalf("exit %d, out %q", code, got)
			}
			if has := strings.Contains(got, "Session not identified"); has != tc.wantNotic {
				t.Fatalf("notice = %v, want %v: %q", has, tc.wantNotic, got)
			}
			if tc.wantNotic == strings.Contains(got, "from this session") {
				t.Fatalf("a guessed session is not \"this session\": %q", got)
			}
		})
	}
}
