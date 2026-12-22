// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

func TestGoDirFlagFamiliesAndDecide(t *testing.T) {
	cases := []struct {
		cmd     string
		wantFam Family
		wantOK  bool
	}{
		{"go -C sub test ./...", FamilyGoTest, true},
		{"go -C=sub test ./...", FamilyGoTest, true},
		{"go -C /tmp/proj build ./...", FamilyGoBuild, true},
		{"go -C=sub vet ./...", FamilyGoVet, true},
		{"go -C sub mod tidy", FamilyGoMod, true},
		{"go -C sub work sync", FamilyGoWork, true},
		{"go -C sub run honnef.co/go/tools/cmd/staticcheck@latest ./...", FamilyGoRun, true},
		{"go -C sub list ./...", FamilyGoList, true},
		{"go -C sub doc fmt.Println", FamilyGoDoc, true},
		{"go -C sub env GOPATH", FamilyGoEnv, true},
		{"go -C sub version", FamilyGoVersion, true},
		{"go -C", FamilyNone, false},
		{"go -C -x test ./...", FamilyNone, false},
		{"go -C \"\" test ./...", FamilyNone, false},
		{"go -C a -C b test ./...", FamilyNone, false},
		{"go -C 'a;b' test ./...", FamilyNone, false},
		{"go -C= test ./...", FamilyNone, false},
	}
	for _, tc := range cases {
		d := Decide(tc.cmd, "/usr/local/bin/downshift")
		if d.Rewrite != tc.wantOK || d.Family != tc.wantFam {
			t.Errorf("Decide(%q) = (rewrite=%v, fam=%q), want (rewrite=%v, fam=%q)",
				tc.cmd, d.Rewrite, d.Family, tc.wantOK, tc.wantFam)
		}
		if tc.wantOK && !strings.Contains(d.Command, "downshift") {
			t.Errorf("Decide(%q) command missing executable: %q", tc.cmd, d.Command)
		}
	}
}

func TestGoDirFlagReadOnly(t *testing.T) {
	cases := []struct {
		cmd  string
		want bool
	}{
		{"go -C sub version", true},
		{"go -C=sub list ./...", true},
		{"go -C sub list -mod=mod ./...", false},
		{"go -C sub doc fmt.Println", true},
		{"go -C sub doc -http=:6060", false},
		{"go -C sub env GOPATH", true},
		{"go -C sub env -w GOPATH=/tmp", false},
		{"go -C sub tool pprof", false},
		{"go -C sub test ./...", false},
		{"go -C a -C b version", false},
		{"go -C -x version", false},
		{"go -C '' version", false},
	}
	for _, tc := range cases {
		if got := ReadOnly(tc.cmd); got != tc.want {
			t.Errorf("ReadOnly(%q) = %v, want %v", tc.cmd, got, tc.want)
		}
	}
}
