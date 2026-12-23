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

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
)

func TestRunPanelClaudeCode(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("CODEX_THREAD_ID", "another-harness")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	sub := filepath.Join(cfg, "projects", "p", "cc-1", "subagents")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	line := `{"type":"assistant","isSidechain":true,"timestamp":"` + time.Now().UTC().Format(time.RFC3339Nano) +
		`","message":{"model":"claude-test-1","stop_reason":"end_turn"}}`
	for path, body := range map[string]string{
		filepath.Join(cfg, "projects", "p", "cc-1.jsonl"): "not json\n",
		filepath.Join(sub, "agent-ok.jsonl"):              line + "\n{\"type\":",
		filepath.Join(sub, "agent-ok.meta.json"):          `{"agentType":"reviewer"}`,
		filepath.Join(sub, "agent-bad.jsonl"):             "\x00garbage\n",
		filepath.Join(sub, "agent-bad.meta.json"):         "[",
	} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) string {
		var out, errBuf bytes.Buffer
		if code := runPanel(append([]string{"--harness=claude-code"}, args...), strings.NewReader(""), &out, &errBuf); code != 0 {
			t.Fatalf("%v exited %d: %s", args, code, errBuf.String())
		}
		return out.String()
	}
	view := func(args ...string) (v agentpanel.View) {
		if err := json.Unmarshal([]byte(run(args...)), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	for name, args := range map[string][]string{"latest": {"--json"}, "named": {"--json", "--session=cc-1"}} {
		if v := view(args...); v.Agents.Counts.Total != 1 { // the garbage file is no agent
			t.Errorf("%s: counts = %+v", name, v.Agents.Counts)
		}
	}
	t.Setenv("CLAUDE_CODE_SESSION_ID", "no-such-session")
	if v := view("--json"); v.Agents.Counts.Total != 0 {
		t.Errorf("env session: counts = %+v", v.Agents.Counts)
	}
	if got := run("--once", "--all", "--session=cc-1"); !strings.Contains(got, "reviewer") {
		t.Errorf("--once = %q", got)
	}
	if got := run("--once", "--session=unknown"); got == "" || strings.Contains(got, "reviewer") {
		t.Errorf("unknown session = %q", got)
	}
}

func TestRunPanelRefusesUnknownHarness(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := runPanel([]string{"--harness=cursor"}, strings.NewReader(""), &out, &errBuf)
	if code != 2 || !strings.Contains(errBuf.String(), "antigravity, claude-code, codex") {
		t.Fatalf("code=%d stderr=%q", code, errBuf.String())
	}
}
