// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

func TestCompressPrettierCheck(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"prettier 3, many files",
			"Checking formatting...\n[warn] src/a.js\n[warn] src/b.ts\n[warn] src/c.css\n[warn] Code style issues found in 3 files. Run Prettier with --write to fix.\n",
			"src/a.js\nsrc/b.ts\nsrc/c.css\nprettier: 3 files not formatted (--write fixes)\n"},
		{"prettier 3, one file",
			"Checking formatting...\n[warn] src/components/very/deep/path/Widget.tsx\n[warn] Code style issues found in the above file. Run Prettier with --write to fix.\n",
			"src/components/very/deep/path/Widget.tsx\nprettier: 1 file not formatted (--write fixes)\n"},
		{"prettier 2",
			"Checking formatting...\n[warn] a.js\n[warn] b.js\n[warn] Code style issues found in the above file(s). Forgot to run Prettier?\n",
			"a.js\nb.js\nprettier: 2 files not formatted (--write fixes)\n"},
		{"error kept verbatim",
			"Checking formatting...\n[error] src/bad.js: SyntaxError: Unexpected token (1:5)\n[error] > 1 | let = ;\n[warn] src/a.js\n[warn] src/b.js\n[warn] Code style issues found in 2 files. Run Prettier with --write to fix.\n",
			"[error] src/bad.js: SyntaxError: Unexpected token (1:5)\n[error] > 1 | let = ;\nsrc/a.js\nsrc/b.js\nprettier: 2 files not formatted (--write fixes)\n"},
	}
	for _, c := range cases {
		r := compressor.CompressCommandOutput([]byte(c.in), compressor.FormatPrettierCheck, 1)
		if !r.Applied || string(r.Output) != c.want {
			t.Errorf("%s: applied=%v reason=%q\n got: %q\nwant: %q", c.name, r.Applied, r.Reason, r.Output, c.want)
		}
		if r.Applied && !compressor.IsLosslessReason(r.Reason) {
			t.Errorf("%s: reason %q must be lossless", c.name, r.Reason)
		}
	}
}

func TestCompressPrettierCheckStaysRaw(t *testing.T) {
	for name, in := range map[string]string{
		"clean run":       "Checking formatting...\nAll matched files use Prettier code style!\n",
		"no closing line": "Checking formatting...\n[warn] src/a.js\n",
		"error only":      "Checking formatting...\n[error] No files matching the pattern were found: \"x\".\n",
		"colour":          "Checking formatting...\n\x1b[33m[warn]\x1b[39m src/a.js\n",
	} {
		r := compressor.CompressCommandOutput([]byte(in), compressor.FormatPrettierCheck, 1)
		if r.Applied || string(r.Output) != in {
			t.Errorf("%s: want raw, got applied=%v %q", name, r.Applied, r.Output)
		}
	}
}
