// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex_test

import (
	"encoding/json"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/codex"
)

// Codex code mode sends shell work as the custom tool `exec`, whose input is
// JavaScript source (session logs, 2026-12): there is no command field to
// rewrite, so the adapter must not treat it as the shell tool.
func TestCodeModeExecIsNotShell(t *testing.T) {
	input, _ := json.Marshal("const r = await tools.exec_command({cmd: 'git status'});\ntext(r.output);")
	ev := codex.Event{ToolName: "exec", ToolInput: input}
	if cmd, ok := ev.ShellCommand(); ok || cmd != "" {
		t.Fatalf("code-mode exec parsed as shell: %q %v", cmd, ok)
	}
}
