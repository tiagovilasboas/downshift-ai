// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"strings"
)

// GoBuildLosslessReason is the Result.Reason of a failed go build rewritten
// without its "# package" markers and module download status. Every compiler
// line is kept byte for byte and each path already names its package
// directory, so the wrapper prints it with no marker.
const GoBuildLosslessReason = "go_build_lossless_rewrite"

// plainFailedGoBuildText accepts a failed go build transcript as written: no
// colour, CRLF or missing final newline, and at least one compiler error.
func plainFailedGoBuildText(input []byte) ([]byte, bool) {
	if input[len(input)-1] != '\n' || bytes.ContainsAny(input, "\r\x1b") {
		return nil, false
	}
	return input, isGoBuild(input)
}

// compactFailedGoBuild drops the "# package" markers and "go: downloading"
// status of a failed go build and keeps every compiler error, and the
// tab-indented lines that continue one (have/want), verbatim. Any other line
// (a linker message, a panic, "too many errors") keeps the run raw.
func compactFailedGoBuild(text string) (string, string) {
	var b strings.Builder
	errors, afterError := 0, false
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		switch {
		case reGoBuildPackage.MatchString(line) || reGoBuildDownloading.MatchString(line):
			afterError = false
			continue
		case reGoBuildError.MatchString(line):
			errors++
			afterError = true
		case afterError && strings.HasPrefix(line, "\t"):
		default:
			return "", "go_build_unrecognized_line"
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	if errors == 0 {
		return "", "go_build_no_errors_grouped"
	}
	if len(text)-b.Len() < goLosslessMinGain {
		return "", noGainReasonText
	}
	return b.String(), ""
}
