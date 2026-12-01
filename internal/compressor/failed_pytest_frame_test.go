// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// A real run of 12 failures (tracebacks, chained frames, dict and string
// diffs, captured stdout, a testpaths header): every failing test, every
// error message and every file:line stay; the rulers, pytest's flag hints and the session header go; the short summary stays (the node ids).
// repeats the failures, pytest's flag hints and the session header go.
func TestCompressFailedPytestManyFailures(t *testing.T) {
	in := readFixture(t, "pytest_fail_many.txt")
	r := compressor.CompressFailed(in, compressor.FormatPytest)
	if !r.Applied {
		t.Fatalf("not compacted: reason=%q", r.Reason)
	}
	out := string(r.Output)
	if first, _, _ := strings.Cut(out, "\n"); first != "Pytest: 12 failed, 10 passed" {
		t.Fatalf("lead = %q", first)
	}
	assertContains(t, r.Output, []string{
		"_ test_total_with_tax _", "_ test_add_zero_quantity _", "_ test_coupon_unknown _",
		"_ test_line_price[4-2.50] _", "_ test_items_snapshot _", "_ test_normalize_lowercases_local _",
		"_ test_normalize_rejects_missing_at _", "_ test_parse_profile_roles _", "_ test_parse_profile_bad_age _",
		"_ test_load_user_missing _", "_ test_names_list _", "_ test_printing_debug _",
		"E       AssertionError: assert Decimal('3.24') == Decimal('3.25')",
		"E           ValueError: quantity must be positive, got 0",
		"E       KeyError: 'SAVE30'",
		"E         {'pear': (2, Decimal('0.75'))} != {'pear': (2, Decimal('0.80'))}",
		"E         - ana@example.com", "E         + Ana@example.com",
		"E         Actual message: 'not enough values to unpack (expected 2, got 1)'",
		"E       ValueError: invalid literal for int() with base 10: 'thirty'",
		"E       TypeError: 'NoneType' object is not subscriptable",
		"E         At index 3 diff: 'd' != 'e'",
		"E       assert 2 == 3",
		"tests/test_cart.py:20", "tests/test_cart.py:25", "shop/cart.py:10", "tests/test_cart.py:30",
		"shop/cart.py:22", "tests/test_cart.py:41", "tests/test_cart.py:45", "tests/test_users.py:10",
		"tests/test_users.py:14", "tests/test_users.py:20", "tests/test_users.py:24", "shop/users.py:9",
		"tests/test_users.py:28", "shop/users.py:16: in load_user", "shop/users.py:8", "tests/test_users.py:38",
		"tests/test_users.py:43: AssertionError",
		"-- Captured stdout call --", "loading fixtures for user 7",
		"=========================== short test summary info ============================",
		"FAILED tests/test_cart.py::test_total_with_tax - AssertionError: assert Decim...",
		"FAILED tests/test_users.py::test_names_list - AssertionError: assert ['a', 'b...",
		"FAILED tests/test_users.py::test_printing_debug - assert 2 == 3",
	})
	for _, gone := range []string{
		"testpaths:", "_ _ _", "Use -v to get more diff",
		"use -vv to show", "where Decimal('3.25') = Decimal('3.25')", "    def ",
	} {
		if strings.Contains(out, gone) {
			t.Errorf("kept %q in:\n%s", gone, out)
		}
	}
	if len(r.Output) > 3818 {
		t.Errorf("output grew: %d bytes, want at most 3818", len(r.Output))
	}
}

// Each rule of a failure block, on one test: the lines that carry nothing are
// cut, the ones that carry a fact stay.
func TestCompressFailedPytestFrameLines(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"blank E line and flag hints go",
			">       assert a == b\nE       AssertionError: assert [1] == [2]\nE         \nE         At index 0 diff: 1 != 2\nE         Use -v to get more diff\nE         Use -vv to get more diff\n\ntests/t.py:3: AssertionError\n",
			"> assert a == b\nE       AssertionError: assert [1] == [2]\nE         At index 0 diff: 1 != 2\ntests/t.py:3\n"},
		{"omitting count stays without its hint",
			">       assert a == b\nE       AssertionError: assert {...} == {...}\nE         Omitting 2 identical items, use -vv to show\n\ntests/t.py:3: AssertionError\n",
			"> assert a == b\nE       AssertionError: assert {...} == {...}\nE         Omitting 2 identical items\ntests/t.py:3\n"},
		{"where with the same text on both sides goes",
			">       assert f() == D('1')\nE       assert D('2') == D('1')\nE        +  where D('2') = f()\nE        +  and   D('1') = D('1')\n\ntests/t.py:3: AssertionError\n",
			"> assert f() == D('1')\nE       assert D('2') == D('1')\nE        +  where D('2') = f()\ntests/t.py:3: AssertionError\n"},
		{"same-text where explained further stays",
			">       assert x == 1\nE       assert 2 == 1\nE        +  where 2 = 2\nE        +    where 2 = g()\n\ntests/t.py:3: AssertionError\n",
			"> assert x == 1\nE       assert 2 == 1\nE        +  where 2 = 2\nE        +    where 2 = g()\ntests/t.py:3: AssertionError\n"},
		{"type the E line does not name stays on the location",
			">       raise Boom()\nE       pkg.errors.Boom: no\n\ntests/t.py:3: Boom\n",
			"> raise Boom()\nE       pkg.errors.Boom: no\ntests/t.py:3: Boom\n"},
		{"chained exception keeps both errors and every location",
			">       return int(s)\nE       ValueError: bad\n\ntests/t.py:3: ValueError\n\nDuring handling of the above exception, another exception occurred:\n\n>       parse('x')\n\ntests/t.py:9: \n_ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ \n\n>       raise RuntimeError('wrap')\nE       RuntimeError: wrap\n\nsrc/p.py:5: RuntimeError\n",
			"E       ValueError: bad\ntests/t.py:3\ntests/t.py:9\n> raise RuntimeError('wrap')\nE       RuntimeError: wrap\nsrc/p.py:5\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := pySession + "tests/t.py F\n\n" + pyRule + pyHeader + "\n" + c.body + "=== 1 failed in 0.01s ===\n"
			r := compressor.CompressFailed([]byte(in), compressor.FormatPytest)
			if !r.Applied {
				t.Fatalf("not compacted: reason=%q", r.Reason)
			}
			if want := "Pytest: 1 failed\n" + pyKeptHeader + c.want; string(r.Output) != want {
				t.Fatalf("output differs\n got: %q\nwant: %q", r.Output, want)
			}
		})
	}
}

// pytest prints the testpaths ini value in its session header; a clean run
// with it still compacts, a value outside the path set keeps the run raw.
func TestCompressPytestTestpathsHeader(t *testing.T) {
	header := "============================= test session starts ==============================\nplatform linux -- Python 3.12.1, pytest-8.3.2, pluggy-1.5.0\nrootdir: /work/app\nconfigfile: pytest.ini\n"
	summary := "collected 3 items\n\ntests/test_a.py ...                                                      [100%]\n\n============================== 3 passed in 0.01s ===============================\n"
	cases := []struct {
		name, line string
		applied    bool
	}{
		{"one path", "testpaths: tests\n", true},
		{"two paths", "testpaths: tests, integration/api\n", true},
		{"value with a space", "testpaths: my tests\n", false},
		{"FAILED text", "testpaths: FAILED tests/x.py::t - boom\n", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := compressor.Compress([]byte(header+c.line+summary), compressor.ModeSafe)
			if r.Applied != c.applied {
				t.Fatalf("applied=%v, want %v (reason=%q)", r.Applied, c.applied, r.Reason)
			}
		})
	}
}
