// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func repeatRows(n int, row func(i int) string) string {
	var b strings.Builder
	for i := range n {
		b.WriteString(row(i) + "\n")
	}
	return b.String()
}

func TestIsDelimitedTable(t *testing.T) {
	prs := repeatRows(20, func(i int) string { return fmt.Sprintf("repo#%d|author%d|ci=FAILURE|fix: title %d", i, i, i) })
	for _, c := range []struct {
		name, text string
		want       bool
	}{
		{"pipe rows", prs, true},
		{"free text cell holds the delimiter", prs + "repo#99|a|ci=SUCCESS|feat: a | b\n", true},
		{"a few lines around the table", "== open PRs\n" + prs + "\ndone\n", true},
		{"markdown table", "| a | b |\n|---|---|\n" + repeatRows(10, func(i int) string { return fmt.Sprintf("| %d | x |", i) }), true},
		{"tab rows", repeatRows(12, func(i int) string { return fmt.Sprintf("check %d\tpass\t1m%ds\thttps://x/%d", i, i, i) }), true},
		{"too few rows", repeatRows(7, func(i int) string { return "a|b|c" }), false},
		{"two cells", repeatRows(20, func(i int) string { return "a|b" }), false},
		{"half prose", prs + repeatRows(20, func(i int) string { return "some prose" }), false},
		{"indented code", repeatRows(30, func(i int) string { return "\t\treturn nil" }), false},
		{"numbered code", repeatRows(30, func(i int) string { return fmt.Sprintf("%6d\t\t\treturn nil", i) }), false},
		{"CI log", repeatRows(30, func(i int) string { return fmt.Sprintf("build\tRun tests\t2026-12-15T10:00:%02dZ ok", i) }), false},
		{"plain log", repeatRows(30, func(i int) string { return "INFO started" }), false},
		{"empty", "", false},
	} {
		if got := IsDelimitedTable([]byte(c.text)); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCutDelimitedTable(t *testing.T) {
	row := func(i int) string { return fmt.Sprintf("repo#%04d|author|ci=SUCCESS|title", i) }
	if _, ok := CutDelimitedTable([]byte(repeatRows(400, row))); ok {
		t.Error("a table under the whole size was cut")
	}
	raw := repeatRows(2000, row)
	out, ok := CutDelimitedTable([]byte(raw))
	if !ok {
		t.Fatal("a large table was not cut")
	}
	shown, note, _ := strings.Cut(string(out), "… ")
	n := strings.Count(shown, "\n")
	if !strings.HasPrefix(raw, shown) || n < 100 {
		t.Errorf("want the first rows with no gap, got %d rows", n)
	}
	if want := fmt.Sprintf("%d more lines of this table", 2000-n); !strings.HasPrefix(note, want) {
		t.Errorf("note %q, want %q", note, want)
	}
	if _, ok := CutDelimitedTable(bytes.Repeat([]byte("a|b|c"), 5000)); ok {
		t.Error("one line over the budget has no whole row to show")
	}
}
