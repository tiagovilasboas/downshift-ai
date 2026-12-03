// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"strings"
	"testing"
)

// A successful make run with CCR on prints its problem lines, the last line
// and the retrieve marker; the raw output is stored. A failed run, a run with
// no store and an anti-loop rerun keep the usual rewrite.
func TestCompactHeld_MakeSuccessDigest(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "echo building unit %02d of the generated project\nbuilding unit %02d of the generated project\n", i, i)
	}
	clean := []byte(b.String())
	warned := []byte(strings.Replace(b.String(), "echo building unit 30 of", "a.c:3: warning: unused x\necho building unit 30 of", 1))
	argv := []string{"make"}
	for _, tc := range []struct {
		name   string
		raw    []byte
		exit   int
		keep   bool
		digest bool
		want   []string
	}{
		{"clean", clean, 0, true, true, []string{"make ok, 119 lines cut\nbuilding unit 59 of the generated project\n", "downshift retrieve abc123]"}},
		{"warning kept", warned, 0, true, true, []string{"a.c:3: warning: unused x\n", "building unit 59"}},
		{"failed run", clean, 2, true, false, nil},
		{"no store", clean, 0, false, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stored []byte
			var keep func([]byte) (string, bool)
			if tc.keep {
				keep = func(r []byte) (string, bool) { stored = r; return "abc123", true }
			}
			h := compactHeld(argv, tc.raw, FamilyMake, tc.exit, false, keep, nil, true, balanceConfig{})
			out := string(h.out)
			if got := strings.HasPrefix(out, "make ok, "); got != tc.digest {
				t.Fatalf("digest = %v, want %v:\n%s", got, tc.digest, out)
			}
			if tc.digest && string(stored) != string(tc.raw) {
				t.Errorf("raw output not stored")
			}
			for _, w := range tc.want {
				if !strings.Contains(out, w) {
					t.Errorf("lacks %q:\n%s", w, out)
				}
			}
			if tc.digest && len(out) > 200 {
				t.Errorf("digest is %d bytes", len(out))
			}
		})
	}
}

// A make run that prints what the user asked to read (help, a dry run, the
// database, a print-X or show-X target) exits 0 but is never folded into
// "make ok"; a plain build with -C, -j, -f or variables still is.
func TestStoredDigest_MakeInformationalRunRefused(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "target-%02d    Build unit %02d of the generated project\n", i, i)
	}
	raw := []byte(b.String())
	for _, tc := range []struct {
		argv   []string
		digest bool
	}{
		{[]string{"make"}, true},
		{[]string{"make", "all"}, true},
		{[]string{"gmake", "-j", "4", "build"}, true},
		{[]string{"make", "-j8", "-k", "-s", "test"}, true},
		{[]string{"make", "-C", "sub", "-f", "Other.mk", "CC=clang", "install"}, true},
		{[]string{"make", "-Csrc", "build"}, true},
		{[]string{"make", "--no-print-directory", "--jobs=4", "dist"}, true},
		{[]string{"make", "help"}, false},
		{[]string{"make", "HELP"}, false},
		{[]string{"make", "list"}, false},
		{[]string{"make", "targets"}, false},
		{[]string{"make", "var"}, false},
		{[]string{"make", "vars"}, false},
		{[]string{"make", "info"}, false},
		{[]string{"make", "version"}, false},
		{[]string{"make", "usage"}, false},
		{[]string{"make", "print-CFLAGS"}, false},
		{[]string{"make", "printvars"}, false},
		{[]string{"make", "show"}, false},
		{[]string{"make", "-C", "d", "show-config"}, false},
		{[]string{"make", "build", "--", "help"}, false},
		{[]string{"make", "-n"}, false},
		{[]string{"make", "-n", "build"}, false},
		{[]string{"make", "--just-print"}, false},
		{[]string{"make", "--dry-run", "all"}, false},
		{[]string{"make", "--dry"}, false},
		{[]string{"make", "--recon"}, false},
		{[]string{"make", "-p"}, false},
		{[]string{"make", "--print-data-base"}, false},
		{[]string{"make", "-v"}, false},
		{[]string{"make", "--version"}, false},
		{[]string{"make", "-q", "all"}, false},
		{[]string{"make", "--question"}, false},
		{[]string{"make", "-h"}, false},
		{[]string{"make", "--help"}, false},
		{[]string{"make", "-np"}, false},
		{[]string{"make", "-kn"}, false},
		{[]string{"make", "-sq"}, false},
		{[]string{"make", "-kv"}, false},
	} {
		t.Run(strings.Join(tc.argv, " "), func(t *testing.T) {
			stored := false
			keep := func([]byte) (string, bool) { stored = true; return "abc123", true }
			out, ok := storedDigest(tc.argv, FamilyMake, 0, keep, balanceConfig{}, raw, raw)
			if ok != tc.digest || stored != tc.digest {
				t.Fatalf("digest = %v, stored = %v, want %v", ok, stored, tc.digest)
			}
			if !tc.digest && string(out) != string(raw) {
				t.Errorf("refused run changed the output")
			}
			if tc.digest && !strings.HasPrefix(string(out), "make ok, ") {
				t.Errorf("not a make digest:\n%s", out)
			}
		})
	}
}
