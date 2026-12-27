// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
)

// globalSection names the checks that belong to no harness in the short text.
const globalSection = "general"

// writePassed prints one line per section with how many of its checks passed,
// in the order the full checklist shows them. A section with a warning or a
// failure keeps its mark, so the count never reads as "all fine".
func (r *doctorReport) writePassed(w io.Writer) {
	type tally struct {
		name          string
		passed, total int
		status        string
	}
	var sections []*tally
	byName := map[string]*tally{}
	for _, c := range groupedChecks(r.Checks) {
		name := c.Harness
		if name == "" {
			name = globalSection
		}
		t := byName[name]
		if t == nil {
			t = &tally{name: name, status: doctorOK}
			byName[name] = t
			sections = append(sections, t)
		}
		t.total++
		switch c.Status {
		case doctorOK:
			t.passed++
		case doctorFail:
			t.status = doctorFail
		case doctorWarn:
			if t.status != doctorFail {
				t.status = doctorWarn
			}
		}
	}
	fmt.Fprintln(w)
	for _, t := range sections {
		mark := map[string]string{doctorOK: "✓", doctorWarn: "!", doctorFail: "✗"}[t.status]
		fmt.Fprintf(w, "  %s %-15s %d of %d checks passed\n", mark, t.name, t.passed, t.total)
	}
}
