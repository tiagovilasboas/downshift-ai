// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Composer (PHP) install/update output compressor. It drops the per-package
// lock, download and extract rows, the progress bars and the fixed progress
// lines, and keeps every other line as printed.

var (
	// Detection: the lines only an install or update transcript prints.
	reComposerPackageOps = lazyre.New(`Package operations: (\d+) installs?, (\d+) updates?, (\d+) removals?`)
	reComposerNothingTo  = lazyre.New(`(?m)^Nothing to install,? (?:update|modify)`)
	reComposerLockFresh  = lazyre.New(`(?m)^Installing dependencies from lock file`)
	reComposerGenerating = lazyre.New(`(?m)^Generating (?:optimized )?autoload files`)

	// reComposerPackageRow is one package's lock, download or extract row.
	// An upgrade, a downgrade, a removal or an install from source stays.
	reComposerPackageRow = lazyre.New(`^  - (Locking|Downloading|Installing) [\w.-]+/[\w.-]+ \([^)]+\)(: Extracting archive)?$`)
	// reComposerProgress is a download or install progress bar.
	reComposerProgress = lazyre.New(`^ *\d+/\d+ \[[=>-]+\] +\d+%$`)
	// reComposerNoise is the fixed progress and funding advice.
	reComposerNoise = lazyre.New("^(?:Loading composer repositories with package information|Updating dependencies|Writing lock file|" +
		"Verifying lock file contents can be installed on current platform\\.|Generating (?:optimized )?autoload files|" +
		"\\d+ packages? you are using (?:is|are) looking for funding\\.|Use the `composer fund` command to find out more!)$")
)

// isComposer detects composer install/update output.
func isComposer(input []byte) bool {
	if len(input) > MaxProcessableBytes || !utf8.Valid(input) {
		return false
	}
	return reComposerPackageOps.Match(input) ||
		reComposerLockFresh.Match(input) ||
		reComposerNothingTo.Match(input) ||
		reComposerGenerating.Match(input)
}

// compressComposer drops each package's Locking, Downloading and Installing
// row, the progress bars and the fixed progress lines. The operation summaries
// ("Lock file operations", "Package operations", "Nothing to install"), every
// warning, script line, upgrade, removal and any line it does not know stay as
// printed. When package rows were dropped, one count line closes the output.
func compressComposer(input []byte) ([]byte, bool, string) {
	if len(input) > MaxProcessableBytes || !utf8.Valid(input) {
		return input, false, "composer_too_large_or_invalid"
	}
	var out strings.Builder
	counts := map[string]int{}
	for _, line := range commandLines(input) {
		if reComposerProgress.MatchString(line) || reComposerNoise.MatchString(line) {
			continue
		}
		if m := reComposerPackageRow.FindStringSubmatch(line); m != nil {
			counts[m[1]]++
			continue
		}
		out.WriteString(line + "\n")
	}
	var parts []string
	for _, k := range []struct{ row, verb string }{{"Locking", "locked"}, {"Downloading", "downloaded"}, {"Installing", "installed"}} {
		if n := counts[k.row]; n > 0 {
			parts = append(parts, itoa(n)+" "+k.verb)
		}
	}
	if len(parts) > 0 {
		out.WriteString("composer: " + strings.Join(parts, ", ") + "\n")
	}
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, "composer_package_rows_counted"
}

// truncateLine truncates a line to maxLen, adding "..." if truncated
func truncateLine(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// atoi converts string to int, returns 0 on error
func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n
}

// FormatComposer constant
const FormatComposer Format = "composer"
