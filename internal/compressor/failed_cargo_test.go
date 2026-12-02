// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// reCargoPassNoise is written here, independently of the compactor, from what
// cargo prints for a crate that passed: its header, blank lines and counts.
var reCargoPassNoise = regexp.MustCompile(`^$|^\s+Running |^failures:$|^    \S+$|^---- .* stdout ----$|^test .* \.\.\. FAILED$|^note: run with .RUST_BACKTRACE|^\s+Doc-tests |^running \d+ tests?$|^test .* \.\.\. (?:ok|ignored.*)$|^test result: ok\. `)

var reCargoRunStart = regexp.MustCompile(`^\s+(?:Running |Doc-tests )`)

var reCargoCondensedWarning = regexp.MustCompile(`^warning: .*(?: \(\d+x\))?$|^\S+:\d+:\d+: warning: |^  --> |^  \.\.\. \d+ more$`)

// assertCargoOnlyPassingCut checks the conformance rule: the output after the
// summary line is a subsequence of the input, and every line that was cut is
// passing noise, so no failure, warning or error line was lost.
func assertCargoOnlyPassingCut(t *testing.T, in, out []byte) {
	t.Helper()
	outLines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	// The build output ahead of the first test binary is condensed on purpose
	// (progress cut, warnings grouped): compare only what follows it.
	inLines := strings.Split(strings.TrimSuffix(string(in), "\n"), "\n")
	for len(inLines) > 0 && !reCargoRunStart.MatchString(inLines[0]) {
		inLines = inLines[1:]
	}
	for len(outLines) > 0 && reCargoCondensedWarning.MatchString(outLines[0]) {
		outLines = outLines[1:]
	}
	i := 0
	for _, l := range inLines {
		if i < len(outLines) && outLines[i] == l {
			i++
			continue
		}
		if !reCargoPassNoise.MatchString(l) {
			t.Errorf("cut a line that is not passing noise: %q", l)
		}
	}
	if i != len(outLines) {
		t.Fatalf("output is not an ordered subset of the input (matched %d of %d)", i, len(outLines))
	}
}

func cargoFixtureCut(t *testing.T, file string) (in []byte, r compressor.Result) {
	t.Helper()
	in = readFixture(t, file)
	r = compressor.CompressFailed(in, compressor.FormatCargoTest)
	if !r.Applied || r.Format != compressor.FormatCargoTest || len(r.Output) >= len(in) {
		t.Fatalf("not compacted: applied=%v reason=%q %d -> %d", r.Applied, r.Reason, len(in), len(r.Output))
	}
	t.Logf("%s: %d -> %d bytes (%.1f%% saved)", file, len(in), len(r.Output), 100*float64(len(in)-len(r.Output))/float64(len(in)))
	assertCargoOnlyPassingCut(t, in, r.Output)
	return in, r
}

func TestCompressFailedCargoLibOnly(t *testing.T) {
	_, r := cargoFixtureCut(t, "cargo_failed_lib_only.txt")
	assertContains(t, r.Output, []string{
		"test tax::tests::us_sales_tax_by_state ... ignored, needs network",
		"thread 'billing::tests::invoice_total_with_discount' panicked at src/billing.rs:118:9:",
		"assertion `left == right` failed: discount applied twice",
		"  left: 9000",
		" right: 9500",
		"test result: FAILED. 22 passed; 1 failed; 1 ignored; 0 measured; 0 filtered out; finished in 0.04s",
		"error: test failed, to rerun pass `--lib`",
	})
}

func TestCompressFailedCargoMultiCrate(t *testing.T) {
	_, r := cargoFixtureCut(t, "cargo_failed_multi_crate.txt")
	out := string(r.Output)
	for _, gone := range []string{"Running unittests src/lib.rs", "Running unittests src/main.rs", "Running tests/ledger.rs", "Doc-tests billing_core", "test result: ok."} {
		if strings.Contains(out, gone) {
			t.Errorf("passing crate line kept: %q", gone)
		}
	}
	if strings.Contains(out, "warning: unused variable") {
		t.Errorf("compiler warning kept in a failed test run")
	}
	assertContains(t, r.Output, []string{
		"thread 'refund_twice_is_conflict' panicked at tests/api.rs:204:5:",
		"expected status 409, got 200",
		"   2: api::refund_twice_is_conflict",
		"test result: FAILED. 5 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.31s",
		"error: 1 target failed:",
		"    `--test api`",
	})
}

func TestCompressFailedCargoFailsOpen(t *testing.T) {
	lib := readFixture(t, "cargo_failed_lib_only.txt")
	multi := readFixture(t, "cargo_failed_multi_crate.txt")
	t.Run("CRLF", func(t *testing.T) {
		assertRaw(t, compressor.FormatCargoTest, bytes.ReplaceAll(lib, []byte("\n"), []byte("\r\n")), "cargo_test_failed_run_raw_preserved")
	})
	t.Run("missing final newline", func(t *testing.T) {
		assertRaw(t, compressor.FormatCargoTest, bytes.TrimSuffix(lib, []byte("\n")), "cargo_test_failed_run_raw_preserved")
	})
	t.Run("colour escape", func(t *testing.T) {
		assertRaw(t, compressor.FormatCargoTest, mutate(t, lib, "running 24 tests", "\x1b[32mrunning 24 tests"), "cargo_test_failed_run_raw_preserved")
	})
	t.Run("no failure signal", func(t *testing.T) {
		compileError := []byte("   Compiling x v0.1.0 (/p)\nerror[E0425]: cannot find value `y` in this scope\n --> src/lib.rs:3:5\n\nerror: could not compile `x` (lib test) due to 1 previous error\n")
		assertRaw(t, compressor.FormatCargoTest, compileError, "cargo_test_failed_run_raw_preserved")
	})
	t.Run("nothing to cut", func(t *testing.T) {
		only := "     Running unittests src/lib.rs (target/debug/deps/x-1)\n\nrunning 1 test\ntest a ... FAILED\n\nfailures:\n\n---- a stdout ----\nthread 'a' panicked at src/lib.rs:1:1:\nboom\n\nfailures:\n    a\n\ntest result: FAILED. 0 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s\n\n"
		assertRaw(t, compressor.FormatCargoTest, []byte(only), "cargo_test_failed_run_no_gain")
	})
	t.Run("passed count disagrees keeps the crate", func(t *testing.T) {
		// A passing crate whose result line does not match its test lines is not cut.
		odd := mutate(t, multi, "test result: ok. 5 passed; 0 failed", "test result: ok. 6 passed; 0 failed")
		r := compressor.CompressFailed(odd, compressor.FormatCargoTest)
		if !strings.Contains(string(r.Output), "test result: ok. 6 passed; 0 failed") || !strings.Contains(string(r.Output), "test append_entry_is_ordered ... ok") {
			t.Fatalf("crate with disagreeing counts was cut")
		}
		assertCargoOnlyPassingCut(t, odd, r.Output)
	})
	t.Run("unrecognised line inside a passing crate keeps the crate", func(t *testing.T) {
		odd := mutate(t, multi, "test replay_from_snapshot ... ok\n", "test replay_from_snapshot ... ok\ndebug: leaked println\n")
		r := compressor.CompressFailed(odd, compressor.FormatCargoTest)
		if !strings.Contains(string(r.Output), "debug: leaked println\n") {
			t.Fatalf("lost an unrecognised line")
		}
		assertCargoOnlyPassingCut(t, odd, r.Output)
	})
	t.Run("interleaved output in a failing crate keeps the crate", func(t *testing.T) {
		// With --nocapture a test prints between the test lines: the count
		// of test lines no longer matches "running N tests", so nothing is cut.
		odd := mutate(t, lib, "test auth::tests::accepts_valid_token ... ok\n", "test auth::tests::accepts_valid_token ... ok\nhello from a test\n")
		r := compressor.CompressFailed(odd, compressor.FormatCargoTest)
		if !strings.Contains(string(r.Output), "test auth::tests::rejects_expired_token ... ok\n") || !strings.Contains(string(r.Output), "hello from a test\n") {
			t.Fatalf("cut inside an unparsed block")
		}
	})
	t.Run("failed count disagrees keeps the crate", func(t *testing.T) {
		odd := mutate(t, lib, "22 passed; 1 failed", "22 passed; 2 failed")
		r := compressor.CompressFailed(odd, compressor.FormatCargoTest)
		if r.Applied {
			t.Fatalf("a crate with disagreeing counts must stay raw")
		}
	})
}

// cargoWarnedFailedRun is a cargo test run that printed a compiler warning (and
// pre, when set, ahead of it) and then failed one of its 30 tests.
func cargoWarnedFailedRun(pre string) string {
	var b strings.Builder
	b.WriteString("   Compiling h2h v0.1.0 (/p)\n" + pre)
	b.WriteString("warning: unused variable: `unused`\n --> src/lib.rs:2:9\n  |\n2 |     let unused = 1;\n  |         ^^^^^^ help: if this is intentional, prefix it with an underscore: `_unused`\n  |\n  = note: `#[warn(unused_variables)]` on by default\n\n")
	b.WriteString("warning: `h2h` (lib test) generated 1 warning\n    Finished `test` profile [unoptimized + debuginfo] target(s) in 0.40s\n")
	b.WriteString("     Running unittests src/lib.rs (target/debug/deps/h2h-1)\n\nrunning 30 tests\n")
	for i := 0; i < 29; i++ {
		b.WriteString("test tests::adds_" + strings.Repeat("x", i+1) + " ... ok\n")
	}
	b.WriteString("test tests::adds_wrongly ... FAILED\n\nfailures:\n\n---- tests::adds_wrongly stdout ----\n")
	b.WriteString("thread 'tests::adds_wrongly' (4031539) panicked at src/lib.rs:157:9:\nassertion `left == right` failed\n  left: 4\n right: 5\nnote: run with `RUST_BACKTRACE=1` environment variable to display a backtrace\n\n\nfailures:\n    tests::adds_wrongly\n\n")
	b.WriteString("test result: FAILED. 29 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s\n\nerror: test failed, to rerun pass `--lib`\n")
	return b.String()
}

func TestCompressFailedCargoDropsCompilerWarnings(t *testing.T) {
	failure := "test tests::adds_wrongly ... FAILED\n" +
		"thread 'tests::adds_wrongly' (4031539) panicked at src/lib.rs:157:9:\n" +
		"assertion `left == right` failed\n  left: 4\n right: 5\n" +
		"test result: FAILED. 29 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s\n" +
		"error: test failed, to rerun pass `--lib`\n"
	errFrame := "error[E0599]: no method named `frob` found\n --> build.rs:3:5\n  |\n3 |     x.frob();\n  |       ^^^^ method not found\n\n"
	cases := []struct {
		name  string
		in    string
		exact string   // the whole output, when set
		want  []string // lines that must stay
	}{
		{name: "warning dropped in a failed test run", in: cargoWarnedFailedRun(""), exact: failure},
		{
			name: "error frame ahead of the tests stays, warning goes",
			in:   cargoWarnedFailedRun(errFrame),
			want: []string{"error[E0599]: no method named `frob` found", " --> build.rs:3:5", "3 |     x.frob();", "test tests::adds_wrongly ... FAILED", "error: test failed, to rerun pass `--lib`"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := compressor.CompressFailed([]byte(tc.in), compressor.FormatCargoTest)
			if !r.Applied {
				t.Fatalf("not compacted: %q", r.Reason)
			}
			out := string(r.Output)
			if strings.Contains(out, "warning") {
				t.Errorf("compiler warning kept:\n%s", out)
			}
			if tc.exact != "" && out != tc.exact {
				t.Errorf("output:\n%s\nwant:\n%s", out, tc.exact)
			}
			assertContains(t, r.Output, tc.want)
			t.Logf("%d -> %d bytes", len(tc.in), len(r.Output))
		})
	}
}

func TestCompressFailedCargoBuildFailureUnchanged(t *testing.T) {
	// A build that failed before any test ran has no "test result:" line: the
	// warnings and errors come back byte for byte.
	build := "   Compiling h2h v0.1.0 (/p)\nwarning: unused variable: `unused`\n --> src/lib.rs:2:9\n  |\n2 |     let unused = 1;\n  |         ^^^^^^\n\n" +
		"error[E0425]: cannot find value `y` in this scope\n --> src/lib.rs:3:5\n\nwarning: `h2h` (lib test) generated 1 warning\nerror: could not compile `h2h` (lib test) due to 1 previous error; 1 warning emitted\n"
	assertRaw(t, compressor.FormatCargoTest, []byte(build), "cargo_test_failed_run_raw_preserved")
}
