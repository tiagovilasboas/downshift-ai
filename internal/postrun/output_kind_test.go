// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// distinctLines returns at least size bytes of lines built from format, which
// takes one three-letter word that differs on every line (a counter would be
// folded as near-repeats).
func distinctLines(size int, format string) string {
	var b strings.Builder
	for i := 0; b.Len() < size; i++ {
		fmt.Fprintf(&b, format, fmt.Sprintf("%c%c%c", 'a'+i/676%26, 'a'+i/26%26, 'a'+i%26))
	}
	return b.String()
}

// The post-run balanced cut starts at a size chosen by what the command
// prints: 2 KiB for search, git and listing output, 8 KiB for a range of one
// file, 16 KiB for several files, 4 KiB for anything else.
func TestCompact_ThresholdByOutputKind(t *testing.T) {
	const rows, text = "pkg/%[1]s/file_%[1]s.go:12:\tbuild check for %[1]s\n", "step %s ok: build check\n"
	const wide = "step %s ok: build check of the generated sources finished without any warnings\n"
	stored := Options{Keep: keepOK, Balanced: true}
	cases := []struct {
		name, command, stdout string
		opts                  Options
		wantCut               bool
	}{
		{"3 KiB grep", "cd src && grep -rn build . | sort", distinctLines(3<<10, rows), stored, true},
		{"3 KiB git log", "cd src && git log --oneline | cat", distinctLines(3<<10, text), stored, true},
		{"3 KiB find", "cd src && find . -name '*.go' | sort", distinctLines(3<<10, text), stored, true},
		{"3 KiB git log under head limit", "git log --oneline | head -50", distinctLines(3<<10, wide), stored, false},
		{"3 KiB git log, no limit", "git log --oneline | cat", distinctLines(3<<10, wide), stored, true},
		{"3 KiB unclassified", "custom-tool --run | sort", distinctLines(3<<10, text), stored, false},
		{"3 KiB sed range", "cd src && sed -n 1,130p main.txt", distinctLines(3<<10, text), stored, false},
		{"6 KiB single-file range", "cd src && sed -n 1,260p main.txt", distinctLines(6<<10, text), stored, false},
		{"6 KiB cat piped to head", "cat main.txt | head -n 300", distinctLines(6<<10, text), stored, false},
		{"10 KiB single-file range", "cd src && sed -n 1,420p main.txt", distinctLines(10<<10, text), stored, true},
		{"6 KiB two-file cat", "cd src && cat a.txt b.txt", distinctLines(6<<10, text), stored, false},
		{"10 KiB two-file cat", "cd src && cat a.txt b.txt", distinctLines(10<<10, text), stored, false},
		{"18 KiB two-file cat", "cd src && cat a.txt b.txt", distinctLines(18<<10, text), stored, true},
		{"6 KiB unclassified", "custom-tool --run | sort", distinctLines(6<<10, text), stored, true},
		{"6 KiB mixed kinds", "git status && cat a.txt", distinctLines(6<<10, text), stored, true},
		{"3 KiB grep, no store", "cd src && grep -rn build . | sort", distinctLines(3<<10, rows), Options{Balanced: true}, false},
		{"6 KiB unclassified, no store", "custom-tool --run | sort", distinctLines(6<<10, text), Options{Balanced: true}, false},
		{"3 KiB grep, configured 4 KiB", "cd src && grep -rn build . | sort", distinctLines(3<<10, rows), Options{Keep: keepOK, Balanced: true, BalanceThreshold: 4 << 10}, false},
		{"6 KiB two-file cat, configured 4 KiB", "cd src && cat a.txt b.txt", distinctLines(6<<10, text), Options{Keep: keepOK, Balanced: true, BalanceThreshold: 4 << 10}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := hookport.ToolOutput{Category: core.CategoryShell, Command: tc.command, Stdout: tc.stdout, HasStdout: true, ExitCode: 0}
			res := Compact(allCaps, in, tc.opts)
			cut := res.Replaced && res.KeptID != ""
			if cut != tc.wantCut {
				t.Fatalf("cut = %v (replaced=%v kept=%q passthrough=%q, %d to %d bytes), want %v", cut, res.Replaced, res.KeptID, res.Passthrough, res.RawBytes, res.EmittedBytes, tc.wantCut)
			}
			if cut && (res.KeptID != "0123456789ab" || !strings.Contains(res.Output.Stdout, "downshift retrieve 0123456789ab") || res.EmittedBytes >= res.RawBytes) {
				t.Errorf("cut without a retrievable id or a gain: %+v", res)
			}
			if tc.opts.Keep == nil && res.Output.Stdout != tc.stdout {
				t.Error("output changed with no store")
			}
		})
	}
}
