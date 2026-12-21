// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookpayload"
	"github.com/tiagovilasboas/downshift-ai/internal/quota"
)

const harnessID = "antigravity"

type ToolCall struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

type Event struct {
	HookEventName string   `json:"hookEventName,omitempty"`
	InvocationNum int      `json:"invocationNum,omitempty"`
	ToolCall      ToolCall `json:"toolCall"`
	// ConversationID is the Antigravity hook field for the conversation /
	// session; SessionID and SessionIDSnake accept optional fallback keys.
	ConversationID string `json:"conversationId,omitempty"`
	SessionID      string `json:"sessionId,omitempty"`
	SessionIDSnake string `json:"session_id,omitempty"`
	// Cwd is the working directory, used to find a project policy file.
	Cwd string `json:"cwd,omitempty"`
	// WorkspacePaths is the IDE hook field for the open workspaces; fallback
	// source for the project directory when cwd is absent.
	WorkspacePaths []string `json:"workspacePaths,omitempty"`
	// Optional allowlist. Nil means the payload did not include one.
	// ResolveSession falls back to the user file when both are nil.
	ModelMetadata   []core.SessionModel `json:"model_metadata,omitempty"`
	SessionModels   *[]string           `json:"session_models,omitempty"`
	AvailableModels *[]string           `json:"available_models,omitempty"`
	// IncludedModels and UnavailableModels are optional quota marks.
	// Absent marks supply no credit evidence. Present marks apply to this call.
	IncludedModels    *[]string       `json:"included_models,omitempty"`
	UnavailableModels *[]string       `json:"unavailable_models,omitempty"`
	UsageQuota        *quota.Snapshot `json:"usage_quota,omitempty"`
	ModelName         string          `json:"modelName,omitempty"`
	TranscriptPath    string          `json:"transcriptPath,omitempty"`
	StepIdx           *int            `json:"stepIdx,omitempty"`
}

type Output struct {
	Decision  string          `json:"decision"`
	Overwrite json.RawMessage `json:"overwrite,omitempty"`
}

// ProjectDir returns the working directory the harness reported, if any.
func (ev Event) ProjectDir() string {
	if ev.Cwd != "" {
		return ev.Cwd
	}
	if len(ev.WorkspacePaths) > 0 {
		return ev.WorkspacePaths[0]
	}
	return ""
}

// SessionIdentifier returns the conversation or session id supplied by the
// harness for telemetry correlation and per-session pause.
func (ev Event) SessionIdentifier() string {
	if ev.ConversationID != "" {
		return ev.ConversationID
	}
	if ev.SessionID != "" {
		return ev.SessionID
	}
	return ev.SessionIDSnake
}

// ParentModelIdentifier returns the parent session model reported in the
// payload's modelName field, if present.
func (ev Event) ParentModelIdentifier() (string, string) {
	if model := strings.TrimSpace(ev.ModelName); model != "" {
		return model, "payload"
	}
	return "", ""
}

// TranscriptRoot returns the root directory holding this session's transcripts.
// For Antigravity brain transcripts (<brain>/<conv>/.system_generated/logs/transcript*.jsonl),
// it returns the brain root directory; otherwise it returns filepath.Dir(p).
func (ev Event) TranscriptRoot() string {
	p := strings.TrimSpace(ev.TranscriptPath)
	if p == "" {
		return ""
	}
	slash := filepath.ToSlash(p)
	if strings.HasSuffix(slash, "/.system_generated/logs/transcript.jsonl") ||
		strings.HasSuffix(slash, "/.system_generated/logs/transcript_full.jsonl") {
		return filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(p))))
	}
	return filepath.Dir(p)
}

// ContextTokens returns the orchestrator's current context size from the
// transcript path the payload carries, if present and readable.
func (ev Event) ContextTokens() (int64, bool) {
	return TranscriptContextTokens(ev.TranscriptPath)
}

func (ev Event) TaskText() string {
	var ti map[string]any
	if err := json.Unmarshal(ev.ToolCall.Args, &ti); err != nil {
		return ""
	}
	if sub := targetSubagent(ev.ToolCall.Name, ti); sub != nil {
		return promptOf(sub)
	}
	return ""
}

// RequestedModel returns the Model of the target subagent before routing,
// resolving empty or "inherit" against the parent payload's modelName when set.
func (ev Event) RequestedModel() string {
	var ti map[string]any
	if json.Unmarshal(ev.ToolCall.Args, &ti) != nil {
		return ""
	}
	if sub := targetSubagent(ev.ToolCall.Name, ti); sub != nil {
		return resolveRequestedModel(sub, ev.ModelName)
	}
	return ""
}

// AgentTypeIdentifier returns the subagent TypeName (or typeName / subagent_type)
// from the decided subagent or flat subagent args, when the tool is a spawn.
func (ev Event) AgentTypeIdentifier() string {
	var ti map[string]any
	if json.Unmarshal(ev.ToolCall.Args, &ti) != nil {
		return ""
	}
	if sub := targetSubagent(ev.ToolCall.Name, ti); sub != nil {
		return hookpayload.TaskText(sub, "TypeName", "typeName", "subagent_type")
	}
	return ""
}

func Handle(ev Event, r ...core.Resolver) (Output, string, core.Decision) {
	var ti map[string]any
	if err := json.Unmarshal(ev.ToolCall.Args, &ti); err != nil {
		return allow(), "", core.Decision{}
	}

	targets := subagentTargets(ev.ToolCall.Name, ti)
	if len(targets) == 0 {
		return allow(), "", core.Decision{}
	}

	var res core.Resolver
	if len(r) > 0 {
		res = r[0]
	}

	session := core.ResolveSessionForID(harnessID, ev.SessionIdentifier(), ev.SessionModels, ev.AvailableModels)
	session = session.WithHookQuota(ev.IncludedModels, ev.UnavailableModels)
	session = session.WithUsageQuota(harnessID, ev.UsageQuota)
	if ev.ModelMetadata != nil {
		session.Metadata = ev.ModelMetadata
	}
	res = core.ResolveSessionModels(harnessID, session, res)

	changed := false
	var lastDecision core.Decision
	lastWritten := false

	for _, subagent := range targets {
		decision, written, routed := routeSubagent(ev, subagent, session, res)
		if !routed {
			continue
		}
		lastDecision = decision
		lastWritten = written
		if written {
			changed = true
		}
	}

	if !changed {
		return allow(), "", lastDecision
	}

	updatedArgs, err := json.Marshal(ti)
	if err != nil {
		return allow(), "", lastDecision
	}

	// The note marks the telemetry row as a rewrite, and the row describes the
	// last child: an earlier child's rewrite must not make a held or unchanged
	// last child look applied.
	note := ""
	if lastWritten {
		note = "downshift: " + lastDecision.Summary()
	}
	return Output{
		Decision:  "allow",
		Overwrite: updatedArgs,
	}, note, lastDecision
}

func allow() Output {
	return Output{Decision: "allow"}
}
