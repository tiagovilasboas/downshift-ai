// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package workers

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestClaudeAskStartsWithNothingButThePrompt(t *testing.T) {
	dir := shim(t, "claude", `pwd > "$(dirname "$0")/pwd"; echo '{"type":"result","subtype":"success","is_error":false,"result":"- Load a.go:3","usage":{"input_tokens":900,"output_tokens":20}}'`)
	got, err := Ask(Spec{Agent: "claude", Model: "small-model", Task: AskTask("claude", "FILES", "what?"), Budget: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "- Load a.go:3" || got.Tokens == nil || got.Tokens.Total != 920 {
		t.Fatalf("answer = %+v, tokens = %+v", got, got.Tokens)
	}
	args := strings.Split(readFile(t, filepath.Join(dir, "claude.args")), "\n")
	for flag, value := range map[string]string{"--tools": "", "--setting-sources": "", "--model": "small-model", "--system-prompt": askSystem} {
		i := slices.Index(args, flag)
		if i < 0 || args[i+1] != value {
			t.Errorf("%s is not %q in %q", flag, value, args)
		}
	}
	for _, flag := range []string{"--strict-mcp-config", "--no-session-persistence", "--disable-slash-commands"} {
		if !slices.Contains(args, flag) {
			t.Errorf("args lack %s", flag)
		}
	}
	if in := readFile(t, filepath.Join(dir, "claude.stdin")); !strings.HasPrefix(in, "FILES") || !strings.Contains(in, "Question: what?") {
		t.Errorf("stdin = %q", in)
	}
	ran := strings.TrimSpace(readFile(t, filepath.Join(dir, "pwd")))
	if _, err := os.Stat(ran); !strings.Contains(ran, "downshift-ask-") || !os.IsNotExist(err) {
		t.Errorf("ran in %q, which should be a removed temporary directory (stat: %v)", ran, err)
	}
}

func TestCodexAskIsReadOnlyAndKeepsNoSession(t *testing.T) {
	a, err := codexAsk(Spec{Model: "small-model", Effort: "low", Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer a.cleanup()
	if a.args[0] != "exec" || a.args[1] != "--ephemeral" || a.args[len(a.args)-1] != "-" {
		t.Errorf("args = %q", a.args)
	}
	if i := slices.Index(a.args, "--sandbox"); i < 0 || a.args[i+1] != "read-only" {
		t.Errorf("not read-only: %q", a.args)
	}
	if task := AskTask("codex", "FILES", "what?"); !strings.HasPrefix(task, askSystem) {
		t.Error("the Codex prompt lacks the answer rules")
	}
}

func TestAskReportsWhyItFailed(t *testing.T) {
	shim(t, "claude", `echo 'model not available' >&2; exit 1`)
	_, err := Ask(Spec{Agent: "claude", Budget: time.Minute})
	if err == nil || !strings.Contains(err.Error(), "model not available") {
		t.Fatalf("err = %v", err)
	}
}

func TestAskStopsAtItsBudget(t *testing.T) {
	shim(t, "claude", `sleep 30`)
	start := time.Now()
	_, err := Ask(Spec{Agent: "claude", Budget: 200 * time.Millisecond})
	if err == nil || !strings.Contains(err.Error(), "no answer after") || time.Since(start) > 10*time.Second {
		t.Fatalf("err = %v after %s", err, time.Since(start))
	}
}

func TestAskRefusesAnAgentWithoutARecipe(t *testing.T) {
	if CanAsk("cursor") {
		t.Error("cursor has no recipe")
	}
	if _, err := Ask(Spec{Agent: "cursor", Budget: time.Second}); err == nil {
		t.Error("want an error")
	}
}
