// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
)

var rosterNow = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func rosterHome(t *testing.T) string {
	t.Helper()
	cfg := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	return filepath.Join(cfg, "projects", "proj")
}

func rosterFile(t *testing.T, path string, mod time.Time, lines ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func at(d time.Duration) string { return rosterNow.Add(d).Format(time.RFC3339Nano) }

func turn(d time.Duration, stop string, apiError bool) string {
	errField := ""
	if apiError {
		errField = `"isApiErrorMessage":true,`
	}
	return `{"type":"assistant","isSidechain":true,` + errField + `"effort":"high","timestamp":"` + at(d) +
		`","message":{"model":"claude-test-1","stop_reason":"` + stop +
		`","usage":{"input_tokens":10,"cache_read_input_tokens":100,"cache_creation_input_tokens":5,"output_tokens":1}}}`
}

func userTurn(d time.Duration, text string) string {
	return `{"type":"user","isSidechain":true,"timestamp":"` + at(d) + `","message":{"content":[{"type":"text","text":"` + text + `"}]}}`
}

func TestReadRosterAgentStates(t *testing.T) {
	for _, tc := range []struct {
		name, meta string
		lines      []string
		want       string
	}{
		{"finished flag", `{"finished":true}`, []string{userTurn(-time.Hour, "go")}, agentpanel.Completed},
		{"end turn", `{}`, []string{turn(-time.Hour, "end_turn", false)}, agentpanel.Completed},
		{"mid tool", `{}`, []string{turn(-time.Hour, "tool_use", false)}, agentpanel.Running},
		{"api error", `{}`, []string{turn(-time.Hour, "stop_sequence", true)}, agentpanel.Failed},
		{"stopped", `{"stoppedByUser":true,"finished":true}`, []string{userTurn(-time.Hour, "go")}, agentpanel.Cancelled},
		{"interrupted", `{}`, []string{userTurn(-time.Hour, "[Request interrupted by user]")}, agentpanel.Cancelled},
		{"resumed after finish", `{"finished":true}`, []string{userTurn(time.Second, "again")}, agentpanel.Running},
		{"partial last line", `{}`, []string{turn(-time.Hour, "end_turn", false), `{"type":"assist`}, agentpanel.Completed},
		{"long line skipped", `{}`, []string{turn(-time.Hour, "end_turn", false), strings.Repeat("x", maxRosterLine+10)}, agentpanel.Completed},
		{"broken meta", `{`, []string{turn(-time.Hour, "tool_use", false)}, agentpanel.Running},
	} {
		t.Run(tc.name, func(t *testing.T) {
			proj := rosterHome(t)
			rosterFile(t, filepath.Join(proj, "s1.jsonl"), rosterNow, `{}`)
			base := filepath.Join(proj, "s1", "subagents", "agent-a1")
			rosterFile(t, base+".jsonl", rosterNow.Add(-time.Hour), tc.lines...)
			// The meta file is written at rosterNow - 30 min.
			rosterFile(t, base+".meta.json", rosterNow.Add(-30*time.Minute), tc.meta)
			r, ok := ReadRoster("s1", rosterNow)
			if !ok || len(r.Agents) != 1 {
				t.Fatalf("ok=%v agents=%+v", ok, r.Agents)
			}
			if got := r.Agents[0].Status; got != tc.want {
				t.Fatalf("status = %q, want %q", got, tc.want)
			}
			// An agent silent for an hour is never counted as active.
			if got := agentpanel.Sweep(r.Agents, rosterNow)[0].Status; got == agentpanel.Running {
				t.Fatalf("still active after an hour of silence")
			}
		})
	}
}

func TestReadRosterTreeAndFigures(t *testing.T) {
	proj := rosterHome(t)
	rosterFile(t, filepath.Join(proj, "s1.jsonl"), rosterNow,
		`{"type":"assistant","message":{"model":"claude-root-1"},"effort":"low"}`,
		turn(0, "tool_use", false)) // a sidechain record is not the orchestrator's
	sub := filepath.Join(proj, "s1", "subagents")
	put := func(dir, id string, start time.Duration, meta string) {
		rosterFile(t, filepath.Join(dir, "agent-"+id+".jsonl"), rosterNow, turn(start, "end_turn", false))
		rosterFile(t, filepath.Join(dir, "agent-"+id+".meta.json"), rosterNow, meta)
	}
	put(sub, "late", -time.Minute, `{"agentType":"reviewer","description":"short name","spawnDepth":1}`)
	put(filepath.Join(sub, "workflows", "wf_1"), "early", -time.Hour, `{"spawnDepth":1}`)
	put(sub, "child", -2*time.Minute, `{"spawnDepth":2,"parentAgentId":"early"}`)
	rosterFile(t, filepath.Join(sub, "workflows", "wf_1", "journal.jsonl"), rosterNow, `{}`)

	r, ok := ReadRoster("s1", rosterNow)
	if !ok || r.RootModel != "claude-root-1" || r.RootEffort != "low" || len(r.Tasks) != 0 {
		t.Fatalf("root = %+v ok=%v", r, ok)
	}
	var ids []string
	for _, a := range r.Agents {
		ids = append(ids, a.ID)
	}
	if strings.Join(ids, ",") != "early,child,late" {
		t.Fatalf("order = %v", ids)
	}
	last := r.Agents[2]
	if last.Role != "reviewer" || last.Task != "short name" || last.Model != "claude-test-1" ||
		last.Effort != "high" || last.PeakContext != 115 || last.Parent != "s1" {
		t.Fatalf("agent = %+v", last)
	}
}

func TestReadRosterRefusesUnknownAndSymlinks(t *testing.T) {
	proj := rosterHome(t)
	for _, id := range []string{"", "missing", "../x", "a/b"} {
		if _, ok := ReadRoster(id, rosterNow); ok {
			t.Errorf("ReadRoster(%q) succeeded", id)
		}
	}
	if runtime.GOOS == "windows" {
		return // symlinks need a privilege there
	}
	outside := t.TempDir()
	rosterFile(t, filepath.Join(outside, "agent-x.jsonl"), rosterNow, turn(0, "end_turn", false))
	rosterFile(t, filepath.Join(proj, "s1.jsonl"), rosterNow, `{}`)
	if err := os.MkdirAll(filepath.Join(proj, "s1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(proj, "s1", "subagents")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "agent-x.jsonl"), filepath.Join(proj, "linked.jsonl")); err != nil {
		t.Fatal(err)
	}
	if r, ok := ReadRoster("s1", rosterNow); !ok || len(r.Agents) != 0 {
		t.Fatalf("followed a symlinked folder: %+v", r.Agents)
	}
	if _, ok := ReadRoster("linked", rosterNow); ok {
		t.Fatal("followed a symlinked transcript")
	}
}

func TestLatestConversation(t *testing.T) {
	proj := rosterHome(t)
	if got := LatestConversation(rosterNow); got != "" {
		t.Fatalf("empty = %q", got)
	}
	rosterFile(t, filepath.Join(proj, "old.jsonl"), rosterNow.Add(-96*time.Hour), `{}`)
	rosterFile(t, filepath.Join(proj, "first.jsonl"), rosterNow.Add(-time.Hour), `{}`)
	rosterFile(t, filepath.Join(proj, "second.jsonl"), rosterNow.Add(-time.Minute), `{}`)
	rosterFile(t, filepath.Join(proj, "second", "subagents", "agent-z.jsonl"), rosterNow, `{}`)
	if got := LatestConversation(rosterNow); got != "second" {
		t.Fatalf("latest = %q", got)
	}
}
