// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

var fcToolUse = []byte(`"tool_use"`)

// fcToolDef translates one tool definition into name and length. Nothing of
// the definition text is kept.
func fcToolDef(name string, deferred bool, chars int) fixedcontext.ToolDef {
	kind, _ := fcToolOwner(name)
	return fixedcontext.ToolDef{Name: name, Deferred: deferred, MCP: strings.HasPrefix(name, "mcp__"), Own: kind == fixedcontext.KindOwnTools, Chars: chars}
}

// fcCountCalls adds one per tool_use block in an assistant message.content to
// calls, keyed by tool name. Inputs and text are decoded past and dropped.
func fcCountCalls(content json.RawMessage, calls map[string]int) {
	if !bytes.Contains(content, fcToolUse) {
		return
	}
	var blocks []struct {
		Type string `json:"type"`
		Name string `json:"name"`
	}
	if json.Unmarshal(content, &blocks) != nil {
		return
	}
	for _, b := range blocks {
		if b.Type == "tool_use" && b.Name != "" {
			calls[b.Name]++
		}
	}
}

// onDemandNames are the MCP tools a deferred-tools listing adds by name.
func (a fcAttachment) onDemandNames() []string {
	var names, mcp []string
	if a.Type != "deferred_tools_delta" || json.Unmarshal(a.AddedNames, &names) != nil {
		return nil
	}
	for _, n := range names {
		if strings.HasPrefix(n, "mcp__") {
			mcp = append(mcp, n)
		}
	}
	return mcp
}

// fcAddOnDemand adds the tools listed by name only to the first turn's
// definitions; a tool already there is not added twice.
func fcAddOnDemand(tools []fixedcontext.ToolDef, names []string) []fixedcontext.ToolDef {
	have := map[string]bool{}
	for _, t := range tools {
		have[t.Name] = true
	}
	for _, n := range names {
		if !have[n] {
			have[n] = true
			tools = append(tools, fcToolDef(n, true, 0))
		}
	}
	return tools
}
