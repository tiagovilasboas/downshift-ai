// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strconv"
	"strings"
)

// Budget of the cut of a grouped find listing: whole group lines up to
// findCutBudget bytes, each group showing at most findCutLine bytes of names.
// The raw listing is stored (CCR), so what the cut hides can be retrieved.
const (
	findCutBudget = 900
	findCutLine   = 200
)

// CutFindGroups cuts a grouped find listing (compressFindGrouped) to its
// first groups and states how many directories and paths it hid. "find: ..."
// diagnostics are always kept. It reports false when text is not a grouped
// listing or the cut would hide nothing; the caller must only use the result
// when the raw output is stored.
func CutFindGroups(text []byte) ([]byte, bool) {
	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
	if !isFindGrouped(lines) {
		return nil, false
	}
	var out, errs []string
	used, shownDirs, hiddenDirs, hiddenPaths := 0, 0, 0, 0
	for _, l := range lines {
		switch {
		case strings.HasPrefix(l, "find: "):
			errs = append(errs, l)
			continue
		case strings.HasPrefix(l, findRootMark):
			out = append(out, l)
			used += len(l) + 1
			continue
		}
		names := strings.Fields(l)
		n := len(names) - 1
		cut, kept := l, n
		if len(l) > findCutLine {
			cut, kept = cutNames(names, findCutLine)
		}
		if hiddenDirs > 0 || (used+len(cut)+1 > findCutBudget && shownDirs > 0) {
			hiddenDirs++
			hiddenPaths += n
			continue
		}
		out = append(out, cut)
		used += len(cut) + 1
		shownDirs++
		hiddenPaths += n - kept
	}
	if hiddenDirs == 0 && hiddenPaths == 0 {
		return nil, false
	}
	more := "+" + strconv.Itoa(hiddenPaths) + " more paths"
	if hiddenDirs > 0 {
		more = "+" + strconv.Itoa(hiddenDirs) + " more dirs, " + strconv.Itoa(hiddenPaths) + " more paths"
	}
	out = append(out, more)
	out = append(out, errs...)
	return []byte(strings.Join(out, "\n") + "\n"), true
}

// CutFindRaw groups the plain paths of a raw find listing by directory and
// cuts the groups like CutFindGroups. It serves a listing whose lossless view
// is the indented tree, which a group cut cannot read. The same caller rule
// holds: use the result only when the raw output is stored.
func CutFindRaw(raw []byte) ([]byte, bool) {
	grouped, ok := compressFindGrouped(raw)
	if !ok {
		return nil, false
	}
	return CutFindGroups(grouped)
}

// cutNames joins names[0] (the directory) and as many following names as fit
// in max bytes, then " +K" for the K it left out. It returns the line and how
// many names it kept.
func cutNames(names []string, max int) (string, int) {
	line := names[0]
	kept := 0
	for _, n := range names[1:] {
		if len(line)+1+len(n) > max && kept > 0 {
			break
		}
		line += " " + n
		kept++
	}
	if left := len(names) - 1 - kept; left > 0 {
		line += " +" + strconv.Itoa(left)
	}
	return line, kept
}

// isFindGrouped reports whether lines have the shape compressFindGrouped
// prints: an optional root header, then groups whose first word ends in "/",
// then optional "find: " diagnostics.
func isFindGrouped(lines []string) bool {
	groups := 0
	for i, l := range lines {
		switch {
		case strings.HasPrefix(l, "find: "):
		case i == 0 && strings.HasPrefix(l, findRootMark):
		default:
			first, _, _ := strings.Cut(l, " ")
			if !strings.HasSuffix(first, "/") {
				return false
			}
			groups++
		}
	}
	return groups > 0
}
