// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/discovery"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// Antigravity validates a subagent's Model against an enum: inherit,
// flash_lite, flash, pro and display names (schema read from agy 1.6.1 on
// 2026-12-21). A model id is never in it, so none may be written.
func TestAntigravityE2E_WritesOnlyAcceptedNames(t *testing.T) {
	cases := []struct {
		name, parent, tier, want string
		listed                   []string
	}{
		{"new version keeps the alias of its line", "gemini-9-neon", "mid", "flash", []string{"gemini-9-hydrogen", "gemini-9-neon"}},
		{"claude has no subagent name", "claude-opus-5-5", "mid", "", []string{"claude-sonnet-5-5", "claude-opus-5-5"}},
		{"mixed claude and gemini picks gemini alias", "gemini-4-neon", "mid", "flash", []string{"claude-sonnet-5-5", "gemini-4-hydrogen", "gemini-4-neon"}},
		{"known model", "gemini-4-neon", "mid", "flash", []string{"gemini-4-hydrogen", "gemini-4-neon"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testenv.SetHome(t, t.TempDir())
			t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
			t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
			cache := filepath.Join(t.TempDir(), "discovered.json")
			t.Setenv(discovery.EnvPath, cache)
			var models []discovery.Model
			for _, id := range tc.listed {
				models = append(models, discovery.Model{ID: id})
			}
			entry := discovery.Entry{Source: "agy-cli", FetchedAt: time.Now(), Models: models, Ranked: discovery.Order("antigravity", models, cmdCat)}
			if err := discovery.Merge(cache, map[string]discovery.Entry{"antigravity": entry}); err != nil {
				t.Fatal(err)
			}
			in, err := json.Marshal(map[string]any{
				"modelName": tc.parent, "conversationId": "c1",
				"toolCall": map[string]any{"name": "invoke_subagent", "args": map[string]any{
					"Model": "inherit", "TypeName": "general", "Prompt": "[tier=" + tc.tier + "] Implement the parser and its tests.",
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			stdout := captureStdout(func() {
				captureStderr(func() { harnessRegistry["antigravity"].Hook(strings.NewReader(string(in)), cmdCat) })
			})
			var out struct {
				Overwrite struct{ Model string } `json:"overwrite"`
			}
			if err := json.Unmarshal([]byte(stdout), &out); err != nil {
				t.Fatalf("%v: %s", err, stdout)
			}
			if out.Overwrite.Model != tc.want {
				t.Fatalf("wrote %q, want %q", out.Overwrite.Model, tc.want)
			}
		})
	}
}
