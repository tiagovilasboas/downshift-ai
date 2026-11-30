// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

func nodeTapRun(pass int, failing bool) string {
	var b strings.Builder
	b.WriteString("TAP version 13\n")
	for i := 1; i <= pass; i++ {
		fmt.Fprintf(&b, "# Subtest: t%d\nok %d - t%d\n  ---\n  duration_ms: 0.5\n  ...\n", i, i, i)
	}
	fail := 0
	if failing {
		fail = 1
		fmt.Fprintf(&b, "# Subtest: bad\nnot ok %d - bad\n  ---\n  duration_ms: 0.6\n  location: 'a.test.js:4:1'\n  failureType: 'testCodeFailure'\n  error: |-\n    Expected values to be strictly equal:\n    \n    4 !== 5\n    \n  code: 'ERR_ASSERTION'\n  expected: 5\n  actual: 4\n  stack: |-\n    TestContext.<anonymous> (a.test.js:5:10)\n  ...\n", pass+1)
	}
	fmt.Fprintf(&b, "1..%d\n# tests %d\n# suites 0\n# pass %d\n# fail %d\n# cancelled 0\n# skipped 0\n# todo 0\n# duration_ms 12.5\n", pass+fail, pass+fail, pass, fail)
	return b.String()
}

func TestCompactNodeTap(t *testing.T) {
	banner := "\n> pkg@1.0.0 test\n> node --test\n\n"
	nested := "TAP version 13\n# Subtest: suite\n    # Subtest: inner ok\n    ok 1 - inner ok\n      ---\n      duration_ms: 0.1\n      ...\n" +
		"    # Subtest: inner bad\n    not ok 2 - inner bad\n      ---\n      error: 'boom'\n      ...\n    1..2\nnot ok 1 - suite\n  ---\n  duration_ms: 1\n  type: 'suite'\n  ...\n" +
		"1..1\n# tests 2\n# suites 1\n# pass 1\n# fail 1\n# cancelled 0\n# skipped 0\n# todo 0\n# duration_ms 3\n"
	tests := []struct {
		name     string
		in       string
		wantHas  []string
		wantNot  []string
		wantFail bool // refused
	}{
		{"all pass", nodeTapRun(30, false), []string{"node --test: 30 passed, 0 failed\n", "# pass 30\n", "# fail 0\n"}, []string{"ok 1 - t1", "# Subtest", "duration_ms: 0.5", "TAP version"}, false},
		{"one failing keeps its block", nodeTapRun(30, true), []string{"node --test: 30 passed, 1 failed\n", "not ok 31 - bad\n", "  error: |-\n    Expected values to be strictly equal:\n    \n    4 !== 5\n    \n", "  expected: 5\n  actual: 4\n", "  location: 'a.test.js:4:1'\n", "  stack: |-\n    TestContext.<anonymous> (a.test.js:5:10)\n  ...\n", "# fail 1\n"}, []string{"ok 3 - t3", "# Subtest"}, false},
		{"npm banner kept", banner + nodeTapRun(5, true), []string{"> pkg@1.0.0 test\n> node --test\n", "node --test: 5 passed, 1 failed\n", "not ok 6 - bad"}, []string{"ok 2 - t2"}, false},
		{"nested keeps inner failure", nested, []string{"not ok 2 - inner bad", "      error: 'boom'\n", "not ok 1 - suite", "  type: 'suite'\n", "node --test: 1 passed, 1 failed"}, []string{"inner ok", "# Subtest"}, false},
		{"skipped counted in head", strings.Replace(nodeTapRun(3, false), "# skipped 0", "# skipped 2", 1), []string{"node --test: 3 passed, 0 failed, 2 skipped\n"}, nil, false},
		{"yaml with an unknown key is kept", "TAP version 13\nok 1 - a\n  ---\n  duration_ms: 1\n  warning: 'careful'\n  ...\n1..1\n# tests 1\n# suites 0\n# pass 1\n# fail 0\n# cancelled 0\n# skipped 0\n# todo 0\n# duration_ms 1\n", []string{"ok 1 - a\n", "  warning: 'careful'\n"}, nil, false},
		{"console output kept", "TAP version 13\nhello from a test\nok 1 - a\n  ---\n  duration_ms: 1\n  ...\n1..1\n# tests 1\n# suites 0\n# pass 1\n# fail 0\n", []string{"hello from a test\n"}, nil, false},
		{"no summary stays raw", "TAP version 13\nok 1 - a\n1..1\n", nil, nil, true},
		{"not tap stays raw", "some other output\n# pass 3\n", nil, nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, reason := compactNodeTap(tc.in)
			if tc.wantFail {
				if reason == "" {
					t.Fatalf("want a refusal, got %q", out)
				}
				return
			}
			if reason != "" {
				t.Fatalf("refused: %s", reason)
			}
			for _, w := range tc.wantHas {
				if !strings.Contains(out, w) {
					t.Errorf("output lacks %q:\n%s", w, out)
				}
			}
			for _, w := range tc.wantNot {
				if strings.Contains(out, w) {
					t.Errorf("output keeps %q:\n%s", w, out)
				}
			}
		})
	}
}

func TestNodeTapDetectedAndSmaller(t *testing.T) {
	in := []byte(nodeTapRun(30, true))
	clean := []byte(nodeTapRun(30, false))
	res := CompressExit(clean, ModeSafe, 0)
	if !res.Applied || res.Format != FormatNodeTest || len(res.Output) >= len(clean) {
		t.Fatalf("applied=%v format=%s reason=%q", res.Applied, res.Format, res.Reason)
	}
	// A report with a failure at exit 0 or an unknown exit stays raw.
	for _, code := range []int{0, -1} {
		if r := CompressExit(in, ModeSafe, code); r.Applied {
			t.Fatalf("exit %d: failing report was compacted", code)
		}
	}
	failed := CompressFailed(in, FormatNodeTest)
	if !failed.Applied || !strings.Contains(string(failed.Output), "not ok 31 - bad") {
		t.Fatalf("failed run: applied=%v reason=%q", failed.Applied, failed.Reason)
	}
	// Other TAP producers (no "# suites" line) are not claimed.
	if isNodeTap([]byte("TAP version 13\nok 1 - a\n1..1\n# pass 1\n")) {
		t.Fatal("a TAP report without the node summary was claimed")
	}
}
