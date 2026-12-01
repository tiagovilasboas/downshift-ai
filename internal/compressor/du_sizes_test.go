// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

// duListing builds n rows from size(i) and a last line.
func duListing(n int, size func(int) string, last string) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "%s\t./dir%02d\n", size(i), i)
	}
	return b.String() + last + "\n"
}

// Rows are sorted by size, largest first, across units and decimal commas;
// the top 25 stay as printed, then the last line, then the count.
func TestCompressDuSizesKeepsLargestRows(t *testing.T) {
	cases := []struct {
		name  string
		size  func(int) string
		last  string
		first []string
	}{
		{"decimal comma", func(i int) string {
			switch i {
			case 3:
				return "1,5G"
			case 17:
				return "1,4G"
			case 30:
				return "900M"
			}
			return "4,0K"
		}, "3,9G\t.", []string{"1,5G\t./dir03", "1,4G\t./dir17", "900M\t./dir30", "4,0K\t./dir00"}},
		{"decimal point, macOS alignment", func(i int) string {
			switch i {
			case 9:
				return "2.4M"
			case 2:
				return "860K"
			}
			return "  0B"
		}, " 72M\t.", []string{"2.4M\t./dir09", "860K\t./dir02", "0B\t./dir00"}},
		{"kilobyte blocks", func(i int) string { return fmt.Sprint(i * 7 % 40) }, "9999\ttotal",
			[]string{"39\t./dir17", "38\t./dir34", "37\t./dir11"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := duListing(40, c.size, c.last)
			out, ok, why := compressDuSizes([]byte(in))
			if !ok || why != "du_rows_omitted" {
				t.Fatalf("ok=%v (%s)", ok, why)
			}
			lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
			if len(lines) != duKeepRows+2 {
				t.Fatalf("%d lines, want %d:\n%s", len(lines), duKeepRows+2, out)
			}
			for i, want := range c.first {
				if lines[i] != want {
					t.Errorf("row %d = %q, want %q", i, lines[i], want)
				}
			}
			if got := lines[duKeepRows]; got != strings.TrimLeft(c.last, " ") {
				t.Errorf("last line = %q, want %q", got, c.last)
			}
			if got := lines[duKeepRows+1]; got != "… 15 more entries (largest 25 shown, sorted by size)" {
				t.Errorf("count line = %q", got)
			}
		})
	}
}

func TestCompressDuSizesStaysRaw(t *testing.T) {
	short := duListing(30, func(int) string { return "4.0K" }, "1.0M\t.")
	bad := duListing(40, func(int) string { return "4.0K" }, "du: ./x: Permission denied")
	odd := duListing(40, func(int) string { return "4.0Q" }, "1.0M\t.")
	for name, in := range map[string]string{"short": short, "error line": bad, "unknown unit": odd} {
		if out, ok, _ := compressDuSizes([]byte(in)); ok || string(out) != in {
			t.Errorf("%s: compacted:\n%s", name, out)
		}
	}
}

func TestDuSize(t *testing.T) {
	for _, c := range []struct {
		num, unit string
		want      float64
	}{{"1,5", "M", 1.5 * 1024 * 1024}, {"1.5", "M", 1.5 * 1024 * 1024}, {"0", "B", 0}, {"12", "", 12}, {"2", "K", 2048}, {"1", "T", 1 << 40}} {
		if got := duSize(c.num, c.unit); got != c.want {
			t.Errorf("duSize(%q, %q) = %v, want %v", c.num, c.unit, got, c.want)
		}
	}
}
