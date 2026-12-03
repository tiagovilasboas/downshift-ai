// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

// grepTree builds grep -rn rows: dirs directories of files files, rows each.
func grepTree(dirs, files, rows int) string {
	var b strings.Builder
	for d := 0; d < dirs; d++ {
		for f := 0; f < files; f++ {
			for r := 0; r < rows; r++ {
				fmt.Fprintf(&b, "pkg/d%02d/f%02d_test.go:%d:func TestCase%d_%d(t *testing.T) {\n", d, f, r+1, f, r)
			}
		}
	}
	return b.String()
}

func TestGrepStoredDigest_BigTree(t *testing.T) {
	in := grepTree(12, 10, 6) // 720 matches in 120 files
	d, ok := grepStoredDigest([]byte(in))
	if !ok {
		t.Fatal("no digest for a large grouped search")
	}
	if len(d) > StoredDigestBudget+256 {
		t.Errorf("digest is %d bytes", len(d))
	}
	first, _, _ := strings.Cut(string(d), "\n")
	if first != "720 matches in 120 files" {
		t.Errorf("first line = %q", first)
	}
	for _, want := range []string{"pkg/d00/ (60 matches in 10 files)", "... 6 more directories (360 matches in 60 files)", " ... 7 more files"} {
		if !strings.Contains(string(d), want) {
			t.Errorf("missing %q in:\n%s", want, d)
		}
	}
}

func TestGrepStoredDigest_Refuses(t *testing.T) {
	for name, in := range map[string]string{
		"small":          grepTree(1, 2, 3),
		"empty":          "",
		"separator":      grepTree(12, 10, 6) + "--\n",
		"binary notice":  grepTree(12, 10, 6) + "Binary file x matches\n",
		"windows drive":  `C:\a\b.go:12:x` + "\n" + grepTree(12, 10, 6),
		"no line number": "a.go:text\n",
	} {
		if d, ok := grepStoredDigest([]byte(in)); ok {
			t.Errorf("%s: digest printed:\n%s", name, d)
		}
	}
}

func TestGrepStoredDigest_DangerRowsFirstAndWhole(t *testing.T) {
	long := "panic: " + strings.Repeat("x", 300)
	in := grepTree(12, 10, 6) + "pkg/d00/f00_test.go:99:" + long + "\n"
	d, ok := grepStoredDigest([]byte(in))
	if !ok {
		t.Fatal("no digest")
	}
	if !strings.Contains(string(d), "99: "+long+"\n") {
		t.Errorf("danger row was cut or dropped:\n%s", d)
	}
	// Rows with a danger word that the caps leave out are counted.
	var b strings.Builder
	for i := 1; i <= 5; i++ {
		fmt.Fprintf(&b, "pkg/d00/f00_test.go:%d:fatal error %d\n", 100+i, i)
	}
	d, ok = grepStoredDigest([]byte(grepTree(12, 10, 6) + b.String()))
	if !ok || !strings.Contains(string(d), "3 rows with danger words are not shown above") {
		t.Errorf("hidden danger rows not counted (ok=%v):\n%s", ok, d)
	}
}

func TestGrepStoredDigest_DeterministicOrder(t *testing.T) {
	// Equal counts tie by path, whatever order grep found the files in.
	var blocks []string // one block of rows per file, in grep's order
	last := ""
	for _, l := range strings.Split(strings.TrimSuffix(grepTree(12, 10, 6), "\n"), "\n") {
		if f, _, _ := strings.Cut(l, ":"); f != last {
			blocks, last = append(blocks, ""), f
		}
		blocks[len(blocks)-1] += l + "\n"
	}
	first, _ := grepStoredDigest([]byte(strings.Join(blocks, "")))
	for i, j := 0, len(blocks)-1; i < j; i, j = i+1, j-1 {
		blocks[i], blocks[j] = blocks[j], blocks[i]
	}
	second, _ := grepStoredDigest([]byte(strings.Join(blocks, "")))
	if string(first) != string(second) {
		t.Errorf("order changed:\n%s\n---\n%s", first, second)
	}
}

func TestGrepStoredDigest_OddInputDoesNotPanic(t *testing.T) {
	long := strings.Repeat("é", 200)
	odd := "a.go:1:" + long + "\nb\xff.go:2:\xff\xfe\n.:3:x\n/:4:y\n:5:z\n"
	for name, in := range map[string]string{
		"multibyte row": grepTree(12, 10, 6) + odd,
		"only odd":      odd,
		"nul":           "a\x00b:1:c\n",
	} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s panicked: %v", name, r)
				}
			}()
			grepStoredDigest([]byte(in))
		}()
	}
	if got := cutRow(long, 101); len(got) > 101+3 || !strings.HasSuffix(got, "...") {
		t.Errorf("cutRow = %q", got)
	}
}

func TestStoredDigest_RoutesGrep(t *testing.T) {
	if _, ok := StoredDigest([]byte(grepTree(12, 10, 6)), FormatGrep, ""); !ok {
		t.Error("FormatGrep did not reach the grep digest")
	}
	if _, ok := StoredDigest([]byte(grepTree(12, 10, 6)), FormatGrepRows, ""); ok {
		t.Error("FormatGrepRows must not digest")
	}
}
