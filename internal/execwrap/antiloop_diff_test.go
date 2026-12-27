// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package execwrap

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// diff exits 1 when the files differ. That is its answer, not a failure, so
// asking again is not a retry loop; exit 2 (trouble) still counts.
func TestRun_AntiLoopIgnoresDiffThatDiffers(t *testing.T) {
	var body strings.Builder
	body.WriteString("diff -u a b\n--- a\n+++ b\n@@ -1,60 +1,60 @@\n")
	for range 29 {
		body.WriteString(" same context line\n")
	}
	body.WriteString("-old\n+new\n")
	for range 30 {
		body.WriteString(" same context line\n")
	}
	t.Setenv(paths.EnvStateDir, t.TempDir())
	fakeBin(t, "diff", shellPrintf(body.String())+"; exit 1")
	session := "aaaaaaaaaaaaaaaa"
	keep := func([]byte) (string, bool) { return "deadbeef0001", true }
	for i := 1; i <= 3; i++ {
		var out, errb bytes.Buffer
		res := Run([]string{"diff", "-u", "a", "b"}, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true, Session: session, Keep: keep})
		if res.ExitCode != 1 || res.KeptID == "" {
			t.Fatalf("run %d: want a kept run with exit 1, got %+v", i, res)
		}
		if errb.Len() != 0 || AntiLoopActive(session) {
			t.Fatalf("run %d counted as a failure: stderr=%q", i, errb.String())
		}
	}
}
