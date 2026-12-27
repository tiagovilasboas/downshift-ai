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

func goSource(funcs int) string {
	var b strings.Builder
	b.WriteString("package app\n\n")
	for i := range funcs {
		fmt.Fprintf(&b, "func Step%d(s string) string {\n", i)
		for j := range 8 {
			fmt.Fprintf(&b, "\ts = trim(s, %d)\n", j)
		}
		b.WriteString("\treturn s\n}\n")
	}
	return b.String()
}

// A slice of an old revision, or text printed next to it, is not the whole
// file: an outline would number it from 1 and fold the lines asked for. With no
// store the outline is the only cut that could apply.
func TestGitShowObjectIsOutlinedOnlyAlone(t *testing.T) {
	src := goSource(40)
	for cmd, outlined := range map[string]bool{
		"git show HEAD:a.go":                         true,
		"git show HEAD:a.go | sed -n '400,850p'":     false,
		"git show HEAD:a.go | cat":                   false,
		"git show HEAD:a.go | grep -n s":             false,
		"git show HEAD~1:a.go && git show HEAD:a.go": false,
	} {
		res := Compact(allCaps, hookport.ToolOutput{Category: core.CategoryShell, Command: cmd, Stdout: src, HasStdout: true, ExitCode: -1}, Options{Balanced: true})
		if got := strings.Contains(res.Output.Stdout, "[downshift read:"); got != outlined {
			t.Errorf("%q: outlined=%v, want %v", cmd, got, outlined)
		}
		if !outlined && res.Output.Stdout != src {
			t.Errorf("%q: output changed", cmd)
		}
	}
}
