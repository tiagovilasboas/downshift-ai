// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

// grepRows returns n numbered rows spread over files of dir, three per file.
func grepRows(dir string, n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "%sfile_%d.go:%d:\tres := compactHeld(argv, data, family) // call %d\n", dir, i/3, 10+i, i)
	}
	return b.String()
}

// unfoldGrepBlocks decodes FoldGrepBlocks output as its comment describes.
func unfoldGrepBlocks(out string) string {
	lines := strings.Split(out, "\n")
	var res []string
	dir, path := "", ""
	for i, l := range lines {
		nextIndented := i+1 < len(lines) && strings.HasPrefix(lines[i+1], grepBlockIndent)
		switch {
		case !strings.HasPrefix(l, grepBlockIndent):
			dir, path = "", ""
			if nextIndented && strings.HasSuffix(l, "/") {
				dir = l
			} else if nextIndented && strings.HasSuffix(l, ":") {
				path = strings.TrimSuffix(l, ":")
			} else {
				res = append(res, l)
			}
		case dir != "" && !strings.HasPrefix(l, grepBlockIndent+grepBlockIndent):
			if name := strings.TrimPrefix(l, grepBlockIndent); strings.HasSuffix(name, ".go:") {
				path = dir + strings.TrimSuffix(name, ":")
			} else {
				res = append(res, dir+name)
			}
		default:
			res = append(res, path+":"+strings.TrimLeft(l, " "))
		}
	}
	return strings.Join(res, "\n")
}

func TestFoldGrepBlocks(t *testing.T) {
	fileText := strings.Repeat("func compactHeld(argv []string, data []byte) held {\n\treturn held{}\n}\n", 6)
	danger := "internal/execwrap/file_1.go:99:\treturn fmt.Errorf(\"compaction failed: %w\", err)\n"
	cases := []struct {
		name, in string
		ok       bool
		keep     []string
	}{
		{"block in the middle of compound output", fileText + grepRows("internal/execwrap/", 24) + "exit 0\n", true,
			[]string{fileText, "\nexit 0\n", "internal/execwrap/\n  file_0.go:\n    10:\tres := compactHeld(argv, data, family) // call 0\n"}},
		{"one file, many rows", strings.Repeat("internal/execwrap/captured.go:12:\th := compactHeld(argv, work)\n", 30), true,
			[]string{"internal/execwrap/captured.go:\n  12:\th := compactHeld(argv, work)\n"}},
		{"short paths, gain under 10%", grepRows("", 30), false, nil},
		{"danger row keeps its text", grepRows("internal/execwrap/", 12) + danger + grepRows("internal/execwrap/", 12), true,
			[]string{"99:\treturn fmt.Errorf(\"compaction failed: %w\", err)\n"}},
		{"block under the minimum", strings.Repeat(fileText, 2) + grepRows("internal/execwrap/", 7) + "exit 0\n", false, nil},
		{"block before an indented line", grepRows("internal/execwrap/", 24) + "  indented tail\n", false, nil},
		{"under 1 KiB", grepRows("internal/execwrap/", 9), false, nil},
		{"times and urls are not rows", strings.Repeat("10:12:44 GET http://host:8080/x 200\nNote: 12: nothing\n", 20), false, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ok := FoldGrepBlocks([]byte(c.in))
			if ok != c.ok {
				t.Fatalf("ok = %v, want %v\n%s", ok, c.ok, out)
			}
			if !ok && string(out) != c.in {
				t.Fatalf("refused input changed")
			}
			for _, k := range c.keep {
				if !strings.Contains(string(out), k) {
					t.Errorf("missing %q in\n%s", k, out)
				}
			}
			if got := unfoldGrepBlocks(string(out)); ok && got != c.in {
				t.Errorf("not lossless:\n%s", got)
			}
			t.Logf("%d -> %d bytes", len(c.in), len(out))
		})
	}
}
