// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "strings"

// PytestLosslessReason is the Result.Reason of a clean pytest run reduced to
// its closing line: the session header and the progress dots are all it
// drops, and the closing line states every count. The wrapper prints such a
// result with no marker (IsLosslessReason).
const PytestLosslessReason = "pytest_lossless_rewrite"

// losslessPytest returns the closing line of a plain passing run (every line a
// known header, collection or progress shape, exactly one passing summary). A
// warning, a deselect count, a traceback or any other line fails the plain
// check, so that run keeps the marker path.
func losslessPytest(input []byte) ([]byte, bool) {
	if !isPlainPytestPass(input) {
		return nil, false
	}
	for _, line := range strings.Split(strings.TrimSuffix(string(input), "\n"), "\n") {
		if rePytestSummary.MatchString(line) {
			out := strings.Trim(line, "= ") + "\n"
			return []byte(out), len(out) < len(input)
		}
	}
	return nil, false
}
