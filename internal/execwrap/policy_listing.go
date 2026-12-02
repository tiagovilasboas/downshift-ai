// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// ════════════════════════════════════════════════════════════════════════════
// DOMAIN: Filesystem listing and search — ls, find, grep (read-only); file
// reads are in policy_read.go
// ════════════════════════════════════════════════════════════════════════════

// Listing and search families. A form is compacted only when its output is a
// plain list of names (ls, find) or of match rows (grep). Any other form is
// not a family here: it is refused and never runs through compact.
const (
	FamilyLs   Family = "ls"
	FamilyFind Family = "find"
	// FamilyTarList is `tar tf ARCHIVE`: one path per line, as find prints.
	FamilyTarList Family = "tar-list"
	FamilyGrep    Family = "grep"
	FamilyTree    Family = "tree"
)

// lsFlags are the ls options that keep the output a list of names: the long
// form (l), one name per line (1), type indicator (F), a slash on directories
// (p), which entries appear and in what order (a, A, r, t, S), and recursion
// (R), whose "dir:" blocks have their own form (compressor.FormatLsRecursive).
// Human sizes (h) are accepted only alongside -l. Blocks (s), columns (C, x),
// colour and every long option are refused.
const lsFlags = "aAl1prtSFhR"

// findRefused are the find primaries that write a file or run a program: the
// owner's list. -ls, -printf, -print0 and -X change the output from a list of
// paths, so they are refused too.
var findRefused = map[string]bool{
	"-exec": true, "-execdir": true, "-ok": true, "-okdir": true, "-delete": true,
	"-fprint": true, "-fprint0": true, "-fprintf": true, "-fls": true,
	"-ls": true, "-printf": true, "-print0": true, "-X": true,
}

// listingFamily names the ls, find, grep or file-read family of argv when its
// form is one the compactor reads, and FamilyNone otherwise.
func listingFamily(argv []string) Family {
	switch argv[0] {
	case "ls":
		if lsPlainForm(argv[1:]) {
			return FamilyLs
		}
	case "find":
		if findPlainForm(argv[1:]) {
			return FamilyFind
		}
	case "grep":
		if grepPlainForm(argv[1:]) {
			return FamilyGrep
		}
	case "tar":
		if tarListForm(argv[1:]) {
			return FamilyTarList
		}
	case "tree":
		if treePlainForm(argv[1:]) {
			return FamilyTree
		}
	case "cat", "head", "tail", "sed", "wc", "jq":
		return readFamily(argv)
	}
	return ripgrepFamily(argv)
}

// lsPlainForm accepts the flags in lsFlags and at most one operand. Two or more
// operands print a "name:" header before each directory, which is not a list,
// unless -R is set: its form reads those headers.
func lsPlainForm(args []string) bool {
	operands := 0
	hasLong, hasHuman := false, false
	for _, a := range args {
		switch {
		case a == "-" || strings.HasPrefix(a, "--"):
			return false
		case strings.HasPrefix(a, "-"):
			flags := a[1:]
			if !onlyFlags(flags, lsFlags) {
				return false
			}
			hasLong = hasLong || strings.ContainsRune(flags, 'l')
			hasHuman = hasHuman || strings.ContainsRune(flags, 'h')
		default:
			operands++
		}
	}
	return (operands <= 1 || lsRecursive(args)) && (!hasHuman || hasLong)
}

// lsRecursive reports whether an ls argv carries -R in a short-flag cluster.
func lsRecursive(args []string) bool {
	for _, a := range args {
		if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.ContainsRune(a, 'R') {
			return true
		}
	}
	return false
}

// findPlainForm accepts any find expression that carries none of the refused
// primaries. An unknown primary makes find fail, and a failed run stays raw.
func findPlainForm(args []string) bool {
	for _, a := range args {
		if findRefused[a] {
			return false
		}
	}
	return true
}

// tarListForm accepts `tar tf ARCHIVE` and `tar -tzf ARCHIVE`: one bundle of
// t, f and a decompression letter (z, j, J), then the archive alone. v (a long
// listing), x/c (extract, create) and any other option leave it raw.
func tarListForm(args []string) bool {
	if len(args) != 2 || !plainWord(args[1]) {
		return false
	}
	letters := strings.TrimPrefix(args[0], "-")
	if !strings.HasSuffix(letters, "f") || !strings.Contains(letters, "t") {
		return false
	}
	for _, r := range letters {
		if !strings.ContainsRune("tfzjJ", r) {
			return false
		}
	}
	return strings.Count(letters, "t") == 1 && strings.Count(letters, "f") == 1
}
