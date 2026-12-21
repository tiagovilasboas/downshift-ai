// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestScanCountsReadsBackOfCutOutput(t *testing.T) {
	home := t.TempDir()
	m := time.Minute
	cut := "head\n[downshift compact: 9000 to 40 bytes; downshift retrieve 0123456789ab]"
	writeLines(t, filepath.Join(home, ".claude", "projects", "p1", "s.jsonl"),
		// a cut, then the same command bare with a pipe: a read back
		claudeUse(60*m, "a", "'/usr/local/bin/downshift' compact -- git show HEAD"),
		claudeResult(60*m, "a", cut),
		claudeUse(59*m, "b", "git show HEAD 2>&1 | sed -n 1,40p"),
		claudeResult(59*m, "b", "0123456789"),
		// a cut, an edit, then the rerun: new information, not counted
		claudeUse(50*m, "c", "go test ./..."),
		claudeResult(50*m, "c", cut),
		claudeNonBashUse(49*m, "d", "Edit"),
		claudeUse(48*m, "e", "go test ./... | tail -5"),
		claudeResult(48*m, "e", "FAIL"),
		// past the window: not counted
		claudeUse(45*m, "f", "grep -rn foo ."),
		claudeResult(45*m, "f", cut),
		claudeUse(5*m, "g", "grep -rn foo . | head"),
		claudeResult(5*m, "g", "hit"),
		// a read of the store file
		claudeUse(4*m, "h", "cat ~/.downshift/ccr/0123456789ab.txt | head -20"),
		claudeResult(4*m, "h", "abcdefgh"),
	)
	got := scan(t, home, HarnessClaudeCode, 24*time.Hour).Total.Reopen
	want := Reopen{Reruns: 1, RerunBytes: 10, StoreReads: 1, StoreReadBytes: 8}
	if got != want {
		t.Fatalf("reopen = %+v, want %+v", got, want)
	}
}

func TestScanCodexCountsApplyPatchInExecAsEdit(t *testing.T) {
	home := t.TempDir()
	m := time.Minute
	cut := "head\n[downshift compact: 9000 to 40 bytes; downshift retrieve 0123456789ab]"
	codexExec := func(ago time.Duration, id, js string) string {
		in, _ := json.Marshal(js)
		return fmt.Sprintf(`{"timestamp":%q,"type":"response_item","payload":{"type":"custom_tool_call","name":"exec","call_id":%q,"input":%s}}`, stamp(ago), id, in)
	}
	codexOut := func(ago time.Duration, id, text string) string {
		out, _ := json.Marshal(text)
		return fmt.Sprintf(`{"timestamp":%q,"type":"response_item","payload":{"type":"custom_tool_call_output","call_id":%q,"output":%s}}`, stamp(ago), id, out)
	}
	writeLines(t, filepath.Join(home, ".codex", "sessions", "2026", "12", "15", "rollout.jsonl"),
		// cut, then tools.apply_patch inside exec, then rerun: NOT a reread
		codexExec(60*m, "c1", `await tools.exec_command({cmd:"go test ./..."})`),
		codexOut(60*m, "c1", cut),
		codexExec(59*m, "c2", `await tools.apply_patch("*** Begin Patch\n*** Update File: a.go\n+x\n*** End Patch")`),
		codexOut(59*m, "c2", `{}`),
		codexExec(58*m, "c3", `await tools.exec_command({cmd:"go test ./... | tail -5"})`),
		codexOut(58*m, "c3", "PASS"),
		// cut, then shell apply_patch invocation, then rerun: NOT a reread
		codexExec(50*m, "c4", `await tools.exec_command({cmd:"pytest -q"})`),
		codexOut(50*m, "c4", cut),
		codexExec(49*m, "c5", `await tools.exec_command({cmd:"apply_patch <<'EOF'\n*** End Patch\nEOF"})`),
		codexOut(49*m, "c5", "ok"),
		codexExec(48*m, "c6", `await tools.exec_command({cmd:"pytest -q | head"})`),
		codexOut(48*m, "c6", "1 passed"),
		// cut, then rerun with no edit in between: counted as 1 rerun
		codexExec(40*m, "c7", `await tools.exec_command({cmd:"git show HEAD"})`),
		codexOut(40*m, "c7", cut),
		codexExec(39*m, "c8", `await tools.exec_command({cmd:"git show HEAD | head"})`),
		codexOut(39*m, "c8", "commit abc"),
	)
	got := scan(t, home, HarnessCodex, 24*time.Hour).Total.Reopen
	want := Reopen{Reruns: 1, RerunBytes: int64(len("commit abc"))}
	if got != want {
		t.Fatalf("codex reopen = %+v, want %+v", got, want)
	}
}
