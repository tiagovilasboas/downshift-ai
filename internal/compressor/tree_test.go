// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

func TestCompressTreeIndentsAndMarksDirectories(t *testing.T) {
	in := ".\n├── calc.py\n├── conftest.py\n└── tests\n    ├── test_a.py\n    └── unit\n        └── test_b.py\n\n2 directories, 4 files\n"
	out, ok, reason := compressTree([]byte(in))
	if !ok {
		t.Fatalf("not applied: %s", reason)
	}
	want := ".\ncalc.py\nconftest.py\ntests/\n  test_a.py\n  unit/\n    test_b.py\n2 directories, 4 files\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

func TestCompressTreeASCIIAndFolding(t *testing.T) {
	var b strings.Builder
	b.WriteString("src\n`-- gen\n")
	for i := 0; i < 30; i++ {
		branch := "|-- "
		if i == 29 {
			branch = "`-- "
		}
		fmt.Fprintf(&b, "    %sfile_%02d.go\n", branch, i)
	}
	b.WriteString("\n1 directory, 30 files\n")
	out, ok, reason := compressTree([]byte(b.String()))
	if !ok {
		t.Fatalf("not applied: %s", reason)
	}
	text := string(out)
	for _, want := range []string{"src\ngen/\n  file_00.go\n", "  file_11.go\n  [... 18 more files]\n1 directory, 30 files\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
	if strings.Contains(text, "file_12.go") {
		t.Errorf("a folded file is shown:\n%s", text)
	}
}

func TestCompressTreeUnknownLineStaysWhole(t *testing.T) {
	in := ".\n├── a.go\nsomething else\n└── b.go\n"
	if out, ok, _ := compressTree([]byte(in)); ok || string(out) != in {
		t.Errorf("an unknown line was rewritten:\n%s", out)
	}
}

func TestCompressTreeKeepsErrorsAndDangerNames(t *testing.T) {
	in := ".\n├── main.go\n├── private [error opening dir]\n└── util.go\n\n1 directory, 2 files\n"
	if out, ok, reason := compressTree([]byte(in)); ok || reason != "tree_error_preserved" {
		t.Errorf("tree error note was rewritten (%s):\n%s", reason, out)
	}
	var b strings.Builder
	b.WriteString(".\n")
	for i := 0; i < 30; i++ {
		name := fmt.Sprintf("file_%02d.go", i)
		if i == 20 {
			name = "errors.go"
		}
		fmt.Fprintf(&b, "├── %s\n", name)
	}
	out, ok, _ := compressTree([]byte(b.String()))
	if !ok || !strings.Contains(string(out), "errors.go\n") || strings.Contains(string(out), "more files") {
		t.Errorf("a run with a danger name was folded:\n%s", out)
	}
}
