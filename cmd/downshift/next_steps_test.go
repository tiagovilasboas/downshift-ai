// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

const chainStepText = "have the agent run test, build and git commands on their own"

// seedChainSkips writes n metachar skips whose command named an allowlisted
// family, the evidence of the shell-chain step.
func seedChainSkips(t *testing.T, harness string, n int) {
	t.Helper()
	p, err := execwrap.SkipsPath()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < n; i++ {
		ev := execwrap.SkipEvent{Reason: execwrap.SkipMetachar, Harness: harness, Metachar: "pipe", Family: "go-test"}
		if err := execwrap.AppendSkipEvent(p, ev, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNextStepsInReportTextMarkdownAndJSON(t *testing.T) {
	whyFixtureEnv(t)
	seedChainSkips(t, "claude-code", 30)

	text := runReportOut(t, "--text")
	if !strings.Contains(text, "NEXT STEPS") || !strings.Contains(text, "1. claude-code: "+chainStepText) {
		t.Errorf("text report lacks the block:\n%s", text)
	}
	md := runReportOut(t)
	head, _, _ := strings.Cut(md, "## Compaction savings per harness")
	if !strings.Contains(head, "## Next steps\n\n"+nextStepsNotTokens+"\n1. claude-code: "+chainStepText) || !strings.Contains(head, "30 calls, measured here; token saving not measured") {
		t.Errorf("markdown block missing or not before the Compactor section:\n%s", head)
	}
	var out struct {
		NextSteps []accounting.NextStep `json:"next_steps"`
		Partial   *bool                 `json:"next_steps_partial"`
	}
	if err := json.Unmarshal([]byte(runReportOut(t, "--json")), &out); err != nil {
		t.Fatal(err)
	}
	if out.Partial == nil || len(out.NextSteps) == 0 || out.NextSteps[0].ID != accounting.StepShellChains ||
		out.NextSteps[0].Kind != accounting.KindUnmeasured || out.NextSteps[0].Unit != "calls" || out.NextSteps[0].Basis != accounting.BasisMeasured || out.NextSteps[0].Estimate {
		t.Errorf("json next_steps = %+v partial=%v", out.NextSteps, out.Partial)
	}
}

func TestNextStepsEmptyState(t *testing.T) {
	whyFixtureEnv(t)
	text := runReportOut(t, "--text")
	if !strings.Contains(text, nextStepsEmpty) {
		t.Errorf("empty state line missing:\n%s", text)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal([]byte(runReportOut(t, "--json")), &out); err != nil {
		t.Fatal(err)
	}
	if string(out["next_steps"]) != "[]" {
		t.Errorf("next_steps = %s, want []", out["next_steps"])
	}
}

func TestNextStepsInSession(t *testing.T) {
	whyFixtureEnv(t)
	seedChainSkips(t, "claude-code", 20)
	got, errOut, rc := sessionCmd(t)
	if rc != 0 {
		t.Fatalf("rc=%d %s", rc, errOut)
	}
	if !strings.Contains(got, "Next steps (last 30 days") || !strings.Contains(got, "1. claude-code: "+chainStepText) {
		t.Errorf("session lacks the block:\n%s", got)
	}
}

func TestShellChainFactsHonorCapabilities(t *testing.T) {
	now := time.Now()
	old := now.AddDate(0, 0, -40).Format(time.RFC3339)
	skips := []execwrap.SkipEvent{
		{TS: now.Format(time.RFC3339), Reason: execwrap.SkipMetachar, Harness: "claude-code", Family: "go-test"},
		{TS: now.Format(time.RFC3339), Reason: execwrap.SkipMetachar, Harness: "claude-code"}, // no allowlisted command in it
		{TS: old, Reason: execwrap.SkipMetachar, Harness: "claude-code", Family: "go-test"},   // outside the window
		{TS: now.Format(time.RFC3339), Reason: execwrap.SkipMetachar, Harness: "kirocrew", Family: "go-test"},
	}
	got := shellChainFacts(skips, now.AddDate(0, 0, -30))
	for _, f := range got {
		caps, _ := core.CapsFor(f.Harness)
		if !caps.CanRewriteShellCommand {
			t.Errorf("%s cannot rewrite a shell command but got a step", f.Harness)
		}
	}
	if len(got) != 1 || got[0].Harness != "claude-code" || got[0].Calls != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestAddFixedContextFactsPartialRead(t *testing.T) {
	short := func(core.NamedCaps) fixedSessions {
		return fixedSessions{sessions: make([]fixedcontext.Session, 3), truncated: true}
	}
	var in accounting.NextStepsInput
	addFixedContextFacts(&in, t.TempDir(), short)
	if !in.Partial || len(in.UnusedTools) != 0 || len(in.UnusedMCP) != 0 {
		t.Errorf("a cut read must judge nothing and mark partial: %+v", in)
	}
}

func TestEffortFactsLastRecordPerChild(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	events := []telemetry.Event{
		{Timestamp: now, Harness: "claude-code", Outcome: telemetry.OutcomeUsage, AgentHash: "a", FinalEffort: "high"},
		{Timestamp: now, Harness: "claude-code", Outcome: telemetry.OutcomeUsage, AgentHash: "a", FinalEffort: "medium"},
		{Timestamp: now, Harness: "claude-code", Outcome: telemetry.OutcomeUsage, AgentHash: "b", FinalEffort: "inherit"},
		{Timestamp: now, Harness: "claude-code", Outcome: "allow", FinalEffort: "low"},
	}
	got := effortFacts(events, time.Time{})
	if len(got) != 1 || got[0].ByLevel["medium"] != 1 || len(got[0].ByLevel) != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestNextStepsLinesGroupByKind(t *testing.T) {
	tok := accounting.NextStep{ID: "a", Title: "tok", Kind: accounting.KindTokens, Gain: "g"}
	quota := accounting.NextStep{ID: "b", Title: "quota", Kind: accounting.KindQuota, Gain: "g"}
	unm := accounting.NextStep{ID: "c", Title: "unm", Kind: accounting.KindUnmeasured, Gain: "g"}
	tests := []struct {
		name  string
		steps []accounting.NextStep
		want  []string
	}{
		{"tokens only: no sub-heading", []accounting.NextStep{tok}, []string{"1. tok (g)."}},
		{"tokens then others: one sub-heading, numbering continues", []accounting.NextStep{tok, quota, unm},
			[]string{"1. tok (g).", nextStepsNotTokens, "2. quota (g).", "3. unm (g)."}},
		{"others only: sub-heading first", []accounting.NextStep{unm}, []string{nextStepsNotTokens, "1. unm (g)."}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := nextStepsLines(tc.steps, false)
			if strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUncutFacts(t *testing.T) {
	now := time.Now()
	ts := now.Format(time.RFC3339Nano)
	old := now.AddDate(0, 0, -90).Format(time.RFC3339Nano)
	mb := int64(1 << 20)
	ev := func(h string, f execwrap.Family, raw int64, pass string, compacted bool, at string) execwrap.Event {
		return execwrap.Event{TS: at, Harness: h, Family: f, RawBytes: raw, EmittedBytes: raw, Passthrough: pass, Compacted: compacted}
	}
	events := []execwrap.Event{
		ev("claude-code", "", 2*mb, execwrap.PassthroughUnrecognized, false, ts),
		ev("claude-code", "", mb, "", false, ts),
		ev("claude-code", execwrap.FamilyMCPTool, mb, execwrap.PassthroughUnrecognized, false, ts),
		ev("claude-code", "go-test", 9*mb, "", true, ts),                               // compacted: not uncut
		ev("claude-code", "go-test", 9*mb, execwrap.PassthroughNonZeroExit, false, ts), // failed, kept on purpose
		ev("claude-code", "git-log", 9*mb, execwrap.PassthroughSmallOutput, false, ts),
		ev("claude-code", execwrap.FamilyFetchTool, 9*mb, execwrap.PassthroughNoRetrieve, false, ts), // whole on purpose
		ev("claude-code", "other-old", 9*mb, execwrap.PassthroughUnrecognized, false, old),           // out of window
		ev("codex", "go-build", 3*mb, execwrap.PassthroughUnrecognized, false, ts),
		ev("", "x", 9*mb, execwrap.PassthroughUnrecognized, false, ts),
		ev(execwrap.HarnessUnknown, "x", 9*mb, execwrap.PassthroughUnrecognized, false, ts),
	}
	facts := uncutFacts(events, now.AddDate(0, 0, -30))
	if len(facts) != 2 || facts[0].Harness != "claude-code" || facts[1].Harness != "codex" {
		t.Fatalf("facts = %+v", facts)
	}
	cc := facts[0].Families
	if len(cc) != 2 || cc[0].Family != "other" || cc[0].Bytes != 3*mb || cc[0].Runs != 2 || cc[1].Family != "mcp-tool" {
		t.Errorf("claude-code families = %+v", cc)
	}
	plan := accounting.RankNextSteps(accounting.NextStepsInput{Uncut: facts})
	if len(plan.Steps) != 2 {
		t.Fatalf("steps = %+v", plan.Steps)
	}
	line := nextStepLine(0, plan.Steps[0])
	want := "claude-code: 1 command family passed 4.0 MiB uncut: mcp-tool (1.0 MiB, 1 run); of that, 3.0 MiB in 2 runs had no compressor"
	if !strings.Contains(line, want) || !strings.Contains(line, "`downshift learning suggestions`") {
		t.Errorf("line = %s", line)
	}
}

func TestUncutFactsDirectAndPostRun(t *testing.T) {
	mb := int64(1 << 20)
	ts := time.Now().UTC().Format(time.RFC3339)
	base := execwrap.Event{TS: ts, Harness: "claude-code", Family: "go-build", RawBytes: 4 * mb, EmittedBytes: 4 * mb, Passthrough: execwrap.PassthroughUnrecognized}
	tests := []struct {
		name  string
		tweak func(*execwrap.Event)
		want  int64
	}{
		{"hook row counts whole", func(e *execwrap.Event) { e.Entry = execwrap.EntryHook }, 4 * mb},
		{"direct row naming a harness is left out", func(e *execwrap.Event) { e.Entry = execwrap.EntryDirect }, 0},
		{"post-run row counts what the harness would show", func(e *execwrap.Event) {
			e.Entry = execwrap.EntryPostToolUse
			e.Limit = execwrap.OutputLimit{InlineBytes: 1000, OverflowBytes: 2000}
		}, 2000},
		{"post-run wc is whole by design", func(e *execwrap.Event) {
			e.Entry, e.Family = execwrap.EntryPostToolUse, execwrap.FamilyWc
		}, 0},
		{"post-run agent-desktop is whole by design", func(e *execwrap.Event) {
			e.Entry, e.Family = execwrap.EntryPostToolUse, execwrap.FamilyAgentDesktop
		}, 0},
		{"wrapped agent-desktop has a compressor", func(e *execwrap.Event) {
			e.Entry, e.Family = execwrap.EntryHook, execwrap.FamilyAgentDesktop
		}, 4 * mb},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := base
			tc.tweak(&e)
			var got int64
			for _, f := range uncutFacts([]execwrap.Event{e}, time.Time{}) {
				for _, fam := range f.Families {
					got += fam.Bytes
				}
			}
			if got != tc.want {
				t.Errorf("bytes = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestUncutFactsSplitOtherByProgram(t *testing.T) {
	now := time.Now()
	ts := now.Format(time.RFC3339Nano)
	mb := int64(1 << 20)
	ev := func(prog string, raw int64) execwrap.Event {
		return execwrap.Event{TS: ts, Harness: "claude-code", RawBytes: raw, EmittedBytes: raw, Passthrough: execwrap.PassthroughUnrecognized, Program: prog}
	}
	facts := uncutFacts([]execwrap.Event{ev("grep", 2*mb), ev("grep", mb), ev("cat", 2*mb), ev("", mb)}, now.AddDate(0, 0, -30))
	if len(facts) != 1 || len(facts[0].OtherPrograms) != 3 {
		t.Fatalf("facts = %+v", facts)
	}
	p := facts[0].OtherPrograms
	if p[0].Name != "grep" || p[0].Bytes != 3*mb || p[1].Name != "cat" || p[2].Name != accounting.UncutUnknownProgram {
		t.Errorf("programs = %+v", p)
	}
	plan := accounting.RankNextSteps(accounting.NextStepsInput{Uncut: facts})
	if len(plan.Steps) != 1 || !strings.Contains(plan.Steps[0].Title, "had no compressor: grep (3.0 MiB), cat (2.0 MiB), unknown program (1.0 MiB)") {
		t.Errorf("steps = %+v", plan.Steps)
	}
}

// A run with no compressor counts only when it is over the size a cut applies
// from: thousands of small outputs are not something to act on.
func TestUncutFactsSkipSmallRunsWithNoCompressor(t *testing.T) {
	ts := time.Now().UTC().Format(time.RFC3339)
	ev := func(f execwrap.Family, raw int64) execwrap.Event {
		return execwrap.Event{TS: ts, Harness: "claude-code", Entry: execwrap.EntryPostToolUse, Family: f, RawBytes: raw, EmittedBytes: raw, Passthrough: execwrap.PassthroughUnrecognized, Prog: "curl"}
	}
	limit := int64(execwrap.PostRunDefaultThreshold)
	facts := uncutFacts([]execwrap.Event{ev("", limit), ev("other", 10), ev("", limit+1), ev("go-build", 10)}, time.Time{})
	if len(facts) != 1 || len(facts[0].Families) != 2 {
		t.Fatalf("facts = %+v", facts)
	}
	other, build := facts[0].Families[0], facts[0].Families[1]
	if other.Family != accounting.UncutFamilyOther || other.Runs != 1 || other.Bytes != limit+1 {
		t.Errorf("no-compressor bucket = %+v, want the one run over the limit", other)
	}
	if build.Family != "go-build" || build.Runs != 1 {
		t.Errorf("a family with a compressor counts at any size, got %+v", build)
	}
	if p := facts[0].OtherPrograms; len(p) != 1 || p[0].Bytes != limit+1 {
		t.Errorf("programs = %+v", p)
	}
}

// A read of several files is kept whole up to 16 KiB on purpose, and the row does
// not say how many files it read, so only a longer file read counts as uncut. A
// heredoc command is no file read, even when cat writes the document.
func TestUncutFactsSkipFileReadsKeptWhole(t *testing.T) {
	ts := time.Now().UTC().Format(time.RFC3339)
	ev := func(f execwrap.Family, prog string, raw int64) execwrap.Event {
		return execwrap.Event{TS: ts, Harness: "claude-code", Entry: execwrap.EntryPostToolUse, Family: f, RawBytes: raw, EmittedBytes: raw, Passthrough: execwrap.PassthroughUnrecognized, Prog: prog}
	}
	limit := int64(execwrap.OutputFiles.PostRunThreshold())
	facts := uncutFacts([]execwrap.Event{
		ev("other", "cat", 10_022), ev("other", "sed", limit), ev(execwrap.FamilyFileRead, "", limit),
		ev("other", "cat", limit+1), ev(execwrap.FamilyFileRead, "", limit+2),
	}, time.Time{})
	if len(facts) != 1 || len(facts[0].Families) != 2 {
		t.Fatalf("facts = %+v", facts)
	}
	if f := facts[0].Families; f[0].Bytes != limit+2 || f[1].Bytes != limit+1 || f[0].Runs+f[1].Runs != 2 {
		t.Errorf("families = %+v, want one run each over %d bytes", f, limit)
	}
	heredoc := ev("other", "cat", 10_022)
	heredoc.Kind = execwrap.KindHeredoc
	if got := uncutFacts([]execwrap.Event{heredoc}, time.Time{}); len(got) != 1 {
		t.Errorf("facts = %+v, want the heredoc run over the default threshold", got)
	}
}

func TestUncutProgramFallsBackToCodes(t *testing.T) {
	for _, tc := range []struct {
		ev   execwrap.Event
		want string
	}{
		{execwrap.Event{Program: "cd", Prog: "sed", Head: "sed"}, "sed"}, // `cd x && sed ...`
		{execwrap.Event{Program: "graphify", Prog: "unknown", Head: "unknown"}, "graphify"},
		{execwrap.Event{Program: "cd", Prog: "unknown", Head: "unknown"}, accounting.UncutUnknownProgram},
		{execwrap.Event{Prog: "sed", Head: "cat"}, "sed"},
		{execwrap.Event{Program: "source", Prog: "source", Head: "source"}, "source"}, // the script's output
		{execwrap.Event{Head: "cat"}, "cat"},
		{execwrap.Event{Prog: "unknown", Head: "unknown"}, accounting.UncutUnknownProgram},
		{execwrap.Event{}, accounting.UncutUnknownProgram},
	} {
		if got := uncutProgram(tc.ev); got != tc.want {
			t.Errorf("uncutProgram(%+v) = %q, want %q", tc.ev, got, tc.want)
		}
	}
}
