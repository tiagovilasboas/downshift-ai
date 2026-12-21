// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// agyGroup builds one usage group; reset "" means the bucket has no reset_time.
func agyGroup(name, bucket, remaining, reset string) string {
	r := ""
	if reset != "" {
		r = `,"reset_time":"` + reset + `"`
	}
	return `{"name":"` + name + `","buckets":[{"id":"` + bucket + `","remaining_fraction":` + remaining + r + `}]}`
}

func agyUsage(groups ...string) []byte {
	out := `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[`
	for i, g := range groups {
		if i > 0 {
			out += ","
		}
		out += g
	}
	return []byte(out + `]}}}`)
}

func stubAgyCatalog(t *testing.T) {
	t.Helper()
	prev := agyCatalogEntries
	t.Cleanup(func() { agyCatalogEntries = prev })
	agyCatalogEntries = func() []catalog.Entry {
		return []catalog.Entry{
			{ID: "g-small", Family: "gemini-lite", Provider: "google", Harness: "antigravity"},
			{ID: "g-pro", Aliases: []string{"g-pro-alias"}, Family: "gemini-premium", Efforts: []string{"low", "medium", "high"}, Provider: "google", Harness: "antigravity"},
			{ID: "c-mid", Family: "claude-sonnet", Efforts: []string{"low", "high"}, Provider: "anthropic", Harness: "antigravity"},
			{ID: "gpt-mid", Family: "gpt-5", Provider: "openai", Harness: "antigravity"},
			{ID: "foreign", Family: "gemini-x", Provider: "google", Harness: "gemini-cli"},
		}
	}
}

// TestAntigravityPoolScopes: each usage pool holds only the models it covers.
// Before the fix every bucket had harness scope, so one exhausted Claude pool
// held every Gemini model too.
func TestAntigravityPoolScopes(t *testing.T) {
	stubAgyCatalog(t)
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	const reset = "2026-12-15T16:00:00Z"
	gemini := agyGroup("Gemini", "gemini-5h", "0.7", reset)
	cases := []struct {
		name  string
		raw   []byte
		model string
		want  Status
	}{
		{"claude exhausted, gemini free", agyUsage(gemini, agyGroup("Claude", "claude-5h", "0", reset)), "g-small", Available},
		{"claude exhausted, gemini alias free", agyUsage(gemini, agyGroup("Claude", "claude-5h", "0", reset)), "g-pro-alias", Available},
		{"claude exhausted holds claude", agyUsage(gemini, agyGroup("Claude", "claude-5h", "0", reset)), "c-mid", Exhausted},
		{"real group names: claude and gpt exhausted leaves gemini free", agyUsage(agyGroup("Gemini Models", "gemini-5h", "0.7", reset), agyGroup("Claude and GPT models", "3p-5h", "0", reset)), "g-pro-medium", Available},
		{"real group names: claude and gpt exhausted leaves gemini alias effort free", agyUsage(agyGroup("Gemini Models", "gemini-5h", "0.7", reset), agyGroup("Claude and GPT models", "3p-5h", "0", reset)), "g-pro-alias-high", Available},
		{"real group names: claude and gpt exhausted holds claude effort", agyUsage(agyGroup("Gemini Models", "gemini-5h", "0.7", reset), agyGroup("Claude and GPT models", "3p-5h", "0", reset)), "c-mid-high", Exhausted},
		{"real group names: claude and gpt exhausted holds gpt", agyUsage(agyGroup("Gemini Models", "gemini-5h", "0.7", reset), agyGroup("Claude and GPT models", "3p-5h", "0", reset)), "gpt-mid", Exhausted},
		{"real group names: gemini models exhausted holds gemini effort, leaves claude free", agyUsage(agyGroup("Gemini Models", "gemini-5h", "0", reset), agyGroup("Claude and GPT models", "3p-5h", "0.9", reset)), "g-pro-medium", Exhausted},
		{"real group names: gemini models exhausted leaves claude effort free", agyUsage(agyGroup("Gemini Models", "gemini-5h", "0", reset), agyGroup("Claude and GPT models", "3p-5h", "0.9", reset)), "c-mid-low", Available},
		{"3p exhausted, gemini free", agyUsage(gemini, agyGroup("3p", "3p-5h", "0", reset)), "g-pro", Available},
		{"3p exhausted holds claude", agyUsage(gemini, agyGroup("3p", "3p-5h", "0", reset)), "c-mid", Exhausted},
		{"claude used without reset holds only claude", agyUsage(gemini, agyGroup("Claude", "claude-5h", "0.5", "")), "c-mid", Unknown},
		{"claude used without reset, gemini free", agyUsage(gemini, agyGroup("Claude", "claude-5h", "0.5", "")), "g-small", Available},
		{"untouched claude pool is available", agyUsage(gemini, agyGroup("Claude", "claude-5h", "1", "")), "c-mid", Available},
		{"unmapped pool exhausted holds the harness", agyUsage(gemini, agyGroup("Mystery", "m-5h", "0", reset)), "g-small", Exhausted},
		{"other harness row not covered", agyUsage(gemini), "foreign", Unknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := ParseNative("antigravity-usage", tc.raw, now, 5*time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if got := s.Evaluate("antigravity", tc.model, now); got != tc.want {
				t.Fatalf("Evaluate(%q) = %q, want %q; windows %+v", tc.model, got, tc.want, s.Windows)
			}
		})
	}
}

// TestAntigravityPoolScopesRealCatalog runs the mapping on the embedded
// catalog rows: a Claude pool at 100% must not hold the Gemini models.
func TestAntigravityPoolScopesRealCatalog(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	const reset = "2026-12-15T16:00:00Z"
	raw := agyUsage(agyGroup("Gemini Models", "gemini-5h", "0.6", reset), agyGroup("Claude and GPT models", "3p-5h", "0", reset))
	s, err := ParseNative("antigravity-usage", raw, now, 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range s.Windows {
		if w.Scope != "models" {
			t.Fatalf("window %q has scope %q, want models", w.ID, w.Scope)
		}
	}
	for _, m := range []string{
		"flash_lite", "flash_lite-low", "flash_lite-high",
		"flash", "flash-medium",
		"pro", "pro-high",
		"gemini-4-argon", "gemini-4-argon-low",
		"gemini-4-neon", "gemini-4-neon-medium",
		"gemini-helium-xhigh", "gemini-4-hydrogen",
		"gemini-pro-orchestrator", "gemini-pro-orchestrator-high",
		"gemini-pro-orchestrator-neon", "gemini-5-neon", "gemini-5-neon-medium",
	} {
		if got := s.Evaluate("antigravity", m, now); got != Available {
			t.Errorf("Gemini model %q = %q, want %q", m, got, Available)
		}
	}
	for _, m := range []string{
		"claude-sonnet-5-5", "claude-sonnet-5-5-high",
		"claude-opus-5-5", "claude-opus-5-5-low",
		"claude-sonnet-5-6", "claude-opus-5-6-high",
		"gpt-5.4", "gpt-6-codex",
	} {
		if got := s.Evaluate("antigravity", m, now); got != Exhausted {
			t.Errorf("Claude/GPT model %q = %q, want %q", m, got, Exhausted)
		}
	}
}
