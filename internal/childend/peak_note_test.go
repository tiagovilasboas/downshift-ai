// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package childend_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/childend"
	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// The large-context note comes once per child, at the stop where its peak first
// passes the threshold, the first one or a later one.
func TestPeakNoteAtTheStopThatCrosses(t *testing.T) {
	for name, tc := range map[string]struct {
		nudge string
		peaks []int64
		want  []bool
	}{
		"first stop":   {"", []int64{1500, 1800, 2500}, []bool{true, false, false}},
		"a later stop": {"", []int64{500, 800, 1500, 1900}, []bool{false, false, true, false}},
		"not reported": {"", []int64{0, 0}, []bool{false, false}},
		"opt-out":      {"0", []int64{500, 1500}, []bool{false, false}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
			t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
			t.Setenv(contextpeak.ThresholdEnv, "1000")
			t.Setenv(contextpeak.NudgeEnv, tc.nudge)
			for i, peak := range tc.peaks {
				res := childend.Record(hookport.ChildEnd{
					Harness: "claude-code", AgentKey: "agent-1", SessionID: "s", Model: "claude-sonnet-5-5",
					Usage:      &hookport.TokenUsage{InputTokens: int64(1000 * (i + 1)), OutputTokens: 10},
					Cumulative: true, Source: hookport.SourceTranscript, IsChild: true, PeakContextTokens: peak,
				}, "test", catalog.Load())
				if got := strings.Contains(res.Line, "context peaked at"); got != tc.want[i] {
					t.Fatalf("stop %d (peak %d): line %q, note %v, want %v", i+1, peak, res.Line, got, tc.want[i])
				}
				if i == 0 && strings.Count(res.Line, "downshift: ") > 1 || strings.Contains(res.Line, "\n") {
					t.Fatalf("line %q", res.Line)
				}
			}
		})
	}
}
