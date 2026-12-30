// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/ccr"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

const capsuleID = "0123456789ab"

// capsuleState points the state directory at a temp dir and stores one cut
// output for raw session id sess, logged as a go-test run.
func capsuleState(t *testing.T, sess string) {
	t.Helper()
	testenv.SetHome(t, t.TempDir())
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	store, err := ccr.Default()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(store.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.Dir, capsuleID+".txt"), []byte("full output"), 0o600); err != nil {
		t.Fatal(err)
	}
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	ev := execwrap.Event{TS: time.Now().UTC().Format(time.RFC3339), Family: "go-test", ExitClass: execwrap.ExitClassNonZero,
		Compacted: true, Session: telemetry.HashSessionID(sess), Kept: capsuleID}
	if err := execwrap.Append(path, ev); err != nil {
		t.Fatal(err)
	}
}

func sessionStartText(t *testing.T, harness, payload string) string {
	t.Helper()
	var out bytes.Buffer
	if code := runSessionStart(strings.NewReader(payload), &out, harness); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	var got struct {
		HookSpecificOutput struct {
			AdditionalContext string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out.String())
	}
	return got.HookSpecificOutput.AdditionalContext
}

// After a compaction, Claude Code's SessionStart answer lists the session's
// stored outputs, and the added row counts the whole text.
func TestSessionStartCompactCarriesTheCapsule(t *testing.T) {
	capsuleState(t, "sess-c")
	ctx := sessionStartText(t, "claude-code", `{"session_id":"sess-c","source":"compact"}`)
	for _, want := range []string{sessionStartContext, capsuleID + " go-test", "downshift retrieve <id>"} {
		if !strings.Contains(ctx, want) {
			t.Errorf("context lacks %q:\n%s", want, ctx)
		}
	}
	var added int64
	for _, r := range sessionStartRows(t) {
		if r.Entry == execwrap.EntryAddedSessionStart {
			added = r.AddedBytes
		}
	}
	if added != int64(len(ctx)) {
		t.Errorf("added bytes = %d, want %d", added, len(ctx))
	}
}

// Any source but compact, another session, or a harness that does not declare
// the capsule event: the plain line only.
func TestSessionStartWithoutCompactionHasNoCapsule(t *testing.T) {
	for name, c := range map[string]struct{ harness, payload string }{
		"startup":       {"claude-code", `{"session_id":"sess-c","source":"startup"}`},
		"resume":        {"claude-code", `{"session_id":"sess-c","source":"resume"}`},
		"clear":         {"claude-code", `{"session_id":"sess-c","source":"clear"}`},
		"other session": {"claude-code", `{"session_id":"sess-x","source":"compact"}`},
		"codex":         {"codex", `{"session_id":"sess-c","source":"compact"}`},
	} {
		t.Run(name, func(t *testing.T) {
			capsuleState(t, "sess-c")
			if ctx := sessionStartText(t, c.harness, c.payload); ctx != sessionLineFor(c.harness) {
				t.Errorf("context = %q", ctx)
			}
		})
	}
}

// A corrupt exec log or store fails open: the hook still answers.
func TestSessionStartCompactFailsOpenOnCorruptState(t *testing.T) {
	capsuleState(t, "sess-c")
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{broken\n\x00\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if ctx := sessionStartText(t, "claude-code", `{"session_id":"sess-c","source":"compact"}`); ctx != sessionLineFor("claude-code") {
		t.Errorf("context = %q", ctx)
	}
}

// The command form prints the same capsule for a raw session id, and a
// plain line when nothing is stored.
func TestRunCapsulePrintsTheSession(t *testing.T) {
	capsuleState(t, "sess-c")
	var out, errOut bytes.Buffer
	if code := runCapsule([]string{"--session", "sess-c"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), capsuleID) {
		t.Fatalf("exit %d, out %q, err %q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runCapsuleEnv(nil, &out, &errOut, func(string) string { return "" }); code != 0 || !strings.Contains(out.String(), capsuleID) {
		t.Fatalf("latest session: exit %d, out %q", code, out.String())
	}
	out.Reset()
	if code := runCapsule([]string{"--session", "sess-none"}, &out, &errOut); code != 0 || strings.Contains(out.String(), capsuleID) {
		t.Fatalf("other session: exit %d, out %q", code, out.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runCapsule([]string{"sess-c"}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "use --session=<id>") {
		t.Fatalf("positional arg: exit %d, err %q", code, errOut.String())
	}
}
