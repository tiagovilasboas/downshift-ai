// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "testing"

// A versioned row loses its parentheses and spaces; a cask keeps "!=", and
// any other row (pinned, several installed versions, a bare name) stays as
// printed.
func TestCompressBrewOutdated(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"formulae",
			"ada-url (4.0.0) < 4.1.1_1\nexample/tap/tool@2.1 (2.1.4_3) < 2.1.4_7\n",
			"ada-url 4.0.0<4.1.1_1\nexample/tap/tool@2.1 2.1.4_3<2.1.4_7\n"},
		{"casks",
			"firefox (144.0) != 145.0.1\ntemurin@21 (21.0.8,9) != 21.0.9,10\n",
			"firefox 144.0!=145.0.1\ntemurin@21 21.0.8,9!=21.0.9,10\n"},
		{"kept rows",
			"jq (1.8.0) < 1.8.1\nnode@20 (20.19.3) < 20.19.5 [pinned at 20.19.3]\npython@3.13 (3.13.8, 3.13.9) < 3.13.10\ngit\n",
			"jq 1.8.0<1.8.1\nnode@20 (20.19.3) < 20.19.5 [pinned at 20.19.3]\npython@3.13 (3.13.8, 3.13.9) < 3.13.10\ngit\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ok, why := compressBrewOutdated([]byte(c.in))
			if !ok || string(out) != c.want || !IsLosslessReason(why) {
				t.Fatalf("ok=%v (%s)\n%s\nwant:\n%s", ok, why, out, c.want)
			}
		})
	}
}

func TestCompressBrewOutdatedStaysRaw(t *testing.T) {
	for _, in := range []string{
		// Off a terminal, without --verbose, brew prints names only.
		"ada-url\nawscli\ngh\n",
		// A pinned row alone has nothing to join.
		"node@20 (20.19.3) < 20.19.5 [pinned at 20.19.3]\n",
	} {
		if out, ok, _ := compressBrewOutdated([]byte(in)); ok || string(out) != in {
			t.Errorf("compacted %q:\n%s", in, out)
		}
	}
}
