// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// writeCodexPlan is a conversation whose only content is a one-step plan. Its
// id is a UUIDv7, whose first 48 bits are when it was created.
func writeCodexPlan(t *testing.T, home, step string, at time.Time) (id string) {
	t.Helper()
	ms := fmt.Sprintf("%012x", at.UnixMilli())
	id = ms[:8] + "-" + ms[8:] + "-7000-8000-00000000000a"
	dir := filepath.Join(home, "sessions", at.Format("2006"), at.Format("01"), at.Format("02"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	plan, _ := json.Marshal(map[string]any{"plan": []any{map[string]any{"step": step, "status": "in_progress"}}})
	var body bytes.Buffer
	for _, r := range []map[string]any{
		{"type": "session_meta", "payload": map[string]any{"id": id, "session_id": id, "source": "vscode"}},
		{"type": "response_item", "payload": map[string]any{"type": "function_call", "name": "update_plan", "arguments": string(plan)}},
	} {
		r["timestamp"] = at.UTC().Format(time.RFC3339)
		raw, _ := json.Marshal(r)
		body.Write(append(raw, '\n'))
	}
	path := filepath.Join(dir, "rollout-"+at.Format("2006-01-02T15-04-05")+"-"+id+".jsonl")
	if err := os.WriteFile(path, body.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
	return id
}

// The tab shows the conversation it is open in, not the latest one.
func TestMcpPanelTabShowsItsOwnConversation(t *testing.T) {
	panelBinaryEnv(t, "v1.0.0")
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	oldThread := writeCodexPlan(t, home, "older work", time.Now().Add(-time.Hour))
	newThread := writeCodexPlan(t, home, "newer work", time.Now().Add(-time.Minute))

	s := startMcp(t, t.TempDir())
	view := func(thread string) agentpanel.View {
		t.Helper()
		id := ""
		if thread != "" {
			id = `"threadId":"` + thread + `",`
		}
		msg := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"panel","arguments":{},"_meta":{` + id +
			`"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"codex-mcp-client","version":"1"},` +
			`"io.modelcontextprotocol/clientCapabilities":{"extensions":{"io.modelcontextprotocol/ui":{}}}}}}`
		if _, err := io.WriteString(s.in, msg+"\n"); err != nil {
			t.Fatal(err)
		}
		select {
		case m := <-s.lines:
			raw, _ := json.Marshal(m)
			var r struct {
				Result struct {
					StructuredContent struct{ View *agentpanel.View }
				}
			}
			if err := json.Unmarshal(raw, &r); err != nil || r.Result.StructuredContent.View == nil {
				t.Fatalf("no view in %s (%v)", raw, err)
			}
			return *r.Result.StructuredContent.View
		case <-time.After(mcpWait):
			t.Fatal("no answer from the server")
		}
		return agentpanel.View{}
	}
	for thread, want := range map[string]string{oldThread: "older work", newThread: "newer work"} {
		// the list, not the current task: an hour-old step is stale by now
		if got := view(thread).Tasks.Items; len(got) != 1 || !strings.Contains(got[0].Label, want) {
			t.Errorf("thread %q shows %v, want %q", thread, got, want)
		}
	}
	none := view("")
	if none.Tasks.Now != nil || none.Status != "unavailable" || none.Notice == nil || !strings.Contains(*none.Notice, "no conversation yet") {
		t.Errorf("without a thread: status %q, notice %v, task %v", none.Status, none.Notice, none.Tasks.Now)
	}
}

// A harness that declares a tab must be one the server can recognise and the
// panel can read; no other client gets it.
func TestTabHarnesses(t *testing.T) {
	tabs := 0
	for _, h := range core.AllHarnessCaps() {
		for _, client := range h.Caps.MCPClientNames {
			if got := tabHarness(client); (got != "") != (h.Caps.MCPTab != "") {
				t.Errorf("client %q: tab harness %q, MCPTab %q", client, got, h.Caps.MCPTab)
			}
		}
		if h.Caps.MCPTab != "" {
			tabs++
			if len(h.Caps.MCPClientNames) == 0 {
				t.Errorf("%s declares a tab and no client name", h.Harness)
			}
		}
	}
	if tabs == 0 {
		t.Error("no harness declares a tab")
	}
	if got := tabHarness("somebody"); got != "" {
		t.Errorf("unknown client got the tab of %q", got)
	}
}

func TestSetupSaysWhereTheTabIs(t *testing.T) {
	target := func(name string) []setup.Target { return []setup.Target{{Name: name}} }
	for _, c := range []struct {
		name    string
		mcp     bool
		targets []setup.Target
		want    bool
	}{
		{"registered", true, target("codex"), true},
		{"without the MCP server", false, target("codex"), false},
		{"a harness without tabs", true, target("claude-code"), false},
	} {
		var out bytes.Buffer
		announceTab(setup.Options{Mcp: c.mcp, Out: &out}, c.targets)
		if got := strings.Contains(out.String(), "pick Downshift"); got != c.want {
			t.Errorf("%s: %q", c.name, out.String())
		}
	}
}

// Agent and task names come from a conversation, so the page never parses
// them as HTML, and it loads nothing from the network.
func TestPanelTabPageIsSelfContained(t *testing.T) {
	for _, bad := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval(", "http://", "https://", `src="`, "<link"} {
		// the drawings' XML namespace is a name, not an address that is loaded
		if strings.Contains(strings.ReplaceAll(panelTabHTML, "http://www.w3.org/2000/svg", ""), bad) {
			t.Errorf("the page has %q", bad)
		}
	}
}

func TestBinaryNoticeInATabNamesTheApp(t *testing.T) {
	c := binaryChange{Replaced: true, Version: "v2.0.0"}
	for _, lang := range []string{"en", "pt"} {
		tab, pane := c.notice(agentpanel.Speaker{Lang: lang}, "v1.0.0", true), c.notice(agentpanel.Speaker{Lang: lang}, "v1.0.0", false)
		if tab == pane || !strings.Contains(tab, "v2.0.0") || !strings.Contains(tab, "app") {
			t.Errorf("%s: tab %q, pane %q", lang, tab, pane)
		}
	}
}
