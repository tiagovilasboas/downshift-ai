// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

const (
	lsGNU = "total 48\n" +
		"drwxr-xr-x  5 dev dev 4096 Nov 30 10:12 .\n" +
		"drwxr-xr-x 12 dev dev 4096 Nov 29 08:01 ..\n" +
		"drwxr-xr-x  2 dev dev 4096 Nov 30 10:12 cmd\n" +
		"-rw-r--r--  1 dev dev 1187 Nov 12  2025 go.mod\n" +
		"-rw-r--r--  1 dev dev 9412 Nov 12 09:30 go.sum\n" +
		"-rwxr-xr-x  1 dev dev  733 Nov  3 17:45 install.sh\n" +
		"lrwxrwxrwx  1 dev dev    9 Nov 30 10:12 current -> v1.2/bin\n" +
		"-rw-r--r--  1 dev dev 5120 Nov 30 10:12 release notes final.md\n" +
		"-rw-r--r--. 1 dev dev  210 2026-11-30 10:12 Makefile\n" +
		"-rw-r--r--+ 1 dev dev 2048 2026-11-30 10:12:44.123456789 +0000 LICENSE\n"
	lsBSD = "total 96\n" +
		"drwxr-xr-x@ 14 dev  staff    448 Nov 30 10:12 .\n" +
		"drwxr-xr-x   9 dev  staff    288 Nov 29 08:01 ..\n" +
		"-rw-r--r--@  1 dev  staff   6148 Nov 30 10:12 .DS_Store\n" +
		"drwxr-xr-x+  6 dev  staff    192 Nov 12  2025 docs\n" +
		"-rw-r--r--   1 dev  staff  11357 Nov 12 09:30 LICENSE\n" +
		"-rw-r--r--   1 dev  staff   1.2K Nov  3 17:45 README.md\n" +
		"lrwxr-xr-x   1 dev  staff     11 Nov 30 10:12 latest -> build/v0.25\n" +
		"-rw-r--r--   1 dev  staff    733 Nov 30 10:12 my notes.txt\n" +
		"-rw-r--r--   1 dev  staff   4096 Nov 30 10:12 errors.go\n" +
		"-rw-r--r--   1 dev  staff    512 Nov 30 10:12 main.go\n"
)

func TestCondenseLsLong(t *testing.T) {
	prose := strings.Repeat("-rw-r--r-- is the default mode of a new file, drwxr-xr-x of a directory\n", 12)
	cases := []struct {
		name, in   string
		ok         bool
		keep, drop []string
	}{
		{"gnu", lsGNU, true,
			[]string{"d 4096 cmd\n", "1187 go.mod\n", "l 9 current -> v1.2/bin\n", "5120 release notes final.md\n", "210 Makefile\n", "2048 LICENSE"},
			[]string{"total 48", "rw-", "dev", "Nov", "2026-11-30", "+0000", " .\n", " ..\n"}},
		{"bsd", lsBSD, true,
			[]string{"6148 .DS_Store\n", "d 192 docs\n", "1.2K README.md\n", "l 11 latest -> build/v0.25\n", "733 my notes.txt\n",
				"-rw-r--r--   1 dev  staff   4096 Nov 30 10:12 errors.go\n"},
			[]string{"total 96", "staff    448", "Nov 12"}},
		{"mixed with other output", "/srv/app\n" + lsGNU + "done\n", true, []string{"/srv/app\n", "done\n", "d 4096 cmd\n"}, []string{"Nov"}},
		{"prose that names modes", prose, false, nil, nil},
		{"under eight rows", strings.Repeat("# heading line of some file\n", 20) + strings.Join(strings.SplitAfter(lsGNU, "\n")[:6], ""), false, nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ok := CondenseLsLong([]byte(c.in))
			if ok != c.ok {
				t.Fatalf("ok = %v, want %v\n%s", ok, c.ok, out)
			}
			if !ok && string(out) != c.in {
				t.Fatalf("refused input changed:\n%s", out)
			}
			for _, k := range c.keep {
				if !strings.Contains(string(out), k) {
					t.Errorf("missing %q in\n%s", k, out)
				}
			}
			for _, d := range c.drop {
				if ok && strings.Contains(string(out), d) {
					t.Errorf("kept %q in\n%s", d, out)
				}
			}
			t.Logf("%d -> %d bytes", len(c.in), len(out))
		})
	}
}
