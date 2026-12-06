// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// `du -sh *` wraps: the shell expands the bare wildcard before downshift runs,
// and the expanded argv is checked again as any du call. The refusals of
// every other shape stay.
func TestDecideDuGlob(t *testing.T) {
	const exe = "/usr/local/bin/downshift"
	tests := []struct {
		cmd  string
		want bool
	}{
		{"du -sh *", true},
		{"du -h -d 1 *", true},
		{"du -sh src/*", true},
		{"du -sh f*", true},
		{"du *", true},
		{"du -sh dir *", true},
		{"du -sh *.txt", false},       // not a bare wildcard, may begin with "-"
		{"du -sh */x", false},         // wildcard in a directory name
		{"du -sh /*", false},          // absolute first byte
		{"du -sh [ab]*", false},       // bracket
		{"du -sh ~/*", false},         // tilde
		{"du -sh * | sort -h", false}, // pipe
		{"du -sh * > out", false},     // redirect
		{"du -sh *; rm -rf x", false}, // guarded recursive rm in list
		{"du -sh $(echo *)", false},   // substitution
		{"du -a *", false},            // option the policy refuses
		{"du --exclude=x *", false},   // long option
		{"du -sh -x *", false},        // option the policy refuses
		{"ls *", false},               // other program
		{"cat *", false},              // other program
		{"wc -l *", false},            // wc keeps its literal first byte
		{"du -sh a b", true},          // plain, unchanged path
	}
	for _, tc := range tests {
		d := Decide(tc.cmd, exe)
		if d.Rewrite != tc.want {
			t.Errorf("Decide(%q).Rewrite = %v (%s), want %v", tc.cmd, d.Rewrite, d.Reason, tc.want)
		}
		if d.Rewrite && d.Family != FamilyDu {
			t.Errorf("Decide(%q).Family = %q", tc.cmd, d.Family)
		}
	}
	d := Decide("du -sh *", exe)
	if want := "'/usr/local/bin/downshift' compact -- du -sh *"; d.Command != want {
		t.Errorf("command = %q, want %q", d.Command, want)
	}
	// What the shell expands a wildcard to is checked as a du argv at run time.
	for argv, want := range map[string]Family{
		"du -sh a.txt b.txt": FamilyDu,
		"du -sh -a":          FamilyNone,
		"du -sh --exclude=x": FamilyNone,
	} {
		if got := FamilyOf(splitWords(argv)); got != want {
			t.Errorf("FamilyOf(%q) = %q, want %q", argv, got, want)
		}
	}
}

func splitWords(s string) []string {
	var words []string
	start := -1
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ' ' {
			if start >= 0 {
				words = append(words, s[start:i])
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	return words
}
