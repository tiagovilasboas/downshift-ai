// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"bytes"
	"encoding/json"

	"github.com/tiagovilasboas/downshift-ai/internal/checkcmd"
)

// claudeEditTools are the Claude Code tools that change a file.
var claudeEditTools = map[string]bool{"Edit": true, "Write": true, "MultiEdit": true, "NotebookEdit": true}

type claudeTurnLine struct {
	Type        string `json:"type"`
	UUID        string `json:"uuid"`
	Timestamp   string `json:"timestamp"`
	IsMeta      bool   `json:"isMeta"`
	IsSidechain bool   `json:"isSidechain"`
	Message     struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type claudeTurnBlock struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	ToolUseID string          `json:"tool_use_id"`
	IsError   bool            `json:"is_error"`
	Input     claudeToolInput `json:"input"`
}

// claudeReplace is one replacement of an Edit or MultiEdit.
type claudeReplace struct {
	OldString string `json:"old_string"`
	NewString string `json:"new_string"`
}

type claudeToolInput struct {
	Command         string `json:"command"`
	RunInBackground bool   `json:"run_in_background"`
	FilePath        string `json:"file_path"`
	NotebookPath    string `json:"notebook_path"`
	claudeReplace
	Content   string          `json:"content"`    // Write
	NewSource string          `json:"new_source"` // NotebookEdit
	Edits     []claudeReplace `json:"edits"`      // MultiEdit
}

// added counts the lines an edit tool call adds.
func (in claudeToolInput) added() int {
	n := addedLines(in.OldString, in.NewString) + addedLines("", in.Content) + addedLines("", in.NewSource)
	for _, e := range in.Edits {
		n += addedLines(e.OldString, e.NewString)
	}
	return n
}

var claudeUserType = []byte(`"user"`)

// claudeTurns reads prompts, edits, check calls and their results from a
// Claude Code transcript. Subagent (sidechain) and meta lines are not the main
// session's turns.
func claudeTurns(line []byte) []turnItem {
	if !bytes.Contains(line, claudeUserType) && !bytes.Contains(line, claudeToolUse) {
		return nil
	}
	var l claudeTurnLine
	if json.Unmarshal(line, &l) != nil || l.IsMeta || l.IsSidechain || len(l.Message.Content) == 0 {
		return nil
	}
	c := l.Message.Content
	if c[0] == '"' {
		if l.Type == "user" {
			return []turnItem{{kind: itemPrompt, at: parseTime(l.Timestamp), promptKey: promptDigest(l.UUID, c)}}
		}
		return nil
	}
	var blocks []claudeTurnBlock
	if c[0] != '[' || json.Unmarshal(c, &blocks) != nil {
		return nil
	}
	var out []turnItem
	text, results := false, false
	for _, b := range blocks {
		switch {
		case b.Type == "text":
			text = true
		case b.Type == "tool_result" && b.ToolUseID != "":
			results = true
			st := statusPassed
			if b.IsError {
				st = statusFailed
			}
			out = append(out, turnItem{kind: itemResult, id: b.ToolUseID, status: st})
		case b.Type == "tool_use" && claudeEditTools[b.Name]:
			if isCodePath(b.Input.FilePath + b.Input.NotebookPath) {
				out = append(out, turnItem{kind: itemEdit, id: b.ID, lines: b.Input.added()})
			}
		case b.Type == "tool_use" && b.Name == "Bash" && checkcmd.IsCheck(b.Input.Command):
			// A background run's result only says it started.
			out = append(out, turnItem{kind: itemCheck, id: b.ID, ambiguous: b.Input.RunInBackground})
		}
	}
	if l.Type == "user" && text && !results {
		return []turnItem{{kind: itemPrompt, at: parseTime(l.Timestamp), promptKey: promptDigest(l.UUID, c)}}
	}
	return out
}
