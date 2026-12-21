// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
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

// TestCutDelimitedTableKeepsNonRowLines: an ERROR or WARN printed between the
// rows past the head is shown after it, in order, so the agent learns of it.
func TestCutDelimitedTableKeepsNonRowLines(t *testing.T) {
	row := func(i int) string { return fmt.Sprintf("repo#%04d|author|ci=SUCCESS|title", i) }
	raw := repeatRows(600, row) + "ERROR db timeout on shard 3\n" + repeatRows(300, row) +
		"WARN retrying shard 3\n" + repeatRows(300, row)
	if !IsDelimitedTable([]byte(raw)) {
		t.Fatal("fixture is not a table")
	}
	out, ok := CutDelimitedTable([]byte(raw))
	if !ok {
		t.Fatal("a large table was not cut")
	}
	s := string(out)
	e, w := strings.Index(s, "ERROR db timeout on shard 3\n"), strings.Index(s, "WARN retrying shard 3\n")
	if e < 0 || w < 0 || e > w {
		t.Fatalf("non-row lines missing or out of order:\n%s", s[max(0, len(s)-300):])
	}
	if m := strings.Index(s, "more lines of this table"); m < 0 || m > e {
		t.Errorf("cut marker missing or after the kept lines")
	}
	if strings.Contains(s[e:], "repo#") {
		t.Error("rows past the head were shown")
	}
}

// TestCutDelimitedTableBoundsNonRowLines: many non-row lines are capped and
// the rest are counted, and a long one is clipped on a rune boundary.
func TestCutDelimitedTableBoundsNonRowLines(t *testing.T) {
	row := func(i int) string { return fmt.Sprintf("repo#%04d|author|ci=SUCCESS|title", i) }
	noise := repeatRows(200, func(i int) string { return fmt.Sprintf("ERROR %d", i) })
	raw := repeatRows(1500, row) + strings.Repeat("é", 2000) + "\n" + noise
	out, ok := CutDelimitedTable([]byte(raw))
	if !ok {
		t.Fatal("a large table was not cut")
	}
	s := string(out)
	if !utf8.ValidString(s) {
		t.Error("cut split a rune")
	}
	if want := fmt.Sprintf("… %d more non-row lines past the %d shown", 201-tableKeepLines, tableKeepLines); !strings.Contains(s, want) {
		t.Errorf("want %q in the tail:\n%s", want, s[max(0, len(s)-200):])
	}
	if extra := len(s) - tableHeadBytes; extra > tableKeepBytes+tableKeepLines*8+256 {
		t.Errorf("kept lines not bounded: %d bytes past the head", extra)
	}
}

// TestCutDelimitedTablePureSaving: a pure table keeps the saving it had, the
// head and one count line.
func TestCutDelimitedTablePureSaving(t *testing.T) {
	raw := repeatRows(3000, func(i int) string { return fmt.Sprintf("repo#%04d|author|ci=SUCCESS|title", i) })
	out, ok := CutDelimitedTable([]byte(raw))
	if !ok {
		t.Fatal("a large table was not cut")
	}
	if len(out) > tableHeadBytes+64 || strings.Count(string(out), "…") != 1 {
		t.Errorf("pure table cut grew: %d bytes", len(out))
	}
}

// TestCutDelimitedTableByteBudgetPreservesOrder: once a non-row line would
// exceed tableKeepBytes, later shorter lines are not appended out-of-order.
func TestCutDelimitedTableByteBudgetPreservesOrder(t *testing.T) {
	row := func(i int) string { return fmt.Sprintf("repo#%04d|author|ci=SUCCESS|title", i) }
	pad := strings.Repeat("x", 250)
	kept := repeatRows(15, func(i int) string { return fmt.Sprintf("ERROR %02d %s", i, pad) })
	oversized := fmt.Sprintf("ERROR big %s\n", strings.Repeat("y", 400))
	raw := repeatRows(1500, row) + kept + oversized + "WARN trailing\n"
	out, ok := CutDelimitedTable([]byte(raw))
	if !ok {
		t.Fatal("a large table was not cut")
	}
	s := string(out)
	if strings.Contains(s, "WARN trailing") {
		t.Errorf("shorter line past budget was shown out-of-order:\n%s", s[max(0, len(s)-300):])
	}
	if strings.Contains(s, "ERROR big") {
		t.Errorf("oversized line past budget was shown:\n%s", s[max(0, len(s)-300):])
	}
	if !strings.Contains(s, "ERROR 00 ") || !strings.Contains(s, "ERROR 14 ") {
		t.Errorf("expected in-budget lines to be kept:\n%s", s[max(0, len(s)-300):])
	}
	if want := "… 2 more non-row lines past the 15 shown"; !strings.Contains(s, want) {
		t.Errorf("want %q in tail:\n%s", want, s[max(0, len(s)-200):])
	}
}

// TestCutDelimitedTablePreservesTrailingErrorsPastProse verifies that 4 KB+ of
// benign non-row prose never crowds out subsequent FAIL/ERROR lines.
func TestCutDelimitedTablePreservesTrailingErrorsPastProse(t *testing.T) {
	row := func(i int) string { return fmt.Sprintf("repo#%04d|author|ci=SUCCESS|title", i) }
	prose := repeatRows(40, func(i int) string {
		return fmt.Sprintf("info line %02d %s", i, strings.Repeat("p", 120))
	})
	raw := repeatRows(1500, row) + prose + "FAIL: auth check broken\nERROR: shard 7 panicked\n"
	out, ok := CutDelimitedTable([]byte(raw))
	if !ok {
		t.Fatal("a large table was not cut")
	}
	s := string(out)
	if !strings.Contains(s, "FAIL: auth check broken\n") || !strings.Contains(s, "ERROR: shard 7 panicked\n") {
		t.Fatalf("trailing errors dropped after benign prose:\n%s", s[max(0, len(s)-400):])
	}
}
