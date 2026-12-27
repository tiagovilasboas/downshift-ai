// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// PrintsSessionNote reports whether command runs `downshift note` or `downshift
// capsule`, in any shell form. Their output can hold the session note, which
// lives in its own store with its own expiry: a second copy would outlive
// `downshift note --clear`. Loose on purpose: a false match only keeps an
// output whole and unstored.
func PrintsSessionNote(command string) bool {
	if !strings.Contains(command, "note") && !strings.Contains(command, "capsule") {
		return false
	}
	ours := false
	for _, w := range strings.FieldsFunc(command, func(r rune) bool { return strings.ContainsRune(" \t\n'\"`;&|()$<>", r) }) {
		switch {
		case programName(w) == "downshift":
			ours = true
		case ours && (w == "note" || w == "capsule"):
			return true
		}
	}
	return false
}
