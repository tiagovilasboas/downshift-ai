// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

// goTestVerboseFixture is a `go test -v ./...` transcript: passing packages,
// then one package with two failing tests. go prints a test's assertion lines
// BEFORE its "--- FAIL" header.
func goTestVerboseFixture() string {
	var b strings.Builder
	pass := func(pkg string, n int) {
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "=== RUN   TestOk%d\n    ok_test.go:%d: note %d\n--- PASS: TestOk%d (0.00s)\n", i, i+1, i, i)
		}
		fmt.Fprintf(&b, "PASS\nok  \texample.com/m/%s\t0.01s\n", pkg)
	}
	pass("alpha", 60)
	b.WriteString("=== RUN   TestGoodSum\n--- PASS: TestGoodSum (0.00s)\n")
	b.WriteString("=== RUN   TestBadSum\n    sum_test.go:9: sum mismatch: got 2 want 3\n--- FAIL: TestBadSum (0.00s)\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "=== RUN   TestMid%d\n--- PASS: TestMid%d (0.00s)\n", i, i)
	}
	b.WriteString("=== RUN   TestBadDiff\n    sum_test.go:21: diff mismatch: got 5 want 6\n    sum_test.go:22: second line of the diff\n--- FAIL: TestBadDiff (0.00s)\nFAIL\nFAIL\texample.com/m/sum\t0.02s\n")
	pass("beta", 60)
	pass("gamma", 60)
	return b.String()
}

func TestBalanceGoTestKeepsEachAssertionUnderItsFailHeader(t *testing.T) {
	in := goTestVerboseFixture()
	cases := []struct {
		name string
		cut  func([]byte) ([]byte, bool)
	}{
		{"log", func(b []byte) ([]byte, bool) { return Balance(BalanceLog, b) }},
		{"failed", BalanceFailed},
		{"bytes", BalanceBytes},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ok := c.cut([]byte(in))
			if !ok {
				t.Fatal("fixture was not cut")
			}
			s := string(out)
			for _, want := range []string{
				"    sum_test.go:9: sum mismatch: got 2 want 3\n--- FAIL: TestBadSum (0.00s)\n",
				"    sum_test.go:21: diff mismatch: got 5 want 6\n    sum_test.go:22: second line of the diff\n--- FAIL: TestBadDiff (0.00s)\n",
			} {
				if !strings.Contains(s, want) {
					t.Errorf("assertion not kept right above its header: %q", want)
				}
			}
			if !strings.Contains(s, "lines cut (downshift retrieve)") {
				t.Error("no cut marker")
			}
		})
	}
}
