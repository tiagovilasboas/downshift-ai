// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

const pyDigestOne = "============================= test session starts ==============================\n" +
	"collected 41 items\n\n" +
	"tests/test_a.py ........................................                 [ 97%]\n" +
	"tests/test_zz_broken.py F                                                [100%]\n\n" +
	"=================================== FAILURES ===================================\n" +
	"______________________________ test_scale_breaks _______________________________\n\n" +
	"    def test_scale_breaks():\n        total = 42\n>       assert total == 43\nE       assert 42 == 43\n\n" +
	"tests/test_zz_broken.py:6: AssertionError\n" +
	"=========================== short test summary info ============================\n" +
	"FAILED tests/test_zz_broken.py::test_scale_breaks - assert 42 == 43\n" +
	"========================= 1 failed, 40 passed in 0.03s =========================\n"

func TestStoredDigestPytestOneFailure(t *testing.T) {
	d, ok := compressor.StoredDigest([]byte(pyDigestOne), compressor.FormatPytest, "")
	if !ok {
		t.Fatal("no digest")
	}
	want := "Pytest: 1 failed, 40 passed\nE       assert 42 == 43\ntests/test_zz_broken.py:6: AssertionError\nFAILED tests/test_zz_broken.py::test_scale_breaks - assert 42 == 43\n"
	if string(d) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", d, want)
	}
}

func TestStoredDigestPytestKeepsWhatIsNotRepeated(t *testing.T) {
	in := strings.Replace(pyDigestOne, "tests/test_zz_broken.py:6: AssertionError", "tests/test_zz_broken.py:6: ValueError", 1)
	in = strings.Replace(in, "- assert 42 == 43", "- something else", 1)
	d, ok := compressor.StoredDigest([]byte(in), compressor.FormatPytest, "")
	if !ok {
		t.Fatal("no digest")
	}
	for _, want := range []string{"tests/test_zz_broken.py:6: ValueError\n", "FAILED tests/test_zz_broken.py::test_scale_breaks - something else\n", "E       assert 42 == 43\n"} {
		if !strings.Contains(string(d), want) {
			t.Errorf("digest lacks %q:\n%s", want, d)
		}
	}
}

func TestStoredDigestPytestManyFailuresKeepHeaders(t *testing.T) {
	in := readFixture(t, "pytest_fail_many.txt")
	d, ok := compressor.StoredDigest(in, compressor.FormatPytest, "")
	if !ok {
		t.Fatal("no digest")
	}
	full := compressor.CompressFailed(in, compressor.FormatPytest).Output
	if len(d) >= len(full) {
		t.Fatalf("digest %d bytes, failed-run rewrite %d", len(d), len(full))
	}
	for _, want := range []string{"_ test_total_with_tax _", "_ test_printing_debug _", "FAILED tests/test_users.py::test_printing_debug", "tests/test_users.py:43"} {
		if !strings.Contains(string(d), want) {
			t.Errorf("digest lacks %q", want)
		}
	}
	if strings.Contains(string(d), "\n> ") {
		t.Errorf("source line kept:\n%s", d)
	}
}

func TestStoredDigestPytestCleanRun(t *testing.T) {
	clean := "============================= test session starts ==============================\ncollected 3 items\n\ntests/test_a.py ...                                                      [100%]\n\n============================== 3 passed in 0.01s ===============================\n"
	if _, ok := compressor.StoredDigest([]byte(clean), compressor.FormatPytest, ""); ok {
		t.Fatal("clean run got a digest")
	}
}
