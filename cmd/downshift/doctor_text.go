// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/console/shared/command"
)

// defaultTextWidth is the line width when no terminal is attached (a pipe, a
// file, a test buffer).
const defaultTextWidth = 80

// minFitWidth keeps a wrapped text readable even in a very narrow window.
const minFitWidth = 20

// writeText prints the checklist as text. Paths under the home directory print
// as ~. A detail wraps at spaces to the terminal width; no word is ever cut, and
// a fix line is printed whole. quiet keeps only the failed and warning checks; with
// none, it says how many checks passed. A short report (r.short) prints the same
// checks plus one count per section. The JSON report is not affected.
func (r *doctorReport) writeText(w io.Writer, verbose, quiet bool) {
	fmt.Fprintf(w, "downshift doctor\n")
	short := r.short && !verbose && !quiet
	r.writeChecks(w, groupedChecks(r.visibleChecks(quiet || short)))
	if short {
		r.writePassed(w)
	}
	if !quiet && len(r.Inactive) > 0 {
		fmt.Fprintf(w, "\nwired, inactive (no events in 30d; --harness NAME to check): %s\n", strings.Join(r.Inactive, ", "))
	}
	if !quiet && len(r.NotDetected) > 0 {
		fmt.Fprintf(w, "\nnot detected (no hook file, skipped): %s\n", strings.Join(r.NotDetected, ", "))
		if !r.anyHarnessChecked() && len(r.Inactive) == 0 {
			fmt.Fprintf(w, "next: downshift setup%s\n", pluginInstallHint())
		}
	}
	if !quiet && verbose && len(r.EffortUnknownModels) > 0 {
		fmt.Fprintf(w, "\nmodels without a verified efforts list:\n")
		for _, m := range r.EffortUnknownModels {
			fmt.Fprintf(w, "  %s\n", m)
		}
	}
	switch {
	case r.Failed > 0:
		fmt.Fprintf(w, "\n%d failed, %d warnings\n", r.Failed, r.Warnings)
	case r.Warnings > 0:
		fmt.Fprintf(w, "\nno failures, %d warnings\n", r.Warnings)
	case quiet:
		fmt.Fprintf(w, "\nall %d checks passed\n", len(r.Checks))
	default:
		fmt.Fprintf(w, "\nall good\n")
	}
	if short {
		fmt.Fprintf(w, "every check: downshift doctor --verbose\n")
	}
}

// writeChecks prints each check with its detail and, when it needs one, its
// fix, under a heading per harness.
func (r *doctorReport) writeChecks(w io.Writer, checks []doctorCheck) {
	section := "\x00"
	for _, c := range checks {
		if c.Harness != section {
			section = c.Harness
			if section != "" {
				fmt.Fprintf(w, "\n%s\n", section)
			} else {
				fmt.Fprintln(w)
			}
		}
		mark := map[string]string{doctorOK: "✓", doctorWarn: "!", doctorFail: "✗"}[c.Status]
		lead := fmt.Sprintf("  %s %-15s ", mark, c.ID)
		pad := strings.Repeat(" ", utf8.RuneCountInString(lead))
		for i, line := range r.fit(c.Detail, lead) {
			if i == 0 {
				fmt.Fprintf(w, "%s%s\n", lead, line)
			} else {
				fmt.Fprintf(w, "%s%s\n", pad, line)
			}
		}
		if c.Fix != "" && c.Status != doctorOK {
			for i, line := range strings.Split(c.Fix, "\n") {
				prefix := "      fix: "
				if i > 0 {
					prefix = "           "
				}
				fmt.Fprintf(w, "%s%s\n", prefix, line)
			}
		}
	}
}

// groupedChecks puts all global checks first and then groups each harness's
// checks together in order of first appearance, preserving relative order
// within each section without mutating the underlying report.
func groupedChecks(checks []doctorCheck) []doctorCheck {
	if len(checks) == 0 {
		return nil
	}
	var out []doctorCheck
	var order []string
	byHarness := make(map[string][]doctorCheck)
	for _, c := range checks {
		if c.Harness == "" {
			out = append(out, c)
			continue
		}
		if _, seen := byHarness[c.Harness]; !seen {
			order = append(order, c.Harness)
		}
		byHarness[c.Harness] = append(byHarness[c.Harness], c)
	}
	for _, h := range order {
		out = append(out, byHarness[h]...)
	}
	return out
}

// visibleChecks is every check, or with quiet only the failed and warning ones.
func (r *doctorReport) visibleChecks(quiet bool) []doctorCheck {
	if !quiet {
		return r.Checks
	}
	var out []doctorCheck
	for _, c := range r.Checks {
		if c.Status != doctorOK {
			out = append(out, c)
		}
	}
	return out
}

// fit wraps text onto lines that fit after lead: home-relative first, then
// broken at spaces. Nothing is cut; continuation lines align under the first.
func (r *doctorReport) fit(text, lead string) []string {
	width := r.width
	if width <= 0 {
		width = defaultTextWidth
	}
	avail := max(width-utf8.RuneCountInString(lead), minFitWidth)
	return wrapWords(r.tidy(text), avail)
}

// wrapWords breaks s at spaces into lines of at most avail runes. A word is
// never cut: one longer than avail (a path, a command) stays whole on its line
// and the terminal wraps it.
func wrapWords(s string, avail int) []string {
	var lines []string
	cur := ""
	for _, w := range strings.Fields(s) {
		switch {
		case cur == "":
			cur = w
		case utf8.RuneCountInString(cur)+1+utf8.RuneCountInString(w) <= avail:
			cur += " " + w
		default:
			lines = append(lines, cur)
			cur = w
		}
	}
	return append(lines, cur)
}

// tidy writes the home directory as ~ wherever a path begins with it.
func (r *doctorReport) tidy(s string) string {
	if r.home == "" || r.home == "/" {
		return s
	}
	return strings.ReplaceAll(s, r.home+"/", "~/")
}

// terminalWidth is the column count of w when it is a terminal, else the width
// the console says it will show the text at, else the default.
func terminalWidth(w io.Writer) int {
	if f, ok := w.(*os.File); ok {
		if c := ttyColumns(f); c > 0 {
			return c
		}
	}
	if c, err := strconv.Atoi(os.Getenv(command.ColumnsEnv)); err == nil && c >= minFitWidth {
		return c
	}
	return defaultTextWidth
}
