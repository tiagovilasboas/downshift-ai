// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

const cargoResultFailed = "test result: FAILED. 0 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s"

func TestTrimCargoErrorFrame(t *testing.T) {
	frame := "error[E0425]: cannot find value `y` in this scope\n" +
		" --> src/lib.rs:3:5\n  |\n3 |     y\n  |     ^ not found in this scope\n  |\n" +
		"help: a local variable with a similar name exists: `x`\n  |\n3 |     x\n  |     ~\n\n"
	got := strings.Join(trimCargoErrorFrame(strings.Split(strings.TrimSuffix(frame, "\n"), "\n")), "\n")
	want := "error[E0425]: cannot find value `y` in this scope\n --> src/lib.rs:3:5\n  not found in this scope\nhelp: a local variable with a similar name exists: `x`"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestTrimCargoFailedBody(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "named failure loses its decoration",
			in:   []string{"test a::b ... FAILED", "", "failures:", "", "---- a::b stdout ----", "thread 'a::b' (7) panicked at src/x.rs:1:2:", "boom", "note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace", "", "", "failures:", "    a::b", "", cargoResultFailed, ""},
			want: []string{"thread 'a::b' (7) panicked at src/x.rs:1:2:", "boom", cargoResultFailed},
		},
		{
			name: "doctest keeps its section header and loses the list",
			in:   []string{"test src/lib.rs - f (line 3) ... FAILED", "", "failures:", "", "---- src/lib.rs - f (line 3) stdout ----", "thread 'main' panicked at src/lib.rs:4:1:", "boom", "", "failures:", "    src/lib.rs - f (line 3)", "", cargoResultFailed},
			want: []string{"---- src/lib.rs - f (line 3) stdout ----", "thread 'main' panicked at src/lib.rs:4:1:", "boom", cargoResultFailed},
		},
		{
			name: "a failure with no section keeps its line and the list",
			in:   []string{"test a ... FAILED", "", "failures:", "    a", "", cargoResultFailed},
			want: []string{"test a ... FAILED", "failures:", "    a", cargoResultFailed},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.Join(trimCargoFailedBody(tc.in), "\n")
			if want := strings.Join(tc.want, "\n"); got != want {
				t.Errorf("got\n%s\nwant\n%s", got, want)
			}
		})
	}
}
