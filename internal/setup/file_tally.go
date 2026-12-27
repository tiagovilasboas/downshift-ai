// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"fmt"
	"io"
)

// fileTally collects the files a run treated the same way, per harness, so they
// print as one line each harness instead of one line per file. one takes the
// harness and the path, many the harness and the count.
type fileTally struct {
	one, many string
	list      bool // name the files under a count, up to maxListed
	order     []string
	files     map[string][]string
}

func (t *fileTally) add(harness, shown string) {
	if t.files == nil {
		t.files = map[string][]string{}
	}
	if len(t.files[harness]) == 0 {
		t.order = append(t.order, harness)
	}
	t.files[harness] = append(t.files[harness], shown)
}

// print writes one line per harness: the path when there is one file, else how
// many there are.
func (t *fileTally) print(w io.Writer) {
	for _, h := range t.order {
		if files := t.files[h]; len(files) == 1 {
			fmt.Fprintf(w, t.one, h, files[0])
		} else {
			fmt.Fprintf(w, t.many, h, len(files))
			if t.list {
				listFiles(w, files)
			}
		}
	}
	if len(t.order) > 0 {
		fmt.Fprintln(w)
	}
}

// maxListed keeps a listing short when an update refreshes every skill file.
const maxListed = 6

func listFiles(w io.Writer, files []string) {
	for i, f := range files {
		if i == maxListed {
			fmt.Fprintf(w, "  and %d more\n", len(files)-maxListed)
			return
		}
		fmt.Fprintf(w, "  %s\n", f)
	}
}
