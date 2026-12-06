// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/codex"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/core/decidertest"
	"github.com/tiagovilasboas/downshift-ai/internal/quota"
)

func TestHandleQuotaGovernsRewriteAndPreservesSiblings(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierSmall))
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "missing"))
	now := time.Now()
	used := 10.0
	s := quota.Snapshot{Version: 1, Harness: "codex", Source: "codex-transcript", ObservedAt: now.Add(-time.Second), ExpiresAt: now.Add(time.Minute), Windows: []quota.Window{{ID: "shared", Scope: "harness", UsedPercent: &used, ResetsAt: now.Add(time.Hour)}}}
	ev := withCatalogSession(codex.Event{Model: catID(core.TierFrontier), ToolInput: json.RawMessage(`{"message":"rename the userId variable to userIdentifier","task_name":"worker_agent_rename","fork_turns":"none","custom":{"keep":true}}`), UsageQuota: &s})
	out, _, d := codex.Handle(ev, cat)
	m := decodeUpdated(t, out)
	if m == nil || m["model"] != catID(core.TierSmall) || m["custom"] == nil || m["fork_turns"] != "none" || d.Session.QuotaStatus != "available" {
		t.Fatalf("funded rewrite lost siblings %+v %+v", m, d)
	}
	for _, tc := range []struct {
		name   string
		change func()
	}{
		{"exhausted", func() { used = 100 }},
		{"stale", func() { used = 10; s.ExpiresAt = now.Add(-time.Millisecond) }},
		{"cross harness", func() { s.ExpiresAt = now.Add(time.Minute); s.Harness = "cursor" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.change()
			out, _, _ := codex.Handle(ev, cat)
			if decodeUpdated(t, out) != nil {
				t.Fatal("unfunded rewrite/effort emitted")
			}
		})
	}
	ev.UsageQuota = nil
	ev.TranscriptPath = filepath.Join(t.TempDir(), "missing.jsonl")
	out, _, d = codex.Handle(ev, cat)
	if decodeUpdated(t, out) != nil || d.Session.QuotaStatus != "unknown" {
		t.Fatal("missing explicit transcript reopened legacy quota")
	}
}

func TestHandlePersistsFreshTranscriptQuotaToCache(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierSmall))
	now := time.Now().UTC().Truncate(time.Second)
	observedAt := now.Add(-10 * time.Second)
	resetAt := now.Add(time.Hour).Unix()

	transcript := filepath.Join(t.TempDir(), "rollout-2026-12-06T10-00-00-abc.jsonl")
	line, err := json.Marshal(map[string]any{
		"timestamp": observedAt,
		"type":      "event_msg",
		"payload": map[string]any{
			"type": "token_count",
			"rate_limits": map[string]any{
				"limit_id":  "codex",
				"primary":   map[string]any{"used_percent": 15.0, "resets_at": resetAt},
				"secondary": map[string]any{"used_percent": 30.0, "resets_at": resetAt},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(transcript, append(line, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}

	quotaFile := filepath.Join(t.TempDir(), "quota.json")
	t.Setenv("DOWNSHIFT_QUOTA_FILE", quotaFile)

	ev := withCatalogSession(codex.Event{
		Model:          catID(core.TierFrontier),
		TranscriptPath: transcript,
		ToolInput:      json.RawMessage(`{"message":"rename the userId variable to userIdentifier","task_name":"worker_agent_rename"}`),
	})
	out, _, d := codex.Handle(ev, cat)
	if decodeUpdated(t, out) == nil || d.Session.QuotaStatus != "available" {
		t.Fatalf("expected funded rewrite from transcript quota, got out=%+v decision=%+v", out, d)
	}

	stored, state := quota.LoadDetailed("codex")
	if state != quota.CachePresent || stored == nil {
		t.Fatalf("expected codex transcript quota to be persisted, got state=%v snap=%+v", state, stored)
	}
	if stored.Source != "codex-transcript" || !stored.ObservedAt.Equal(observedAt) {
		t.Fatalf("persisted snapshot mismatch: %+v", stored)
	}
	if stored.Evaluate("codex", catID(core.TierSmall), now) != quota.Available {
		t.Fatalf("persisted snapshot not available: %+v", stored)
	}

	// Unwritable quota path must never block or break hook routing (fail-open).
	blocker := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(blocker, "quota.json"))
	out, _, d = codex.Handle(ev, cat)
	if decodeUpdated(t, out) == nil || d.Session.QuotaStatus != "available" {
		t.Fatalf("unwritable quota.json broke hook routing: out=%+v decision=%+v", out, d)
	}
}
