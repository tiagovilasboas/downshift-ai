// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// eslintReport is a stylish report the way ESLint prints it: a blank line
// first, absolute paths under cwd, padded columns, summary and fixable line.
func eslintReport(cwd string) string {
	a := filepath.Join(cwd, "src", "a.js")
	b := filepath.Join(cwd, "src", "b.js")
	return "\n" + a + "\n" +
		"   1:5   error  'x' is assigned a value but never used  no-unused-vars\n" +
		"   1:34  error  Missing semicolon                       semi\n" +
		"\n" + b + "\n" +
		"  2:1  warning  Unexpected console statement  no-console\n" +
		"  7:1  warning  Unexpected console statement  no-console\n" +
		"\n✖ 4 problems (2 errors, 2 warnings)\n" +
		"  1 error and 0 warnings potentially fixable with the `--fix` option.\n\n"
}

// The cause of eslint passing through whole: ESLint exits 1 whenever it
// reports an error, and a failed run went to the failure compressor, which
// has no eslint grammar. A failed run (exit 1) and a warnings-only run (exit
// 0) both compact now, with no marker (the rewrite is lossless) and paths
// relative to the directory the agent runs in. (The temp dir carries the test
// name, and a danger word in a path keeps its line raw: keep it out.)
func TestCompactOutput_ESLintReportsExitOneAndZero(t *testing.T) {
	t.Chdir(t.TempDir())
	cwd, err := os.Getwd() // the resolved spelling (macOS /var is /private/var)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("src", "a.js") + "\n" +
		"1:5 error no-unused-vars 'x' is assigned a value but never used\n" +
		"1:34 error semi Missing semicolon\n" +
		filepath.Join("src", "b.js") + "\n" +
		"2:1,7:1 warning no-console Unexpected console statement\n" +
		"\n✖ 4 problems (2 errors, 2 warnings)\n" +
		"  1 error and 0 warnings potentially fixable with the `--fix` option.\n"
	for _, argv := range [][]string{{"eslint", "."}, {"npx", "eslint", "src/a.js"}} {
		if FamilyOf(argv) != FamilyESLint {
			t.Fatalf("FamilyOf(%q) = %q", argv, FamilyOf(argv))
		}
		for _, exit := range []int{1, 0} {
			raw := []byte(eslintReport(cwd))
			out, reason, detail := compactOutputFor(argv, exit, raw, FamilyESLint, false)
			if reason != "" || string(out) != want {
				t.Fatalf("%q exit %d: reason=%q detail=%q\ngot:\n%s\nwant:\n%s", argv, exit, reason, detail, out, want)
			}
			if strings.Contains(string(out), "[downshift") {
				t.Errorf("lossless rewrite carries a marker:\n%s", out)
			}
		}
	}
}

// A failed ESLint run that wrote to stderr (a config error, a crash) stays
// raw, and so does one whose stdout is not a stylish report.
func TestCompactOutput_ESLintFailureOutsideTheGrammarStaysRaw(t *testing.T) {
	raw := []byte(eslintReport(t.TempDir()))
	if out, reason, _ := compactOutputFor([]string{"eslint", "."}, 1, raw, FamilyESLint, true); reason != PassthroughNonZeroExit || string(out) != string(raw) {
		t.Errorf("stderr run: reason=%q", reason)
	}
	crash := []byte("\nOops! Something went wrong! :(\n\nESLint: 9.0.0\n\nNo config file found.\n")
	if out, reason, _ := compactOutputFor([]string{"eslint", "."}, 2, crash, FamilyESLint, false); reason != PassthroughNonZeroExit || string(out) != string(crash) {
		t.Errorf("crash: reason=%q", reason)
	}
}
