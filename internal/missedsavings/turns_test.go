// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func claudeEdit(ago time.Duration, id, tool, path string) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"message":{"content":[{"type":"tool_use","id":%q,"name":%q,"input":{"file_path":%q}}]}}`, stamp(ago), id, tool, path)
}

func claudeError(ago time.Duration, id string) string {
	return fmt.Sprintf(`{"type":"user","timestamp":%q,"message":{"content":[{"type":"tool_result","tool_use_id":%q,"is_error":true,"content":"FAIL"}]}}`, stamp(ago), id)
}

func TestClaudeTurnVerdicts(t *testing.T) {
	home := t.TempDir()
	h := time.Hour
	writeLines(t, filepath.Join(home, ".claude", "projects", "p", "s.jsonl"),
		// verified: edit, then a passing check
		claudeUserText(h, "fix the parser"),
		claudeEdit(h, "e1", "Edit", "/r/parse.go"),
		claudeUse(h, "t1", "go test ./..."),
		claudeResult(h, "t1", "ok"),
		// unchecked: the check ran before the last edit
		claudeUserText(h, "and the flag"),
		claudeUse(h, "t2", "go test ./..."),
		claudeResult(h, "t2", "ok"),
		claudeEdit(h, "e2", "Write", `C:\r\flag.go`),
		// failed: the last check after the edit failed
		claudeUserText(h, "rename it"),
		claudeEdit(h, "e3", "MultiEdit", "/r/a.go"),
		claudeUse(h, "t3", "downshift compactor -- go test ./x"),
		claudeError(h, "t3"),
		// no code edit: documentation only
		claudeUserText(h, "update the readme"),
		claudeEdit(h, "e4", "Edit", "/r/README.MD"),
		// unknown: a check with no result
		claudeUserText(h, "one more"),
		claudeEdit(h, "e5", "Edit", "/r/b.go"),
		claudeUse(h, "t5", "make check"),
		// unknown: a background check's result only says it started
		claudeUserText(h, "in the background"),
		claudeEdit(h, "e6", "Edit", "/r/b.go"),
		claudeUseBackground(h, "t6", "go test ./...", true),
		claudeResult(h, "t6", "Command running in background with ID: x"),
		// sidechain lines are a subagent's, not the main session's
		`{"type":"user","isSidechain":true,"timestamp":"`+stamp(h)+`","message":{"content":"sub prompt"}}`,
	)
	writeLines(t, filepath.Join(home, ".claude", "projects", "p", "s", "subagents", "agent-1.jsonl"),
		claudeUserText(h, "subagent task"),
		claudeEdit(h, "x1", "Edit", "/r/c.go"),
	)
	got := scan(t, home, HarnessClaudeCode, 24*h).Total.Turns
	want := Turns{Total: 6, Edit: 5, Verified: 1, Failed: 1, Unchecked: 1, Unknown: 2, VerifiedPct: 20}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("turns = %+v, want %+v", got, want)
	}
}

func TestTurnsOutsideTheWindowAreNotCounted(t *testing.T) {
	home := t.TempDir()
	writeLines(t, filepath.Join(home, ".claude", "projects", "p", "s.jsonl"),
		claudeUserText(48*time.Hour, "old"),
		claudeEdit(48*time.Hour, "e1", "Edit", "/r/a.go"),
		claudeUserText(time.Hour, "new"),
		claudeEdit(time.Hour, "e2", "Edit", "/r/a.go"),
	)
	got := scan(t, home, HarnessClaudeCode, 24*time.Hour).Total.Turns
	if got.Total != 1 || got.Edit != 1 || got.Unchecked != 1 {
		t.Fatalf("turns = %+v, want one unchecked edit turn", got)
	}
}

func TestCodexTurnVerdicts(t *testing.T) {
	home := t.TempDir()
	line := func(kind, payload string) string {
		return fmt.Sprintf(`{"timestamp":%q,"type":%q,"payload":%s}`, stamp(time.Hour), kind, payload)
	}
	exec := func(id, js string) string {
		in, _ := json.Marshal(js)
		return line("response_item", fmt.Sprintf(`{"type":"custom_tool_call","name":"exec","call_id":%q,"input":%s}`, id, in))
	}
	out := func(id, text string) string {
		t, _ := json.Marshal(text)
		return line("response_item", fmt.Sprintf(`{"type":"custom_tool_call_output","call_id":%q,"output":[{"type":"input_text","text":%s}]}`, id, t))
	}
	started := line("event_msg", `{"type":"task_started"}`)
	patch := `await tools.apply_patch("*** Begin Patch\n*** Update File: src/a.go\n+x\n*** End Patch")`
	writeLines(t, filepath.Join(home, ".codex", "sessions", "2026", "12", "14", "r.jsonl"),
		// verified: patch, then a passing check in its own call
		started,
		exec("c1", patch),
		out("c1", `{"exit_code":0}`),
		exec("c2", `const r = await tools.exec_command({cmd:"go test ./...", yield_time_ms:100}); text(JSON.stringify(r))`),
		out("c2", `{"exit_code":0,"output":"ok"}`),
		// failed: the patch and a failing check in one call, check after patch
		started,
		exec("c3", patch+`; await tools.exec_command({cmd:"go test ./..."})`),
		out("c3", `Process exited with code 1`),
		// unknown: the check shares its call with another command
		started,
		exec("c4", patch),
		exec("c5", `await tools.exec_command({cmd:"go test ./..."}); await tools.exec_command({cmd:"git status"})`),
		out("c5", `{"exit_code":0}`),
		// no code edit: a markdown patch
		started,
		exec("c6", `await tools.apply_patch("*** Begin Patch\n*** Add File: docs/x.md\n+y\n*** End Patch")`),
	)
	got := scan(t, home, HarnessCodex, 24*time.Hour).Total.Turns
	want := Turns{Total: 4, Edit: 3, Verified: 1, Failed: 1, Unknown: 1, VerifiedPct: 33.3, LinesP50: 1, LinesP90: 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("turns = %+v, want %+v", got, want)
	}
}

func TestExitStatus(t *testing.T) {
	cases := map[string]checkStatus{
		`"{\"exit_code\":0,\"output\":\"ok\"}"`:         statusPassed,
		`[{"text":"{\"checks\":[{\"exit_code\":1}]}"}]`: statusFailed,
		`"Process exited with code 0\nOutput:"`:         statusPassed,
		`{"output":"x","metadata":{"exit_code": 2}}`:    statusFailed,
		`"Exit code: 0"`: statusPassed,
		`"no code here"`: statusUnknown,
		`"{\"exit_code\":0} then {\"exit_code\":127}"`: statusFailed,
	}
	for raw, want := range cases {
		if got := exitStatus(json.RawMessage(raw)); got != want {
			t.Errorf("exitStatus(%s) = %v, want %v", raw, got, want)
		}
	}
}

func TestIsCodePath(t *testing.T) {
	cases := map[string]bool{
		"/r/main.go": true, `C:\r\x.ts`: true, "Makefile": true, "": true,
		"/r/README.md": false, "docs/Guide.MDX": false, "a/b/logo.PNG": false, `C:\r\notes.txt`: false,
	}
	for p, want := range cases {
		if got := isCodePath(p); got != want {
			t.Errorf("isCodePath(%q) = %v, want %v", p, got, want)
		}
	}
}
