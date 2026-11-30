// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// cargo clippy output: see cargo_diagnostics.go for what is kept and cut.
var (
	// "  --> src/main.rs:4:9"
	reClippyLocation = lazyre.New(`(?m)^\s*-->\s+(\S+?):(\d+):(\d+)\s*$`)
	// "warning: `crate` (bin "crate") generated 2 warnings" / "could not compile"
	reClippyGenerated = lazyre.New(`(?m)^(?:error|warning):\s+.*\bgenerated\s+\d+\s+(?:warnings?|errors?)\b|^error: could not compile\b`)
)

func isCargoClippy(input []byte) bool {
	if reCargoTestHeader.Match(input) || bytes.Contains(input, []byte("test result:")) {
		return false
	}
	return reClippyGenerated.Match(input) && reClippyLocation.Match(input)
}

// compressCargoClippy condenses clippy output like cargo build: see
// compressCargoDiagnostics.
func compressCargoClippy(input []byte) ([]byte, bool, string) {
	return compressCargoDiagnostics(input, "cargo_clippy")
}
