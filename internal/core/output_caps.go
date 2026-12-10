// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

// OutputLimit is what a harness shows the model of one tool result by
// default: the whole result up to InlineBytes, else OverflowBytes of it (a
// preview or an excerpt). Characters are read as bytes, an approximation for
// non-ASCII output. Zero InlineBytes means unknown: no adjustment. Zero
// OverflowBytes with a known InlineBytes reads as InlineBytes.
type OutputLimit struct {
	InlineBytes, OverflowBytes int64
}

// OutputCap is a harness's default limit on one kind of tool output, apart
// for a successful and a failed call. Accounting measures a cut against what
// the harness would have shown, never the whole raw output. Only defaults are
// declared: a user setting that changes them is not read.
type OutputCap struct {
	Success, Failure OutputLimit
}

// claudeCodeOutputCaps: a successful Bash result is shown whole up to ~30,000
// characters; above that the model gets a file path and a ~2,000-character
// preview (observed median ~2.2 KB with the path message). A failed result is
// shown up to ~10,000 characters, above that a head-and-tail excerpt of that
// size. Defaults of BASH_MAX_OUTPUT_LENGTH and bashOutputMaxChars
// (https://code.claude.com/docs/en/tools-reference.md#output-limits, read
// 2026-12-10). Read, search and MCP stay zero on purpose: the post-run hook
// gets their result after Claude Code's own limits (Read 25,000 tokens per
// call and 256 KB per file, an error message above; Glob 100 files; Grep 250
// entries; MCP 25,000 tokens or 50,000 characters, a file path above:
// tools-reference.md#large-files and mcp.md#mcp-output-limits-and-warnings,
// read 2026-12-10), so its raw output is already what the model would see.
// Measured on the author's log (30 days to 2026-12-10): Read max 79,420 B over
// 3,548 rows, MCP max 56,669 B over 3,709 rows. A byte cap here would only
// misread the character limits.
var claudeCodeOutputCaps = map[ToolCategory]OutputCap{
	CategoryShell: {Success: OutputLimit{30000, 2000}, Failure: OutputLimit{10000, 10000}},
}

// codexOutputCaps: tool output is cut to 10,000 tokens, middle elided, which
// Codex itself converts at 4 bytes per token: 40,000 bytes (openai/codex
// codex-rs/core/src/unified_exec/mod.rs, the models.json output policy
// {"mode":"tokens","limit":10000} and its string helpers; read 2026-12-10).
//
// MCP results get the same token policy with a 1.2 serialization allowance:
// 12,000 tokens, 48,000 bytes (codex-rs/core/src/context_manager/history.rs
// and utils/output-truncation, commit 0f0f05d, read 2026-12-10). Codex has no
// built-in Read or search tool: files are read through the shell.
var codexOutputCaps = map[ToolCategory]OutputCap{
	CategoryShell: {Success: OutputLimit{40000, 40000}, Failure: OutputLimit{40000, 40000}},
	CategoryOther: {Success: OutputLimit{48000, 48000}, Failure: OutputLimit{48000, 48000}},
}

// openCodeOutputCaps: tool output keeps its head up to 50 KiB (51,200 bytes)
// or 2,000 lines plus a path to the rest (anomalyco/opencode
// packages/core/src/tool-output.ts; read 2026-12-10). The same truncation
// runs on every tool, MCP included (session/runner/step.ts); Read pages at
// 2,000 lines or 50 KiB (tool/read-filesystem.ts) and Grep caps its output at
// 50 KiB (tool/plugin/grep.ts), commit c9b55845. The line limits are not
// modelled.
var openCodeOutputCaps = map[ToolCategory]OutputCap{
	CategoryShell:  {Success: OutputLimit{51200, 51200}, Failure: OutputLimit{51200, 51200}},
	CategoryRead:   {Success: OutputLimit{51200, 51200}, Failure: OutputLimit{51200, 51200}},
	CategorySearch: {Success: OutputLimit{51200, 51200}, Failure: OutputLimit{51200, 51200}},
	CategoryOther:  {Success: OutputLimit{51200, 51200}, Failure: OutputLimit{51200, 51200}},
}

// OutputCapFor returns the declared cap of one output kind; zero when none is
// known.
func (c HarnessCapabilities) OutputCapFor(kind ToolCategory) OutputCap {
	return c.OutputCaps[kind]
}
