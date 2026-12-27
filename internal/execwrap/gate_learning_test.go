// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"sync/atomic"
	"testing"
)

func TestGate_ObserveSkipsSmallOutputAndRecordsUnrecognized(t *testing.T) {
	prev := ObserveUncompactedHook
	defer func() { ObserveUncompactedHook = prev }()

	var calls atomic.Int32
	var lastFamily Family
	var lastSample []byte
	ObserveUncompactedHook = func(_ []string, sample []byte, family Family) {
		calls.Add(1)
		lastFamily = family
		lastSample = append([]byte(nil), sample...)
	}

	t.Run("PassthroughSmallOutput from compressor does not trigger hook", func(t *testing.T) {
		calls.Store(0)
		raw := readCorpusFixture(t, "gitdiff_unstaged_change.txt")
		var out, errb bytes.Buffer
		g := newGate(&out, &errb, true, []string{"git", "diff"}, FamilyGitDiff)
		_, _ = stdoutWriter{g}.Write(raw)
		_, _, compacted, _, passthrough := g.finish(0, FamilyGitDiff)
		if compacted || passthrough != PassthroughSmallOutput {
			t.Fatalf("compacted=%v passthrough=%q, want false / %q", compacted, passthrough, PassthroughSmallOutput)
		}
		if got := calls.Load(); got != 0 {
			t.Fatalf("ObserveUncompactedHook calls = %d, want 0", got)
		}
	})

	t.Run("PassthroughSmallOutput from noteBytes budget does not trigger hook", func(t *testing.T) {
		calls.Store(0)
		raw := []byte("ok  \tpkg/a\t0.01s\n")
		var out, errb bytes.Buffer
		g := newGate(&out, &errb, true, []string{"go", "test"}, FamilyGoTest)
		g.noteBytes = len(raw)
		_, _ = stdoutWriter{g}.Write(raw)
		_, _, compacted, _, passthrough := g.finish(0, FamilyGoTest)
		if compacted || passthrough != PassthroughSmallOutput {
			t.Fatalf("compacted=%v passthrough=%q, want false / %q", compacted, passthrough, PassthroughSmallOutput)
		}
		if got := calls.Load(); got != 0 {
			t.Fatalf("ObserveUncompactedHook calls = %d, want 0", got)
		}
	})

	t.Run("PassthroughUnrecognized triggers hook", func(t *testing.T) {
		calls.Store(0)
		lastFamily = ""
		lastSample = nil
		raw := []byte("unrecognized output line\n")
		var out, errb bytes.Buffer
		g := newGate(&out, &errb, true, []string{"go", "test"}, FamilyGoTest)
		_, _ = stdoutWriter{g}.Write(raw)
		_, _, compacted, _, passthrough := g.finish(0, FamilyGoTest)
		if compacted || passthrough != PassthroughUnrecognized {
			t.Fatalf("compacted=%v passthrough=%q, want false / %q", compacted, passthrough, PassthroughUnrecognized)
		}
		if got := calls.Load(); got != 1 {
			t.Fatalf("ObserveUncompactedHook calls = %d, want 1", got)
		}
		if lastFamily != FamilyGoTest || !bytes.Equal(lastSample, raw) {
			t.Fatalf("observed (%q, %q), want (%q, %q)", lastFamily, lastSample, FamilyGoTest, raw)
		}
	})
}
