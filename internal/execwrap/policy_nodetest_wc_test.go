// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

func TestFamilyOfNodeTestAndWc(t *testing.T) {
	tests := []struct {
		argv []string
		want Family
	}{
		{[]string{"node", "--test"}, FamilyNodeTest},
		{[]string{"node", "--test", "test/", "a.test.js"}, FamilyNodeTest},
		{[]string{"node", "--test", "--eval", "x"}, FamilyNone},
		{[]string{"node", "--test", "--require=./x.js"}, FamilyNone},
		{[]string{"node", "--test", "--watch"}, FamilyNone},
		{[]string{"node", "-e", "1"}, FamilyNone},
		{[]string{"node", "--eval", "1"}, FamilyNone},
		{[]string{"node", "x.js"}, FamilyNone},
		{[]string{"node", "--test", "/dev/zero"}, FamilyNone},
		{[]string{"wc", "-l", "a.txt", "b.txt"}, FamilyWc},
		{[]string{"wc", "-w", "a.txt"}, FamilyWc},
		{[]string{"wc", "-c", "a.txt"}, FamilyWc},
		{[]string{"wc", "-m", "a.txt"}, FamilyWc},
		{[]string{"wc", "-lw", "a.txt"}, FamilyWc},
		{[]string{"wc", "--files0-from=x"}, FamilyNone},
		{[]string{"wc", "-l", "--files0-from=x"}, FamilyNone},
		{[]string{"wc", "--files0-from=x", "-l", "a"}, FamilyNone},
		{[]string{"wc", "-L", "a.txt"}, FamilyNone},
		{[]string{"wc", "-l"}, FamilyNone},
		{[]string{"wc", "-l", "-"}, FamilyNone},
		{[]string{"wc", "-l", "/proc/self/environ"}, FamilyNone},
	}
	for _, tc := range tests {
		if got := FamilyOf(tc.argv); got != tc.want {
			t.Errorf("FamilyOf(%v) = %q, want %q", tc.argv, got, tc.want)
		}
	}
}

func TestDecideWcGlob(t *testing.T) {
	const exe = "/usr/local/bin/downshift"
	tests := []struct {
		cmd  string
		want bool
	}{
		{"wc -l file_*.txt", true},
		{"wc -l src/*.go", true},
		{"wc -lw a?.txt b.txt", true},
		{"wc -l *.txt", false},           // may expand to a name starting with "-"
		{"wc -l [ab].txt", false},        // bracket
		{"wc -l {a,b}.txt", false},       // brace
		{"wc -l ~/x*.txt", false},        // tilde
		{"wc -l sr*/x.go", false},        // wildcard in a directory name
		{"wc -l /dev/z*", false},         // absolute first byte
		{"wc --files0-from=x f*", false}, // long option
		{"wc -L f*", false},              // not a counting flag
		{"wc f*", false},                 // no flag
		{"wc -l f*; rm -rf x", false},    // guarded recursive rm in list
		{"wc -l f* | sort", false},       // pipe
		{"wc -l f* > out", false},        // redirect
		{"wc -l $(echo f)*", false},      // substitution
		{"wc -l f*`id`", false},          // backtick
		{"wc -l f*\nrm x", false},        // newline
		{"wc -l f* && rm -rf x", false},  // guarded recursive rm in list
		{"cat f*", false},                // other program
		{"wc -l a.txt b.txt", true},      // plain, unchanged path
	}
	for _, tc := range tests {
		d := Decide(tc.cmd, exe)
		if d.Rewrite != tc.want {
			t.Errorf("Decide(%q).Rewrite = %v (%s), want %v", tc.cmd, d.Rewrite, d.Reason, tc.want)
		}
		if d.Rewrite && d.Family != FamilyWc {
			t.Errorf("Decide(%q).Family = %q", tc.cmd, d.Family)
		}
	}
	d := Decide("wc -l file_*.txt", exe)
	if want := "'/usr/local/bin/downshift' compact -- wc -l file_*.txt"; d.Command != want {
		t.Errorf("command = %q, want %q", d.Command, want)
	}
}

func TestDecideNodeTest(t *testing.T) {
	const exe = "/usr/local/bin/downshift"
	for cmd, want := range map[string]bool{
		"node --test":           true,
		"node --test test/":     true,
		"node --test --eval 1":  false,
		"node -e 1":             false,
		"node --test $(id)":     false,
		"node --test test/*.js": false,
	} {
		if d := Decide(cmd, exe); d.Rewrite != want {
			t.Errorf("Decide(%q).Rewrite = %v (%s), want %v", cmd, d.Rewrite, d.Reason, want)
		}
	}
}

func TestFailedFormatNpmTestNodeTap(t *testing.T) {
	tap := []byte("TAP version 13\nok 1 - a\n1..1\n# tests 1\n# suites 0\n# pass 1\n# fail 0\n")
	if got := failedFormat(FamilyNpmTest, tap); got != "node_test" {
		t.Errorf("failedFormat = %q, want node_test", got)
	}
	if got := failedFormat(FamilyNodeTest, tap); got != "node_test" {
		t.Errorf("failedFormat(node-test) = %q", got)
	}
}
