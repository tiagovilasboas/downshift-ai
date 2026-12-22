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

func TestRunPanelAntigravityIgnoresCodexEnvAndReadsBrain(t *testing.T) {
	brain := t.TempDir()
	t.Setenv("DOWNSHIFT_ANTIGRAVITY_BRAIN_DIR", brain)
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	t.Setenv("CODEX_THREAD_ID", "codex-thread-should-not-leak")
	t.Setenv("CODEX_SESSION_ID", "codex-session-should-not-leak")

	t.Setenv("DOWNSHIFT_CONTEXT_PEAK_THRESHOLD", "1000")

	now := time.Now().UTC()
	writeAG := func(id string, mod time.Time, body string) {
		dir := filepath.Join(brain, id, ".system_generated", "logs")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, "transcript.jsonl")
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mod, mod); err != nil {
			t.Fatal(err)
		}
	}

	parentLine, _ := json.Marshal(map[string]any{
		"type":       "GENERIC",
		"created_at": now.Add(-10 * time.Second).Format(time.RFC3339),
		"content":    "Created the following subagent:\n{\"conversationId\":\"ag-child\"}\n",
	})
	rootResp, _ := json.Marshal(map[string]any{
		"type":       "PLANNER_RESPONSE",
		"created_at": now.Add(-5 * time.Second).Format(time.RFC3339),
		"model":      "ag-root-model",
	})
	childResp, _ := json.Marshal(map[string]any{
		"type":              "PLANNER_RESPONSE",
		"created_at":        now.Add(-4 * time.Second).Format(time.RFC3339),
		"model":             "ag-child-model",
		"input_tokens":      1200,
		"cache_read_tokens": 800,
	})

	writeAG("ag-root", now.Add(-5*time.Second), string(parentLine)+"\n"+string(rootResp)+"\n")
	writeAG("ag-child", now.Add(-4*time.Second), string(childResp)+"\n")

	var out, errBuf bytes.Buffer
	code := runPanel([]string{"--harness", "antigravity", "--json", "--once"}, bytes.NewReader(nil), &out, &errBuf)
	if code != 0 {
		t.Fatalf("runPanel exited %d: %s", code, errBuf.String())
	}
	var view agentpanel.View
	if err := json.Unmarshal(out.Bytes(), &view); err != nil {
		t.Fatalf("unmarshal view: %v\nraw: %s", err, out.String())
	}
	if view.Agents.Root.Model != "ag-root-model" {
		t.Errorf("Root.Model = %q, want %q", view.Agents.Root.Model, "ag-root-model")
	}
	if view.Agents.Counts.Total != 1 || view.Agents.Counts.Active != 1 {
		t.Errorf("Counts = %+v, want total=1 active=1", view.Agents.Counts)
	}
	// The child's context is past the threshold the panel was given.
	if len(view.Agents.All) != 1 || !view.Agents.All[0].OverContext {
		t.Errorf("All = %+v, want the child marked over_context", view.Agents.All)
	}
}

func TestRunPanelUnexpectedArg(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := runPanel([]string{"antigravity", "--once"}, bytes.NewReader(nil), &out, &errBuf)
	if code != 2 || out.Len() != 0 || !strings.Contains(errBuf.String(), `downshift panel: unexpected argument "antigravity" (use --harness=antigravity)`) {
		t.Fatalf("code=%d out=%q stderr=%q", code, out.String(), errBuf.String())
	}
}
