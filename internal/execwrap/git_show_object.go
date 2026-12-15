// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"strings"
)

// showsObject reports whether argv is a `git show REV:PATH`: it prints one
// stored file (or a tree's names), not a commit and its patch. The diff cut
// finds no hunk in it and keeps every line, so it is cut as a file read. Every
// operand must name an object: one that also shows a commit prints a patch. A
// pathspec after "--" and the `:/text` and `:(magic)` forms name no file.
func showsObject(family Family, argv []string) bool {
	if family != FamilyGitShow {
		return false
	}
	seen, found := false, false // the show word, an object operand
	for _, a := range argv {
		switch {
		case a == "--":
			return false
		case !seen:
			seen = a == "show"
		case strings.HasPrefix(a, "-"):
		default:
			i := strings.IndexByte(a, ':')
			if i < 0 || i == len(a)-1 || (i == 0 && strings.ContainsRune("/(!^", rune(a[1]))) {
				return false
			}
			found = true
		}
	}
	return found
}

// printsObject is showsObject for body, the text to cut. After a run, argv is
// only the last command of a chain (`git diff; git show REV:PATH`), so text that
// holds a patch keeps the diff cut.
func printsObject(family Family, argv []string, body []byte) bool {
	return showsObject(family, argv) && !bytes.HasPrefix(body, []byte("diff --git ")) && !bytes.Contains(body, []byte("\n@@ -"))
}
