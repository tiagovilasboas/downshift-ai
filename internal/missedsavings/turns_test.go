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
		// unchecked: apply_patch -> go test -> apply_patch in a single exec call
		started,
		exec("c7", patch+`; await tools.exec_command({cmd:"go test ./..."}); `+`await tools.apply_patch("*** Begin Patch\n*** Update File: src/b.go\n+y\n*** End Patch")`),
		out("c7", `{"exit_code":0}`),
	)
	got := scan(t, home, HarnessCodex, 24*time.Hour).Total.Turns
	want := Turns{Total: 5, Edit: 4, Verified: 1, Failed: 1, Unchecked: 1, Unknown: 1, VerifiedPct: 25, LinesP50: 1, LinesP90: 2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("turns = %+v, want %+v", got, want)
	}
}

func TestCodexTurns_ApplyPatchLiteralIgnoredAndShellApplyPatchIsEdit(t *testing.T) {
	home := t.TempDir()
	line := func(kind, payload string) string {
		return fmt.Sprintf(`{"timestamp":%q,"type":%q,"payload":%s}`, stamp(time.Hour), kind, payload)
	}
	exec := func(id, js string) string {
		in, _ := json.Marshal(js)
		return line("response_item", fmt.Sprintf(`{"type":"custom_tool_call","name":"exec","call_id":%q,"input":%s}`, id, in))
	}
	fnShell := func(id, cmd string) string {
		args, _ := json.Marshal(map[string]string{"cmd": cmd})
		return line("response_item", fmt.Sprintf(`{"type":"function_call","name":"exec_command","call_id":%q,"arguments":%q}`, id, string(args)))
	}
	out := func(id, text string) string {
		txt, _ := json.Marshal(text)
		return line("response_item", fmt.Sprintf(`{"type":"custom_tool_call_output","call_id":%q,"output":%s}`, id, txt))
	}
	started := line("event_msg", `{"type":"task_started"}`)
	writeLines(t, filepath.Join(home, ".codex", "sessions", "2026", "12", "14", "r.jsonl"),
		// Turn 1: grep mentioning tools.apply_patch( and a comment must NOT count as an edit turn.
		started,
		exec("g1", `await tools.exec_command({cmd: "grep 'tools.apply_patch(' internal/"}); /* tools.apply_patch( */`),
		out("g1", `{"exit_code":0}`),
		// Turn 2: shell apply_patch via JS exec_command followed by passing check -> Verified edit turn.
		started,
		exec("p1", `await tools.exec_command({cmd: "apply_patch <<'EOF'\n*** Update File: main.go\n+line1\n+line2\n*** End Patch\nEOF"})`),
		out("p1", `{"exit_code":0}`),
		exec("t1", `await tools.exec_command({cmd: "go test ./..."})`),
		out("t1", `{"exit_code":0}`),
		// Turn 3: shell apply_patch via function_call exec_command without check -> Unchecked edit turn.
		started,
		fnShell("p2", "apply_patch <<'EOF'\n*** Update File: app.go\n+x\n*** End Patch\nEOF"),
	)
	got := scan(t, home, HarnessCodex, 24*time.Hour).Total.Turns
	want := Turns{Total: 3, Edit: 2, Verified: 1, Unchecked: 1, VerifiedPct: 50, LinesP50: 1, LinesP90: 2}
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

func TestScanDedupResumedSessionTurns(t *testing.T) {
	t.Run("claude resumed session", func(t *testing.T) {
		home := t.TempDir()
		m := time.Minute
		turn1 := []string{
			claudeUserText(30*m, "explain the bug"),
			claudeUserText(20*m, "fix the parser"),
			claudeEdit(20*m, "e1", "Edit", "/r/parse.go"),
			claudeUse(20*m, "t1", "go test ./..."),
			claudeResult(20*m, "t1", "ok"),
			claudeUserText(10*m, "update flag"),
			claudeEdit(10*m, "e2", "Edit", "/r/flag.go"),
			claudeUse(10*m, "t2", "go test ./..."),
			claudeError(10*m, "t2"),
		}
		resumed := append([]string{}, turn1...)
		resumed = append(resumed,
			claudeUserText(5*m, "add final comment"),
			claudeEdit(5*m, "e3", "Edit", "/r/final.go"),
		)
		writeLines(t, filepath.Join(home, ".claude", "projects", "p", "s1.jsonl"), turn1...)
		writeLines(t, filepath.Join(home, ".claude", "projects", "p", "s2.jsonl"), resumed...)

		noDedup, err := Scan(Options{Home: home, Harness: HarnessClaudeCode, Since: 24 * time.Hour, Label: "1d", Top: 10, Now: testNow})
		if err != nil {
			t.Fatal(err)
		}
		if noDedup.Total.Turns.Total != 7 || noDedup.Total.Turns.Edit != 5 {
			t.Fatalf("without dedup: turns = %+v, want Total=7 Edit=5", noDedup.Total.Turns)
		}

		dedup, err := Scan(Options{Home: home, Harness: HarnessClaudeCode, Since: 24 * time.Hour, Label: "1d", Top: 10, Dedup: true, Now: testNow})
		if err != nil {
			t.Fatal(err)
		}
		want := Turns{Total: 4, Edit: 3, Verified: 1, Failed: 1, Unchecked: 1, VerifiedPct: 33.3}
		if !reflect.DeepEqual(dedup.Total.Turns, want) {
			t.Fatalf("with dedup: turns = %+v, want %+v", dedup.Total.Turns, want)
		}
	})

	t.Run("codex resumed session", func(t *testing.T) {
		home := t.TempDir()
		m := time.Minute
		line := func(ago time.Duration, kind, payload string) string {
			return fmt.Sprintf(`{"timestamp":%q,"type":%q,"payload":%s}`, stamp(ago), kind, payload)
		}
		exec := func(ago time.Duration, id, js string) string {
			in, _ := json.Marshal(js)
			return line(ago, "response_item", fmt.Sprintf(`{"type":"custom_tool_call","name":"exec","call_id":%q,"input":%s}`, id, in))
		}
		out := func(ago time.Duration, id, text string) string {
			b, _ := json.Marshal(text)
			return line(ago, "response_item", fmt.Sprintf(`{"type":"custom_tool_call_output","call_id":%q,"output":[{"type":"input_text","text":%s}]}`, id, b))
		}
		patch := `await tools.apply_patch("*** Begin Patch\n*** Update File: src/a.go\n+x\n*** End Patch")`
		first := []string{
			line(20*m, "event_msg", `{"type":"task_started"}`),
			exec(20*m, "c1", patch),
			out(20*m, "c1", `{"exit_code":0}`),
			exec(20*m, "c2", `await tools.exec_command({cmd:"go test ./..."})`),
			out(20*m, "c2", `{"exit_code":0}`),
		}
		resumed := append([]string{}, first...)
		resumed = append(resumed,
			line(10*m, "event_msg", `{"type":"task_started"}`),
			exec(10*m, "c3", patch),
			out(10*m, "c3", `{"exit_code":0}`),
			exec(10*m, "c4", `await tools.exec_command({cmd:"go test ./..."})`),
			out(10*m, "c4", `Process exited with code 1`),
		)
		writeLines(t, filepath.Join(home, ".codex", "sessions", "2026", "12", "15", "r1.jsonl"), first...)
		writeLines(t, filepath.Join(home, ".codex", "sessions", "2026", "12", "15", "r2.jsonl"), resumed...)

		dedup, err := Scan(Options{Home: home, Harness: HarnessCodex, Since: 24 * time.Hour, Label: "1d", Top: 10, Dedup: true, Now: testNow})
		if err != nil {
			t.Fatal(err)
		}
		want := Turns{Total: 2, Edit: 2, Verified: 1, Failed: 1, VerifiedPct: 50, LinesP50: 1, LinesP90: 1}
		if !reflect.DeepEqual(dedup.Total.Turns, want) {
			t.Fatalf("codex with dedup: turns = %+v, want %+v", dedup.Total.Turns, want)
		}
	})
}
