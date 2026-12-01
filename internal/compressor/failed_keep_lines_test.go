// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// The lines an agent greps or reruns from a failed run reach the output
// verbatim: pytest's "FAILED <nodeid>" summary and E lines, cargo's
// "test x ... FAILED" lines. Only an E line that says nothing may go.
func TestCompressFailedKeepsFailureLinesVerbatim(t *testing.T) {
	for _, c := range []struct {
		file   string
		format compressor.Format
		keep   func(string) bool
	}{
		{"pytest_fail.txt", compressor.FormatPytest, isPytestFailureLine},
		{"pytest_fail_many.txt", compressor.FormatPytest, isPytestFailureLine},
		{"pytest_fail_warnings_rA.txt", compressor.FormatPytest, isPytestFailureLine},
		{"cargo_failed_lib_only.txt", compressor.FormatCargoTest, isCargoFailedLine},
		{"cargo_failed_multi_crate.txt", compressor.FormatCargoTest, isCargoFailedLine},
	} {
		t.Run(c.file, func(t *testing.T) {
			in := readFixture(t, c.file)
			r := compressor.CompressFailed(in, c.format)
			if !r.Applied {
				t.Fatalf("not compacted: reason=%q", r.Reason)
			}
			seen := 0
			for _, l := range strings.Split(string(in), "\n") {
				if !c.keep(l) {
					continue
				}
				seen++
				if !strings.Contains(string(r.Output), l+"\n") {
					t.Errorf("lost %q", l)
				}
			}
			if seen == 0 {
				t.Fatal("fixture has no failure line to check")
			}
		})
	}
}

func isPytestFailureLine(l string) bool {
	if strings.HasPrefix(l, "FAILED ") {
		return true
	}
	body, ok := strings.CutPrefix(l, "E ")
	// Cut by design: blank lines, pytest's flag hints, the ", use -vv to show"
	// tail and a "where X = X" explanation that repeats itself.
	return ok && strings.TrimSpace(body) != "" && !strings.Contains(l, "Use -v") &&
		!strings.Contains(l, "use -vv") && !strings.Contains(l, "+  where") && !strings.Contains(l, "+  and")
}

func isCargoFailedLine(l string) bool {
	return strings.HasPrefix(l, "test ") && strings.HasSuffix(l, " ... FAILED")
}
