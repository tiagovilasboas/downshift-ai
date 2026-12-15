// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package childend_test

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/childend"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// A child that called an advisor model records those calls beside its own
// tokens, never inside them, and a later stop records only their growth. Before
// this, the advisor's tokens (58k uncached Opus input for one call in a real
// Claude Code 2.1.328 subagent) were missing from the child's cost.
func TestRecord_AdvisorCallsGrowWithTheChild(t *testing.T) {
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	r := catalog.Load()
	stop := func(total hookport.TokenUsage, advisor ...telemetry.AdvisorUsage) childend.Result {
		return childend.Record(hookport.ChildEnd{
			Harness: "claude-code", AgentKey: "agent-1", SessionID: "sess-1", Model: "claude-sonnet-5-5",
			Usage: &total, Advisor: advisor, Cumulative: true, Source: hookport.SourceTranscript, IsChild: true,
		}, "test", r)
	}
	opus := func(calls, in, out int64) telemetry.AdvisorUsage {
		return telemetry.AdvisorUsage{Model: "claude-opus-5-5", Calls: calls, InputTokens: in, OutputTokens: out}
	}

	first := stop(hookport.TokenUsage{InputTokens: 3, OutputTokens: 274, CachedTokens: 114140}, opus(1, 58468, 680))
	if first.Usage == nil {
		t.Fatal("the first stop was not recorded")
	}
	if got := *first.Usage.InputTokens; got != 3 {
		t.Errorf("child input = %d, want 3: advisor tokens must stay out of the child's own counts", got)
	}
	if want := []telemetry.AdvisorUsage{opus(1, 58468, 680)}; !reflect.DeepEqual(first.Usage.Advisor, want) {
		t.Errorf("advisor = %+v, want %+v", first.Usage.Advisor, want)
	}
	if !strings.Contains(first.Line, "advisor") || !strings.Contains(first.Line, "1 call") {
		t.Errorf("the child-end line does not name the advisor call: %q", first.Line)
	}

	if again := stop(hookport.TokenUsage{InputTokens: 3, OutputTokens: 274, CachedTokens: 114140}, opus(1, 58468, 680)); again.Usage != nil {
		t.Fatalf("a repeated stop with nothing new was recorded: %+v", again.Usage)
	}
	resumed := stop(hookport.TokenUsage{InputTokens: 5, OutputTokens: 400, CachedTokens: 130000}, opus(2, 120000, 1500))
	if resumed.Usage == nil {
		t.Fatal("the resumed child's growth was dropped")
	}
	if want := []telemetry.AdvisorUsage{opus(1, 61532, 820)}; !reflect.DeepEqual(resumed.Usage.Advisor, want) {
		t.Errorf("advisor growth = %+v, want %+v", resumed.Usage.Advisor, want)
	}

	events, _ := telemetry.ReadEvents()
	var sum []telemetry.AdvisorUsage
	for _, ev := range events {
		if ev.Outcome == telemetry.OutcomeUsage {
			sum = telemetry.AddAdvisor(sum, ev.Advisor)
		}
	}
	if want := []telemetry.AdvisorUsage{opus(2, 120000, 1500)}; !reflect.DeepEqual(sum, want) {
		t.Fatalf("advisor over all records = %+v, want the final transcript %+v", sum, want)
	}
}
