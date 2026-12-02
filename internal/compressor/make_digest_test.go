// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

func TestMakeSuccessDigest(t *testing.T) {
	var echo strings.Builder
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&echo, "echo building unit %02d\nbuilding unit %02d\n", i, i)
	}
	tests := []struct {
		name    string
		in      string
		ok      bool
		want    []string
		notWant []string
	}{
		{"clean build", echo.String(), true,
			[]string{"make ok, 39 lines cut", "building unit 19"}, []string{"unit 00"}},
		{"warning survives", "cc a.c\na.c:3: warning: unused variable x\ncc b.c\nBuild done\n", true,
			[]string{"warning: unused variable x", "Build done", "2 lines cut"}, []string{"cc a.c", "cc b.c"}},
		{"directory chatter is not the last line", "cc a.c\ncc b.c\nlinked app\nmake[1]: Leaving directory '/x'\n", true,
			[]string{"linked app"}, []string{"Leaving"}},
		{"nothing to cut", "all good\n", false, nil, nil},
		{"every line is a problem", "warning: a\nerror: b\n", false, nil, nil},
		{"empty", "", false, nil, nil},
		{"blank only", "\n\n", false, nil, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d, ok := MakeSuccessDigest([]byte(tc.in))
			if ok != tc.ok {
				t.Fatalf("ok = %v, want %v (%q)", ok, tc.ok, d)
			}
			for _, w := range tc.want {
				if !strings.Contains(string(d), w) {
					t.Errorf("missing %q in %q", w, d)
				}
			}
			for _, w := range tc.notWant {
				if strings.Contains(string(d), w) {
					t.Errorf("unexpected %q in %q", w, d)
				}
			}
		})
	}
}
