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
// 2026-12-10). Read, search and MCP are not modelled yet: zero.
var claudeCodeOutputCaps = map[ToolCategory]OutputCap{
	CategoryShell: {Success: OutputLimit{30000, 2000}, Failure: OutputLimit{10000, 10000}},
}

// codexOutputCaps: tool output is cut to 10,000 tokens, middle elided, which
// Codex itself converts at 4 bytes per token: 40,000 bytes (openai/codex
// codex-rs/core/src/unified_exec/mod.rs, the models.json output policy
// {"mode":"tokens","limit":10000} and its string helpers; read 2026-12-10).
var codexOutputCaps = map[ToolCategory]OutputCap{
	CategoryShell: {Success: OutputLimit{40000, 40000}, Failure: OutputLimit{40000, 40000}},
}

// openCodeOutputCaps: tool output keeps its head up to 50 KiB (51,200 bytes)
// or 2,000 lines plus a path to the rest (anomalyco/opencode
// packages/core/src/tool-output.ts; read 2026-12-10). The line limit is not
// modelled.
var openCodeOutputCaps = map[ToolCategory]OutputCap{
	CategoryShell: {Success: OutputLimit{51200, 51200}, Failure: OutputLimit{51200, 51200}},
}

// OutputCapFor returns the declared cap of one output kind; zero when none is
// known.
func (c HarnessCapabilities) OutputCapFor(kind ToolCategory) OutputCap {
	return c.OutputCaps[kind]
}
