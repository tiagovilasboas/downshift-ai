// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import "encoding/json"

// fcAttachment is the text-bearing slice of a Claude Code attachment record.
// Each field is only measured; nothing here is kept after textLen returns.
type fcAttachment struct {
	Type  string `json:"type"`
	Files []struct {
		Content string `json:"content"`
	} `json:"files"`
	Content     json.RawMessage `json:"content"`
	AddedNames  json.RawMessage `json:"addedNames"`
	AddedLines  json.RawMessage `json:"addedLines"`
	AddedBlocks json.RawMessage `json:"addedBlocks"`
	Snapshot    json.RawMessage `json:"snapshot"`
	Context     json.RawMessage `json:"context"`
	Text        json.RawMessage `json:"text"`
	Date        json.RawMessage `json:"date"`
}

// textLen is the length of the attachment text that reaches the model: the
// instructions files, the skill, deferred-tool, MCP-instruction and agent
// listings, hook context and the environment blocks. Names, paths, ids and the
// logged copy of the system prompt (prompt_snapshot) are not counted.
func (a fcAttachment) textLen() int {
	switch a.Type {
	case "instructions":
		n := 0
		for _, f := range a.Files {
			n += len(f.Content)
		}
		return n
	case "skill_listing", "hook_additional_context":
		return fcTextLen(a.Content)
	case "deferred_tools_delta", "agent_listing_delta":
		return fcTextLen(a.AddedLines)
	case "mcp_instructions_delta":
		return fcTextLen(a.AddedBlocks)
	case "environment":
		return fcTextLen(a.Snapshot)
	case "session_context":
		return fcTextLen(a.Context)
	case "model", "total_tokens_reminder":
		return fcTextLen(a.Text)
	case "date":
		return fcTextLen(a.Date)
	}
	return 0
}

// fcTextLen measures a JSON string, or the strings of a JSON array.
func fcTextLen(raw json.RawMessage) int {
	if len(raw) == 0 {
		return 0
	}
	switch raw[0] {
	case 34:
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return len(s)
		}
	case 91:
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) == nil {
			n := 0
			for _, it := range items {
				n += fcTextLen(it)
			}
			return n
		}
	}
	return 0
}
