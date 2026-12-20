// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"testing"
)

func stepIDs(p NextStepsPlan) []string {
	out := make([]string, len(p.Steps))
	for i, s := range p.Steps {
		out[i] = s.ID + "/" + s.Harness
	}
	return out
}

func TestRankNextStepsOrderAndOmission(t *testing.T) {
	tests := []struct {
		name string
		in   NextStepsInput
		want []string
	}{
		{"empty input is the empty state", NextStepsInput{}, []string{}},
		{"facts with nothing to act on are omitted", NextStepsInput{
			UnusedTools: []UnusedToolsFact{{Harness: "h", Tools: 0}},
			UnusedMCP:   []UnusedMCPFact{{Harness: "h", Server: "", Chars: 10}},
			RareMCP:     []RareMCPFact{{Harness: "h", Server: "s", Sessions: 20, CalledSessions: 0, Chars: 5000}},
			ShellChains: []ShellChainFact{{Harness: "h"}},
			MainWork:    []MainWorkFact{{Harness: "h"}},
			Effort:      []EffortFact{{Harness: "h", ByLevel: map[string]int{"low": 3}, TierKnown: 3, Small: 3}},
		}, []string{}},
		{"token figures first, largest first, then counts in fixed order", NextStepsInput{
			ShellChains: []ShellChainFact{{Harness: "a", Calls: 9000}},
			MainWork:    []MainWorkFact{{Harness: "a", Frontier: 50}},
			Effort:      []EffortFact{{Harness: "a", TierKnown: 4, Small: 4, SmallHigh: 4}},
			UnusedTools: []UnusedToolsFact{{Harness: "a", Tools: 2, Sessions: 20, Chars: 4000, Tokens: 1000}},
			UnusedMCP:   []UnusedMCPFact{{Harness: "a", Server: "s", Sessions: 20, Chars: 9000, Tokens: 3000}},
		}, []string{"unused-mcp-server/a", "deny-unused-tools/a", "unwrapped-shell-chains/a", "main-session-frontier-work/a", "child-effort/a"}},
		{"a size with no token ratio goes after the counts", NextStepsInput{
			UnusedTools: []UnusedToolsFact{{Harness: "a", Tools: 2, Sessions: 20, Chars: 4000}},
			MainWork:    []MainWorkFact{{Harness: "a", Frontier: 50}},
		}, []string{"main-session-frontier-work/a", "deny-unused-tools/a"}},
		{"cap of five", NextStepsInput{
			ShellChains: []ShellChainFact{{Harness: "a", Calls: 100}, {Harness: "b", Calls: 100}, {Harness: "c", Calls: 100}},
			MainWork:    []MainWorkFact{{Harness: "a", Frontier: 100}, {Harness: "b", Frontier: 100}, {Harness: "c", Frontier: 100}},
		}, []string{"unwrapped-shell-chains/a", "unwrapped-shell-chains/b", "unwrapped-shell-chains/c", "main-session-frontier-work/a", "main-session-frontier-work/b"}},
		{"effort distribution only when no tier is known", NextStepsInput{
			Effort: []EffortFact{{Harness: "a", ByLevel: map[string]int{"medium": 3, "high": 1}}},
		}, []string{"child-effort/a"}},
		{"rare MCP ranks after unused MCP when uncalibrated", NextStepsInput{
			UnusedMCP: []UnusedMCPFact{{Harness: "a", Server: "u", Sessions: 20, Chars: 5000}},
			RareMCP:   []RareMCPFact{{Harness: "a", Server: "r", Sessions: 25, CalledSessions: 1, Chars: 6000}},
		}, []string{"unused-mcp-server/a", "rare-mcp-server/a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := RankNextSteps(tc.in)
			if got.Steps == nil {
				t.Fatal("Steps is nil; JSON must carry an empty array")
			}
			if strings.Join(stepIDs(got), ",") != strings.Join(tc.want, ",") {
				t.Errorf("got %v, want %v", stepIDs(got), tc.want)
			}
		})
	}
}

func TestRankNextStepsLabels(t *testing.T) {
	tests := []struct {
		name                       string
		in                         NextStepsInput
		unit, basis, cmd, evidence string
		estimate                   bool
		gainHas                    []string
	}{
		{"unused tools: cache reads, estimated, study link", NextStepsInput{UnusedTools: []UnusedToolsFact{{Harness: "h", Tools: 6, Sessions: 40, Chars: 16000, Tokens: 4100}}},
			"cache-read tokens per turn", BasisEstimated, DenyUnusedCommand, ToolsDenyEvidence, true, []string{"≈4.1k tokens per turn", "not billable tokens", "estimated here"}},
		{"unused tools without a ratio: characters", NextStepsInput{UnusedTools: []UnusedToolsFact{{Harness: "h", Tools: 1, Sessions: 40, Chars: 900}}},
			"characters per turn", BasisMeasured, DenyUnusedCommand, ToolsDenyEvidence, false, []string{"900 characters", "measured here"}},
		{"shell chains: count measured, post-run note", NextStepsInput{ShellChains: []ShellChainFact{{Harness: "h", Calls: 120, PostRun: true}}},
			"calls", BasisMeasured, "", "", false, []string{"120 calls, measured here", "token saving not measured", "more turns", "post-run hook still cuts"}},
		{"main work: count only", NextStepsInput{MainWork: []MainWorkFact{{Harness: "h", Frontier: 70}}},
			"calls", BasisMeasured, "", "", false, []string{"70 calls, measured here", "token saving not measured", "cheaper tier (quota), not fewer tokens", "own token cost"}},
		{"effort: study evidence, never this machine's saving", NextStepsInput{Effort: []EffortFact{{Harness: "h", TierKnown: 5, Small: 5, SmallHigh: 4}}},
			"billable tokens (study)", BasisStudy, "", EffortEvidence, true, []string{"8.2% [3.1%, 12.8%]", "mid-tier model", "small-tier children is not measured", "study evidence", "not this machine's saving"}},
		{"mcp: estimated, no command", NextStepsInput{UnusedMCP: []UnusedMCPFact{{Harness: "h", Server: "srv", Sessions: 30, Chars: 8000, Tokens: 2000}}},
			"cache-read tokens per turn", BasisEstimated, "", "", true, []string{"≈2.0k tokens per turn", "not billable tokens"}},
		{"rare mcp: estimated, no command", NextStepsInput{RareMCP: []RareMCPFact{{Harness: "h", Server: "srv", Sessions: 25, CalledSessions: 1, Chars: 6000, Tokens: 1500}}},
			"cache-read tokens per turn", BasisEstimated, "", "", true, []string{"≈1.5k tokens per turn", "not billable tokens"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := RankNextSteps(tc.in)
			if len(p.Steps) != 1 {
				t.Fatalf("steps = %d, want 1", len(p.Steps))
			}
			s := p.Steps[0]
			if s.Unit != tc.unit || s.Basis != tc.basis || s.Command != tc.cmd || s.Evidence != tc.evidence || s.Estimate != tc.estimate {
				t.Errorf("got %+v", s)
			}
			for _, w := range tc.gainHas {
				if !strings.Contains(s.Gain, w) {
					t.Errorf("gain %q lacks %q", s.Gain, w)
				}
			}
			if strings.Contains(s.Title+s.Gain, "$") {
				t.Errorf("dollar figure in %q", s.Title+s.Gain)
			}
		})
	}
}

func TestRankNextStepsPartialPassesThrough(t *testing.T) {
	if !RankNextSteps(NextStepsInput{Partial: true}).Partial {
		t.Error("Partial lost")
	}
}

func TestEffortVocabulary(t *testing.T) {
	for level, want := range map[string]bool{"low": false, "medium": true, "high": true, "xhigh": true, "max": true, "inherit": false, "": false} {
		if EffortAtLeastMedium(level) != want {
			t.Errorf("EffortAtLeastMedium(%q) != %v", level, want)
		}
	}
	if KnownEffort("inherit") || !KnownEffort("low") {
		t.Error("KnownEffort vocabulary")
	}
}

// A count-only step with a handful of calls is left out, so it never takes a
// slot from a larger one.
func TestCountOnlyStepsNeedAFloor(t *testing.T) {
	if _, ok := shellChainStep(ShellChainFact{Harness: "codex", Calls: minCountStep - 1}); ok {
		t.Fatal("a shell chain step below the floor was shown")
	}
	if _, ok := shellChainStep(ShellChainFact{Harness: "codex", Calls: minCountStep}); !ok {
		t.Fatal("a shell chain step at the floor was left out")
	}
	if _, ok := mainWorkStep(MainWorkFact{Harness: "codex", Frontier: minCountStep - 1}); ok {
		t.Fatal("a main work step below the floor was shown")
	}
}

func TestNextStepKinds(t *testing.T) {
	mb := int64(1 << 20)
	tests := []struct {
		name string
		in   NextStepsInput
		want string
	}{
		{"unused tools with a ratio: tokens", NextStepsInput{UnusedTools: []UnusedToolsFact{{Harness: "h", Tools: 2, Sessions: 20, Chars: 400, Tokens: 100}}}, KindTokens},
		{"unused tools without a ratio: unmeasured", NextStepsInput{UnusedTools: []UnusedToolsFact{{Harness: "h", Tools: 2, Sessions: 20, Chars: 400}}}, KindUnmeasured},
		{"unused MCP with a ratio: tokens", NextStepsInput{UnusedMCP: []UnusedMCPFact{{Harness: "h", Server: "s", Sessions: 20, Chars: 400, Tokens: 100}}}, KindTokens},
		{"unused MCP without a ratio: unmeasured", NextStepsInput{UnusedMCP: []UnusedMCPFact{{Harness: "h", Server: "s", Sessions: 20, Chars: 400}}}, KindUnmeasured},
		{"rare MCP with a ratio: tokens", NextStepsInput{RareMCP: []RareMCPFact{{Harness: "h", Server: "s", Sessions: 25, CalledSessions: 1, Chars: 6000, Tokens: 1500}}}, KindTokens},
		{"rare MCP without a ratio: unmeasured", NextStepsInput{RareMCP: []RareMCPFact{{Harness: "h", Server: "s", Sessions: 25, CalledSessions: 1, Chars: 6000}}}, KindUnmeasured},
		{"shell chains: unmeasured", NextStepsInput{ShellChains: []ShellChainFact{{Harness: "h", Calls: 30}}}, KindUnmeasured},
		{"main-session work: quota", NextStepsInput{MainWork: []MainWorkFact{{Harness: "h", Frontier: 30}}}, KindQuota},
		{"effort suggestion: unmeasured", NextStepsInput{Effort: []EffortFact{{Harness: "h", TierKnown: 2, Small: 2, SmallHigh: 2}}}, KindUnmeasured},
		{"effort distribution: unmeasured", NextStepsInput{Effort: []EffortFact{{Harness: "h", ByLevel: map[string]int{"low": 1}}}}, KindUnmeasured},
		{"uncut output: unmeasured", NextStepsInput{Uncut: []UncutFact{{Harness: "h", Families: []UncutFamily{{"other", 2 * mb, 5}}}}}, KindUnmeasured},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := RankNextSteps(tc.in)
			if len(p.Steps) != 1 || p.Steps[0].Kind != tc.want {
				t.Errorf("steps = %+v, want kind %s", p.Steps, tc.want)
			}
		})
	}
}

func TestRankNextStepsTokenKindFirst(t *testing.T) {
	p := RankNextSteps(NextStepsInput{
		ShellChains: []ShellChainFact{{Harness: "a", Calls: 100}},
		MainWork:    []MainWorkFact{{Harness: "a", Frontier: 100}},
		UnusedTools: []UnusedToolsFact{{Harness: "a", Tools: 1, Sessions: 20, Chars: 100, Tokens: 10}},
	})
	if got := strings.Join(stepIDs(p), ","); got != "deny-unused-tools/a,unwrapped-shell-chains/a,main-session-frontier-work/a" {
		t.Errorf("got %s", got)
	}
}

func TestUncutStepThresholdAndShape(t *testing.T) {
	mb := int64(1 << 20)
	fams := []UncutFamily{{"other", 2 * mb, 18201}, {"mcp-tool", mb / 2, 7}, {"git-log", mb / 4, 1}, {"go-test", mb / 8, 1}}
	tests := []struct {
		name string
		fact UncutFact
		ok   bool
	}{
		{"below one MiB is noise", UncutFact{Harness: "h", Families: []UncutFamily{{"other", mb - 1, 99}}}, false},
		{"no families", UncutFact{Harness: "h"}, false},
		{"at the threshold", UncutFact{Harness: "h", Families: []UncutFamily{{"other", mb, 3}}}, true},
		{"many families name three", UncutFact{Harness: "h", Families: fams}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, ok := uncutStep(tc.fact)
			if ok != tc.ok {
				t.Fatalf("ok = %v", ok)
			}
			if ok && (s.Command != UncutCandidatesCommand || s.Unit != "bytes" || s.Estimate || !strings.Contains(s.Gain, "not a promised saving")) {
				t.Errorf("step = %+v", s)
			}
		})
	}
	titles := []struct {
		name string
		fams []UncutFamily
		want string
	}{
		{"other is not a family and is said plainly", fams,
			"h: 3 command families passed 2.9 MiB uncut: mcp-tool (512.0 KiB, 7 runs), git-log (256.0 KiB, 1 run), go-test (128.0 KiB, 1 run); of that, 2.0 MiB in 18201 runs had no compressor (no compressor exists for these; the command ranks them by program)"},
		{"only other: no family count", []UncutFamily{{"other", 2 * mb, 5}},
			"h: 2.0 MiB passed uncut: 2.0 MiB in 5 runs had no compressor (no compressor exists for these; the command ranks them by program)"},
		{"no other: unchanged", []UncutFamily{{"mcp-tool", 2 * mb, 1}},
			"h: 1 command family passed 2.0 MiB uncut: mcp-tool (2.0 MiB, 1 run)"},
	}
	for _, tc := range titles {
		t.Run(tc.name, func(t *testing.T) {
			if s, _ := uncutStep(UncutFact{Harness: "h", Families: tc.fams}); s.Title != tc.want {
				t.Errorf("title = %q", s.Title)
			}
		})
	}
}

func TestUncutTitleNamesProgramsOfOther(t *testing.T) {
	mb := int64(1 << 20)
	f := UncutFact{Harness: "h", Families: []UncutFamily{{"other", 37 * mb, 26133}},
		OtherPrograms: []UncutProgram{{"grep", 12 * mb}, {"cat", 8 * mb}, {"python3", 4 * mb}, {"ls", mb}}}
	s, _ := uncutStep(f)
	want := "h: 37.0 MiB passed uncut: 37.0 MiB in 26133 runs had no compressor: grep (12.0 MiB), cat (8.0 MiB), python3 (4.0 MiB)"
	if s.Title != want {
		t.Errorf("title = %q", s.Title)
	}
}

func TestRareMCPStepText(t *testing.T) {
	s, ok := rareMCPStep(RareMCPFact{Harness: "claude-code", Server: "jira", Sessions: 25, CalledSessions: 1, Chars: 6000, Tokens: 1500})
	if !ok {
		t.Fatal("expected rareMCPStep to apply")
	}
	want := "claude-code: the MCP server `jira` was loaded in 25 sessions and called in only 1 session; consider deferring or disabling it in the harness's MCP settings (Downshift does not do this for you); if a task needs it, enable it again there"
	if s.ID != StepRareMCP || s.Title != want {
		t.Errorf("got ID=%q Title=%q, want %q", s.ID, s.Title, want)
	}
}
