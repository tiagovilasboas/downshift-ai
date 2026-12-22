// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextpeak

import (
	"strings"
	"testing"
)

func TestThreshold_Env(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int64
	}{
		{"", DefaultThreshold},
		{"150000", 150000},
		{" 90000 ", 90000},
		{"0", DefaultThreshold},
		{"-5", DefaultThreshold},
		{"abc", DefaultThreshold},
		{"1.5e5", DefaultThreshold},
	} {
		t.Setenv(ThresholdEnv, tc.raw)
		if got := Threshold(); got != tc.want {
			t.Errorf("Threshold(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestOver(t *testing.T) {
	t.Setenv(ThresholdEnv, "")
	if Over(200000) || !Over(200001) || Over(0) {
		t.Fatal("Over must be strictly above the default 200000")
	}
	t.Setenv(ThresholdEnv, "1000")
	if !Over(1001) || Over(1000) {
		t.Fatal("Over must follow the env threshold")
	}
}

func TestNudgeOn(t *testing.T) {
	for raw, want := range map[string]bool{"": true, "1": true, "0": false, " 0 ": false, "false": true} {
		t.Setenv(NudgeEnv, raw)
		if got := NudgeOn(); got != want {
			t.Errorf("NudgeOn(%q) = %v, want %v", raw, got, want)
		}
	}
}

func TestSubagentNoteRoundsTheFigure(t *testing.T) {
	if note := SubagentNote(212600); !strings.Contains(note, "~213k") {
		t.Errorf("note %q lacks ~213k", note)
	}
}

func TestNotes(t *testing.T) {
	sub := SubagentNote(212400)
	orch := OrchestratorNote(950)
	for _, tc := range []struct{ note, figure, action string }{
		{sub, "~212k", "smaller parts"},
		{orch, "950 tokens", "Delegate exploration to subagents"},
	} {
		for _, want := range []string{tc.figure, "heuristic, not a hard limit", tc.action, "downshift:"} {
			if !strings.Contains(tc.note, want) {
				t.Errorf("note %q lacks %q", tc.note, want)
			}
		}
	}
}
