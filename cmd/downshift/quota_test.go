// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/quota"
)

func TestQuotaImportNativeAndStatuslineBridge(t *testing.T) {
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "quota.json"))
	reset := time.Now().Add(time.Hour).Unix()
	b, _ := json.Marshal(map[string]any{"rate_limits": map[string]any{"five_hour": map[string]any{"used_percentage": 25, "resets_at": reset}, "seven_day": map[string]any{"used_percentage": 100, "resets_at": reset}}})
	var out, errOut bytes.Buffer
	if rc := runQuota([]string{"claude-statusline"}, bytes.NewReader(b), &out, &errOut); rc != 0 {
		t.Fatalf("bridge rc%d %s", rc, errOut.String())
	}
	if out.String() != "5h 25% · 7d 100%\n" {
		t.Fatalf("unexpected status UI %s", out.String())
	}
	s, present := quota.Load("claude-code")
	if !present || s == nil || s.Evaluate("claude-code", "m", time.Now()) != quota.Exhausted {
		t.Fatal("native bridge did not persist real exhaustion")
	}
	out.Reset()
	if rc := runQuota([]string{"status", "--harness", "claude-code"}, strings.NewReader(""), &out, &errOut); rc != 0 || !strings.Contains(out.String(), `"status":"exhausted"`) {
		t.Fatalf("status %d %s", rc, out.String())
	}
	// A context-window-only payload cannot refresh this evidence's timestamp.
	previous := s.ObservedAt
	if rc := runQuota([]string{"claude-statusline"}, strings.NewReader(`{"context_window":{"used_percentage":0}}`), &out, &errOut); rc != 0 {
		t.Fatal(rc)
	}
	s, _ = quota.Load("claude-code")
	if !s.ObservedAt.Equal(previous) {
		t.Fatal("missing rate_limits renewed budget")
	}
}

func TestQuotaImportRejectsWrongHarnessAndNormalizesProvenance(t *testing.T) {
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "quota.json"))
	now := time.Now().UTC()
	used := 10.0
	s := quota.Snapshot{Version: 1, Harness: "cursor", Source: "codex-transcript", ObservedAt: now, ExpiresAt: now.Add(time.Minute), Windows: []quota.Window{{ID: "pool", Scope: "models", ModelIDs: []string{"runtime-model"}, UsedPercent: &used, ResetsAt: now.Add(time.Hour)}}}
	b, _ := json.Marshal(s)
	var out, errOut bytes.Buffer
	if rc := runQuota([]string{"import", "--harness", "codex", "--source", "normalized"}, bytes.NewReader(b), &out, &errOut); rc == 0 {
		t.Fatal("accepted wrong harness")
	}
	if rc := runQuota([]string{"import", "--harness", "cursor", "--source", "normalized"}, bytes.NewReader(b), &out, &errOut); rc != 0 {
		t.Fatalf("valid import rejected %s", errOut.String())
	}
	got, _ := quota.Load("cursor")
	if got.Source != "operator-normalized" {
		t.Fatal("operator JSON impersonated native collector")
	}
	s.ObservedAt = now.Add(time.Hour)
	s.ExpiresAt = s.ObservedAt.Add(time.Minute)
	b, _ = json.Marshal(s)
	if rc := runQuota([]string{"import", "--harness", "cursor", "--source", "normalized"}, bytes.NewReader(b), &out, &errOut); rc == 0 {
		t.Fatal("accepted future observation")
	}
}

func TestQuotaCollectGatedByCapability(t *testing.T) {
	run := func(h string) (int, string) {
		var out, errOut bytes.Buffer
		rc := runQuota([]string{"collect", "--harness", h, "--transcript", filepath.Join(t.TempDir(), "missing")}, strings.NewReader(""), &out, &errOut)
		return rc, errOut.String()
	}
	const want = "collect requires --harness codex [--transcript PATH]"
	if rc, msg := run("cursor"); rc != 2 || !strings.Contains(msg, want) {
		t.Fatalf("cursor: %d %q", rc, msg)
	}
	orig := harnessCaps
	defer func() { harnessCaps = orig }()
	harnessCaps = func(h string) (core.HarnessCapabilities, bool) {
		if h == "newharness" {
			return core.HarnessCapabilities{TranscriptQuota: true}, true
		}
		return orig(h)
	}
	if rc, msg := run("newharness"); strings.Contains(msg, want) {
		t.Fatalf("capable harness rejected: %d %q", rc, msg)
	}
}

// The status view carries the headroom verdict built from the same statusline
// snapshot, so a critical week window reads as critical here too.
func TestQuotaStatusCarriesClaudeHeadroom(t *testing.T) {
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "quota.json"))
	reset := time.Now().Add(time.Hour).Unix()
	b, _ := json.Marshal(map[string]any{"rate_limits": map[string]any{"five_hour": map[string]any{"used_percentage": 25, "resets_at": reset}, "seven_day": map[string]any{"used_percentage": 100, "resets_at": reset}}})
	var out, errOut bytes.Buffer
	if rc := runQuota([]string{"claude-statusline"}, bytes.NewReader(b), &out, &errOut); rc != 0 {
		t.Fatalf("bridge rc%d %s", rc, errOut.String())
	}
	out.Reset()
	if rc := runQuota([]string{"status", "--harness", "claude-code"}, strings.NewReader(""), &out, &errOut); rc != 0 {
		t.Fatalf("status rc%d %s", rc, errOut.String())
	}
	if !strings.Contains(out.String(), `"headroom":{"harness":"claude-code","strain":"critical","window":"week","used_pct":100}`) {
		t.Fatalf("status lacks the headroom verdict: %s", out.String())
	}
}

func TestQuotaCollectAutoDiscoversLatestCodexTranscript(t *testing.T) {
	codexHome := t.TempDir()
	sessionsDir := filepath.Join(codexHome, "sessions")
	quotaFile := filepath.Join(t.TempDir(), "quota.json")
	t.Setenv("CODEX_HOME", codexHome)
	t.Setenv("DOWNSHIFT_QUOTA_FILE", quotaFile)

	now := time.Now().UTC().Truncate(time.Second)
	resetAt := now.Add(time.Hour).Unix()
	writeRollout := func(rel string, observedAt, modTime time.Time, primaryUsed float64) {
		t.Helper()
		p := filepath.Join(sessionsDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		line, err := json.Marshal(map[string]any{
			"timestamp": observedAt,
			"type":      "event_msg",
			"payload": map[string]any{
				"type": "token_count",
				"rate_limits": map[string]any{
					"limit_id":  "codex",
					"primary":   map[string]any{"used_percent": primaryUsed, "resets_at": resetAt},
					"secondary": map[string]any{"used_percent": 10.0, "resets_at": resetAt},
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, append(line, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, modTime, modTime); err != nil {
			t.Fatal(err)
		}
	}

	writeRollout("2026/12/05/rollout-2026-12-05T10-00-00-old.jsonl", now.Add(-2*time.Minute), now.Add(-2*time.Minute), 80)
	writeRollout("2026/12/06/rollout-2026-12-06T10-00-00-new.jsonl", now.Add(-20*time.Second), now.Add(-20*time.Second), 25)

	var out, errOut bytes.Buffer
	rc := runQuota([]string{"collect", "--harness", "codex"}, strings.NewReader(""), &out, &errOut)
	if rc != 0 {
		t.Fatalf("collect without --transcript failed: rc=%d stderr=%q", rc, errOut.String())
	}
	s, state := quota.LoadDetailed("codex")
	if state != quota.CachePresent || s == nil {
		t.Fatalf("expected persisted codex snapshot, got (%+v, %v)", s, state)
	}
	if s.Source != "codex-transcript" || len(s.Windows) == 0 || s.Windows[0].UsedPercent == nil || *s.Windows[0].UsedPercent != 25 {
		t.Fatalf("expected newest rollout snapshot (25%%), got %+v", s)
	}
}

func TestQuotaStatusAntigravityEmptyAndSpecificModel(t *testing.T) {
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "quota.json"))
	reset := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	payload := `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Gemini Models","buckets":[{"id":"gemini-5h","remaining_fraction":0.8,"reset_time":"` + reset + `"}]},{"name":"Claude and GPT models","buckets":[{"id":"3p-5h","remaining_fraction":1.0}]}]}}}`
	var out, errOut bytes.Buffer
	if rc := runQuota([]string{"import", "--harness", "antigravity", "--source", "antigravity-usage"}, strings.NewReader(payload), &out, &errOut); rc != 0 {
		t.Fatalf("import rc=%d %s", rc, errOut.String())
	}

	out.Reset()
	if rc := runQuota([]string{"status", "--harness", "antigravity"}, strings.NewReader(""), &out, &errOut); rc != 0 {
		t.Fatalf("status rc=%d %s", rc, errOut.String())
	}
	if !strings.Contains(out.String(), `"status":"available"`) {
		t.Fatalf("empty --model status = %s, want available", out.String())
	}

	out.Reset()
	if rc := runQuota([]string{"status", "--harness", "antigravity", "--model", "gemini-4-neon-medium"}, strings.NewReader(""), &out, &errOut); rc != 0 {
		t.Fatalf("status with model rc=%d %s", rc, errOut.String())
	}
	if !strings.Contains(out.String(), `"status":"available"`) {
		t.Fatalf("effort-suffixed --model status = %s, want available", out.String())
	}

	out.Reset()
	if rc := runQuota([]string{"status", "--harness", "antigravity", "--model", "unknown-model"}, strings.NewReader(""), &out, &errOut); rc != 0 {
		t.Fatalf("status with unknown model rc=%d %s", rc, errOut.String())
	}
	if !strings.Contains(out.String(), `"status":"unknown"`) {
		t.Fatalf("unlisted --model status = %s, want unknown", out.String())
	}
}
