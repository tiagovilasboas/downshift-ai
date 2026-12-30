// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package workers

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestWriteReturnsOnlyTheFileBody(t *testing.T) {
	dir := shim(t, "claude", "cat <<'J'\n{\"type\":\"result\",\"subtype\":\"success\",\"is_error\":false,\"result\":\"```go\\npackage a\\n```\"}\nJ")
	got, err := Write(Spec{Agent: "claude", Task: WriteTask("claude", "FILES", "b.go", "mirror a.go"), Budget: time.Minute})
	if err != nil || got.Text != "package a\n" {
		t.Fatalf("body = %q, err = %v", got.Text, err)
	}
	args := strings.Split(readFile(t, filepath.Join(dir, "claude.args")), "\n")
	if i := slices.Index(args, "--system-prompt"); i < 0 || args[i+1] != writeSystem {
		t.Errorf("the call does not carry the write rules: %q", args)
	}
	if in := readFile(t, filepath.Join(dir, "claude.stdin")); !strings.Contains(in, "File to write: b.go\nTask: mirror a.go") {
		t.Errorf("stdin = %q", in)
	}
}

func TestWriteReportsARefusalInsteadOfSavingIt(t *testing.T) {
	shim(t, "claude", `echo '{"type":"result","subtype":"success","is_error":false,"result":"CANNOT WRITE: the type Store is not shown"}'`)
	if _, err := Write(Spec{Agent: "claude", Budget: time.Minute}); err == nil || !strings.Contains(err.Error(), "Store is not shown") {
		t.Errorf("err = %v", err)
	}
}

func TestFileBodyKeepsFencesThatBelongToTheFile(t *testing.T) {
	for in, want := range map[string]string{
		"package a":                         "package a\n",
		"```go\npackage a\n```":             "package a\n",
		"# Title\n\n```sh\nls\n```":         "# Title\n\n```sh\nls\n```\n",
		"```sh\nls\n```\ntext\n```\nx\n```": "```sh\nls\n```\ntext\n```\nx\n```\n",
	} {
		if got := fileBody(in); got != want {
			t.Errorf("fileBody(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWriteTaskCarriesTheRulesForCodex(t *testing.T) {
	if task := WriteTask("codex", "FILES", "b.go", "x"); !strings.HasPrefix(task, writeSystem) {
		t.Error("the Codex prompt lacks the write rules")
	}
}
