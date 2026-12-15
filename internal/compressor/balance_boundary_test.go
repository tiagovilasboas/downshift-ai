// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

func TestBalanceFailureAcrossBoundaries(t *testing.T) {
	const head = "ERROR: mismatch\n"
	const assertion = "wanted two, got one\n"
	const location = "    math_test.go:17: got 9\n"
	const tail = "--- FAIL: TestSum\n"
	raw := []byte(head + assertion + strings.Repeat("working\n", 3000) + location + tail)
	for _, mode := range []string{"lines", "bytes"} {
		var got []byte
		var ok bool
		if mode == "lines" {
			got, ok = BalanceWith(BalanceLog, raw, BalanceLimits{LogHead: 1, LogTail: 1})
		} else {
			got, ok = balanceBytes(raw, len(head), len(tail), byteBudgetKeep)
		}
		if !ok || !strings.HasPrefix(string(got), head+assertion) || !strings.HasSuffix(string(got), location+tail) {
			t.Errorf("%s lost assertion or location at a cut boundary (applied=%v): %.180s", mode, ok, got)
		}
	}
}

func TestBalanceKeepsShortFailureTail(t *testing.T) {
	line := "ERROR " + strings.Repeat("x", 320) + " expected two"
	if got := balanceCut(line); got != line {
		t.Errorf("failure within head + tail budget lost its assertion: %q", got)
	}
}
