// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

const cargoWarnFrame = "warning: unused variable: `%s`\n" +
	" --> src/lib.rs:%d:9\n" +
	"  |\n" +
	"%d |     let %s = 3;\n" +
	"  |         ^^^^^^ help: if this is intentional, prefix it with an underscore\n" +
	"  |\n" +
	"  = note: `#[warn(unused_variables)]` (part of `#[warn(unused)]`) on by default\n\n"

const cargoErrFrame = "error[E0308]: mismatched types\n" +
	" --> src/lib.rs:3:5\n" +
	"  |\n" +
	"1 | pub fn f() -> String {\n" +
	"  |               ------ expected `String` because of return type\n" +
	"3 |     1\n" +
	"  |     ^ expected `String`, found integer\n" +
	"  |\n" +
	"help: try using a conversion method\n" +
	"  |\n" +
	"3 |     1.to_string()\n" +
	"  |      ++++++++++++\n\n"

// cargoErrKept is what cargoErrFrame keeps: all of it but its closing blank
// line, source lines and carets included.
var cargoErrKept = strings.TrimSuffix(cargoErrFrame, "\n")

func cargoWarn(name string, line int) string {
	return fmt.Sprintf(cargoWarnFrame, name, line, line, name)
}

func manyWarnings(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(cargoWarn("v", i+2))
	}
	return b.String()
}

func TestCompressCargoBuildDiagnostics(t *testing.T) {
	const compiling = "   Compiling h2h v0.1.0 (/p)\n"
	const finished = "    Finished `dev` profile [unoptimized + debuginfo] target(s) in 0.07s\n"
	rollUp := "warning: `h2h` (lib) generated %d warnings (run `cargo fix --lib -p h2h` to apply 1 suggestion)\n"
	tests := []struct {
		name    string
		in      string
		want    []string // every substring must appear
		dropped []string // none may appear
		exact   string   // when set, the whole output
	}{
		{
			name:  "one warning",
			in:    compiling + cargoWarn("unused", 2) + fmt.Sprintf(rollUp, 1) + finished,
			exact: "src/lib.rs:2:9: warning: unused variable: `unused`\n",
		},
		{
			name: "many warnings of one kind keep three locations",
			in:   compiling + manyWarnings(6) + fmt.Sprintf(rollUp, 6) + finished,
			exact: "cargo build: 0 errors, 6 warnings\n" +
				"warning: unused variable: `v` (6x)\n" +
				"  --> src/lib.rs:2:9\n  --> src/lib.rs:3:9\n  --> src/lib.rs:4:9\n" +
				"  ... 3 more\n",
		},
		{
			name: "one kind with other names collapses and keeps each name",
			in:   compiling + cargoWarn("a", 2) + cargoWarn("b", 5) + cargoWarn("a", 9) + finished,
			exact: "cargo build: 0 errors, 3 warnings\n" +
				"warning: unused variable: `…` (3x)\n  --> src/lib.rs:2:9 `a`\n  --> src/lib.rs:5:9 `b`\n  --> src/lib.rs:9:9 `a`\n",
		},
		{
			name: "two kinds stay apart in first-seen order",
			in:   compiling + cargoWarn("a", 2) + "warning: function `f` is never used\n --> src/lib.rs:4:4\n  |\n4 | fn f() {}\n  |    ^\n\n" + cargoWarn("a", 9) + finished,
			exact: "cargo build: 0 errors, 3 warnings\n" +
				"warning: unused variable: `a` (2x)\n  --> src/lib.rs:2:9\n  --> src/lib.rs:9:9\n" +
				"src/lib.rs:4:4: warning: function `f` is never used\n",
		},
		{
			name:    "error frame is kept as written",
			in:      "  Downloaded serde v1.0.0\n  Downloaded rand v0.8.0\n" + compiling + compiling + cargoErrFrame + "error: could not compile `h2h` (lib) due to 1 previous error\n",
			want:    []string{cargoErrKept, "error: could not compile `h2h` (lib) due to 1 previous error\n", "cargo build: 1 error, 0 warnings\n"},
			dropped: []string{"Compiling", "Downloaded"},
		},
		{
			name:    "error and warning mixed",
			in:      compiling + cargoWarn("unused", 2) + cargoErrFrame + "error: aborting due to 1 previous error; 1 warning emitted\n",
			want:    []string{cargoErrKept, "src/lib.rs:2:9: warning: unused variable: `unused`\n", "cargo build: 1 error, 1 warning\n"},
			dropped: []string{"#[warn", "prefix it with an underscore"},
		},
		{
			name: "unknown line is kept",
			in:   compiling + cargoWarn("unused", 2) + "linker said something odd\n" + finished,
			want: []string{"linker said something odd\n", "src/lib.rs:2:9: warning: unused variable: `unused`"},
		},
		{
			name: "cargo level warning has no location",
			in:   "warning: unused manifest key: package.foo\n" + compiling + cargoWarn("unused", 2) + finished,
			want: []string{"warning: unused manifest key: package.foo\n", "cargo build: 0 errors, 2 warnings\n"},
		},
		{
			name:  "check label",
			in:    "    Checking h2h v0.1.0 (/p)\n" + cargoWarn("unused", 2) + finished,
			exact: "src/lib.rs:2:9: warning: unused variable: `unused`\n",
		},
		{
			name:  "clippy label",
			in:    "    Checking h2h v0.1.0 (/p)\nwarning: this is bad\n --> src/lib.rs:4:5\n  |\n4 | x\n  |\n  = help: for further information visit https://rust-lang.github.io/rust-clippy/master/index.html#bad\n  = note: `#[warn(clippy::bad)]` on by default\n\n" + finished,
			exact: "src/lib.rs:4:5: warning: this is bad\n",
		},
		{
			name:  "clippy label with two lints",
			in:    "    Checking h2h v0.1.0 (/p)\nwarning: this is bad\n --> src/lib.rs:4:5\n  |\n4 | x\n  |\n  = help: for further information visit https://rust-lang.github.io/rust-clippy/master/index.html#bad\n\nwarning: this is worse\n --> src/lib.rs:9:1\n  |\n9 | y\n  |\n  = help: for further information visit https://rust-lang.github.io/rust-clippy/master/index.html#worse\n\n" + finished,
			exact: "cargo clippy: 0 errors, 2 warnings\nsrc/lib.rs:4:5: warning: this is bad\nsrc/lib.rs:9:1: warning: this is worse\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, applied, reason := compressCargoBuild([]byte(tc.in))
			if !applied {
				t.Fatalf("not applied: %s", reason)
			}
			got := string(out)
			if tc.exact != "" && got != tc.exact {
				t.Errorf("got\n%s\nwant\n%s", got, tc.exact)
			}
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in\n%s", w, got)
				}
			}
			for _, d := range append(tc.dropped, "Finished", "= note") {
				if strings.Contains(got, d) {
					t.Errorf("should not contain %q in\n%s", d, got)
				}
			}
		})
	}
}

func TestCompressCargoBuildPreserved(t *testing.T) {
	base := cargoWarn("x", 2)
	for name, in := range map[string]string{
		"no diagnostics":       "   Compiling myapp v0.1.0\n    Finished dev in 2.34s\n",
		"no newline":           strings.TrimRight(base, "\n"),
		"crlf":                 strings.ReplaceAll(base, "\n", "\r\n"),
		"empty":                "",
		"error beside a panic": cargoErrFrame + "thread 'main' panicked at 'explicit panic', src/lib.rs:11:9\n" + cargoWarn("x", 2),
	} {
		out, applied, reason := compressCargoBuild([]byte(in))
		if applied || string(out) != in || !strings.HasPrefix(reason, "cargo_build_") {
			t.Errorf("%s: applied=%v reason=%q", name, applied, reason)
		}
	}
}

func TestCompressFailedCargoCondensesBuildWarnings(t *testing.T) {
	var passing strings.Builder
	for i := 0; i < 3; i++ {
		fmt.Fprintf(&passing, "test tests::adds_%02d ... ok\n", i)
	}
	in := "   Compiling h2h v0.1.0 (/p)\n" + cargoWarn("unused", 2) +
		"warning: `h2h` (lib) generated 1 warning (run `cargo fix --lib -p h2h` to apply 1 suggestion)\n" +
		"    Finished `test` profile [unoptimized + debuginfo] target(s) in 0.17s\n" +
		"     Running unittests src/lib.rs (target/debug/deps/h2h-450e)\n\nrunning 4 tests\n" +
		passing.String() + "test tests::adds_wrongly ... FAILED\n\nfailures:\n\n---- tests::adds_wrongly stdout ----\n\n" +
		"thread 'tests::adds_wrongly' panicked at src/lib.rs:157:9:\nassertion `left == right` failed\n  left: 4\n right: 5\n\n\n" +
		"failures:\n    tests::adds_wrongly\n\n" +
		"test result: FAILED. 3 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s\n\n" +
		"error: test failed, to rerun pass `--lib`\n"
	got := string(CompressFailed([]byte(in), FormatCargoTest).Output)
	for _, w := range []string{
		"src/lib.rs:2:9: warning: unused variable: `unused`\n",
		"tests::adds_wrongly ... FAILED\n", "thread 'tests::adds_wrongly' panicked at src/lib.rs:157:9:\n", "assertion `left == right` failed\n  left: 4\n right: 5\n",
		"test result: FAILED. 3 passed; 1 failed;", "error: test failed, to rerun pass `--lib`\n",
	} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}
	for _, d := range []string{"Compiling", "Finished", "Running", "adds_00", "#[warn", "generated 1 warning", "running 4 tests", "failures:", "---- "} {
		if strings.Contains(got, d) {
			t.Errorf("should not contain %q in\n%s", d, got)
		}
	}
}

func TestCompressFailedCargoLeavesTestStdoutAlone(t *testing.T) {
	in := "     Running unittests src/lib.rs (x)\n\nrunning 2 tests\ntest a ... ok\ntest b ... FAILED\n\nfailures:\n\n---- b stdout ----\n" +
		"warning: printed by the test itself\n --> not/a/frame.rs:1:1\npanicked\n\nfailures:\n    b\n\n" +
		"test result: FAILED. 1 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s\n\n"
	got := string(CompressFailed([]byte(in), FormatCargoTest).Output)
	if !strings.Contains(got, "warning: printed by the test itself\n --> not/a/frame.rs:1:1\n") {
		t.Errorf("test stdout was condensed:\n%s", got)
	}
}
