// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/mainwork"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// observeMainWork records one main-session tool call (tool, category code and
// hashed session) and returns any one-time frontier delegation nudge. A tool
// the capabilities do not list, or a subagent call, returns "".
func observeMainWork(payload map[string]any, r core.Resolver) string {
	tool := stringFieldAny(payload, "tool_name", "toolName")
	if tool == "" {
		return ""
	}
	if _, listed := core.ClaudeCodeCaps.MainToolCategories[tool]; !listed {
		return ""
	}
	transcript := stringFieldAny(payload, "transcript_path", "transcriptPath")
	if isSubagentCall(payload, transcript) {
		return ""
	}
	session := stringFieldAny(payload, "session_id", "sessionId", "sessionID")
	if session == "" {
		session = sessionFromTranscript(transcript)
	}
	sessionModel := stringFieldAny(payload, "parent_model", "parentModel")
	if sessionModel == "" {
		sessionModel = configuredModel(
			stringFieldAny(payload, "cwd"),
			stringFieldAny(payload, "permission_mode", "permissionMode"),
			r,
		)
	}
	text, image := mainwork.ResultSizes(payload["tool_response"])
	return mainwork.ObserveAndNudge(mainwork.Call{
		Harness:      harnessID,
		Tool:         tool,
		Session:      telemetry.HashSessionID(session),
		SessionModel: sessionModel,
		ResultBytes:  text,
		ImageBytes:   image,
	}, core.ClaudeCodeCaps)
}

// isSubagentCall: Claude Code adds a top-level agent_id (and agent_type) to the
// hook input of a call made inside a subagent. A transcript under a
// "subagents" directory is the same call seen through its file.
func isSubagentCall(payload map[string]any, transcript string) bool {
	if stringFieldAny(payload, "agent_id", "agentId") != "" {
		return true
	}
	return strings.Contains(strings.ReplaceAll(transcript, `\`, "/"), "/subagents/")
}
