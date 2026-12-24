// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
)

// A cut result names `downshift retrieve`. NoRetrieve tells the shared policy
// that the agent which made the call has no tool to run it.
func TestParseToolOutput_NoRetrieve(t *testing.T) {
	cases := []struct {
		name       string
		agentType  string
		definition string // frontmatter lines of <cwd>/.claude/agents/<agentType>.md, "" for no file
		tool       string // "" means WebFetch
		want       bool
	}{
		{name: "main session"},
		{name: "built-in web-fetch has only WebFetch", agentType: "web-fetch", want: true},
		{name: "a definition named web-fetch replaces the built-in", agentType: "web-fetch", definition: "tools: WebFetch, Bash"},
		{name: "built-in with every tool", agentType: "general-purpose"},
		{name: "unknown type keeps the cut", agentType: "not-defined-anywhere"},
		{name: "definition without tools inherits the shell", agentType: "reader", definition: "model: haiku"},
		{name: "tools without a shell", agentType: "reader", definition: "tools: Read, WebFetch", want: true},
		{name: "tools with a shell", agentType: "reader", definition: "tools: WebFetch, Bash"},
		{name: "tools with a limited shell", agentType: "reader", definition: "tools: WebFetch, Bash(downshift *)"},
		{name: "tools with the retrieve MCP tool", agentType: "reader", definition: "tools: WebFetch, mcp__downshift__retrieve"},
		{name: "tools with the whole downshift server", agentType: "reader", definition: "tools: WebFetch, mcp__plugin_downshift_downshift__*"},
		{name: "tools with another downshift tool only", agentType: "reader", definition: "tools: WebFetch, mcp__downshift__status", want: true},
		{name: "every tool by wildcard", agentType: "reader", definition: "tools: \"*\""},
		{name: "inline list without a shell", agentType: "reader", definition: "tools: [\"Read\", 'WebFetch']", want: true},
		{name: "inline list with a shell", agentType: "reader", definition: "tools: [\"WebFetch\", \"Bash\"]"},
		{name: "block list without a shell", agentType: "reader", definition: "tools:\n  - Read\n  - WebFetch\nmodel: haiku", want: true},
		{name: "block list with a shell", agentType: "reader", definition: "tools:\n- WebFetch\n- Bash"},
		{name: "shell disallowed", agentType: "reader", definition: "disallowedTools: Write, Bash", want: true},
		{name: "shell listed and disallowed", agentType: "reader", definition: "tools: WebFetch, Bash\ndisallowedTools: Bash", want: true},
		{name: "another tool disallowed", agentType: "reader", definition: "disallowedTools: Write, Edit"},
		{name: "mcp result, tools without a shell", agentType: "reader", definition: "tools: mcp__jira__search", tool: "mcp__jira__search", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
			cwd := t.TempDir()
			if tc.definition != "" {
				dir := filepath.Join(cwd, ".claude", "agents")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				body := "---\nname: " + tc.agentType + "\n" + tc.definition + "\n---\nBody.\n"
				if err := os.WriteFile(filepath.Join(dir, tc.agentType+".md"), []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			tool := tc.tool
			if tool == "" {
				tool = "WebFetch"
			}
			payload := map[string]any{
				"hook_event_name": "PostToolUse", "session_id": "s", "cwd": cwd, "tool_name": tool,
				"tool_input": map[string]any{}, "tool_response": map[string]any{"result": strings.Repeat("page\n", 10)},
			}
			if tc.agentType != "" {
				payload["agent_id"], payload["agent_type"] = "agent-1", tc.agentType
			}
			raw, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			out, ok := claudecode.ParseToolOutput(raw)
			if !ok {
				t.Fatal("payload not read")
			}
			if out.NoRetrieve != tc.want {
				t.Errorf("NoRetrieve = %v, want %v", out.NoRetrieve, tc.want)
			}
		})
	}
}
