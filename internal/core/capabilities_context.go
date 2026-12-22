// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

// HookContextCaps says which parts of a spawn-time hook answer the harness puts
// in the model's context. Accounting only, but for ContextNoteEvent: the shared hook runner measures the
// Downshift-authored bytes in these channels and logs them as added context
// (byte counts, never the text). Embedded in HarnessCapabilities, so the fields
// read as caps.HookModelFields and caps.HookStderrOnBlock. Declared only from
// the harness's own documentation or a probe; empty means not known to reach
// the model, and nothing is counted (docs/reference/accounting.md lists every
// channel with its source).
type HookContextCaps struct {
	// HookModelFields lists the keys of the hook's stdout JSON answer whose
	// string value reaches the model, at any depth (additionalContext,
	// agent_message). Keys that only the harness or the user reads
	// (systemMessage, permission, updatedInput) are never listed.
	HookModelFields []string
	// HookStderrOnBlock means everything the hook writes to stderr reaches the
	// model when the hook blocks the call (exit 2).
	HookStderrOnBlock bool
	// SubagentLoadsSteering means every subagent the harness spawns starts
	// with a fresh context that again holds the global instructions file setup
	// writes the steering block into. The shared hook runner then charges that
	// block once per spawn it lets through (cmd/downshift/steering_spawn.go).
	// False means not known: nothing is charged per spawn.
	SubagentLoadsSteering bool
	// ListsSkillDescriptions means the harness puts the name and description
	// of every installed skill, subagent definition and slash command in the
	// main session's context up front; a body loads only on use. The session
	// steering row then also charges what Downshift's own installed ones list
	// (setup.InstalledListingBytes). False means not known: nothing is charged.
	ListsSkillDescriptions bool
	// SubagentLoadsMCPInstructions means every subagent's fresh context again
	// holds the instructions of the MCP servers its parent session connected.
	// The shared hook runner then charges the Downshift MCP server's
	// instructions once per spawn it lets through, sized from the stamp the
	// server wrote for that session (cmd/downshift/mcp_instructions_stamp.go).
	// Tool definitions are never charged per spawn. False means not known.
	SubagentLoadsMCPInstructions bool
	// ReloadsContextOnClear means the harness fires SessionStart again with
	// source "clear" or "compact" once it has rebuilt the model's context, so
	// the steering block, the listing and the MCP server's instructions enter
	// it again. The SessionStart hook then charges them once more for that
	// rebuild (cmd/downshift/steering_reload.go). False means not known:
	// nothing is charged beyond the once-per-session rows.
	ReloadsContextOnClear bool
	// ContextNoteEvent is the hook event, other than the spawn's own, whose
	// answer carries the large-context note to the orchestrator. Empty: the
	// spawn answer carries it when CanReturnNote, else nothing does.
	ContextNoteEvent string
}

var (
	// claudeCodeHookContext: PreToolUse additionalContext reaches the model
	// (probe, Claude Code 2.1.316, 2026-11-01); a blocking exit 2 shows stderr
	// to Claude (hooks reference, "Exit code 2 behavior"). systemMessage is
	// shown to the user only and is not listed. A subagent's context carries
	// ~/.claude/CLAUDE.md again, as user memory (observed in a Claude Code
	// subagent, Opus 5.5 session, 2026-12-11), and the "MCP Server
	// Instructions" block with the downshift server's text (observed in a
	// Claude Code subagent's context, Opus 5.5 session, 2026-12-11). Skill
	// descriptions are in context every session (code.claude.com/docs/en/skills),
	// and the Agent tool lists each subagent's description
	// (code.claude.com/docs/en/sub-agents). A subagent does not inherit the
	// skills (same page) and has no Agent tool, so the listing is charged per
	// session, not per spawn. SessionStart fires again with source "clear" or
	// "compact" after /clear or a compaction (matchers startup|resume|clear|
	// compact|fork, https://code.claude.com/docs/en/hooks-guide.md), when the
	// context is rebuilt with the instructions files, the skill listing and the
	// MCP server instructions.
	claudeCodeHookContext = HookContextCaps{HookModelFields: []string{"additionalContext"}, HookStderrOnBlock: true,
		SubagentLoadsSteering: true, SubagentLoadsMCPInstructions: true, ListsSkillDescriptions: true,
		ReloadsContextOnClear: true}
	// cursorHookContext: agent_message is the message Cursor sends to the agent
	// (cursor.com/docs/agent/hooks, preToolUse and beforeShellExecution
	// output); not verified live. Exit 2 is not used by Downshift on Cursor.
	cursorHookContext = HookContextCaps{HookModelFields: []string{"agent_message"}}
	// codexHookContext: PreToolUse additionalContext is collected into
	// additional_contexts_for_model, and a block (JSON reason or non-empty
	// stderr) becomes block_reason (openai/codex
	// codex-rs/hooks/src/events/pre_tool_use.rs, read 2026-12-12). A spawned
	// agent is its own thread that renders AGENTS.md into its own context
	// (codex-rs/core session/mod.rs and session/world_state.rs, commit
	// 640a5d9e2442). Whether its hook events carry its own session id, which
	// would already charge it once as a session, is not traced; charging per
	// spawn too could count it twice, so nothing is charged per spawn.
	codexHookContext = HookContextCaps{HookModelFields: []string{"additionalContext"}, HookStderrOnBlock: true}
	// OpenCode declares no HookContextCaps: a child session (parentID) builds
	// its own instructions from the AGENTS.md files and the instructions of
	// each MCP server with a tool in its snapshot (anomalyco/opencode
	// packages/core/src/session/context.ts and mcp/instructions.ts, commit
	// ea5c26909). The spawn already names the child session, so its steering
	// is charged once as that session's row; the MCP instructions cannot be
	// sized, as no OpenCode MCP session variable is known to stamp them.
	// kiroCrewHookContext: the preToolUse contract is exit 0 (allow) or exit 2
	// (block, stderr relayed to the LLM); stdout carries nothing.
	kiroCrewHookContext = HookContextCaps{HookStderrOnBlock: true}
)
