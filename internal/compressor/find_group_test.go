// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

func TestCompressFindGrouped(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string // "" means the grouped form is refused
	}{
		{
			name:  "groups per directory with the shared root stated once",
			input: "internal/b/y_test.go\ninternal/a/x_test.go\ninternal/a/z_test.go\ninternal/b/w_test.go\n",
			want:  "#root: internal/\na/ x_test.go z_test.go\nb/ y_test.go w_test.go\n",
		},
		{
			name:  "files directly under the root print as ./",
			input: "source/main_test.go\nsource/util_test.go\nsource/sub/deep_test.go\n",
			want:  "#root: source/\n./ main_test.go util_test.go\nsub/ deep_test.go\n",
		},
		{
			name:  "find diagnostics are kept verbatim after the groups",
			input: "find: 'x/s': Permission denied\ncommand/a/one_test.go\ncommand/b/two_test.go\ncommand/b/three_test.go\n",
			want:  "#root: command/\na/ one_test.go\nb/ two_test.go three_test.go\nfind: 'x/s': Permission denied\n",
		},
		{
			name:  "absolute paths keep their leading slash",
			input: "/var/log/app/aaaa.log\n/var/log/app/bbbb.log\n/var/log/sys/cccc.log\n",
			want:  "#root: /var/log/\napp/ aaaa.log bbbb.log\nsys/ cccc.log\n",
		},
		{name: "a name with a space is refused", input: "dir/my file.txt\ndir/b.txt\n"},
		{name: "find -ls style rows are refused", input: "12 4 -rw-r--r-- 1 u g 10 Jan 1 10:00 ./a.go\n13 4 -rw-r--r-- 1 u g 10 Jan 1 10:00 ./b.go\n"},
		{name: "a repeated path is refused", input: "a/b.go\na/b.go\n"},
		{name: "a trailing slash is refused", input: "a/b/\na/c.go\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := compressFindGrouped([]byte(c.input))
			if c.want == "" {
				if ok {
					t.Fatalf("grouped a non-path listing: %q", got)
				}
				return
			}
			if !ok || string(got) != c.want {
				t.Fatalf("got ok=%v %q, want %q", ok, got, c.want)
			}
		})
	}
}

func TestCompressFindFallsBackToTreeForNonPaths(t *testing.T) {
	in := "dir/my file.txt\ndir/other.txt\n"
	out, _, reason := compressFind([]byte(in))
	if strings.Contains(reason, "grouped") || strings.Contains(string(out), findRootMark) {
		t.Fatalf("non-path output was grouped: %q (%s)", out, reason)
	}
}

func TestCutFindGroups(t *testing.T) {
	var b strings.Builder
	b.WriteString(findRootMark + "internal/\n")
	for d := 0; d < 60; d++ {
		fmt.Fprintf(&b, "pkg%02d/", d)
		for f := 0; f < 5; f++ {
			fmt.Fprintf(&b, " file_%d_test.go", f)
		}
		b.WriteByte('\n')
	}
	b.WriteString("find: 'x': Permission denied\n")
	out, ok := CutFindGroups([]byte(b.String()))
	if !ok {
		t.Fatal("grouped listing was not cut")
	}
	s := string(out)
	if !strings.HasPrefix(s, findRootMark+"internal/\npkg00/ ") || !strings.Contains(s, "more dirs") || !strings.HasSuffix(s, "find: 'x': Permission denied\n") {
		t.Errorf("unexpected cut: %q", s)
	}
	if len(s) > findCutBudget+200 {
		t.Errorf("cut is %d bytes, budget %d", len(s), findCutBudget)
	}
	for _, in := range []string{"plain line\nother line\n", "pkg/ a.go\n"} {
		if got, ok := CutFindGroups([]byte(in)); ok {
			t.Errorf("cut %q into %q", in, got)
		}
	}
}

func TestCutFindRaw(t *testing.T) {
	var nested strings.Builder
	for d := 0; d < 80; d++ {
		for f := 0; f < 4; f++ {
			fmt.Fprintf(&nested, "./a/b/c/pkg%02d/file_%d.md\n", d, f)
		}
		fmt.Fprintf(&nested, "./a/top%02d.md\n", d)
	}
	cases := []struct {
		name     string
		in       string
		ok       bool
		wantHead string
		maxLen   int
	}{
		{name: "nested paths fold to one line per directory", in: nested.String(), ok: true, wantHead: findRootMark + "./a/\n", maxLen: findCutBudget + 200},
		{name: "a short listing is not cut", in: "a/x.md\na/y.md\nb/z.md\n"},
		{name: "a name with a space is refused", in: "dir/my file.md\ndir/b.md\n"},
		{name: "empty input", in: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ok := CutFindRaw([]byte(c.in))
			if ok != c.ok {
				t.Fatalf("ok=%v want %v: %q", ok, c.ok, out)
			}
			if !ok {
				return
			}
			s := string(out)
			if !strings.HasPrefix(s, c.wantHead) || !strings.Contains(s, "more dirs") {
				t.Errorf("unexpected cut: %q", s)
			}
			if len(s) > c.maxLen {
				t.Errorf("cut is %d bytes, max %d", len(s), c.maxLen)
			}
		})
	}
}
