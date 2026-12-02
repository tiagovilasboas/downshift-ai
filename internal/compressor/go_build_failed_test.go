// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

const failedGoBuild = "go: downloading example.com/dep v1.2.3\n" +
	"# example.com/app/beta\n" +
	"beta/beta.go:4:9: invalid operation: n + \"one\" (mismatched types int and untyped string)\n" +
	"# example.com/app/alpha\n" +
	"alpha/alpha.go:4:9: cannot use x (variable of type int) as string value in return statement\n" +
	"\thave (int)\n" +
	"\twant (string)\n"

func TestCompressFailedGoBuildKeepsEveryErrorLine(t *testing.T) {
	r := compressor.CompressFailed([]byte(failedGoBuild), compressor.FormatGoBuild)
	want := "beta/beta.go:4:9: invalid operation: n + \"one\" (mismatched types int and untyped string)\n" +
		"alpha/alpha.go:4:9: cannot use x (variable of type int) as string value in return statement\n" +
		"\thave (int)\n" +
		"\twant (string)\n"
	if !r.Applied || string(r.Output) != want {
		t.Fatalf("applied=%v reason=%q\n got: %q\nwant: %q", r.Applied, r.Reason, r.Output, want)
	}
	if !compressor.IsLosslessReason(r.Reason) {
		t.Errorf("reason %q must be lossless (no marker)", r.Reason)
	}
}

func TestCompressFailedGoBuildFailsOpen(t *testing.T) {
	cases := map[string]string{
		"linker error":      "# example.com/app\n/usr/bin/ld: cannot find -lfoo\nmain.go:1:1: x\n",
		"too many errors":   "# example.com/app/a\na/a.go:1:1: undefined: x\na/a.go:2:1: undefined: y\ntoo many errors\n",
		"tab without error": "# example.com/app/a\n\tstray\na/a.go:1:1: undefined: x\n",
		"go vet":            "# [example.com/app/a]\na/a.go:1:1: unreachable code\n",
		"crlf":              "# example.com/app/a\r\na/a.go:1:1: undefined: x\r\n",
		"small gain":        "# a\na/a.go:1:1: undefined: x\n",
	}
	for name, s := range cases {
		r := compressor.CompressFailed([]byte(s), compressor.FormatGoBuild)
		if r.Applied || string(r.Output) != s {
			t.Errorf("%s: want raw, got applied=%v output=%q", name, r.Applied, r.Output)
		}
	}
}

func TestCompressFailedGoTestDropsRedundantRunHeader(t *testing.T) {
	in := "=== RUN   TestOK\n--- PASS: TestOK (0.00s)\n" +
		"=== RUN   TestAddWrongly\n    calc_test.go:187: Add(2, 2) = 4, want 5\n--- FAIL: TestAddWrongly (0.00s)\n" +
		"FAIL\nFAIL\th2htest\t0.167s\nFAIL\n"
	want := "Go test: 1 passing test cut\n    calc_test.go:187: Add(2, 2) = 4, want 5\n--- FAIL: TestAddWrongly (0.00s)\nFAIL\th2htest\t0.167s\n"
	r := compressor.CompressFailed([]byte(in), compressor.FormatGoTest)
	if !r.Applied || string(r.Output) != want {
		t.Fatalf("applied=%v\n got: %q\nwant: %q", r.Applied, r.Output, want)
	}
}

func TestCompressFailedGoTestKeepsRunHeaderWhenParallel(t *testing.T) {
	in := "=== RUN   TestOK\n--- PASS: TestOK (0.00s)\n" +
		"=== RUN   TestP\n=== PAUSE TestP\n=== CONT  TestP\n    p_test.go:3: boom\n--- FAIL: TestP (0.00s)\n" +
		"FAIL\nFAIL\tpkg\t0.1s\n"
	r := compressor.CompressFailed([]byte(in), compressor.FormatGoTest)
	if !r.Applied {
		t.Fatalf("want applied, reason %q", r.Reason)
	}
	for _, l := range []string{"=== RUN   TestP\n", "=== CONT  TestP\n", "--- FAIL: TestP (0.00s)\n"} {
		if !containsLine(string(r.Output), l) {
			t.Errorf("parallel run lost %q:\n%s", l, r.Output)
		}
	}
}

func containsLine(out, line string) bool {
	return strings.HasPrefix(out, line) || strings.Contains(out, "\n"+line)
}
