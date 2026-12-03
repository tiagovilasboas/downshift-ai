// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

// A failed pytest run prints the stored digest once CCR keeps the raw output;
// with no store, or on an anti-loop rerun, the failed-run rewrite prints whole.
func TestCompactHeld_PytestFailedDigest(t *testing.T) {
	raw := []byte("============================= test session starts ==============================\n" +
		"collected 41 items\n\n" +
		"tests/test_a.py ........................................                 [ 97%]\n" +
		"tests/test_zz_broken.py F                                                [100%]\n\n" +
		"=================================== FAILURES ===================================\n" +
		"______________________________ test_scale_breaks _______________________________\n\n" +
		"    def test_scale_breaks():\n        total = 42\n>       assert total == 43\nE       assert 42 == 43\n\n" +
		"tests/test_zz_broken.py:6: AssertionError\n" +
		"=========================== short test summary info ============================\n" +
		"FAILED tests/test_zz_broken.py::test_scale_breaks - assert 42 == 43\n" +
		"========================= 1 failed, 40 passed in 0.03s =========================\n")
	argv := []string{"pytest"}
	var stored []byte
	keep := func(d []byte) (string, bool) { stored = d; return "abc123", true }

	h := compactHeld(argv, raw, FamilyPytest, 1, false, keep, nil, false, balanceConfig{})
	out := string(h.out)
	if string(stored) != string(raw) || strings.Contains(out, "> assert") || strings.Contains(out, "_ test_scale_breaks _") ||
		!strings.Contains(out, "FAILED tests/test_zz_broken.py::test_scale_breaks - assert 42 == 43\n") || !strings.Contains(out, "tests/test_zz_broken.py:6: AssertionError\n") || !strings.Contains(out, "E       assert 42 == 43\n") ||
		!strings.Contains(out, "downshift retrieve abc123]") {
		t.Fatalf("ccr on:\n%s", out)
	}

	for name, h := range map[string]held{
		"ccr off":   compactHeld(argv, raw, FamilyPytest, 1, false, nil, nil, false, balanceConfig{}),
		"anti-loop": compactHeld(argv, raw, FamilyPytest, 1, false, keep, nil, false, balanceConfig{bypassFail: true}),
	} {
		if !strings.Contains(string(h.out), "> assert total == 43") || !strings.Contains(string(h.out), "FAILED tests/test_zz_broken.py::test_scale_breaks - assert 42 == 43") {
			t.Errorf("%s: failed-run rewrite not whole:\n%s", name, h.out)
		}
	}
}
