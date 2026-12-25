// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// reloadStep is one event of a session: a SessionStart with a source, or
// (source "") an ordinary hook event through the shared runner.
type reloadStep struct{ source, id string }

// runReloadStep fires one step on harness.
func runReloadStep(t *testing.T, harness string, s reloadStep) {
	t.Helper()
	if s.source != "" {
		payload := `{"hook_event_name":"SessionStart","session_id":"` + s.id + `","source":"` + s.source + `"}`
		if code := runSessionStart(strings.NewReader(payload), io.Discard, harness); code != 0 {
			t.Fatalf("exit = %d", code)
		}
		return
	}
	payload := `{"hook_event_name":"PreToolUse","tool_name":"Read","session_id":"` + s.id + `","tool_use_id":"toolu_r","tool_input":{"file_path":"x"}}`
	if harness == "codex" {
		withExec(t, true, nil, true)
		payload = strings.Replace(codexBashPayload(t, "Bash", "git status --short"), `"s1"`, `"`+s.id+`"`, 1)
	}
	captureStdout(func() {
		captureStderr(func() { harnessRegistry[harness].Hook(strings.NewReader(payload), cmdCat) })
	})
}

// After /clear or a compaction (SessionStart source clear or compact) the
// rebuilt context is charged once more, with Scope clear or compact; the
// next ordinary hook adds nothing, whether the id stayed or changed. Resume
// and fork add no rebuild row. A compaction charges MCP bytes only from the
// session's own stamp. A harness that does not declare
// ReloadsContextOnClear is charged once per session only.
func TestFixedContextChargedAgainOnRebuild(t *testing.T) {
	const mcp = 321
	type key struct{ id, scope, part, what string }
	cases := []struct {
		name    string
		harness string
		steps   []reloadStep
		want    map[key]int
	}{
		{"startup charges once", "claude-code",
			[]reloadStep{{"startup", "a"}, {"", "a"}, {"", "a"}},
			map[key]int{{"a", "", "", "steer"}: 1, {"a", "", "listing", "listing"}: 1}},
		{"clear with the same id charges again once", "claude-code",
			[]reloadStep{{"startup", "a"}, {"", "a"}, {"clear", "a"}, {"", "a"}, {"", "a"}},
			map[key]int{{"a", "", "", "steer"}: 1, {"a", "", "listing", "listing"}: 1,
				{"a", "clear", "", "steer"}: 1, {"a", "clear", "", "mcp"}: 1, {"a", "clear", "listing", "listing"}: 1}},
		{"clear with a new id charges once, not again on its first hook", "claude-code",
			[]reloadStep{{"startup", "a"}, {"", "a"}, {"clear", "b"}, {"", "b"}, {"", "b"}},
			map[key]int{{"a", "", "", "steer"}: 1, {"a", "", "listing", "listing"}: 1,
				{"b", "clear", "", "steer"}: 1, {"b", "clear", "", "mcp"}: 1, {"b", "clear", "listing", "listing"}: 1}},
		{"compact charges again", "claude-code",
			[]reloadStep{{"startup", "a"}, {"compact", "a"}, {"", "a"}, {"compact", "a"}},
			map[key]int{{"a", "", "", "steer"}: 1, {"a", "", "listing", "listing"}: 1,
				{"a", "compact", "", "steer"}: 2, {"a", "compact", "", "mcp"}: 2, {"a", "compact", "listing", "listing"}: 2}},
		{"compact never borrows another session's stamp", "claude-code",
			[]reloadStep{{"startup", "b"}, {"compact", "b"}, {"", "b"}},
			map[key]int{{"b", "", "", "steer"}: 1, {"b", "", "listing", "listing"}: 1,
				{"b", "compact", "", "steer"}: 1, {"b", "compact", "listing", "listing"}: 1}},
		{"resume and fork rebuild nothing more", "claude-code",
			[]reloadStep{{"startup", "a"}, {"resume", "a"}, {"", "a"}, {"fork", "c"}, {"", "c"}},
			map[key]int{{"a", "", "", "steer"}: 1, {"a", "", "listing", "listing"}: 1,
				{"c", "", "", "steer"}: 1, {"c", "", "listing", "listing"}: 1}},
		{"other harness: once per session only", "codex",
			[]reloadStep{{"startup", "a"}, {"clear", "a"}, {"compact", "a"}, {"", "a"}},
			map[key]int{{"a", "", "", "steer"}: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			testenv.SetHome(t, home)
			t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
			t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
			t.Setenv("DOWNSHIFT_QUIET", "1")
			steer := installTestSteering(t, home, tc.harness)
			installTestSkill(t, home, tc.harness)
			listing := len("downshift-effort") + len("effort follows stakes")
			// The MCP server stamped session "a" only: a new id after /clear
			// falls back to the harness's newest stamp; a compaction counts
			// the session's own stamp only.
			dir, err := paths.Join(mcpStampDirName)
			if err != nil {
				t.Fatal(err)
			}
			if err := writeMCPStamp(dir, tc.harness, telemetry.HashSessionID("a"), mcp, time.Now()); err != nil {
				t.Fatal(err)
			}
			for _, s := range tc.steps {
				runReloadStep(t, tc.harness, s)
			}
			ids := map[string]string{}
			for _, s := range tc.steps {
				ids[telemetry.HashSessionID(s.id)] = s.id
			}
			got := map[key]int{}
			for _, r := range fixedContextRows(t) {
				what := map[int64]string{int64(steer): "steer", mcp: "mcp", int64(listing): "listing"}[r.AddedBytes]
				if r.Harness != tc.harness || what == "" {
					t.Fatalf("unexpected row %+v", r)
				}
				got[key{ids[r.Session], r.Scope, r.Part, what}]++
			}
			if fmt.Sprint(got) != fmt.Sprint(tc.want) {
				t.Fatalf("rows = %v\nwant   %v", got, tc.want)
			}
		})
	}
}
