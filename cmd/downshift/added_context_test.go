// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/core/decidertest"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// The complex-on-small advice is text Downshift adds to the model's context.
// The shared runner must log its size, labels only: one added row whose bytes
// equal the note the harness received.
func TestHookRunnerLogsAddedAdviceBytes(t *testing.T) {
	keep := decidertest.Keep()
	decidertest.Use(t, core.DeciderFunc(func(req core.Request) core.Decision {
		d := keep.Decide(req)
		d.Advice = core.AdviceComplexOnSmall
		return d
	}))
	testenv.SetHome(t, t.TempDir())
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "quota.json"))
	setSessionAllowlist(t, "claude-code", []string{
		cmdCat.ModelFor("claude-code", core.TierSmall).ID,
		cmdCat.ModelFor("claude-code", core.TierMid).ID,
		cmdCat.ModelFor("claude-code", core.TierFrontier).ID,
	})
	stdin, _ := json.Marshal(map[string]any{
		"hook_event_name": "PreToolUse", "tool_name": "Agent", "session_id": "sess-added-1",
		"tool_input": map[string]any{"prompt": "design the distributed ledger", "model": cmdCat.ModelFor("claude-code", core.TierSmall).ID},
	})
	stdout := captureStdout(func() {
		runHookAdapter(
			"claude-code",
			bytes.NewReader(stdin),
			func(b []byte) (claudecode.Event, error) { var e claudecode.Event; return e, json.Unmarshal(b, &e) },
			func(e claudecode.Event) (any, string, core.Decision) { return claudecode.Handle(e, cmdCat) },
			printAllow,
		)
	})
	var answer struct {
		Hook struct {
			Context string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(stdout), &answer); err != nil || answer.Hook.Context == "" {
		t.Fatalf("the answer carries no note (%v): %q", err, stdout)
	}
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := execwrap.ReadEvents(path)
	if err != nil || len(rows) != 1 {
		t.Fatalf("want one added row, got %d (%v)", len(rows), err)
	}
	r := rows[0]
	if r.Passthrough != execwrap.PassthroughAdded || r.Entry != execwrap.EntryAddedAdvice || r.Harness != "claude-code" {
		t.Errorf("row labels = %q %q %q", r.Passthrough, r.Entry, r.Harness)
	}
	if r.AddedBytes != int64(len(answer.Hook.Context)) {
		t.Errorf("added bytes = %d, want len(note) = %d", r.AddedBytes, len(answer.Hook.Context))
	}
	if r.Session != telemetry.HashSessionID("sess-added-1") {
		t.Errorf("session = %q, want the hashed session id", r.Session)
	}
}
