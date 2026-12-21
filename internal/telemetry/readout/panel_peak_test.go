// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package readout

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

func TestPanelPeakContextTokens(t *testing.T) {
	session := strings.Repeat("d", 64)
	decision := func(corr, toolUse string) telemetry.Event {
		return telemetry.Event{
			Harness: "claude-code", SessionID: session, Outcome: telemetry.OutcomeRewriteEmitted, Tier: "MID",
			FromModel: "claude-opus-5-5", ToModel: "claude-sonnet-5-5", CorrelationID: corr,
			Timestamp: "2026-10-20T10:00:00Z", ToolUseHash: ToolUseKey(toolUse),
		}
	}
	usage := func(harness, linked string, peak *int64, outcome string) telemetry.Event {
		return telemetry.Event{
			Harness: harness, SessionID: session, Outcome: outcome, LinkedDecision: linked,
			FromModel: "claude-sonnet-5-5", ToModel: "claude-sonnet-5-5", PeakContextTokens: peak,
			Timestamp: "2026-10-20T10:00:05Z",
		}
	}
	p := func(n int64) *int64 { return &n }

	t.Setenv(contextpeak.ThresholdEnv, "150000")
	events := []telemetry.Event{
		decision("corr-1", "toolu_1"),
		usage("claude-code", "corr-1", p(120_000), telemetry.OutcomeUsage),
		usage("claude-code", "corr-1", p(212_400), telemetry.OutcomeUsage),
		usage("claude-code", "corr-1", p(180_000), telemetry.OutcomeUsage),
		usage("claude-code", "corr-1", p(999_000), telemetry.OutcomeResolved), // non-usage ignored
		usage("codex", "corr-1", p(888_000), telemetry.OutcomeUsage),          // other harness ignored
		decision("corr-2", "toolu_2"),
		usage("claude-code", "corr-2", p(0), telemetry.OutcomeUsage), // non-positive ignored
		usage("claude-code", "", p(777_000), telemetry.OutcomeUsage), // unlinked ignored
	}

	v := BuildPanel(events, session)
	if v.ContextPeakThreshold != 150_000 {
		t.Fatalf("ContextPeakThreshold = %d, want 150000", v.ContextPeakThreshold)
	}
	if len(v.Spawns) != 2 {
		t.Fatalf("spawns = %d, want 2", len(v.Spawns))
	}
	if v.Spawns[0].PeakContextTokens != 212_400 {
		t.Fatalf("spawns[0].PeakContextTokens = %d, want 212400", v.Spawns[0].PeakContextTokens)
	}
	if v.Spawns[1].PeakContextTokens != 0 {
		t.Fatalf("spawns[1].PeakContextTokens = %d, want 0", v.Spawns[1].PeakContextTokens)
	}

	raw0, err := json.Marshal(v.Spawns[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw0), `"peak_context_tokens":212400`) {
		t.Fatalf("spawn[0] JSON = %s, want peak_context_tokens", raw0)
	}
	raw1, err := json.Marshal(v.Spawns[1])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw1), "peak_context_tokens") {
		t.Fatalf("spawn[1] JSON = %s, must omit unmeasured peak_context_tokens", raw1)
	}
	rawView, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawView), `"context_peak_threshold":150000`) {
		t.Fatalf("view JSON = %s, want context_peak_threshold", rawView)
	}
}
