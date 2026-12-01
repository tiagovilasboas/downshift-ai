// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// ESLint's stylish report, failed (exit 1) or with warnings only (exit 0),
// becomes one path line per file and one `line:col severity rule message` row
// per problem, padding gone; the summary and the fixable line stay as printed.
// Nothing is dropped, so the rewrite carries the lossless reason.
func TestEslintStylishRewrite(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
		exit           int
	}{
		{
			name: "errors with fixable line, blank line first",
			exit: 1,
			in: "\n/work/proj/src/a.js\n" +
				"   1:5   error  'x' is assigned a value but never used  no-unused-vars\n" +
				"   1:34  error  Missing semicolon                       semi\n" +
				"  12:1   error  'y' is not defined                      no-undef\n" +
				"\n/work/proj/src/b.js\n" +
				"  3:7  error  Parsing error: Unexpected token )\n" +
				"\n✖ 4 problems (4 errors, 0 warnings)\n" +
				"  1 error and 0 warnings potentially fixable with the `--fix` option.\n\n",
			want: "/work/proj/src/a.js\n" +
				"1:5 error no-unused-vars 'x' is assigned a value but never used\n" +
				"1:34 error semi Missing semicolon\n" +
				"12:1 error no-undef 'y' is not defined\n" +
				"/work/proj/src/b.js\n" +
				"3:7 error Parsing error: Unexpected token )\n" +
				"\n✖ 4 problems (4 errors, 0 warnings)\n" +
				"  1 error and 0 warnings potentially fixable with the `--fix` option.\n",
		},
		{
			name: "warnings only, no fixable line",
			exit: 0,
			in: "\n/work/proj/lib/format.js\n" +
				"   5:7   warning  'moment' is defined but never used        no-unused-vars\n" +
				"  17:12  warning  Unexpected var, use let or const instead  no-var\n" +
				"  44:1   warning  Prefer default export                     import/prefer-default-export\n" +
				"\n✖ 3 problems (0 errors, 3 warnings)\n\n",
			want: "/work/proj/lib/format.js\n" +
				"5:7 warning no-unused-vars 'moment' is defined but never used\n" +
				"17:12 warning no-var Unexpected var, use let or const instead\n" +
				"44:1 warning import/prefer-default-export Prefer default export\n" +
				"\n✖ 3 problems (0 errors, 3 warnings)\n",
		},
		{
			name: "same rule and message folds its positions",
			exit: 1,
			in: "\n/work/proj/src/c.js\n" +
				"  1:9   error  Missing semicolon  semi\n" +
				"  2:4   error  Unexpected var     no-var\n" +
				"  4:12  error  Missing semicolon  semi\n" +
				"\n✖ 3 problems (3 errors, 0 warnings)\n" +
				"  2 errors and 0 warnings potentially fixable with the `--fix` option.\n\n",
			want: "/work/proj/src/c.js\n" +
				"1:9,4:12 error semi Missing semicolon\n" +
				"2:4 error no-var Unexpected var\n" +
				"\n✖ 3 problems (3 errors, 0 warnings)\n" +
				"  2 errors and 0 warnings potentially fixable with the `--fix` option.\n",
		},
		{
			name: "windows paths with backslashes and spaces",
			exit: 1,
			in: "\nC:\\work\\my proj\\src\\a.ts\n" +
				"  2:1  error    Unexpected console statement              no-console\n" +
				"  9:3  warning  Unexpected any. Specify a different type  @typescript-eslint/no-explicit-any\n" +
				"\n✖ 2 problems (1 error, 1 warning)\n\n",
			want: "C:\\work\\my proj\\src\\a.ts\n" +
				"2:1 error no-console Unexpected console statement\n" +
				"9:3 warning @typescript-eslint/no-explicit-any Unexpected any. Specify a different type\n" +
				"\n✖ 2 problems (1 error, 1 warning)\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := compressor.CompressCommandOutput([]byte(tc.in), compressor.FormatEslint, tc.exit)
			if !r.Applied || string(r.Output) != tc.want {
				t.Fatalf("applied=%v reason=%q\ngot:\n%s\nwant:\n%s", r.Applied, r.Reason, r.Output, tc.want)
			}
			if !compressor.IsLosslessReason(r.Reason) {
				t.Errorf("reason %q is not lossless", r.Reason)
			}
		})
	}
}

// Anything that is not a clean stylish report stays raw: a config error, a
// problem row with no file above it, a stack trace, an unknown trailer.
func TestEslintStylishKeepsUnknownShapesRaw(t *testing.T) {
	for name, in := range map[string]string{
		"no summary":       "/work/proj/a.js\n  1:1  error  Boom  semi\n",
		"row without file": "  1:1  error  Boom  semi\n\n✖ 1 problem (1 error, 0 warnings)\n",
		"stack trace": "\nOops! Something went wrong! :(\n\nESLint: 9.0.0\n" +
			"\n✖ 1 problem (1 error, 0 warnings)\n",
		"too many warnings": "\n/work/proj/a.js\n  1:1  warning  Boom  semi\n\n✖ 1 problem (0 errors, 1 warning)\n\n" +
			"ESLint found too many warnings (maximum: 0).\n",
	} {
		t.Run(name, func(t *testing.T) {
			r := compressor.CompressCommandOutput([]byte(in), compressor.FormatEslint, 1)
			if r.Applied || string(r.Output) != in {
				t.Fatalf("applied=%v reason=%q, want raw:\n%s", r.Applied, r.Reason, r.Output)
			}
		})
	}
}
