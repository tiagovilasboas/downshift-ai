// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import (
	"os"
	"strings"
	"testing"
	"time"
)

// A transcript rewritten at the same path without shrinking must not be read
// from the old offset.
func TestScanTranscriptRewrittenFileIsReadFromTheStart(t *testing.T) {
	old := plannerLine("2026-12-21T19:00:00Z", "m1", 100, 0)
	rewritten := plannerLine("2026-12-21T19:05:00Z", "m2", 200, 0)
	if len(old) != len(rewritten) {
		t.Fatalf("the same-size case needs lines of one length: %d, %d", len(old), len(rewritten))
	}
	for name, body := range map[string]string{
		"same size": rewritten + "\n",
		"larger":    rewritten + "\n" + strings.Repeat("z", 2*scanMarkSize) + "\n",
	} {
		for _, replace := range []bool{false, true} {
			brain := t.TempDir()
			path := writeRosterTranscript(t, brain, "conv", time.Time{}, old)
			scan := func() transcriptInfo {
				f, st, ok := openRegularTranscript(brain, "conv")
				if !ok {
					t.Fatal("transcript not opened")
				}
				defer f.Close()
				return scanTranscript(f, st)
			}
			if got := scan(); got.model != "m1" || got.peak != 100 {
				t.Fatalf("%s: first read = %+v", name, got)
			}
			target := path
			if replace {
				target = path + ".new"
			}
			if err := os.WriteFile(target, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			if replace {
				if err := os.Rename(target, path); err != nil {
					t.Fatal(err)
				}
			}
			for range 2 {
				if got := scan(); got.model != "m2" || got.peak != 200 {
					t.Errorf("%s, replace=%v: stale read %+v", name, replace, got)
				}
			}
		}
	}
}
