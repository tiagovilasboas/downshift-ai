// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

// Per-harness capability table. Adapters import these instead of
// declaring HarnessCapabilities inline.
var (
	// ClaudeCodeCaps — PreToolUse hook honors updatedInput.model, but only
	// family names (haiku/sonnet/opus/fable); a full id fails schema validation.
	// The same hook can return updatedInput.command for the Bash tool
	// (CanRewriteShellCommand, opt-in exec wrapper).
	ClaudeCodeCaps = HarnessCapabilities{CanRewriteModel: true, CanApplyEffort: true, RewritePreservesInput: true, StrictModelName: true, ModelOverrideEnv: "CLAUDE_CODE_SUBAGENT_MODEL", ModelForceEnv: "CLAUDE_CODE_SUBAGENT_MODEL_FORCE", SessionFromCatalog: true, CanShowChildLine: true, CanReturnNote: true, SessionEnv: "CLAUDE_CODE_SESSION_ID", ShellEnv: "CLAUDE_CODE_ENTRYPOINT", MCPCaps: claudeCodeMCP, HookContextCaps: claudeCodeHookContext, ChildEndEvent: "SubagentStop", UsageSource: UsageTranscript, ReportsChildVerification: true, HookEntries: []string{"settings-hook", "mod"}, CanRewriteShellCommand: true, ShellDialect: ShellPOSIX, SquadAgentPrefix: "downshift:", WorkerAgent: "claude", WorkerReadOnlyVerified: true, MainToolEvent: "PostToolUse", MainToolCategories: claudeCodeToolCategories, SessionWideTranscript: true, ContextLogDir: ".claude/projects", ContextLogFormat: "claude-jsonl", ToolDenyKey: "permissions.deny", ToolDenyProtected: claudeCodeToolDenyProtected, ToolDenyLocalFile: ".claude/settings.local.json", ToolDenyUserFile: ".claude/settings.json", OutputCaps: claudeCodeOutputCaps,
		// PostToolUse updatedToolOutput replaces a built-in tool's result when
		// the value keeps the tool's output shape (hooks reference, 2026-11-10),
		// and updatedMCPToolOutput replaces an MCP tool's result.
		ReplacesToolOutput: []ToolCategory{CategoryShell, CategorySearch, CategoryRead, CategoryOther},
		// Explore is read-only search, Plan is design work (built-in types).
		AgentTypeHints: map[string]Tier{"Explore": TierSmall, "Plan": TierMid}}

	// CursorCaps — preToolUse hook accepts updated_input.model.
	// Model rewrite is silently ignored on free/legacy plans. Shell:
	// updated_input.command is documented, unverified live; the advise
	// fallback (beforeShellExecution agent_message) never denies.
	CursorCaps = HarnessCapabilities{HookContextCaps: cursorHookContext, CanRewriteModel: true, CanApplyEffort: false, RewritePreservesInput: true, CanRewriteShellCommand: true, ShellDialect: ShellPOSIX, UnknownUserRules: true, CanAdviseShellWrap: true, NativeSessionEnv: "DOWNSHIFT_CURSOR_NATIVE_FILE", NativeUsageSource: "cursor-usage", ChildEndEvent: "subagentStop", UsageSource: UsageNone,
		// Cursor's common hook input; Claude Code sends none of these. A live
		// preToolUse on 3.13 carried conversation_id, generation_id and
		// workspace_roots (the maintainer's private research notes).
		PayloadMarkers: []string{"cursor_version", "conversation_id", "generation_id", "workspace_roots"}}

	// CodexCaps — PreToolUse hook accepts updatedInput.model + reasoning_effort.
	// Child usage stays UsageNone until transcript_path is proven the child's
	// rollout, not the parent's (2026-10-13); the end status is still recorded.
	// ShellEnv CODEX_THREAD_ID is in every agent shell (codex-rs exec_env.rs);
	// SessionEnv CODEX_SESSION_ID equals the hook session_id, shared by child
	// agents (`inject_session_env`, Codex >= 0.155; checked 2026-12-14).
	CodexCaps = HarnessCapabilities{HookContextCaps: codexHookContext, SessionEnv: "CODEX_SESSION_ID", ShellEnv: "CODEX_THREAD_ID", MCPCaps: codexMCP, CanRewriteModel: true, CanApplyEffort: true, EffortByTier: true, RewritePreservesInput: true, TranscriptQuota: true, ChildEndEvent: "PostToolUse", UsageSource: UsageNone, CanRewriteShellCommand: true, ShellDialect: ShellPOSIX, RewriteImpliesApproval: true, UnknownUserRules: true, WorkerAgent: "codex", OutputCaps: codexOutputCaps}

	// KiroCaps — Kiro IDE (VS Code extension) is observation-only, like KiroCrew.
	// REA 2026-11-10 (kiro.dev docs, GitHub issues #6637, #4180, #7500) confirms:
	// (1) updatedInput is NOT supported in Kiro IDE hooks (Claude Code only),
	// (2) invoke_sub_agent payload has no model field (decided internally),
	// (3) custom agent model: field is ignored in IDE (issue #6637).
	// The adapter records decisions but cannot rewrite models in place. Child end
	// (N5): PostToolUse carries spawn result. Shell rewrite: not supported.
	// SessionEnv is not set to avoid collision with KiroCrew (both use KIRO_SESSION_ID).
	KiroCaps = HarnessCapabilities{CanRewriteModel: false, CanApplyEffort: false, RewritePreservesInput: false, ChildEndEvent: "PostToolUse", UsageSource: UsageNone, CanRewriteShellCommand: false, ShellDialect: ShellPOSIX, UnknownUserRules: true, MainToolEvent: "PostToolUse",
		MainToolCategories: map[string]ToolCategory{"execute_bash": CategoryShell, "read_file": CategoryRead, "grep_search": CategorySearch, "file_search": CategorySearch}}

	// KiroCrewCaps — KiroCrew's preToolUse hook is policy-only: its contract is
	// exit 0 (allow) / exit 2 (block + stderr to the LLM), with NO updated_input
	// rewrite path. So the model cannot be replaced in place; the adapter blocks
	// a mismatched spawn and instructs the agent to respawn at the right tier.
	// Child end (N5): postToolUse carries the spawn result; usage stays None.
	// CanAdviseShellWrap: a shell call of a compressing family is answered with
	// exit 2 and the wrapped command, so the model retries it compacted.
	// SessionEnv: KIRO_SESSION_ID is set by the KiroCrew gateway for every agent
	// process, so envHarness() can identify compactor calls from KiroCrew.
	KiroCrewCaps = HarnessCapabilities{HookContextCaps: kiroCrewHookContext, CanRewriteModel: false, CanApplyEffort: false, ChildEndEvent: "postToolUse", UsageSource: UsageNone, CanAdviseShellWrap: true, SessionEnv: "KIRO_SESSION_ID"}

	// AntigravityCaps — the Antigravity hook accepts a model override on the
	// subagent payload. The wire format carries tier aliases (flash_lite,
	// flash, pro), not catalog ids, so the adapter maps the routed tier to
	// the alias and writes it only when the session plan allows a rewrite.
	// No effort field. Shell rewrite (run_command) is documented, not live-verified.
	// No ShellEnv: none is documented (same for Cursor).
	AntigravityCaps = HarnessCapabilities{CanRewriteModel: true, CanApplyEffort: false, RewritePreservesInput: true, CanRewriteShellCommand: true, ShellDialect: ShellPOSIX, UnknownUserRules: true, ContextLogDir: ".gemini/antigravity/brain", ContextLogFormat: "antigravity-jsonl"}

	// OpenCodeCaps — the OpenCode plugin forwards subagent_spawn_intent to
	// `downshift opencode` and applies a {action:"route", model:{providerID,
	// id}} answer to the child before the spawn; CanRewriteModel is true
	// because the wire carries the target model rather than editing the spawn
	// input, so RewritePreservesInput is false. Effort has no wire field
	// (CanApplyEffort false). ChildEndEvent is the child_done observation
	// envelope the end hook parses. UsageSource is payload: the plugin sums
	// the per-step token report (session.step.ended) and sends it with the
	// child_done envelope, so a child's usage is recorded from the payload.
	// CanRewriteShellCommand: the plugin replaces the command of the shell
	// tool (execute.before) with the answer the adapter gives.
	// ShellEnv: the bash tool exports OPENCODE_SESSION_ID (and OPENCODE=1) to
	// the command (anomalyco/opencode packages/core/src/tool/plugin/shell.ts;
	// checked 2026-11-03).
	OpenCodeCaps = HarnessCapabilities{ShellEnv: "OPENCODE_SESSION_ID", AgentEnv: []string{"OPENCODE"}, CanRewriteModel: true, CanApplyEffort: false, ChildEndEvent: "child_done", UsageSource: UsagePayload, CanRewriteShellCommand: true, ShellDialect: ShellPOSIX, OutputCaps: openCodeOutputCaps}

	// GrokCaps — one model, configurable reasoning; no hook, so deliberately
	// not in AllHarnessCaps.
	GrokCaps = HarnessCapabilities{SingleModelReasoning: true}
)

// AllHarnessCaps lists every declared harness in a stable order, so shared
// tooling (doctor, audits) can iterate harnesses without naming any of them.
func AllHarnessCaps() []NamedCaps {
	return []NamedCaps{
		{"claude-code", ClaudeCodeCaps},
		{"cursor", CursorCaps},
		{"codex", CodexCaps},
		{"kiro", KiroCaps},
		{"kirocrew", KiroCrewCaps},
		{"antigravity", AntigravityCaps},
		{"opencode", OpenCodeCaps},
	}
}
