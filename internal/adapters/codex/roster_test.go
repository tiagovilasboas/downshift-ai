// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
)

const (
	rootID  = "01a279f9-d643-7ee1-827e-f9c255eea5d1"
	leadID  = "01a279fa-0000-7000-8000-000000000001"
	costID  = "01a279fa-0000-7000-8000-000000000002"
	otherID = "01a279f8-0000-7000-8000-000000000009"
)

var rosterNow = time.Date(2026, 12, 15, 14, 30, 0, 0, time.UTC)

func record(t *testing.T, ts, typ string, payload map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"timestamp": ts, "type": typ, "payload": payload})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw) + "\n"
}

func writeRollout(t *testing.T, home, id string, lines ...string) string {
	t.Helper()
	dir := filepath.Join(home, "sessions", "2026", "12", "15")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "rollout-2026-12-15T10-52-26-"+id+".jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "")), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func meta(id, parent, path, role string, depth int) map[string]any {
	m := map[string]any{"id": id, "session_id": rootID, "timestamp": "2026-12-15T14:00:00Z", "source": "vscode"}
	if parent != "" {
		m["parent_thread_id"], m["thread_source"], m["agent_path"], m["agent_role"] = parent, "subagent", path, role
		m["source"] = map[string]any{"subagent": map[string]any{"thread_spawn": map[string]any{"depth": depth}}}
	}
	return m
}

func event(t *testing.T, ts, kind string) string {
	return record(t, ts, "event_msg", map[string]any{"type": kind, "turn_id": "t"})
}

func fixture(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	steps := `{"plan":[{"step":"Read the code","status":"completed"},{"step":"Fix\u001b[31m it` +
		strings.Repeat("x", 100) + `","status":"in_progress"},{"step":"Ship","status":"pending"},{"step":"Odd","status":"weird"}]}`
	writeRollout(t, home, rootID,
		record(t, "2026-12-15T14:00:00Z", "session_meta", meta(rootID, "", "", "", 0)),
		record(t, "2026-12-15T14:00:01Z", "turn_context", map[string]any{"model": "gpt-root", "effort": "high"}),
		record(t, "2026-12-15T14:00:02Z", "response_item", map[string]any{"type": "function_call", "name": "update_plan", "arguments": `{"plan":[{"step":"old","status":"pending"}]}`}),
		record(t, "2026-12-15T14:00:03Z", "response_item", map[string]any{"type": "function_call", "name": "update_plan", "arguments": steps}),
		record(t, "2026-12-15T14:00:04Z", "response_item", map[string]any{"type": "message", "content": "PRIVATE " + strings.Repeat("y", maxLineScan)}))
	writeRollout(t, home, leadID,
		record(t, "2026-12-15T14:01:00Z", "session_meta", meta(leadID, rootID, "/root/lead", "staff", 1)),
		record(t, "2026-12-15T14:01:00Z", "turn_context", map[string]any{"model": "gpt-lead", "effort": "medium"}),
		event(t, "2026-12-15T14:01:00Z", "task_started"),
		event(t, "2026-12-15T14:03:00Z", "task_complete"))
	writeRollout(t, home, costID,
		record(t, "2026-12-15T14:02:00Z", "session_meta", meta(costID, leadID, "/root/lead/cost", "backend", 2)),
		event(t, "2026-12-15T14:02:00Z", "task_started"),
		event(t, "2026-12-15T14:02:30Z", "turn_aborted"))
	return home
}

func TestReadRosterBuildsTheTreeAndPlan(t *testing.T) {
	fixture(t)
	r, ok := ReadRoster(rootID, rosterNow)
	if !ok {
		t.Fatal("roster not read")
	}
	if r.RootModel != "gpt-root" || r.RootEffort != "high" {
		t.Errorf("root = %s/%s", r.RootModel, r.RootEffort)
	}
	if len(r.Agents) != 2 {
		t.Fatalf("agents = %+v", r.Agents)
	}
	lead, cost := r.Agents[0], r.Agents[1]
	if lead.Task != "lead" || lead.Role != "staff" || lead.Depth != 1 || lead.Status != agentpanel.Completed ||
		lead.Model != "gpt-lead" || lead.Ended.Sub(lead.Started) != 2*time.Minute {
		t.Errorf("lead = %+v", lead)
	}
	if cost.Task != "cost" || cost.Depth != 2 || cost.Status != "interrupted" {
		t.Errorf("cost = %+v", cost)
	}
	if len(r.Tasks) != 3 || r.Tasks[0].Status != agentpanel.Completed || r.Tasks[1].Status != agentpanel.Running {
		t.Fatalf("plan = %+v", r.Tasks)
	}
	if label := r.Tasks[1].Label; len([]rune(label)) != 80 || strings.ContainsRune(label, 0x1b) {
		t.Errorf("plan label not cleaned: %q", label)
	}
	raw, _ := json.Marshal(r)
	if strings.Contains(string(raw), "PRIVATE") {
		t.Error("message text reached the roster")
	}
}

// A conversation resumed after the first week still shows the agents it starts.
func TestReadRosterFindsAgentsOfAResumedConversation(t *testing.T) {
	home := fixture(t)
	resumed := rosterNow.AddDate(0, 0, 12)
	ts := resumed.Format(time.RFC3339)
	root := filepath.Join(home, "sessions", "2026", "12", "15", "rollout-2026-12-15T10-52-26-"+rootID+".jsonl")
	f, err := os.OpenFile(root, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString(event(t, ts, "task_started"))
	_ = f.Close()
	dir := filepath.Join(home, "sessions", filepath.FromSlash(resumed.Local().Format(dayFolder)))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	late := "01a279fa-0000-7000-8000-000000000003"
	body := record(t, ts, "session_meta", meta(late, rootID, "/root/late", "staff", 1)) + event(t, ts, "task_started")
	if err := os.WriteFile(filepath.Join(dir, "rollout-2026-12-27T14-30-00-"+late+".jsonl"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	r, ok := ReadRoster(rootID, resumed.Add(time.Minute))
	if !ok || len(r.Agents) != 3 {
		t.Fatalf("ok %v, agents = %+v", ok, r.Agents)
	}
	if last := r.Agents[2]; last.Task != "late" || last.Status != agentpanel.Running {
		t.Errorf("late agent = %+v", last)
	}
}

func TestLatestConversationSkipsSubagents(t *testing.T) {
	home := fixture(t)
	later := rosterNow.Add(-time.Minute)
	_ = os.Chtimes(writeRollout(t, home, otherID, record(t, "2026-12-15T13:00:00Z", "session_meta", meta(otherID, "", "", "", 0))), later.Add(-time.Hour), later.Add(-time.Hour))
	for _, id := range []string{leadID, costID} {
		_ = os.Chtimes(filepath.Join(home, "sessions", "2026", "12", "15", "rollout-2026-12-15T10-52-26-"+id+".jsonl"), later, later)
	}
	if got := LatestConversation(rosterNow); got != rootID {
		t.Errorf("latest = %q, want the newest top-level thread", got)
	}
	t.Setenv("CODEX_HOME", t.TempDir())
	if got := LatestConversation(rosterNow); got != "" {
		t.Errorf("no sessions: latest = %q", got)
	}
}

func TestScanReadsOnlyWhatWasAppended(t *testing.T) {
	home := fixture(t)
	path := filepath.Join(home, "sessions", "2026", "12", "15", "rollout-2026-12-15T10-52-26-"+leadID+".jsonl")
	if s := scan(path); s.status != agentpanel.Completed {
		t.Fatalf("status = %s", s.status)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString(event(t, "2026-12-15T14:05:00Z", "task_started") + `{"timestamp":"2026-12-15T14:05:01Z","type":"event_msg","payload":{"type":"task_compl`)
	_ = f.Close()
	s := scan(path)
	if s.status != agentpanel.Running || !s.finish.IsZero() {
		t.Errorf("after a new turn: %+v", s)
	}
	if ReadRosterUnknown := func() bool { _, ok := ReadRoster("not-a-thread", rosterNow); return ok }; ReadRosterUnknown() {
		t.Error("a malformed id must not read")
	}
}

// A step keeps the time it last changed, so a plan repeated unchanged does not
// make a silent step look busy.
func TestPlanStepsKeepTheirLastChange(t *testing.T) {
	first, second := time.Unix(100, 0), time.Unix(200, 0)
	plan := func(b string) []agentpanel.Task {
		return []agentpanel.Task{{Label: "a", Status: agentpanel.Running}, {Label: "b", Status: b}}
	}
	got := stampTouched(stampTouched(nil, plan(agentpanel.Pending), first), plan(agentpanel.Running), second)
	if !got[0].Touched.Equal(first) || !got[1].Touched.Equal(second) {
		t.Errorf("touched = %v, %v; want %v, %v", got[0].Touched, got[1].Touched, first, second)
	}
}
