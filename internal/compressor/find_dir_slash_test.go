// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

// `find src/` prints its starting point with the slash, and `tar tf` ends
// every directory with one; both used to stay raw.
func TestFindReadsADirectoryWithATrailingSlash(t *testing.T) {
	var b strings.Builder
	b.WriteString("src/\nsrc/app/\n")
	for _, n := range []string{"main.go", "main_test.go", "router.go", "router_test.go", "store.go", "store_test.go"} {
		b.WriteString("src/app/" + n + "\n")
	}
	r := CompressCommandOutput([]byte(b.String()), FormatFind, 0)
	if !r.Applied {
		t.Fatalf("not compacted: %s", r.Reason)
	}
	got := string(r.Output)
	if !strings.Contains(got, "main.go") || !strings.Contains(got, "store_test.go") || strings.Contains(got, "//") {
		t.Errorf("unexpected listing:\n%s", got)
	}
}

func TestFindDirPath(t *testing.T) {
	for in, want := range map[string]string{"src/": "src", "/": "/", "a/b/": "a/b", "a//": "a//", "a.go": "a.go"} {
		if got := findDirPath(in); got != want {
			t.Errorf("findDirPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFindSlashAndBareFormOfOnePathStaysRaw(t *testing.T) {
	in := "src/\nsrc\nsrc/a.go\nsrc/b.go\nsrc/c.go\n"
	if r := CompressCommandOutput([]byte(in), FormatFind, 0); r.Applied {
		t.Errorf("a path listed twice was compacted:\n%s", r.Output)
	}
}
