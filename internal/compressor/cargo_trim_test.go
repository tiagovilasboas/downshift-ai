// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

const cargoResultFailed = "test result: FAILED. 0 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s"

func TestTrimCargoErrorFrame(t *testing.T) {
	frame := []string{"error: unused variable: `y`", " --> src/lib.rs:3:5", "  |", "3 |     let y = 1;", "  |         ^ help: prefix it with an underscore: `_y`", "  |",
		"  = note: `-D unused-variables` implied by `-D warnings`", "  = help: to override `-D warnings` add `#[allow(unused_variables)]`",
		"   = help: for further information visit https://rust-lang.github.io/rust-clippy/master/index.html#x", "  = note: expected type `u32`"}
	seen := map[string]bool{}
	if got := trimCargoErrorFrame(frame, seen); strings.Join(got, "\n") != strings.Join(frame, "\n") {
		t.Errorf("first frame changed:\n%s", strings.Join(got, "\n"))
	}
	// The same frame again loses its boilerplate notes, never a site note.
	got := strings.Join(trimCargoErrorFrame(frame, seen), "\n")
	if want := strings.Join(append(append([]string{}, frame[:6]...), frame[9]), "\n"); got != want {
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
			want: []string{"test a::b ... FAILED", "thread 'a::b' (7) panicked at src/x.rs:1:2:", "boom", cargoResultFailed},
		},
		{
			name: "doctest keeps its section header and loses the list",
			in:   []string{"test src/lib.rs - f (line 3) ... FAILED", "", "failures:", "", "---- src/lib.rs - f (line 3) stdout ----", "thread 'main' panicked at src/lib.rs:4:1:", "boom", "", "failures:", "    src/lib.rs - f (line 3)", "", cargoResultFailed},
			want: []string{"test src/lib.rs - f (line 3) ... FAILED", "---- src/lib.rs - f (line 3) stdout ----", "thread 'main' panicked at src/lib.rs:4:1:", "boom", cargoResultFailed},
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
