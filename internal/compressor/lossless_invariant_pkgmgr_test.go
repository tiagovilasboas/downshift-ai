// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	reComposerRowCheck   = regexp.MustCompile(`^  - (Locking|Downloading|Installing) \S+/\S+ \([^)]+\)(: Extracting archive)?$`)
	reComposerBarCheck   = regexp.MustCompile(`^ *\d+/\d+ \[[=>-]+\] +\d+%$`)
	reComposerFixedCheck = regexp.MustCompile("^(Loading composer repositories with package information|Updating dependencies|Writing lock file|" +
		"Verifying lock file contents can be installed on current platform\\.|Generating (optimized )?autoload files|" +
		"\\d+ packages? you are using (is|are) looking for funding\\.|Use the `composer fund` command to find out more!)$")
	reBundleRowCheck   = regexp.MustCompile(`^(Fetching|Installing|Using) \S+ \d\S*( \([^)]*\))*$`)
	reBundleFixedCheck = regexp.MustCompile("^(Fetching gem metadata from \\S+|Fetching source index from \\S+|Resolving dependencies\\.*|" +
		"Use `bundle info \\[gemname\\]` to see where a bundled gem is installed\\.)$")
)

// keptLinesInvariant compares the output with every input line that drop
// does not claim, in order, and the closing line last returns from the
// counts of the dropped rows ("" for none).
func keptLinesInvariant(in, out []byte, drop func(string) string, last func(map[string]int) string) []string {
	var want []string
	counts := map[string]int{}
	for _, l := range strings.Split(strings.TrimSuffix(string(in), "\n"), "\n") {
		if kind := drop(l); kind != "" {
			counts[kind]++
			continue
		}
		want = append(want, l)
	}
	if l := last(counts); l != "" {
		want = append(want, l)
	}
	if got := strings.TrimSuffix(string(out), "\n"); got != strings.Join(want, "\n") {
		return []string{"a kept line or the count line changed"}
	}
	return nil
}

// composerInvariant: every line but the package rows, progress bars and fixed
// progress lines comes back in order, and the count line counts the rows.
func composerInvariant(in, out []byte) []string {
	drop := func(l string) string {
		if m := reComposerRowCheck.FindStringSubmatch(l); m != nil {
			return m[1]
		}
		if reComposerBarCheck.MatchString(l) || reComposerFixedCheck.MatchString(l) {
			return "noise"
		}
		return ""
	}
	last := func(c map[string]int) string {
		var parts []string
		for _, k := range [][2]string{{"Locking", "locked"}, {"Downloading", "downloaded"}, {"Installing", "installed"}} {
			if c[k[0]] > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", c[k[0]], k[1]))
			}
		}
		if len(parts) == 0 {
			return ""
		}
		return "composer: " + strings.Join(parts, ", ")
	}
	return keptLinesInvariant(in, out, drop, last)
}

// bundleInstallInvariant: every line but the gem rows and the resolution
// progress comes back in order, and the count line counts the gems.
func bundleInstallInvariant(in, out []byte) []string {
	drop := func(l string) string {
		if m := reBundleRowCheck.FindStringSubmatch(l); m != nil {
			return m[1]
		}
		if reBundleFixedCheck.MatchString(l) {
			return "noise"
		}
		return ""
	}
	last := func(c map[string]int) string {
		return fmt.Sprintf("bundle: %d installed, %d already present", c["Installing"], c["Using"])
	}
	return keptLinesInvariant(in, out, drop, last)
}

// boxChars are the borders pnpm draws around its tables.
var boxChars = strings.NewReplacer("┌", " ", "┐", " ", "└", " ", "┘", " ", "├", " ", "┤", " ", "┬", " ", "┴", " ", "┼", " ", "─", " ", "│", " ")

// pnpmOutdatedInvariant: only the borders leave, so the words of the table
// and of every other line read the same, in order (pnpm_outdated).
func pnpmOutdatedInvariant(in, out []byte) []string {
	if strings.Join(strings.Fields(boxChars.Replace(string(in))), " ") != strings.Join(strings.Fields(string(out)), " ") {
		return []string{"a package, a version or a line changed"}
	}
	return nil
}

// pnpmAuditInvariant: every line outside the boxes comes back in order, and
// every word of every advisory value (severity, title, package, ranges,
// paths, URL) is in the output at least as often as in the input (pnpm_audit).
func pnpmAuditInvariant(in, out []byte) []string {
	var plain []string
	words := map[string]int{}
	firstRow := false
	for _, l := range strings.Split(strings.TrimSuffix(string(in), "\n"), "\n") {
		switch {
		case strings.HasPrefix(l, "┌"):
			firstRow = true
		case strings.HasPrefix(l, "├"), strings.HasPrefix(l, "└"):
			firstRow = false
		case strings.HasPrefix(l, "│"):
			cells := strings.Split(l, "│")
			cells = cells[1 : len(cells)-1]
			if !firstRow {
				cells = cells[1:]
			}
			for _, w := range strings.Fields(strings.Join(cells, " ")) {
				words[strings.TrimRight(w, ":;")]++
			}
		default:
			plain = append(plain, l)
		}
	}
	var lost []string
	outLines := strings.Split(string(out), "\n")
	i := 0
	for _, p := range plain {
		for i < len(outLines) && outLines[i] != p {
			i++
		}
		if i == len(outLines) {
			lost = append(lost, p)
			i = 0
		}
	}
	got := map[string]int{}
	for _, w := range strings.Fields(string(out)) {
		// The rewrite ends the package with ":" and joins paths with ";".
		got[strings.TrimRight(w, ":;")]++
	}
	for w, n := range words {
		if got[w] < n {
			lost = append(lost, w)
		}
	}
	return lost
}
