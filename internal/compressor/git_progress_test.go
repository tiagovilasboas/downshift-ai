// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "testing"

func TestCompressGitObjectProgress(t *testing.T) {
	out := "Enumerating objects: 5, done.\n" +
		"Counting objects:  20% (1/5)\rCounting objects: 100% (5/5)\rCounting objects: 100% (5/5), done.\n" +
		"Compressing objects:  33% (1/3)\rCompressing objects: 100% (3/3), done.\n" +
		"Writing objects:  33% (1/3)\rWriting objects: 100% (3/3), 300 bytes | 300.00 KiB/s, done.\n" +
		"remote: Resolving deltas:   0% (0/2)\x1b[K\rremote: Resolving deltas: 100% (2/2), completed with 2 local objects.\x1b[K\n" +
		"To github.com:x/y.git\n   abc..def  main -> main\n"
	cases := []struct {
		name, in string
		exit     int
		applied  bool
		want     string
	}{
		{"out compacts", out, 0, true, "Enumerating objects: 5, done.\nCounting objects: 100% (5/5), done.\nCompressing objects: 100% (3/3), done.\nWriting objects: 100% (3/3), 300 bytes | 300.00 KiB/s, done.\nremote: Resolving deltas: 100% (2/2), completed with 2 local objects.\nTo github.com:x/y.git\n   abc..def  main -> main\n"},
		{"nonzero exit stays raw", out, 1, false, ""},
		{"rejected stays raw", out + " ! [remote rejected] main -> main (declined)\nerror: failed to update refs\n", 0, false, ""},
		{"remote error line stays raw", "Counting objects:  20% (1/5)\rCounting objects: 100% (5/5), done.\nremote: error: GH006 protected branch\n", 0, false, ""},
		{"other escape stays raw", "Counting objects:  20% (1/5)\rCounting objects: 100% (5/5), done.\n\x1b[2Jx\n", 0, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := CompressExit([]byte(tc.in), ModeSafe, tc.exit)
			if r.Applied != tc.applied {
				t.Fatalf("applied=%v reason=%s out=%q", r.Applied, r.Reason, r.Output)
			}
			if tc.applied && string(r.Output) != tc.want {
				t.Fatalf("out=%q want %q", r.Output, tc.want)
			}
			if !tc.applied && string(r.Output) != tc.in {
				t.Fatalf("raw changed: %q", r.Output)
			}
		})
	}
}
