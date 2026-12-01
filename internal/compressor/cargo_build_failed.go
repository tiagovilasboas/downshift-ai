// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// A cargo build, check or clippy run that failed (exit 101). It reads like a
// clean one (cargo_diagnostics.go): progress and roll-ups go, warnings become
// a digest, and every error frame is kept as written, carets and source lines
// included. Unlike a clean run, a line the grammar does not know next to an
// error (a build script's output, an internal compiler error) does not keep
// the whole run raw: it is kept as written, in its place among the errors.

// reCargoErrorHeaderM is a rustc or cargo error line anywhere in the input.
var reCargoErrorHeaderM = lazyre.New(`(?m)^error(?:\[[A-Za-z0-9]+\])?: `)

// plainFailedCargoBuildText accepts the output only as cargo wrote it to a
// pipe: no colour or other escape, CRLF or missing final newline, and at least
// one error line.
func plainFailedCargoBuildText(input []byte) ([]byte, bool) {
	if input[len(input)-1] != '\n' || !validCargoText(string(input)) || !reCargoErrorHeaderM.Match(input) {
		return nil, false
	}
	return input, true
}

// compactFailedCargoDiagnostics returns the failed-run compactor of a cargo
// format; name prefixes the reason a run stays raw.
func compactFailedCargoDiagnostics(name string) func(string) (string, string) {
	return func(text string) (string, string) {
		lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
		d := condenseCargoDiagnostics(lines, true)
		if d.errN == 0 {
			return "", name + "_failed_run_no_error_frame"
		}
		return renderCargoDiagnostics(d, text), ""
	}
}
