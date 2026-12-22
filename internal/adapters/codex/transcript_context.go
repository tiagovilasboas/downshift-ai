// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex

import (
	"bytes"
	"encoding/json"

	"github.com/tiagovilasboas/downshift-ai/internal/transcript"
)

// SpawnedFromSubagent reports a spawn issued from inside a subagent: Codex puts
// agent_id on the hook input of a child's call (hook input schema, 0.163.0),
// while session_id stays the root session's.
func (ev Event) SpawnedFromSubagent() bool { return ev.AgentID != "" }

// ContextTokens is the optional method shared hook code reads: the
// orchestrator's current context, from the rollout transcript_path names.
// Unknown for a nested spawn, whose rollout is not the orchestrator's.
func (ev Event) ContextTokens() (int64, bool) {
	if ev.SpawnedFromSubagent() {
		return 0, false
	}
	if m, ok := readMeta(ev.TranscriptPath); ok && m.subagent() {
		return 0, false
	}
	return transcript.LastCount(ev.TranscriptPath, lineContextTokens)
}

// lineContextTokens is last_token_usage.input_tokens of a token_count event;
// the cached part is already inside it. Codex writes 0 right after a
// compaction, which clears the reading.
func lineContextTokens(line []byte) (int64, bool) {
	var rec struct {
		Type    string `json:"type"`
		Payload struct {
			Type string `json:"type"`
			Info *struct {
				Last struct {
					Input int64 `json:"input_tokens"`
				} `json:"last_token_usage"`
			} `json:"info"`
		} `json:"payload"`
	}
	if !bytes.Contains(line, []byte(`"token_count"`)) || json.Unmarshal(line, &rec) != nil {
		return 0, false
	}
	p := rec.Payload
	if rec.Type != "event_msg" || p.Type != "token_count" || p.Info == nil {
		return 0, false
	}
	return p.Info.Last.Input, true
}
