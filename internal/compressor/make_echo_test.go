// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "testing"

func TestFoldEchoedRecipes(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string // "" means not applied
	}{
		{"echo then same text", "echo building a\nbuilding a\necho building b\nbuilding b\n", "building a\nbuilding b\n"},
		{"quoted echo", "echo \"two words\"\ntwo words\n", "two words\n"},
		{"echo not followed by its text stays", "echo building a\nsomething else\n", ""},
		{"warning and error lines stay", "echo x\nx\nwarning: careful\nmake: *** [all] Error 2\n", "x\nwarning: careful\nmake: *** [all] Error 2\n"},
		{"variable echo stays", "echo $(NAME)\nvalue\n", ""},
		{"echo as last line stays", "echo only\n", ""},
		{"no trailing newline stays raw", "echo a\na", ""},
		{"CRLF stays raw", "echo a\r\na\r\n", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := foldEchoedRecipes([]byte(tc.in))
			if tc.want == "" {
				if res.Applied {
					t.Fatalf("applied: %q", res.Output)
				}
				return
			}
			if !res.Applied || string(res.Output) != tc.want {
				t.Fatalf("got applied=%v %q (%s), want %q", res.Applied, res.Output, res.Reason, tc.want)
			}
		})
	}
}

func TestFoldTestRunsDropsEchoes(t *testing.T) {
	in := []byte("echo step 1\nstep 1\necho step 2\nstep 2\n")
	res := FoldTestRuns(in)
	if !res.Applied || string(res.Output) != "step 1\nstep 2\n" || res.OriginalBytes != len(in) {
		t.Fatalf("got %+v", res)
	}
}
