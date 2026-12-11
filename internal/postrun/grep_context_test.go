// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// TestShellGrepContextNotUncut: a search with context lines in a compound
// command has no family, and used to pass through as "family has no
// compressor". It is now compacted, so the uncut step no longer counts it.
func TestShellGrepContextNotUncut(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	var b strings.Builder
	for f := 0; f < 3; f++ {
		for k := 0; k < 2; k++ {
			if b.Len() > 0 {
				b.WriteString("--\n")
			}
			p, n := fmt.Sprintf("internal/payments/refund_flow_%d.go", f), 20+40*k
			fmt.Fprintf(&b, "%s-%d-\tamount := order.Total()\n%s:%d:\tif err := refund(amount); err != nil {\n%s-%d-\t\treturn err\n", p, n, p, n+1, p, n+2)
		}
	}
	in := b.String()
	opts := Options{Keep: keepOK, Balanced: true, Session: strings.Repeat("34", 32)}
	res := Compact(allCaps, shellRead("grep -rn -C1 refund internal/ | head -40", in), opts)
	if !res.Compacted || res.Detail == execwrap.DetailNoCompressor || res.EmittedBytes >= res.RawBytes {
		t.Fatalf("compacted=%v detail=%q emitted=%d raw=%d", res.Compacted, res.Detail, res.EmittedBytes, res.RawBytes)
	}
	if n := strings.Count(res.Output.Stdout, "if err := refund(amount); err != nil {"); n != 6 {
		t.Fatalf("match rows kept = %d, want 6:\n%s", n, res.Output.Stdout)
	}
}
