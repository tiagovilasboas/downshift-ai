// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

func TestMaskLine(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"2026-01-01T00:00:00Z info request 000123 served in 12ms", "#-#-#T#:#:#Z info request # served in #ms"},
		{"trace deadbeef01 done", "trace # done"},
		{"commit abcdefab fine", "commit abcdefab fine"},
		{"no digits here", "no digits here"},
	} {
		if got := maskLine([]byte(c.in)); got != c.want {
			t.Errorf("maskLine(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestLineLevel(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"2026-01-01T00:00:00Z info request", "INFO"},
		{"[WARN] disk", "WARN"},
		{"level=error msg=x", "ERROR"},
		{"plain text", ""},
		{strings.Repeat("x", 80) + " INFO", ""},
	} {
		if got := lineLevel([]byte(c.in)); got != c.want {
			t.Errorf("lineLevel(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func foldLog(n int, extra map[int]string) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		if l, ok := extra[i]; ok {
			b.WriteString(l + "\n")
		}
		fmt.Fprintf(&b, "2026-01-01T00:00:%02dZ INFO request %06d served in 12ms\n", i%60, i)
	}
	return b.String()
}

func TestFetchTextDigestFold(t *testing.T) {
	fail := "2026-01-01T00:00:00Z ERROR deploy failed: migration 0042 did not apply"
	for _, c := range []struct {
		name      string
		body      string
		folded    bool
		mustHave  []string
		mustNotIn []string
	}{
		{"one failure kept", foldLog(3000, map[int]string{1500: fail}), true,
			[]string{fail, "(×1499 similar)", "levels: 1 ERROR, 3000 INFO"}, nil},
		{"warn level counted", foldLog(3000, map[int]string{10: "2026-01-01T00:00:00Z WARN slow disk"}), true,
			[]string{"slow disk", "1 WARN, 3000 INFO"}, nil},
		{"failure lines never folded", foldLog(500, map[int]string{5: fail + "\n" + fail}), true,
			[]string{fail + "\n" + fail}, nil},
		{"no levels is not a log", strings.Repeat("an ordinary line of the page\n", 400), false,
			nil, []string{"similar", "levels:"}},
		{"varied lines are not folded", func() string {
			var b strings.Builder
			for i := 0; i < 300; i++ {
				fmt.Fprintf(&b, "INFO %s line\n", strings.Repeat("w", i%97+1)+string(rune('a'+i%26)))
			}
			return b.String()
		}(), false, nil, []string{"(×"}},
	} {
		for _, n := range []int{1 << 20, 7, 4096} {
			got := feed(t, c.body, CommandHint{}, n)
			if c.folded != strings.Contains(got, "similar)") {
				t.Errorf("%s (chunk %d): folded=%v, view:\n%s", c.name, n, !c.folded, got)
			}
			for _, w := range c.mustHave {
				if !strings.Contains(got, w) {
					t.Errorf("%s (chunk %d): view lacks %q:\n%s", c.name, n, w, got)
				}
			}
			for _, w := range c.mustNotIn {
				if strings.Contains(got, w) {
					t.Errorf("%s (chunk %d): view holds %q", c.name, n, w)
				}
			}
		}
	}
}

func TestFetchTextDigestFoldSize(t *testing.T) {
	fail := "2026-01-01T00:00:00Z ERROR deploy failed: migration 0042 did not apply"
	body := foldLog(27000, nil) + fail + "\n" + foldLog(27000, nil)
	got := feed(t, body, CommandHint{}, 1<<16)
	if len(got) > 400 || !strings.Contains(got, fail) || !strings.Contains(got, "1 ERROR, 54000 INFO") {
		t.Errorf("%d bytes:\n%s", len(got), got)
	}
}
