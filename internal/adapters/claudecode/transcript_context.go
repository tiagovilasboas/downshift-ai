// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"bytes"
	"encoding/json"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/transcript"
)

// TranscriptContextTokens is the context the latest assistant message of a
// Claude Code transcript read: input + cache read + cache write of its usage.
// For the main session transcript that is the orchestrator's current context.
// ok is false when the transcript tail holds no assistant usage after the
// latest compaction (transcript.LastCount). Only counts leave this function.
func TranscriptContextTokens(path string) (int64, bool) {
	return transcript.LastCount(path, lineContextTokens)
}

// lineContextTokens is the context one transcript line reports, when it is a
// main-thread assistant line with usage, or 0 for a compact_boundary row: the
// readings before it are of a context that is gone.
func lineContextTokens(line []byte) (int64, bool) {
	if !bytes.Contains(line, []byte(`"assistant"`)) && !bytes.Contains(line, []byte(`"compact_boundary"`)) {
		return 0, false
	}
	var row struct {
		Type        string `json:"type"`
		Subtype     string `json:"subtype"`
		IsSidechain bool   `json:"isSidechain"`
		Message     struct {
			Usage map[string]any `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &row) != nil || row.IsSidechain {
		return 0, false
	}
	if row.Type == "system" && row.Subtype == "compact_boundary" {
		return 0, true
	}
	if row.Type != "assistant" || row.Message.Usage == nil {
		return 0, false
	}
	u := telemetry.TokenUsageFromPayload(map[string]any{"usage": row.Message.Usage})
	if u.InputTokens < 0 || u.CachedTokens < 0 { // corrupt or overflowed
		return 0, false
	}
	// CachedTokens already holds cache read + cache write.
	n := u.InputTokens + u.CachedTokens
	return n, n > 0
}

// ContextTokens is the optional method shared hook code reads (by interface
// assertion, as with ProjectDir): the orchestrator's current context, from the
// transcript_path the payload carries. Claude Code hands every hook the main
// session's transcript, even for a spawn made inside a subagent.
func (ev Event) ContextTokens() (int64, bool) {
	return TranscriptContextTokens(ev.TranscriptPath)
}
