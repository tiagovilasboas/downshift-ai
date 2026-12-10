// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/antigravity"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/codex"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/cursor"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/kiro"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/kirocrew"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/opencode"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// ctxEvent is the smallest payload the shared runner needs here: a session id.
type ctxEvent struct {
	SessionID string `json:"session_id"`
}

func (e ctxEvent) SessionIdentifier() string { return e.SessionID }

// isolateLedger points every log the hook runner writes at temp dirs.
func isolateLedger(t *testing.T) {
	t.Helper()
	testenv.SetHome(t, t.TempDir())
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "quota.json"))
}

// addedRows reads the exec log rows that are added context.
func addedRows(t *testing.T) []execwrap.Event {
	t.Helper()
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := execwrap.ReadEvents(path)
	var out []execwrap.Event
	for _, r := range rows {
		if r.Passthrough == execwrap.PassthroughAdded {
			out = append(out, r)
		}
	}
	return out
}

// Every channel through which a spawn-time hook answer can carry Downshift's
// text, one case per harness and channel: the shared runner logs the bytes that
// reach the model on that harness (HookContextCaps) as one added row, and
// nothing for a channel that does not reach it.
func TestHookRunnerLogsTextThatReachesTheModel(t *testing.T) {
	nonShell := true
	routed := func(h string) core.Decision { return core.Decision{Harness: h} }
	cases := []struct {
		name      string
		harness   string
		wire      hookWire
		out       any
		decision  core.Decision
		wantEntry string // "" means no added row
		wantBytes func(stdout, stderr string) int
	}{
		{
			name: "claude-code additionalContext advice", harness: "claude-code", wire: printAllow,
			out:       claudecode.Output{HookSpecificOutput: &claudecode.HookSpecificOutput{HookEventName: "PreToolUse", AdditionalContext: "downshift: advice note"}},
			wantEntry: execwrap.EntryAddedAdvice, wantBytes: func(_, _ string) int { return len("downshift: advice note") },
		},
		{
			name: "claude-code systemMessage reaches the user only", harness: "claude-code", wire: printAllow,
			out: claudecode.Output{SystemMessage: "downshift: SIMPLE task → haiku", HookSpecificOutput: &claudecode.HookSpecificOutput{
				HookEventName: "PreToolUse", PermissionDecision: "allow", UpdatedInput: json.RawMessage(`{"model":"haiku","prompt":"x"}`)}},
			decision: routed("claude-code"),
		},
		{
			name: "cursor agent_message on a rewrite", harness: "cursor", wire: cursorWire{rewriteWire: printCursorAllow, nonShell: &nonShell},
			out:       cursor.Output{Permission: "allow", UpdatedInput: json.RawMessage(`{"model":"haiku"}`), AgentMessage: "downshift: SIMPLE task → haiku"},
			decision:  routed("cursor"),
			wantEntry: execwrap.EntryAddedRoute, wantBytes: func(_, _ string) int { return len("downshift: SIMPLE task → haiku") },
		},
		{
			name: "cursor bare allow", harness: "cursor", wire: cursorWire{rewriteWire: printCursorAllow, nonShell: &nonShell},
			out: cursor.Output{Permission: "allow"}, decision: routed("cursor"),
		},
		{
			name: "kirocrew block: all of stderr", harness: "kirocrew", wire: policyWire{},
			out:       kirocrew.Output{Block: true, Message: "downshift: SIMPLE\nRespawn this subagent with model=m (tier small)."},
			decision:  routed("kirocrew"),
			wantEntry: execwrap.EntryAddedRoute, wantBytes: func(_, stderr string) int { return len(stderr) },
		},
		{
			name: "kirocrew allow: stderr is not relayed on exit 0", harness: "kirocrew", wire: policyWire{},
			out: kirocrew.Output{}, decision: routed("kirocrew"),
		},
		{
			name: "codex rewrite: no declared channel", harness: "codex", wire: printAllow,
			out: codex.Output{HookSpecificOutput: &codex.HookSpecificOutput{HookEventName: "PreToolUse", PermissionDecision: "allow",
				PermissionDecisionReason: "not emitted today", UpdatedInput: json.RawMessage(`{"model":"m"}`)}},
			decision: routed("codex"),
		},
		{name: "kiro observe", harness: "kiro", wire: printAllow, out: kiro.Output{}, decision: routed("kiro")},
		{
			name: "antigravity overwrite", harness: "antigravity", wire: rewriteWire(func() {}),
			out: antigravity.Output{Decision: "allow", Overwrite: json.RawMessage(`{"model":"flash"}`)}, decision: routed("antigravity"),
		},
		{
			name: "opencode route reasonCode", harness: "opencode", wire: openCodeWire{},
			out: opencode.Response{V: 1, Action: "route", ReasonCode: "downshift", TTLMs: 15000}, decision: routed("opencode"),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isolateLedger(t)
			var stderr string
			stdout := captureStdout(func() {
				stderr = captureStderr(func() {
					runHookAdapter(tc.harness, strings.NewReader(`{"session_id":"sess-ctx"}`),
						func(b []byte) (ctxEvent, error) { var e ctxEvent; return e, json.Unmarshal(b, &e) },
						func(ctxEvent) (any, string, core.Decision) { return tc.out, "", tc.decision },
						tc.wire)
				})
			})
			rows := addedRows(t)
			if tc.wantEntry == "" {
				if len(rows) != 0 {
					t.Fatalf("want no added row, got %+v", rows)
				}
				return
			}
			if len(rows) != 1 {
				t.Fatalf("want one added row, got %d (stdout %q)", len(rows), stdout)
			}
			r := rows[0]
			want := int64(tc.wantBytes(stdout, stderr))
			if r.Entry != tc.wantEntry || r.Harness != tc.harness || r.AddedBytes != want || want == 0 {
				t.Errorf("row = %s/%s/%d bytes, want %s/%s/%d", r.Entry, r.Harness, r.AddedBytes, tc.wantEntry, tc.harness, want)
			}
			if r.Session != telemetry.HashSessionID("sess-ctx") {
				t.Errorf("session = %q, want the hashed session id", r.Session)
			}
		})
	}
}

// A shell advise is netted once, from its skip row: the row carries every
// byte of the answer that reached the model (KiroCrew: the whole stderr,
// wrapper prefix included; Cursor: the agent_message), and no exec row is
// written for it.
func TestHookRunnerShellAdviseCountedOnce(t *testing.T) {
	cases := []struct {
		harness, payload string
		wantRC           int
		wantBytes        func(stdout, stderr string) int
	}{
		{"kirocrew", `{"tool_name":"shell","tool_input":{"command":"go test ./..."},"session_id":"k1"}`, 2,
			func(_, stderr string) int { return len(stderr) }},
		{"cursor", `{"hook_event_name":"beforeShellExecution","command":"go test ./...","session_id":"c1"}`, 0,
			func(stdout, _ string) int {
				var m map[string]string
				_ = json.Unmarshal([]byte(stdout), &m)
				return len(m["agent_message"])
			}},
	}
	for _, tc := range cases {
		t.Run(tc.harness, func(t *testing.T) {
			withExec(t, true, nil, true)
			isolateLedger(t)
			var rc int
			var stderr string
			stdout := captureStdout(func() {
				stderr = captureStderr(func() { rc = harnessRegistry[tc.harness].Hook(strings.NewReader(tc.payload), cmdCat) })
			})
			if rc != tc.wantRC {
				t.Fatalf("rc = %d, want %d (stderr %q)", rc, tc.wantRC, stderr)
			}
			path, err := execwrap.SkipsPath()
			if err != nil {
				t.Fatal(err)
			}
			skips, err := execwrap.ReadSkips(path)
			if err != nil || len(skips) != 1 || skips[0].Reason != execwrap.SkipAdvised {
				t.Fatalf("want one advised skip row, got %+v (%v)", skips, err)
			}
			if want := tc.wantBytes(stdout, stderr); want == 0 || skips[0].Bytes != want {
				t.Errorf("advised bytes = %d, want %d", skips[0].Bytes, want)
			}
			if rows := addedRows(t); len(rows) != 0 {
				t.Errorf("an advise must not also write an exec added row: %s", fmt.Sprint(rows))
			}
		})
	}
}

// Every harness that can advise a shell wrap declares the channel the advice
// travels on, so its bytes are never logged as zero.
func TestAdvisingHarnessesDeclareAContextChannel(t *testing.T) {
	for _, n := range core.AllHarnessCaps() {
		c := n.Caps
		if c.CanAdviseShellWrap && len(c.HookModelFields) == 0 && !c.HookStderrOnBlock {
			t.Errorf("%s advises shell wraps but declares no HookContextCaps channel", n.Harness)
		}
	}
}
