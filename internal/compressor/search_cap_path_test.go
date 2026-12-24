// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

const longDir = "/Users/someone/projects/service/internal/logs/"

// numberedRows is n lines, each made from format with the line's number.
func numberedRows(n int, format string) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		b.WriteString(strings.ReplaceAll(format, "#", fmt.Sprint(i)) + "\n")
	}
	return b.String()
}

// A long directory must not use up the row: it is printed once, and every row
// keeps its match.
func TestCapSearchRows_LongDirKeepsTheMatch(t *testing.T) {
	win := `C:\Users\someone\projects\service\internal\logs\`
	for _, c := range []struct{ name, dir, in, want string }{
		{"numbered", longDir, numberedRows(30, longDir+"a.go:#:func Match#() {}"), "a.go:7:func Match7() {}\n"},
		{"unnumbered", longDir, numberedRows(30, longDir+"a.go:func Match#() {}"), "a.go:func Match7() {}\n"},
		{"windows drive", win, numberedRows(30, win+"a.go:#:func Match#() {}"), "a.go:7:func Match7() {}\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, ok := CapSearchRows([]byte(c.in))
			got := string(out)
			if !ok || !strings.HasPrefix(got, "(paths start with "+c.dir+")\na.go:") || strings.Count(got, c.dir) != 1 {
				t.Fatalf("ok = %v, directory not printed once:\n%s", ok, got)
			}
			if !strings.Contains(got, c.want) || strings.Count(got, "func Match") != 25 || !strings.HasSuffix(got, "  … 5 more in a.go\n") {
				t.Errorf("rows or count wrong:\n%s", got)
			}
		})
	}
}

// With no long directory in common a row keeps its path and 40 bytes after it.
func TestCapSearchRows_LongPathsApart(t *testing.T) {
	other := "/srv/checkouts/another-service/node_modules/@scope/package/dist/esm/index.js"
	in := numberedRows(30, longDir+"some/deeper/folder/for/this/file.go:#:func Match#(ctx context.Context, request Request) error {") +
		numberedRows(30, other+":#:export function match#(a, b, c, d, e, f, g, h, i, j) {")
	out, ok := CapSearchRows([]byte(in))
	got := string(out)
	if !ok || strings.Count(got, ":func Match") != 25 || strings.Count(got, ":export function match") != 25 {
		t.Errorf("ok = %v, rows lost their match:\n%s", ok, got)
	}
}

// Every row shown is the start of a row of the search once the directory is put
// back: nothing is renamed, moved to another file or stripped of its ":" or "-".
func TestCapSearchRows_LongDirRowsStayAsWritten(t *testing.T) {
	for name, in := range map[string]string{
		"one name starts another": numberedRows(4, longDir+"app.log:#:payment ok") + numberedRows(39, longDir+"app.log-2026-12-23:#:payment refused"),
		"the same, no numbers":    numberedRows(4, longDir+"app.log:payment ok #") + numberedRows(90, longDir+"app.log-2026-12-23:payment refused #"),
		"one row of another file": longDir + "LICENSE-2-clause:1:copyright\n" + numberedRows(40, longDir+"LICENSE:#:copyright holder #"),
		"dated context":           numberedRows(40, longDir+"app.log-2026-12-23 10:00:# INFO served\n"+longDir+"app.log:2026-12-23 10:01:# ERROR refused"),
		"RFC 3339 context":        numberedRows(40, longDir+"app.log-2026-12-23T10:00:00Z INFO #\n"+longDir+"app.log:2026-12-23T10:00:01Z ERROR #\n--"),
		"numbered context":        numberedRows(40, longDir+"compose.yaml-#-service#:\n"+longDir+"compose.yaml:#:  image: x"),
		"dashed text":             numberedRows(40, longDir+"todo.md:- [ ] task #\n"+longDir+"todo.md- [x] note #"),
		"names with a colon":      numberedRows(20, longDir+"run-2026-12-23T10:00:33.log:#:boom") + numberedRows(20, longDir+"run-2026-12-23T10:01:33.log:#:boom"),
	} {
		t.Run(name, func(t *testing.T) {
			out, ok := CapSearchRows([]byte(in))
			head, body, found := strings.Cut(string(out), "\n")
			if !ok || !found || head != "(paths start with "+longDir+")" {
				t.Fatalf("ok = %v, got:\n%.300s", ok, out)
			}
			for _, l := range strings.Split(strings.TrimSuffix(body, "\n"), "\n") {
				row := strings.TrimSuffix(l, searchCutMark)
				if !strings.Contains("\n"+in, "\n"+longDir+row) && !strings.HasPrefix(strings.TrimSpace(l), "… ") && l != searchSeparator {
					t.Errorf("no row of the search starts with %q", row)
				}
			}
		})
	}
}

// A line that does not start with the directory, such as the output of another
// command of the same call, would read as a path in it: every row then keeps
// its own.
func TestCapSearchRows_LongDirNotShared(t *testing.T) {
	rows := numberedRows(40, longDir+"a.go:#:match")
	for name, in := range map[string]string{
		"list before":      "cmd/run.go\ncmd/hook.go\n" + rows,
		"counts after":     rows + "README.md:2\ndocs/guide.md:1\n",
		"binary file note": rows + "Binary file x matches\n",
	} {
		out, ok := CapSearchRows([]byte(in))
		if got := string(out); !ok || strings.Contains(got, "(paths start") || !strings.Contains(got, "\n"+longDir+"a.go:9:match\n") {
			t.Errorf("%s: ok = %v, got:\n%.400s", name, ok, got)
		}
	}
}

// A name that ends in a separator still has a name once the directory is off.
func TestCapSearchRows_NameEndsInSeparator(t *testing.T) {
	out, ok := CapSearchRows([]byte(numberedRows(40, longDir+":#:match")))
	if got := string(out); !ok || !strings.Contains(got, "\nlogs/:9:match\n") || !strings.HasSuffix(got, "  … 15 more in logs/\n") {
		t.Errorf("ok = %v, got:\n%s", ok, got)
	}
}

// Text before the first ":" of a minified line is no path to print whole.
func TestCapSearchRows_HugeKey(t *testing.T) {
	long := strings.Repeat("x", 3000)
	for name, in := range map[string]string{
		"match":   numberedRows(230, "window.__STATE__"+long+"#:{a}"),
		"context": numberedRows(40, longDir+"bundle.js:#:// match\n"+longDir+"bundle.js-#-window.__STATE__"+long+":{a}"),
	} {
		if out, ok := CapSearchRows([]byte(in)); !ok || len(out) > 20_000 {
			t.Errorf("%s: ok = %v, %d bytes kept of %d", name, ok, len(out), len(in))
		}
	}
}
