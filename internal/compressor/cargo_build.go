// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// cargo build output: see cargo_diagnostics.go for what is kept and cut.
var (
	// A rustc diagnostic header anywhere in the input.
	reCargoBuildHeaderM = lazyre.New(`(?m)^(?:error|warning)(?:\[[A-Za-z0-9]+\])?:\s+`)
	// A "  --> src/main.rs:4:9" location line.
	reCargoBuildLocationM = lazyre.New(`(?m)^\s*-->\s+\S+?:\d+:\d+\s*$`)
)

// isCargoBuild returns true when the output carries at least one rustc
// diagnostic header and its location line AND a cargo build marker (a
// "Compiling/Checking" progress line or an "aborting due to"/"could not
// compile" roll-up): the fingerprint of a cargo build invocation. A cargo test
// transcript (a "running N tests" header or a "test result:" line) is excluded,
// as is a bare "error[E...]: ... --> file:line" fragment with no build marker,
// which stays with cargo test (checked after this detector).
var reCargoBuildMarker = lazyre.New(`(?m)^\s*(?:Compiling|Checking|Finished)\s+\S|^error:\s+(?:aborting due to|could not compile)\b`)

func isCargoBuild(input []byte) bool {
	if reCargoTestHeader.Match(input) || bytes.Contains(input, []byte("test result:")) {
		return false
	}
	return reCargoBuildHeaderM.Match(input) &&
		reCargoBuildLocationM.Match(input) &&
		reCargoBuildMarker.Match(input)
}

// compressCargoBuild condenses cargo build and check output: see
// compressCargoDiagnostics. A build that failed goes through CompressFailed
// instead (cargo_build_failed.go).
func compressCargoBuild(input []byte) ([]byte, bool, string) {
	return compressCargoDiagnostics(input, "cargo_build")
}
