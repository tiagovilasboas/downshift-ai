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
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func makeNumberedLines(count int, dangerAt int) string {
	var b strings.Builder
	for i := 1; i <= count; i++ {
		if i == dangerAt {
			fmt.Fprintf(&b, "%5d\t// ERROR: critical invariant check on line %d\n", i, i)
			continue
		}
		word := fmt.Sprintf("%c%c%c", 'a'+i/676%26, 'a'+i/26%26, 'a'+i%26)
		fmt.Fprintf(&b, "%5d\t%s := compute_%s(%d, \"%s_payload_data_segment\")\n", i, word, word, i*7, word)
	}
	return b.String()
}

func makeSingleFileGrepLines(count int) string {
	var b strings.Builder
	for i := 1; i <= count; i++ {
		word := fmt.Sprintf("%c%c%c", 'a'+i/676%26, 'a'+i/26%26, 'a'+i%26)
		switch i % 3 {
		case 0:
			fmt.Fprintf(&b, "%d:const key_%s = \"%s_val\"\n", i*3, word, word)
		case 1:
			fmt.Fprintf(&b, "%d:func parse_%s(raw string) bool { return raw != \"\" }\n", i*3, word)
		default:
			fmt.Fprintf(&b, "%d:type Node_%s struct { Next *Node_%s }\n", i*3, word, word)
		}
	}
	return b.String()
}

func TestCompactCompoundSlice_NumberedAndGrep(t *testing.T) {
	opts := Options{Keep: keepOK, Balanced: true, Session: strings.Repeat("12", 32)}
	numbered := makeNumberedLines(140, 70) // ~7.7 KiB > 4 KiB
	if len(numbered) <= 4<<10 || len(numbered) >= 8<<10 {
		t.Fatalf("unexpected numbered fixture len=%d", len(numbered))
	}

	cases := []struct {
		name    string
		command string
		stdout  string
		wantSub []string
	}{
		{
			name:    "compound cd and sed -n numbered",
			command: "cd pkg && sed -n '1,140p' file.go",
			stdout:  numbered,
			wantSub: []string{"    1\t", "  140\t", "ERROR: critical invariant", "lines omitted", "downshift retrieve"},
		},
		{
			name:    "compound cd and cat -n multi-file",
			command: "cd pkg && cat -n a.go b.go",
			stdout:  makeNumberedLines(180, 90), // ~10 KiB > 4 KiB, <= 16 KiB OutputFiles
			wantSub: []string{"    1\t", "  180\t", "ERROR: critical invariant", "lines omitted", "downshift retrieve"},
		},
		{
			name:    "compound nl",
			command: "cd pkg && nl -ba file.go",
			stdout:  numbered,
			wantSub: []string{"    1\t", "  140\t", "downshift retrieve"},
		},
		{
			name:    "compound export and single-file grep -n",
			command: "export LANG=C && grep -n token_ file.go",
			stdout:  makeSingleFileGrepLines(140), // ~6.6 KiB
			wantSub: []string{"3:func parse_", "420:type Node_", "downshift retrieve"},
		},
		{
			name:    "for loop grep -rn",
			command: "for d in a b; do grep -rn token_ \"$d\"; done",
			stdout:  distinctLines(6<<10, "pkg/%[1]s/file.go:12:\tmatch_%[1]s\n"),
			wantSub: []string{"downshift retrieve"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(paths.EnvStateDir, t.TempDir())
			in := hookport.ToolOutput{
				Category:  core.CategoryShell,
				Command:   tc.command,
				Stdout:    tc.stdout,
				HasStdout: true,
				ExitCode:  0,
			}
			res := Compact(allCaps, in, opts)
			if !res.Replaced || !res.Compacted || !res.Folded {
				t.Fatalf("expected compaction, got %+v", res)
			}
			if res.EmittedBytes >= res.RawBytes {
				t.Fatalf("expected smaller output: raw=%d emitted=%d", res.RawBytes, res.EmittedBytes)
			}
			if !execwrap.HasMarker(res.Output.Stdout) {
				t.Errorf("missing CCR marker in:\n%s", res.Output.Stdout)
			}
			for _, sub := range tc.wantSub {
				if !strings.Contains(res.Output.Stdout, sub) {
					t.Errorf("missing %q in output:\n%s", sub, res.Output.Stdout)
				}
			}
		})
	}
}

func TestCompactCompoundSlice_SafetyPassthroughs(t *testing.T) {
	opts := Options{Keep: keepOK, Balanced: true}
	numbered := makeNumberedLines(140, 0)

	// Direct compactCompoundSlice guards (secret, mutating, redirect, small, limit, no-keep).
	directCases := []struct {
		name    string
		command string
		stdout  string
		opts    Options
	}{
		{"secret output", "cd pkg && cat -n key.pem", numbered + "-----BEGIN RSA PRIVATE KEY-----\n", opts},
		{"mutating sed -i", "cd pkg && sed -i 's/a/b/' file.go && cat -n file.go", numbered, opts},
		{"redirect write", "cd pkg && cat -n file.go > copy.txt", numbered, opts},
		{"small output <= 4 KiB", "cd pkg && cat -n file.go", makeNumberedLines(30, 0), opts},
		{"head limit respected", "cd pkg && cat -n file.go | head -n 140", numbered, opts},
		{"no CCR store", "cd pkg && cat -n file.go", numbered, Options{Balanced: true}},
	}
	for _, tc := range directCases {
		t.Run(tc.name, func(t *testing.T) {
			if out, ok := compactCompoundSlice(tc.command, tc.stdout, tc.opts); ok || out.Compacted {
				t.Fatalf("expected compactCompoundSlice passthrough, got %+v", out)
			}
		})
	}

	// End-to-end Compact guards (small output, head limit, no CCR store, non-zero exit).
	e2eCases := []struct {
		name    string
		command string
		stdout  string
		exit    int
		opts    Options
	}{
		{"small output stays raw", "cd pkg && cat -n file.go", makeNumberedLines(30, 0), 0, opts},
		{"head limit stays raw", "cd pkg && cat -n file.go | head -n 140", numbered, 0, opts},
		{"no CCR store stays raw", "cd pkg && cat -n file.go", numbered, 0, Options{Balanced: true}},
		{"non-zero exit with balanced off stays raw", "cd pkg && sed -n '1,140p' file.go", numbered, 2, Options{Keep: keepOK, Balanced: false}},
	}
	for _, tc := range e2eCases {
		t.Run("e2e_"+tc.name, func(t *testing.T) {
			in := hookport.ToolOutput{
				Category:  core.CategoryShell,
				Command:   tc.command,
				Stdout:    tc.stdout,
				HasStdout: true,
				ExitCode:  tc.exit,
			}
			res := Compact(allCaps, in, tc.opts)
			if res.Replaced || res.Output.Stdout != tc.stdout {
				t.Fatalf("expected passthrough, got replaced=%v kept=%q", res.Replaced, res.KeptID)
			}
		})
	}

	// Non-zero exit with Balanced=true must never invoke compactCompoundSlice.
	errIn := hookport.ToolOutput{
		Category:  core.CategoryShell,
		Command:   "cd pkg && sed -n '1,140p' file.go",
		Stdout:    numbered,
		HasStdout: true,
		ExitCode:  2,
	}
	if errRes := Compact(allCaps, errIn, opts); strings.Contains(errRes.Output.Stdout, "lines omitted") {
		t.Fatalf("compactCompoundSlice must not run on non-zero exit: %s", errRes.Output.Stdout)
	}
}
