// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// peakRow is one assistant transcript line with the given context parts.
func peakRow(t *testing.T, id string, in, read, write int) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{
		"id": id, "model": "claude-test",
		"usage": map[string]any{"input_tokens": in, "output_tokens": 7,
			"cache_read_input_tokens": read, "cache_creation_input_tokens": write},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func writeJSONL(t *testing.T, name string, rows ...string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(strings.Join(rows, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// The peak is the largest single turn, not the sum, and a message streamed on
// several lines counts once (its last line).
func TestReadSubagentUsage_PeakContextIsTheLargestTurn(t *testing.T) {
	p := writeJSONL(t, "agent-a.jsonl",
		`{"type":"user"}`,
		peakRow(t, "m1", 10, 1000, 200),     // 1210
		peakRow(t, "m2", 5, 90000, 10),      // streamed first line
		peakRow(t, "m2", 20, 150000, 30000), // last line of m2: 180020, the peak
		peakRow(t, "m3", 3, 160000, 100),    // 160103
	)
	got, ok := readSubagentUsage(p)
	if !ok {
		t.Fatal("want usage")
	}
	if got.PeakContext != 180020 {
		t.Fatalf("PeakContext = %d, want 180020", got.PeakContext)
	}
	if got.Usage.InputTokens != 33 {
		t.Fatalf("input = %d, want 33 (m2 counted once)", got.Usage.InputTokens)
	}
}

func TestParseSubagentStop_CarriesPeakContext(t *testing.T) {
	p := writeJSONL(t, "agent-b.jsonl", peakRow(t, "m1", 1, 2, 3), peakRow(t, "m2", 100, 200, 300))
	ce, ok := parseSubagentStop(map[string]any{"agent_id": "agent-b", "agent_transcript_path": p})
	if !ok || ce.PeakContextTokens != 600 {
		t.Fatalf("ok=%v PeakContextTokens=%d, want 600", ok, ce.PeakContextTokens)
	}
}
