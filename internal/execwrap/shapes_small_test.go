// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"strings"
	"testing"
)

// longListing is an `ls -la` listing of 20 files, BSD layout.
func longListing() string {
	names := strings.Fields("Makefile README.md go.mod go.sum main.go LICENSE NOTICE install.sh CHANGELOG.md AGENTS.md " +
		"docs.tar cmd.zip internal.txt bench.json site.css examples.yml scripts.sh lefthook.yml CLAUDE.md CONTRIBUTING.md")
	var b strings.Builder
	b.WriteString("total 96\n")
	for i, name := range names {
		fmt.Fprintf(&b, "-rw-r--r--@  1 dev  staff  %5d Nov %2d 10:%02d %s\n", 137*(i+1)*(i%4+1), i+1, i, name)
	}
	return b.String()
}

// grepBlockRows is n `path:line:text` rows, three per file.
func grepBlockRows(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "internal/execwrap/file_%d.go:%d:\th := compactHeld(argv, work, family) // %d\n", i/3, 10+i, i)
	}
	return b.String()
}

func TestSmallOutputShapes(t *testing.T) {
	listing, rows := longListing(), grepBlockRows(24)
	fileText := strings.Repeat("func compactHeld() held {\n\treturn held{}\n}\n", 5)
	keep := func([]byte) (string, bool) { return "abcdef012345", true }
	const stored, dated = "downshift retrieve abcdef012345]\n", "Nov  1 10:00 Makefile\n"
	byName := []string{"137 Makefile\n", "10960 CONTRIBUTING.md\n", stored}
	columns := []string{"Nov ", "staff", "total 96"}
	cases := []struct {
		name, command string
		family        Family
		in            string
		keep          func([]byte) (string, bool)
		has, hasNot   []string
	}{
		{"ls -la alone", "ls -la", FamilyLs, listing, keep, byName, columns},
		{"ls -la after cd", "cd src && ls -la", FamilyLs, listing, keep, byName, columns},
		{"ls -la beside pwd", "pwd && ls -la", FamilyNone, "/srv/app\n" + listing, keep, append([]string{"/srv/app\n"}, byName...), columns},
		{"ls -la with no store", "ls -la", FamilyLs, listing, nil, []string{dated}, nil},
		{"ls -lt sorts by time", "ls -lt", FamilyLs, listing, keep, []string{dated}, nil},
		{"ls -ltr beside pwd", "pwd && ls -ltr", FamilyNone, "/srv/app\n" + listing, keep, []string{listing}, nil},
		{"ls -la piped to grep", "ls -la | grep Nov", FamilyLs, listing, keep, []string{dated}, nil},
		{"ls -la piped to awk", "ls -la | awk '{print $6}'", FamilyNone, listing, keep, []string{listing}, nil},
		{"ls -la with TZ", "TZ=UTC ls -la", FamilyNone, listing, keep, []string{listing}, nil},
		{"ls -la inside head", "pwd && ls -la | head -40", FamilyNone, listing, keep, []string{listing}, nil},
		{"grep block in a compound command", "cd p && sed -n 1,15p a.go && grep -rn compactHeld .", FamilyNone, fileText + rows, keep,
			[]string{fileText, "internal/execwrap/\n  file_0.go:\n    10:\th := compactHeld(argv, work, family) // 0\n", "33:\th := compactHeld(argv, work, family) // 23\n"},
			[]string{"internal/execwrap/file_", stored}},
		{"grep block inside head", "cd p && sed -n 1,15p a.go && grep -rn compactHeld . | head -60", FamilyNone, fileText + rows, keep,
			[]string{"    10:\th :=", "    21:\th :=", "    33:\th :="}, []string{"internal/execwrap/file_", stored}},
		{"grep block under the minimum", "cat a.go; grep -rn compactHeld . | head -80", FamilyNone, strings.Repeat(fileText, 3) + grepBlockRows(7), keep,
			[]string{grepBlockRows(7)}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := CompactCapturedShaped(strings.Fields(c.command), c.family, []byte(c.in), 0, c.keep, true, 0, "", ShapesFor(c.command, []byte(c.in)))
			out := string(res.Output)
			for _, h := range c.has {
				if !strings.Contains(out, h) {
					t.Errorf("missing %q in\n%s", h, out)
				}
			}
			for _, h := range c.hasNot {
				if strings.Contains(out, h) {
					t.Errorf("kept %q in\n%s", h, out)
				}
			}
			if len(out) > len(c.in) {
				t.Errorf("grew: %d -> %d bytes", len(c.in), len(out))
			}
			t.Logf("%d -> %d bytes", len(c.in), len(out))
		})
	}
}
