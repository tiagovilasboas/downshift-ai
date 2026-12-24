// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package hookport

import (
	"encoding/json"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// ToolOutput is one finished tool call, read from a harness's post-run hook
// payload into harness-free fields. The adapter fills it (ParseToolOutputFunc)
// and writes it back into its own wire answer (ReplaceToolOutputFunc); the
// shared post-run policy (internal/postrun) only reads and changes the text
// fields. A Has* flag is false when the harness's result does not carry that
// field: the policy never adds one, and the adapter never writes it.
type ToolOutput struct {
	// Category is the tool's category from the harness capabilities
	// (core.HarnessCapabilities.CategoryOf).
	Category core.ToolCategory
	// ToolName is the harness's tool name when the adapter knows it (for
	// example "mcp__downshift__retrieve").
	ToolName string
	// VerboseKind names a non-shell/non-search/non-read verbose tool kind
	// ("mcp" or "fetch") when Category is CategoryOther. Empty for tools
	// whose output must not be compacted.
	VerboseKind string
	// Session is the harness's raw session id, or "". The runner hashes it
	// before anything is logged.
	Session string
	// ToolUse is the harness's raw id of this tool call (Claude Code
	// tool_use_id), or "". The runner hashes it before anything is logged; it
	// joins a row to the transcript's result when the row kept no CCR id.
	ToolUse string
	// Agent is the raw id of the subagent that made the call, or "" for the
	// main session or a harness that names none. The runner hashes it; with
	// it the repeat-read dedup keys on session plus agent, so a child never
	// gets a pointer to text only its parent read.
	Agent string
	// NoRetrieve is set when the agent that made the call is known to have no
	// tool that can run `downshift retrieve` (no shell, no retrieve MCP tool).
	// Text cut from its result would be lost to it. False when unknown.
	NoRetrieve bool
	// Command is the shell command that ran (shell tools only).
	Command string
	// ToolInput holds the raw JSON tool_input object when needed by a shared
	// post-run policy (for example Read repeat-read deduplication).
	ToolInput json.RawMessage
	// Stdout and Stderr are a shell tool's two streams.
	Stdout, Stderr       string
	HasStdout, HasStderr bool
	// Content is a search tool's matches as text, one per line.
	Content    string
	HasContent bool
	// Paths is a search tool's list of files.
	Paths    []string
	HasPaths bool
	// ExitCode is the shell exit code when the result carries one, else -1.
	ExitCode int
	// Opaque is set when the result must never be replaced: an interrupted
	// run, an image, or a shape the adapter does not know.
	Opaque bool
	// Native is the harness's own result object. Only the adapter reads it,
	// to keep every sibling field when it writes the answer.
	Native map[string]any
}

// ParseToolOutputFunc reads a post-run hook payload. ok is false when the
// payload is not a finished tool call the adapter can read.
type ParseToolOutputFunc func(raw []byte) (out ToolOutput, ok bool)

// ReplaceToolOutputFunc returns the hook answer that makes the harness show
// out instead of the tool's own result. prev is the answer the hook would
// have printed otherwise (the honor runner's), so nothing it carries is lost.
type ReplaceToolOutputFunc func(prev any, out ToolOutput) any
