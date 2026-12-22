// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex

import "testing"

func TestContextTokensIsTheLatestTurn(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	root := record(t, "2026-12-15T14:00:00Z", "session_meta", meta(rootID, "", "", "", 0))
	child := record(t, "2026-12-15T14:00:00Z", "session_meta", meta(leadID, rootID, "/root/lead", "staff", 1))
	big := tokenCount(t, "2026-12-15T14:00:02Z", 212_400, 400_000)
	small := tokenCount(t, "2026-12-15T14:00:04Z", 40_000, 440_000)
	null := record(t, "2026-12-15T14:00:05Z", "event_msg", map[string]any{"type": "token_count", "info": nil})
	compacted := tokenCount(t, "2026-12-15T14:00:06Z", 0, 440_000)
	for name, tc := range map[string]struct {
		agent string
		lines []string
		want  int64
	}{
		"latest, not largest, cached not added": {"", []string{root, big, small, null}, 40_000},
		"right after a compaction":              {"", []string{root, big, compacted}, 0},
		"a turn after the compaction":           {"", []string{root, big, compacted, small}, 40_000},
		"no reading":                            {"", []string{root, null}, 0},
		"nested by agent_id":                    {"agent-1", []string{root, big}, 0},
		"nested by the rollout's own meta":      {"", []string{child, big}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			path := writeRollout(t, t.TempDir(), rootID, tc.lines...)
			got, ok := Event{TranscriptPath: path, AgentID: tc.agent}.ContextTokens()
			if got != tc.want || ok != (tc.want > 0) {
				t.Fatalf("got %d ok=%v, want %d", got, ok, tc.want)
			}
		})
	}
}
