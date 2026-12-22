// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/discovery"
)

// newerClaudeCache writes a detected list of versions the catalog has no row for.
func newerClaudeCache(t *testing.T, opus string, age time.Duration, native bool) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "discovered.json")
	found := []discovery.Model{
		{ID: opus, Native: "opus"},
		{ID: "claude-sonnet-9-9", Native: "sonnet"},
		{ID: "claude-haiku-9-9", Native: "haiku"},
		{ID: "claude-fable-9-9", Native: "fable"},
	}
	for i := range found {
		if !native {
			found[i].Native = ""
		}
	}
	e := discovery.Entry{Source: "test", FetchedAt: time.Now().UTC().Add(-age), Models: found, Ranked: discovery.Order("claude-code", found, catalog.Load())}
	if err := discovery.Merge(path, map[string]discovery.Entry{"claude-code": e}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOWNSHIFT_DISCOVERED", path)
	t.Setenv("DOWNSHIFT_DISCOVERY", "")
	t.Setenv("DOWNSHIFT_DISCOVERY_TTL", "")
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
}

// The Agent tool takes "sonnet", not a versioned id: a model newer than the
// catalog must still be written under the name the harness reported.
func TestHookWritesTheHarnessNameOfAModelNewerThanTheCatalog(t *testing.T) {
	for _, native := range []bool{true, false} { // false: the API source, or a cache of an older version
		newerClaudeCache(t, "claude-opus-9-9", 0, native)
		in := `{"session_id":"s","hook_event_name":"PreToolUse","tool_name":"Agent","tool_use_id":"t","tool_input":{"description":"d","subagent_type":"general-purpose","prompt":"[tier=mid] implement the parser","model":"opus"}}`
		out := captureStdout(func() { harnessRegistry["claude-code"].Hook(strings.NewReader(in), cmdCat) })
		if !strings.Contains(out, `"model":"sonnet"`) {
			t.Fatalf("native=%v: want the name sonnet, got %s", native, out)
		}
	}
}

func TestHookRefreshesWhenTheSessionRunsANewerModelThanTheList(t *testing.T) {
	for _, tc := range []struct {
		listed string
		want   int32
	}{{"claude-opus-9-8", 1}, {"claude-opus-9-9", 0}} {
		newerClaudeCache(t, tc.listed, 2*time.Hour, true)
		n := countDiscoverSpawns(t)
		log := filepath.Join(t.TempDir(), "s.jsonl")
		line := `{"type":"assistant","message":{"model":"claude-opus-9-9","content":[{"type":"tool_use","id":"t","name":"Agent","input":{}}]}}` + "\n"
		if err := os.WriteFile(log, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
		in := `{"session_id":"s","hook_event_name":"PreToolUse","tool_name":"Agent","tool_use_id":"t","transcript_path":` + jsonString(log) + `,"tool_input":{"description":"d","subagent_type":"general-purpose","prompt":"implement the parser"}}`
		captureStdout(func() { harnessRegistry["claude-code"].Hook(strings.NewReader(in), cmdCat) })
		if n.Load() != tc.want {
			t.Errorf("list has %s: %d rounds, want %d", tc.listed, n.Load(), tc.want)
		}
	}
}

// A frontier floor lifts to Opus: Fable has a weekly limit of its own.
func TestFrontierFloorOnADetectedListDoesNotPickFable(t *testing.T) {
	newerClaudeCache(t, "claude-opus-9-9", 0, true)
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".downshift"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".downshift", "policy.json"), []byte(`{"version":1,"min_tier":"frontier"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	in := `{"session_id":"s","hook_event_name":"PreToolUse","tool_name":"Agent","tool_use_id":"t","cwd":` + jsonString(project) + `,"tool_input":{"description":"d","subagent_type":"general-purpose","prompt":"rename foo to bar","model":"haiku"}}`
	out := captureStdout(func() { harnessRegistry["claude-code"].Hook(strings.NewReader(in), cmdCat) })
	if !strings.Contains(out, `"model":"opus"`) {
		t.Fatalf("want opus, got %s", out)
	}
}
