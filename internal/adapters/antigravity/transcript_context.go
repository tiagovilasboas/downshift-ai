// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import (
	"bytes"
	"encoding/json"

	"github.com/tiagovilasboas/downshift-ai/internal/transcript"
)

// TranscriptContextTokens returns the latest valid PLANNER_RESPONSE turn's
// input_tokens + cache_read_tokens from the tail of an Antigravity transcript
// (transcript.LastCount). ok is false when there is none. Only counts leave
// this function, never text or content.
func TranscriptContextTokens(path string) (int64, bool) {
	return transcript.LastCount(path, lineContextTokens)
}

// lineContextTokens returns input_tokens + cache_read_tokens when line is a
// valid PLANNER_RESPONSE row with a positive total.
func lineContextTokens(line []byte) (int64, bool) {
	if !bytes.Contains(line, []byte(`"PLANNER_RESPONSE"`)) {
		return 0, false
	}
	var row struct {
		Type            string `json:"type"`
		InputTokens     int64  `json:"input_tokens"`
		CacheReadTokens int64  `json:"cache_read_tokens"`
	}
	if json.Unmarshal(line, &row) != nil || row.Type != "PLANNER_RESPONSE" {
		return 0, false
	}
	if row.InputTokens < 0 || row.CacheReadTokens < 0 {
		return 0, false
	}
	n := row.InputTokens + row.CacheReadTokens
	return n, n > 0
}
