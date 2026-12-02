// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatBundleInstall is what `bundle install` prints: the metadata fetch,
// one "Fetching"/"Installing" pair per gem it downloads, one "Using" row per
// gem already present, then "Bundle complete!". It is command-directed.
const FormatBundleInstall Format = "bundle_install"

var (
	// reBundleGemRow is one gem's progress row: name, version, and the
	// optional notes Bundler adds ("(with native extensions)", "(was 1.2)",
	// a platform). A gem from a git or path source ("Using x 1.0 from ...")
	// does not match and stays.
	reBundleGemRow = lazyre.New(`^(Fetching|Installing|Using) [\w.-]+ \d[\w.-]*(?: \([^)]*\))*$`)
	// reBundleNoise is the resolution progress and the closing advice.
	reBundleNoise = lazyre.New("^(?:Fetching gem metadata from \\S+\\.*|Fetching source index from \\S+|Resolving dependencies\\.*|" +
		"Use `bundle info \\[gemname\\]` to see where a bundled gem is installed\\.)$")
)

// compressBundleInstall drops each gem's Fetching, Installing and Using row
// and the resolution progress, and closes with one count line. "Bundle
// complete!", a post-install message, a warning and any line it does not
// know stay as printed. Output with no gem row stays raw.
func compressBundleInstall(input []byte) ([]byte, bool, string) {
	var out strings.Builder
	installed, using := 0, 0
	for _, line := range commandLines(input) {
		if reBundleNoise.MatchString(line) {
			continue
		}
		m := reBundleGemRow.FindStringSubmatch(line)
		switch {
		case m == nil:
			out.WriteString(line + "\n")
		case m[1] == "Installing":
			installed++
		case m[1] == "Using":
			using++
		}
	}
	if installed+using == 0 {
		return input, false, "no_compression_gain"
	}
	fmt.Fprintf(&out, "bundle: %d installed, %d already present\n", installed, using)
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, "bundle_install_gem_rows_counted"
}
