// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// The pull request list whose middle rows were cut, so the agent ran the
// command again into a file.
func prTable(n int) string {
	var b strings.Builder
	for i := range n {
		ci := []string{"SUCCESS", "FAILURE"}[i%2]
		fmt.Fprintf(&b, "back#%d|author%d|team|my=None|moved=True|ci=%s|draft=False|fix: title %d\n", 400+i, i%7, ci, i)
	}
	return b.String()
}

func TestCompactShellTable(t *testing.T) {
	run := func(stdout string, keep func([]byte) (string, bool)) Result {
		caps, _ := core.CapsFor("claude-code")
		return Compact(caps, hookport.ToolOutput{
			Category: core.CategoryShell, Command: "cd /w && python3 list_prs.py", Stdout: stdout, HasStdout: true,
		}, Options{Keep: keep, Balanced: true})
	}
	keep := func([]byte) (string, bool) { return "0123456789ab", true }

	table := prTable(150)
	if len(table) < 2*PostRunBalanceThreshold || len(table) > 16<<10 {
		t.Fatalf("fixture is %d bytes", len(table))
	}
	res := run(table, keep)
	if res.Output.Stdout != table || res.Replaced || res.Detail != execwrap.DetailTable {
		t.Errorf("replaced=%v detail=%q: want every row", res.Replaced, res.Detail)
	}

	big := prTable(400)
	res = run(big, keep)
	out := res.Output.Stdout
	shown, _, cut := strings.Cut(out, "… ")
	if !res.Replaced || !cut || !strings.HasPrefix(big, shown) || !strings.Contains(out, "downshift retrieve 0123456789ab") {
		t.Errorf("a large table: replaced=%v, want its first rows and the id", res.Replaced)
	}
	if res = run(big, nil); res.Output.Stdout != big {
		t.Error("a table was cut with no store")
	}
}
