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
	if !strings.Contains(head, "## Next steps\n\n1. claude-code: "+chainStepText) || !strings.Contains(head, "30 calls, measured here; token saving not measured") {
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
		out.NextSteps[0].Unit != "calls" || out.NextSteps[0].Basis != accounting.BasisMeasured || out.NextSteps[0].Estimate {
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
