// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookpayload"
	"github.com/tiagovilasboas/downshift-ai/internal/quota"
)

// Event is the JSON Claude Code sends on stdin for a PreToolUse hook.
type Event struct {
	HookEventName string          `json:"hook_event_name"`
	CorrelationID string          `json:"correlation_id,omitempty"`
	ToolName      string          `json:"tool_name"`
	ToolInput     json.RawMessage `json:"tool_input"`
	Model         string          `json:"model"`
	Prompt        string          `json:"prompt"`
	// Optional opaque session id. Persisted only as a hash by runHookAdapter
	// (SessionIdentifier); empty when the harness omits it, keeping old logs
	// byte-identical. Enables PostToolUse cost linkage by session.
	SessionID string `json:"session_id,omitempty"`
	// Cwd is the hook's working directory, used to find a project policy file.
	Cwd string `json:"cwd,omitempty"`
	// TranscriptPath is the parent session transcript. Read only to learn the
	// session model a Task call without "model" inherits.
	TranscriptPath string `json:"transcript_path,omitempty"`
	// PermissionMode is the session's permission mode; it decides which model
	// the "opusplan" setting means (see configuredModel).
	PermissionMode string `json:"permission_mode,omitempty"`
	// ToolUseID is the harness id of this Task call; PostToolUse repeats it.
	ToolUseID string `json:"tool_use_id,omitempty"`
	// AgentID is set by Claude Code, with agent_type, on the hook input of a call
	// made inside a subagent. On a spawn it marks a nested one. Only its presence
	// is used; it is never logged (observed on 2.1.319, harness-matrix.md).
	AgentID string `json:"agent_id,omitempty"`
	// ParentModel is the parent's effective model when a caller already knows
	// it (the Claude Code mod's agent.spawn event). Used as the baseline only
	// for inheriting agent types, before the transcript tail; never a guess.
	ParentModel string `json:"parent_model,omitempty"`
	// Entry names which spawn-time path built this payload ("hook" or "mod").
	// Empty means the settings/plugin PreToolUse hook; the runner records "hook".
	Entry string `json:"entry,omitempty"`
	// Optional allowlist. Nil means the payload did not include one.
	// Claude Code PreToolUse does not send this field today.
	ModelMetadata   []core.SessionModel `json:"model_metadata,omitempty"`
	SessionModels   *[]string           `json:"session_models,omitempty"`
	AvailableModels *[]string           `json:"available_models,omitempty"`
	// IncludedModels and UnavailableModels are optional quota marks.
	// Absent marks supply no credit evidence. Present marks apply to this call.
	IncludedModels    *[]string       `json:"included_models,omitempty"`
	UnavailableModels *[]string       `json:"unavailable_models,omitempty"`
	UsageQuota        *quota.Snapshot `json:"usage_quota,omitempty"`
}

// ProjectDir returns the working directory the harness reported, if any.
func (ev Event) ProjectDir() string { return ev.Cwd }

// TranscriptRoot is the projects directory holding this session's transcript
// (<config dir>/projects), "" when the payload carries no transcript path
// under one. It tells shared code where a session run with its own
// CLAUDE_CONFIG_DIR keeps its transcripts.
func (ev Event) TranscriptRoot() string {
	for dir := filepath.Dir(ev.TranscriptPath); ev.TranscriptPath != "" && dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if filepath.Base(dir) == "projects" {
			return dir
		}
	}
	return ""
}

// EntryIdentifier returns the spawn-time entry point named in the payload.
// Empty means the settings or plugin PreToolUse hook.
func (ev Event) EntryIdentifier() string { return ev.Entry }

// PermissionModeIdentifier returns the session's permission mode name as sent.
// The runner keeps only a known label (telemetry.PermissionModeLabel).
func (ev Event) PermissionModeIdentifier() string { return ev.PermissionMode }

// clientEntrypointEnv is the variable Claude Code sets in the environment of
// the processes it starts, naming which client launched it (for example "cli"
// or "claude-desktop"). Claude Desktop's Code tab runs an embedded Claude Code.
const clientEntrypointEnv = "CLAUDE_CODE_ENTRYPOINT"

// ClientIdentifier returns the Claude Code client that fired the hook, read
// from CLAUDE_CODE_ENTRYPOINT in the environment. This is a Claude Code harness
// fact, so it lives in the adapter; the runner stores only the sanitized label
// (telemetry.ClientOrDrop). The value is opaque and never used for policy.
func (ev Event) ClientIdentifier() string { return os.Getenv(clientEntrypointEnv) }

// ToolUseIdentifier returns the harness id of this tool call, if any.
func (ev Event) ToolUseIdentifier() string { return ev.ToolUseID }

// CorrelationIdentifier returns the optional opaque ID supplied by a caller.
func (ev Event) CorrelationIdentifier() string { return ev.CorrelationID }

// AgentTypeIdentifier returns the Task call's subagent_type exactly as sent,
// empty when the call named none. The runner turns it into a storable label
// (telemetry.AgentTypeLabel); the raw value never reaches the event log.
func (ev Event) AgentTypeIdentifier() string {
	var ti map[string]any
	if json.Unmarshal(ev.ToolInput, &ti) != nil {
		return ""
	}
	return hookpayload.StringField(ti, "subagent_type")
}
