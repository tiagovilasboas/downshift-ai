// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package childend

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

func TestSetPeakContext_CountOnlyAndAbsentWhenUnknown(t *testing.T) {
	ev := buildUsageEvent("claude-code", telemetry.TokenUsage{InputTokens: 10}, "", "s", "test", nil, nil, time.Now())
	setPeakContext(&ev, hookport.ChildEnd{PeakContextTokens: 180020, AgentKey: "agent-x"})
	if ev.PeakContextTokens == nil || *ev.PeakContextTokens != 180020 {
		t.Fatalf("PeakContextTokens = %v, want 180020", ev.PeakContextTokens)
	}
	raw, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"peak_context_tokens":180020`) {
		t.Fatalf("json lacks peak_context_tokens: %s", raw)
	}
	if strings.Contains(string(raw), ".jsonl") || strings.Contains(string(raw), "agent-x") {
		t.Fatalf("usage record carries a path or raw id: %s", raw)
	}

	none := buildUsageEvent("claude-code", telemetry.TokenUsage{InputTokens: 10}, "", "s", "test", nil, nil, time.Now())
	setPeakContext(&none, hookport.ChildEnd{})
	raw, _ = json.Marshal(none)
	if none.PeakContextTokens != nil || strings.Contains(string(raw), "peak_context_tokens") {
		t.Fatalf("unknown peak must stay absent: %s", raw)
	}
}
