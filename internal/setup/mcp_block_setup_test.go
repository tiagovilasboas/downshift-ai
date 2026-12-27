// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"strings"
	"testing"
)

// Codex writes hook trust before the trailing end marker, inside our block.
func TestSetupAndUndoKeepTablesCodexPutInTheBlock(t *testing.T) {
	const trust = "[hooks.state.\"/h/hooks.json:stop:0:0\"]\ntrusted_hash = \"sha256:ab\"\n"
	e := newSetupEnv(t, ".codex")
	f := &fakeMcpClaude{e: e}
	e.write(".codex/config.toml", "model = \"m\"\n")
	if code, _, errOut := e.mcpRun(f, "codex", "--mcp", "--yes"); code != 0 {
		t.Fatalf("setup: %d %s", code, errOut)
	}
	e.write(".codex/config.toml", strings.Replace(e.read(".codex/config.toml"),
		McpBlockEnd, "\n"+trust+McpBlockEnd, 1))
	var first string
	for i := range 2 {
		code, out, errOut := e.mcpRun(f, "codex", "--mcp", "--yes")
		if code != 0 {
			t.Fatalf("setup again: %d %s", code, errOut)
		}
		if said := strings.Contains(out, "are kept and moved outside them"); said != (i == 0) {
			t.Errorf("run %d: moved lines announced = %v\n%s", i, said, out)
		}
		got := e.read(".codex/config.toml")
		if !strings.Contains(got, McpBlockEnd+"\n\n"+trust) {
			t.Fatalf("trust lost on run %d:\n%s", i, got)
		}
		if i == 1 && got != first {
			t.Errorf("second run changed the file:\n%s", got)
		}
		first = got
	}
	if code, _, errOut := e.mcpRun(f, "codex", "--undo", "--yes"); code != 0 {
		t.Fatalf("undo: %d %s", code, errOut)
	}
	if got := e.read(".codex/config.toml"); got != "model = \"m\"\n\n"+trust {
		t.Errorf("after undo:\n%q", got)
	}
}
