// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package childend_test

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/childend"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// recordAtOnce records the same child end from several callers at the same
// moment, as a harness that runs its hooks in parallel does, and returns how
// many usage and child_ended events the log holds.
func recordAtOnce(t *testing.T, ce hookport.ChildEnd) (usage, ended int) {
	t.Helper()
	r := catalog.Load()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			<-start
			childend.Record(ce, "test", r)
		})
	}
	close(start)
	wg.Wait()
	events, err := telemetry.ReadEvents()
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range events {
		switch ev.Outcome {
		case telemetry.OutcomeUsage:
			usage++
		case telemetry.OutcomeChildEnded:
			ended++
		}
	}
	return usage, ended
}

// Two hooks for the same child can both read the log before either writes, so
// each finds nothing recorded: the usage was then counted twice.
func TestRecord_ParallelEndsOfOneChildAreCountedOnce(t *testing.T) {
	const harness, session, call, agent = "claude-code", "sess-1", "toolu_1", "agent-1"
	spent := &hookport.TokenUsage{InputTokens: 1000, OutputTokens: 200}
	for name, ce := range map[string]hookport.ChildEnd{
		"stop event": {
			Harness: harness, AgentKey: agent, SessionID: session, Model: "claude-sonnet-5-5", Usage: spent,
			Cumulative: true, Source: hookport.SourceTranscript, IsChild: true, Status: telemetry.ChildError,
		},
		"tool result": {
			Harness: harness, ToolUseID: call, SessionID: session, Model: "claude-sonnet-5-5", Usage: spent,
			Source: hookport.SourcePayload, IsChild: true, Status: telemetry.ChildCompleted,
		},
	} {
		t.Run(name, func(t *testing.T) {
			for range 5 {
				t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
				telemetry.Record(telemetry.Event{
					CorrelationID: "d1", Timestamp: time.Now().UTC().Add(-time.Minute).Format(time.RFC3339Nano),
					Harness: harness, Outcome: telemetry.OutcomeRewriteEmitted, Verdict: "DOWNSHIFT",
					FromModel: "claude-opus-5-5", ToModel: "claude-sonnet-5-5",
					SessionID: telemetry.HashSessionID(session), ToolUseHash: telemetry.HashSessionID(call),
				})
				if ce.Source == hookport.SourceTranscript {
					childend.Record(hookport.ChildEnd{
						Harness: harness, AgentKey: agent, ToolUseID: call, SessionID: session,
						ResolvedModel: "claude-sonnet-5-5", Source: hookport.SourcePayload, IsChild: true,
					}, "test", catalog.Load())
				}
				if usage, ended := recordAtOnce(t, ce); usage != 1 || ended != 1 {
					t.Fatalf("usage records = %d, child_ended records = %d, want 1 of each", usage, ended)
				}
			}
		})
	}
}

// The lock only avoids a duplicate: a holder that never lets go must neither
// lose the record nor hold the hook for long.
func TestRecord_StuckHolderDelaysButDoesNotDropTheRecord(t *testing.T) {
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	held, err := telemetry.LockChildEnds(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	start := time.Now()
	res := childend.Record(hookport.ChildEnd{
		Harness: "claude-code", ToolUseID: "toolu_1", SessionID: "sess-1", Model: "claude-sonnet-5-5",
		Usage: &hookport.TokenUsage{InputTokens: 10}, Source: hookport.SourcePayload, IsChild: true,
	}, "test", catalog.Load())
	if res.Usage == nil {
		t.Error("the usage was dropped")
	}
	if waited := time.Since(start); waited > 1500*time.Millisecond {
		t.Errorf("the hook waited %v", waited)
	}
}

// When transcript and payload ends for the same agent race concurrently, only
// one usage record is written.
func TestRecord_MixedTranscriptAndPayloadAreCountedOnce(t *testing.T) {
	const harness, session, call, agent = "claude-code", "sess-mix", "toolu_mix", "agent-mix"
	spent := &hookport.TokenUsage{InputTokens: 1000, OutputTokens: 200}
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	telemetry.Record(telemetry.Event{
		CorrelationID: "d-mix", Timestamp: time.Now().UTC().Add(-time.Minute).Format(time.RFC3339Nano),
		Harness: harness, Outcome: telemetry.OutcomeRewriteEmitted, Verdict: "DOWNSHIFT",
		FromModel: "claude-opus-5-5", ToModel: "claude-sonnet-5-5",
		SessionID: telemetry.HashSessionID(session), ToolUseHash: telemetry.HashSessionID(call),
	})
	ceTranscript := hookport.ChildEnd{
		Harness: harness, AgentKey: agent, SessionID: session, Model: "claude-sonnet-5-5", Usage: spent,
		Cumulative: true, Source: hookport.SourceTranscript, IsChild: true, Status: telemetry.ChildCompleted,
	}
	cePayload := hookport.ChildEnd{
		Harness: harness, AgentKey: agent, SessionID: session, Model: "claude-sonnet-5-5", Usage: spent,
		Source: hookport.SourcePayload, IsChild: true, Status: telemetry.ChildCompleted,
	}
	r := catalog.Load()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range 6 {
		ce := ceTranscript
		if i%2 == 1 {
			ce = cePayload
		}
		wg.Go(func() {
			<-start
			childend.Record(ce, "test", r)
		})
	}
	close(start)
	wg.Wait()
	events, err := telemetry.ReadEvents()
	if err != nil {
		t.Fatal(err)
	}
	usage := 0
	for _, ev := range events {
		if ev.Outcome == telemetry.OutcomeUsage {
			usage++
		}
	}
	if usage != 1 {
		t.Fatalf("usage records = %d, want 1", usage)
	}
}
