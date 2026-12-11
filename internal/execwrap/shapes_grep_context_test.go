// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"strings"
	"testing"
)

// grepContextOutput is `grep -rn -C1` over files blocks per file: every row
// repeats its path.
func grepContextOutput(files, blocks int) string {
	var b strings.Builder
	for f := 0; f < files; f++ {
		p := fmt.Sprintf("internal/orders/checkout_step_%d.go", f)
		for k := 0; k < blocks; k++ {
			if b.Len() > 0 {
				b.WriteString("--\n")
			}
			n := 10 + 30*k
			fmt.Fprintf(&b, "%s-%d-\tif err := validate(order); err != nil {\n", p, n)
			fmt.Fprintf(&b, "%s:%d:\t\treturn fmt.Errorf(\"checkout: %%w\", err)\n", p, n+1)
			fmt.Fprintf(&b, "%s-%d-\t}\n", p, n+2)
		}
	}
	return b.String()
}

// TestShapesGroupGrepContext: a search with context lines, piped or not,
// inside the agent's head limit or not, is grouped by file with every row
// kept, so the run is compacted instead of passing through with no
// compressor.
func TestShapesGroupGrepContext(t *testing.T) {
	in := grepContextOutput(3, 3)
	for _, cmd := range []string{
		"grep -rn -C1 validate internal/ | head -60",
		"grep -rn -A1 -B1 validate internal/ 2>/dev/null",
		"cd repo && rg -n -C1 validate internal/",
	} {
		t.Run(cmd, func(t *testing.T) {
			keep := func([]byte) (string, bool) { return "abcdef012345", true }
			// A threshold above the output: only the grouping runs, no byte cut.
			res := CompactCapturedShaped(nil, FamilyNone, []byte(in), 0, keep, true, 64<<10, "", ShapesFor(cmd, []byte(in)))
			if !res.Compacted || res.Detail == DetailNoCompressor || len(res.Output) >= len(in) {
				t.Fatalf("not grouped: compacted=%v detail=%q %d >= %d", res.Compacted, res.Detail, len(res.Output), len(in))
			}
			out := string(res.Output)
			if !strings.HasPrefix(out, "internal/orders/checkout_step_0.go:\n  10-") {
				t.Errorf("no file header: %.80q", out)
			}
			if n := strings.Count(out, "return fmt.Errorf(\"checkout: %w\", err)"); n != 9 {
				t.Errorf("match rows kept = %d, want 9", n)
			}
		})
	}
}

// TestShapesGrepContextNeedsSearch: the same text from a command that runs no
// search is not read as grep rows.
func TestShapesGrepContextNeedsSearch(t *testing.T) {
	in := grepContextOutput(3, 3)
	if out, ok := ShapesFor("cat notes.txt | head -60", []byte(in)).rewrite([]byte(in), true); ok && strings.Contains(string(out), "\n  11:") {
		t.Fatalf("context grouping ran without a search:\n%s", out)
	}
}
