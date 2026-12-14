// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"strings"
	"testing"
)

// grepDangerOutput is `grep -rn error internal/`: every match row carries a
// danger word, because that is what was searched for.
func grepDangerOutput(files, perFile int) string {
	var b strings.Builder
	for f := 0; f < files; f++ {
		for k := 0; k < perFile; k++ {
			fmt.Fprintf(&b, "internal/orders/checkout_step_%d.go:%d:\t\treturn fmt.Errorf(\"checkout failed: %%w\", err)\n", f, 10+k*9)
		}
	}
	return b.String()
}

// TestShapesGroupSearchForDangerWord: a search whose matches all hold error,
// fail or panic is grouped by file, every row whole, instead of passing through
// with no compressor. The output stays under the byte threshold: only the
// lossless grouping runs.
func TestShapesGroupSearchForDangerWord(t *testing.T) {
	in := grepDangerOutput(3, 6)
	for _, cmd := range []string{
		"grep -rn 'error' internal/ | head -60",
		"grep -rn failed internal/ 2>/dev/null",
		"cd repo && rg -n failed internal/",
	} {
		t.Run(cmd, func(t *testing.T) {
			keep := func([]byte) (string, bool) { return "abcdef012345", true }
			res := CompactCapturedShaped(nil, FamilyNone, []byte(in), 0, keep, true, 64<<10, "", ShapesFor(cmd, []byte(in)))
			if !res.Compacted || res.Detail == DetailNoCompressor || len(res.Output) >= len(in)*85/100 {
				t.Fatalf("not grouped: compacted=%v detail=%q %d of %d bytes", res.Compacted, res.Detail, len(res.Output), len(in))
			}
			if n := strings.Count(string(res.Output), "return fmt.Errorf(\"checkout failed: %w\", err)"); n != 18 {
				t.Errorf("match rows kept = %d, want 18", n)
			}
		})
	}
}
