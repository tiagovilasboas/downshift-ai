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
		})
	}
}
