// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"strings"
)

// scanObjectOperands inspects argv for `git show REV:PATH` operands, returning
// the first object's file path and the count of object operands. Every operand
// must name an object: one that also shows a commit prints a patch. A pathspec
// after "--" and the `:/text` and `:(magic)` forms name no file.
func scanObjectOperands(family Family, argv []string) (string, int) {
	if family != FamilyGitShow {
		return "", 0
	}
	seen, firstPath, count := false, "", 0
	for _, a := range argv {
		switch {
		case a == "--":
			return "", 0
		case !seen:
			seen = a == "show"
		case strings.HasPrefix(a, "-"):
		default:
			i := strings.IndexByte(a, ':')
			if i < 0 || i == len(a)-1 || (i == 0 && strings.ContainsRune("/(!^", rune(a[1]))) {
				return "", 0
			}
			path := a[i+1:]
			if i == 0 && len(path) >= 2 && path[0] >= '0' && path[0] <= '3' && path[1] == ':' {
				path = path[2:]
			}
			if path == "" {
				return "", 0
			}
			if count == 0 {
				firstPath = path
			}
			count++
		}
	}
	return firstPath, count
}

// showsObject reports whether argv is a `git show REV:PATH`: it prints one
// stored file (or a tree's names), not a commit and its patch. The diff cut
// finds no hunk in it and keeps every line, so it is cut as a file read.
func showsObject(family Family, argv []string) bool {
	_, count := scanObjectOperands(family, argv)
	return count > 0
}

// objectPath extracts the file path from a single-object `git show REV:PATH`
// command. Multi-object commands still satisfy showsObject (so balanced cuts
// avoid diff rules), while returning false here so FormatFileRead only outlines
// a single file.
func objectPath(family Family, argv []string) (string, bool) {
	path, count := scanObjectOperands(family, argv)
	return path, count == 1
}

// displayCommand is argv as one shell line, each word quoted when it needs it.
func displayCommand(argv []string) string {
	words := make([]string, len(argv))
	for i, w := range argv {
		words[i] = displayWord(w)
	}
	return strings.Join(words, " ")
}

// ShowsObject reports whether argv of family prints stored files
// (`git show REV:PATH`), for callers outside this package.
func ShowsObject(family Family, argv []string) bool { return showsObject(family, argv) }

// gitShowFeedsPipe reports whether a wrapped git show would hand its reader a
// view instead of the text it asked for: a filter (grep, wc, sort) counts and
// matches the printed lines, and a stored file is outlined, so even head and
// tail would slice the outline. Any ":" in the command is read as REV:PATH.
func gitShowFeedsPipe(d Decision, filter bool) bool {
	return d.Family == FamilyGitShow && (filter || strings.Contains(d.Argv, ":"))
}

// printsObject is showsObject for body, the text to cut. After a run, argv is
// only the last command of a chain (`git diff; git show REV:PATH`), so text that
// holds a patch keeps the diff cut.
func printsObject(family Family, argv []string, body []byte) bool {
	return showsObject(family, argv) && !bytes.HasPrefix(body, []byte("diff --git ")) && !bytes.Contains(body, []byte("\n@@ -"))
}
