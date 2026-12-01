// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "testing"

func TestCompressWcCounts(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string // "" means kept raw
	}{
		{"padded rows and total", "      22 a.txt\n      16 b.txt\n      38 total\n", "22 a.txt\n16 b.txt\n38 total\n"},
		{"three columns", "       3      12      80 a.txt\n", "3 12 80 a.txt\n"},
		{"name with spaces kept", "   5 my file.txt\n", "5 my file.txt\n"},
		{"unrecognized line keeps raw", "      22 a.txt\nwc: x.txt: No such file or directory\n", ""},
		{"no padding no gain", "1 a\n", ""},
		{"shared directory once", "  22 src/app/a.go\n  16 src/app/b.go\n   9 src/app/c.go\n  47 total\n", "src/app/\n22 a.go\n16 b.go\n9 c.go\n47 total\n"},
		{"mixed directories keep paths", "  22 src/a.go\n  16 lib/b.go\n   9 src/c.go\n  47 total\n", "22 src/a.go\n16 lib/b.go\n9 src/c.go\n47 total\n"},
		{"two files keep paths", "  22 src/a.go\n  16 src/b.go\n  38 total\n", "22 src/a.go\n16 src/b.go\n38 total\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := CompressCommandOutput([]byte(tc.in), FormatWcCounts, 0)
			if tc.want == "" {
				if res.Applied {
					t.Fatalf("applied: %q", res.Output)
				}
				return
			}
			if !res.Applied || string(res.Output) != tc.want {
				t.Fatalf("got applied=%v %q, want %q", res.Applied, res.Output, tc.want)
			}
		})
	}
	if res := CompressCommandOutput([]byte("      22 a.txt\n"), FormatWcCounts, 1); res.Applied {
		t.Fatal("a non-zero exit must stay raw")
	}
}
