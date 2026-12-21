// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex

import "testing"

// tokenCount is a token_count event shaped as Codex writes it: last_token_usage
// is one turn, input_tokens already counts cached_input_tokens.
func tokenCount(t *testing.T, ts string, last, total int64) string {
	usage := func(in int64) map[string]any {
		return map[string]any{"input_tokens": in, "cached_input_tokens": in / 2, "cache_write_input_tokens": 0, "output_tokens": 10}
	}
	return record(t, ts, "event_msg", map[string]any{"type": "token_count",
		"info": map[string]any{"total_token_usage": usage(total), "last_token_usage": usage(last), "model_context_window": 475000}})
}

func TestPeakContextIsTheLargestTurn(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	writeRollout(t, home, rootID,
		record(t, "2026-12-15T14:00:00Z", "session_meta", meta(rootID, "", "", "", 0)))
	writeRollout(t, home, leadID,
		record(t, "2026-12-15T14:01:00Z", "session_meta", meta(leadID, rootID, "/root/lead", "staff", 1)),
		event(t, "2026-12-15T14:01:00Z", "task_started"),
		record(t, "2026-12-15T14:01:01Z", "event_msg", map[string]any{"type": "token_count", "info": nil}),
		tokenCount(t, "2026-12-15T14:01:02Z", 36_770, 36_770),
		tokenCount(t, "2026-12-15T14:01:03Z", 212_400, 249_170),
		tokenCount(t, "2026-12-15T14:01:04Z", 40_000, 289_170))
	writeRollout(t, home, costID,
		record(t, "2026-12-15T14:02:00Z", "session_meta", meta(costID, leadID, "/root/lead/cost", "backend", 2)),
		event(t, "2026-12-15T14:02:00Z", "task_started"))
	r, ok := ReadRoster(rootID, rosterNow)
	if !ok || len(r.Agents) != 2 {
		t.Fatalf("roster = %+v ok=%v", r, ok)
	}
	if got := r.Agents[0].PeakContext; got != 212_400 {
		t.Errorf("lead peak = %d, want the largest last_token_usage.input_tokens (212400), never the running total", got)
	}
	if got := r.Agents[1].PeakContext; got != 0 {
		t.Errorf("cost peak = %d, want 0 (not measured)", got)
	}
}
