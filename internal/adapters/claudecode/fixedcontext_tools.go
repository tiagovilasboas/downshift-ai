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
	return fixedcontext.ToolDef{Name: name, Deferred: deferred, MCP: strings.HasPrefix(name, "mcp__"), Chars: chars}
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
