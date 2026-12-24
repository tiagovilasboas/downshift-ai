// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

func TestFailedGoTestHeaderStatesFailureFirst(t *testing.T) {
	var oks strings.Builder
	for i := range 4 {
		fmt.Fprintf(&oks, "ok  \texample.com/acme/widget/internal/passing%d\t0.1s\n", i)
	}
	ok := oks.String()
	cases := []struct {
		name, in, want string
		keep           []string
	}{
		{"one failing package", ok + "--- FAIL: TestX (0.00s)\n    x_test.go:7: want 1\nFAIL\nFAIL\texample.com/x\t0.1s\nFAIL\n",
			"Go test: FAIL (1 of 5 packages failed)", []string{"TestX", "x_test.go:7: want 1"}},
		{"build failure", ok + "# example.com/x\nx.go:3:2: undefined: y\nFAIL\texample.com/x [build failed]\nFAIL\n",
			"Go test: FAIL (1 of 5 packages failed)", []string{"x.go:3:2: undefined: y", "[build failed]"}},
		{"panic", ok + "--- FAIL: TestP (0.00s)\npanic: boom [recovered]\n\t/src/p_test.go:6 +0x1\nFAIL\texample.com/p\t0.1s\nFAIL\n",
			"Go test: FAIL (1 of 5 packages failed)", []string{"TestP", "panic: boom", "p_test.go:6"}},
		{"several failing, coverage and no tests", ok + "ok  \texample.com/c\t0.1s\tcoverage: 50.0% of statements\n" +
			"?   \texample.com/n\t[no test files]\n--- FAIL: TestA (0.00s)\nFAIL\texample.com/a\t0.1s\n--- FAIL: TestB (0.00s)\nFAIL\texample.com/b\t(cached)\nFAIL\n",
			"Go test: FAIL (2 of 8 packages failed)", []string{"TestA", "TestB", "example.com/a", "example.com/b"}},
		{"no package line, counts unknown", ok + "--- FAIL: TestX (0.00s)\n    x_test.go:7: want 1\n",
			"Go test: FAIL", []string{"TestX"}},
		{"json", strings.Repeat(`{"Action":"output","Package":"a","Output":"ok  \ta\t0.1s\n"}`+"\n", 4) + `{"Action":"pass","Package":"a"}
{"Action":"skip","Package":"n"}
{"Action":"fail","Package":"b","Test":"TestB"}
{"Action":"fail","Package":"b"}
`, "Go test -json: FAIL (1 of 3 packages failed), 0 passing tests cut (failures kept verbatim)", []string{"TestB"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := compressor.CompressFailed([]byte(c.in), compressor.FormatGoTest)
			if !r.Applied {
				t.Fatalf("not applied: %q", r.Reason)
			}
			first, rest, _ := strings.Cut(string(r.Output), "\n")
			if first != c.want {
				t.Errorf("first line = %q, want %q", first, c.want)
			}
			for _, k := range c.keep {
				if !strings.Contains(rest, k) {
					t.Errorf("lost %q:\n%s", k, rest)
				}
			}
		})
	}
}
