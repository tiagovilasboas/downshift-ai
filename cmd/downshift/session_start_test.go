// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
	"github.com/tiagovilasboas/downshift-ai/internal/workers"
)

func sessionStartRows(t *testing.T) []execwrap.Event {
	t.Helper()
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := execwrap.ReadEvents(path)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// The SessionStart payload carries the session id: the added row gets its hash,
// so a session-scoped report nets the line Downshift put in that session.
func TestSessionStartRowCarriesTheHashedSession(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	var out bytes.Buffer
	in := strings.NewReader(`{"hook_event_name":"SessionStart","session_id":"sess-start-1","source":"startup"}`)
	if code := runClaudeCodeSessionStart(in, &out); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	rows := sessionStartRows(t)
	if len(rows) != 1 || rows[0].Entry != execwrap.EntryAddedSessionStart {
		t.Fatalf("want one session-start row, got %+v", rows)
	}
	hash := telemetry.HashSessionID("sess-start-1")
	if rows[0].Session != hash {
		t.Fatalf("session = %q, want the hashed id", rows[0].Session)
	}
	own := accounting.Compute(nil, rows, accounting.Scope{Kind: accounting.ScopeSession, SessionHash: hash})
	if own.Compactor.AddedBytes != int64(len(sessionLineFor("claude-code"))) {
		t.Errorf("session-scoped added bytes = %d, want %d", own.Compactor.AddedBytes, len(sessionLineFor("claude-code")))
	}
	other := accounting.Compute(nil, rows, accounting.Scope{Kind: accounting.ScopeSession, SessionHash: telemetry.HashSessionID("another")})
	if other.Compactor.AddedBytes != 0 {
		t.Errorf("another session netted %d added bytes", other.Compactor.AddedBytes)
	}
}

// A harness that sends no payload, or one without a session id, keeps the
// session empty, and the hook still answers.
func TestSessionStartWithoutSessionKeepsItEmpty(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "no id": `{"source":"startup"}`, "not json": "nope"} {
		t.Run(name, func(t *testing.T) {
			testenv.SetHome(t, t.TempDir())
			t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
			t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
			var out bytes.Buffer
			if code := runSessionStart(strings.NewReader(in), &out, "codex"); code != 0 || out.Len() == 0 {
				t.Fatalf("exit %d, output %q", code, out.String())
			}
			rows := sessionStartRows(t)
			if len(rows) != 1 || rows[0].Session != "" || rows[0].Harness != "codex" {
				t.Fatalf("rows = %+v", rows)
			}
		})
	}
}

// The session-start hook must answer with one JSON object Claude Code reads as
// additional context, and that context must name the tools and the hint.
func TestSessionStartAnswersWithContextAndTheToolsToCall(t *testing.T) {
	var out bytes.Buffer
	if code := runClaudeCodeSessionStart(nil, &out); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	var got struct {
		HookSpecificOutput struct {
			HookEventName     string `json:"hookEventName"`
			AdditionalContext string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out.String())
	}
	if got.HookSpecificOutput.HookEventName != "SessionStart" {
		t.Errorf("event = %q", got.HookSpecificOutput.HookEventName)
	}
	ctx := got.HookSpecificOutput.AdditionalContext
	for _, want := range []string{"Downshift is installed", "by tier", "never by model name", "[tier=small]"} {
		if !strings.Contains(ctx, want) {
			t.Errorf("context lacks %q: %s", want, ctx)
		}
	}
	// The [tier=small] hint works through the hooks alone, so it stays here for
	// sessions without the MCP server; the full spawn rules live in the MCP
	// instructions, and repeating them here costs tokens in every session. The
	// line on ask and write has its own cap, for the same reason.
	if strings.Contains(ctx, "providers first") || len(sessionStartContext) > 300 || len(oneCallContext) > 400 {
		t.Errorf("context repeats the instructions or is too long (%d bytes, cap 300; %d, cap 400): %s", len(sessionStartContext), len(oneCallContext), ctx)
	}
}

// With the agent-trigger block installed in the harness's instructions file,
// session start also logs its size once as fixed context for that session.
func TestSessionStartLogsTheInstalledSteeringOnce(t *testing.T) {
	home := t.TempDir()
	testenv.SetHome(t, home)
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	block := setup.AgentsBlockBegin + "\n" + setup.AgentTriggers + "\n" + setup.AgentsBlockEnd
	path := filepath.Join(home, ".claude", "CLAUDE.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# mine\n"+block+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	in := strings.NewReader(`{"hook_event_name":"SessionStart","session_id":"sess-fixed","source":"startup"}`)
	if code := runClaudeCodeSessionStart(in, io.Discard); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	var fixed []execwrap.Event
	for _, r := range sessionStartRows(t) {
		if r.Entry == execwrap.EntryAddedFixedContext {
			fixed = append(fixed, r)
		}
	}
	if len(fixed) != 1 || fixed[0].AddedBytes != int64(len(block)) || fixed[0].Session != telemetry.HashSessionID("sess-fixed") {
		t.Fatalf("want one fixed-context row of %d bytes in the session, got %+v", len(block), fixed)
	}
}

func sessionLineFor(harness string) string {
	caps, _ := core.CapsFor(harness)
	return sessionStartLine(caps)
}

// The lead must learn of ask and write without loading a skill, on every
// harness that can run them and on no other.
func TestSessionStartNamesTheSmallCallsOnlyWhereTheyRun(t *testing.T) {
	t.Setenv(workers.WorkerMarkerEnv, "")
	named := 0
	for _, n := range core.AllHarnessCaps() {
		line := sessionStartLine(n.Caps)
		has := strings.Contains(line, "downshift ask --question") && strings.Contains(line, "downshift write --task") && strings.Contains(line, "Without being asked")
		if can := workers.CanAsk(n.Caps.WorkerAgent); has != can {
			t.Errorf("%s: names the calls = %v, can run them = %v", n.Harness, has, can)
		}
		if has {
			named++
		}
	}
	if named == 0 {
		t.Error("no harness names the calls")
	}
	t.Setenv(workers.WorkerMarkerEnv, "1")
	if line := sessionLineFor("claude-code"); line != sessionStartContext {
		t.Errorf("a worker is told to start calls it cannot start: %q", line)
	}
}
