// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"fmt"
	"strings"
)

// prettierCheckInvariant: every listed path and every other line except the
// progress line and the closing advice come back in order, and the count line
// names as many files as were listed (prettier_check).
func prettierCheckInvariant(in, out []byte) []string {
	var want []string
	paths := 0
	for _, l := range strings.Split(strings.TrimSuffix(string(in), "\n"), "\n") {
		switch {
		case l == "Checking formatting...", strings.HasPrefix(l, "[warn] Code style issues"):
		case strings.HasPrefix(l, "[warn] "):
			paths++
			want = append(want, strings.TrimPrefix(l, "[warn] "))
		default:
			want = append(want, l)
		}
	}
	noun := "files"
	if paths == 1 {
		noun = "file"
	}
	want = append(want, fmt.Sprintf("prettier: %d %s not formatted (--write fixes)", paths, noun))
	if got := strings.TrimSuffix(string(out), "\n"); got != strings.Join(want, "\n") {
		return []string{"a path, a line or the count changed"}
	}
	return nil
}

// pipListInvariant: every row's fields come back in order, joined by one space
// (pip_list).
func pipListInvariant(in, out []byte) []string {
	var want []string
	for i, l := range strings.Split(strings.TrimSuffix(string(in), "\n"), "\n") {
		if i < 2 {
			continue
		}
		want = append(want, strings.Join(strings.Fields(l), " "))
	}
	if got := strings.TrimSuffix(string(out), "\n"); got != strings.Join(want, "\n") {
		return []string{"a name or a version changed"}
	}
	return nil
}
