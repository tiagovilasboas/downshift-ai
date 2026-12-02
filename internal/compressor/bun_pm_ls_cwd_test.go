// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "testing"

// The header of bun pm ls names the project directory; StripNoise drops it
// when it is the cwd and leaves any other directory (and every package) alone.
func TestStripNoiseBunPmLsHeader(t *testing.T) {
	const rows = "  a@1.0.0\n  @sc/{one@1.0.0,two@3.0.0}\n"
	cases := []struct {
		name, cwd, in, want string
	}{
		{"cwd header", "/work/app", "/work/app node_modules (6)\n" + rows, "node_modules (6)\n" + rows},
		{"cwd with slash", "/work/app/", "/work/app node_modules (6)\n" + rows, "node_modules (6)\n" + rows},
		{"no count", "/work/app", "/work/app node_modules\n" + rows, "node_modules\n" + rows},
		{"other directory", "/work/app", "/work/other node_modules (6)\n" + rows, "/work/other node_modules (6)\n" + rows},
		{"sibling prefix", "/work/app", "/work/app2 node_modules (6)\n" + rows, "/work/app2 node_modules (6)\n" + rows},
		{"parent project", "/work/app/sub", "/work/app node_modules (6)\n" + rows, "/work/app node_modules (6)\n" + rows},
		{"empty cwd", "", "/work/app node_modules (6)\n" + rows, "/work/app node_modules (6)\n" + rows},
		{"root cwd", "/", "/ node_modules (6)\n" + rows, "/ node_modules (6)\n" + rows},
		{"danger path", "/work/error", "/work/error node_modules (6)\n" + rows, "/work/error node_modules (6)\n" + rows},
		{"header only", "/work/app", "/work/app node_modules (0)", "node_modules (0)"},
		{"windows", `C:\work\app`, `C:\work\app node_modules (6)` + "\n" + rows, "node_modules (6)\n" + rows},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := Result{Output: []byte(c.in), Applied: true, Format: FormatBunPmLs, OriginalBytes: 1000, ReducedBytes: len(c.in)}
			got := StripNoise(in, c.cwd)
			if string(got.Output) != c.want {
				t.Fatalf("output = %q, want %q", got.Output, c.want)
			}
			if got.ReducedBytes != len(got.Output) {
				t.Fatalf("ReducedBytes = %d, want %d", got.ReducedBytes, len(got.Output))
			}
			a, okA := BunPmLsEntries([]byte(c.in))
			b, okB := BunPmLsEntries(got.Output)
			if okA != okB || len(a) != len(b) {
				t.Fatalf("packages changed: %v (%v) -> %v (%v)", a, okA, b, okB)
			}
			for i := range a {
				if a[i] != b[i] {
					t.Fatalf("package %d changed: %v -> %v", i, a[i], b[i])
				}
			}
		})
	}
}
