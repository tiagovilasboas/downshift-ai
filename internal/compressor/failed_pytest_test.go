// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// Real-looking pytest runs (testdata/corpus): the default dot progress, -v with
// colour, -rA with a warnings summary, and --tb=no. Each leads with the closing
// summary, keeps every failure line, and cuts the session header, the progress
// and the passed tests.
func TestCompressFailedPytestCorpus(t *testing.T) {
	cases := []struct {
		file    string
		lead    string
		failure []string
		cut     []string
	}{
		{"pytest_fail.txt", "Pytest: 1 failed, 24 passed", []string{
			"tests/test_billing.py:42: AssertionError",
			"E       assert 100 == 110",
		}, []string{"test session starts", "platform ", "rootdir:", "collected 25 items", "tests/test_auth.py ."}},
		{"pytest_fail_verbose_colour.txt", "Pytest: 1 failed, 5 passed", []string{
			"E       assert 0 == 30",
			"tests/test_orders.py:21: AssertionError",
		}, []string{"test session starts", "PASSED", "rootdir:"}},
		{"pytest_fail_warnings_rA.txt", "Pytest: 1 failed, 11 passed, 1 warning", []string{
			"tests/test_cart.py::test_totals",
			"  /home/ci/shop/shop/tax.py:12: DeprecationWarning: round_half_even is deprecated",
			"-- Docs: https://docs.pytest.org/en/stable/how-to/capture-warnings.html",
			"tests/test_checkout.py:31",
		}, []string{"test session starts", "PASSED tests/", "rootdir:", "test_checkout.py:31: AssertionError"}},
		{"pytest_fail_tb_no.txt", "Pytest: 1 failed, 7 passed", []string{
			"FAILED tests/test_billing.py::test_charge - assert 100 == 110",
		}, []string{"test session starts", "rootdir:"}},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			in := readFixture(t, c.file)
			r := compressor.CompressFailed(in, compressor.FormatPytest)
			if !r.Applied || r.Format != compressor.FormatPytest || len(r.Output) >= len(in) {
				t.Fatalf("not compacted: applied=%v format=%s reason=%q %d -> %d", r.Applied, r.Format, r.Reason, len(in), len(r.Output))
			}
			out := string(r.Output)
			if first, _, _ := strings.Cut(out, "\n"); first != c.lead {
				t.Fatalf("lead = %q, want %q", first, c.lead)
			}
			assertContains(t, r.Output, c.failure)
			for _, gone := range c.cut {
				if strings.Contains(out, gone) {
					t.Errorf("kept noise %q in:\n%s", gone, out)
				}
			}
		})
	}
}

const (
	pyRule          = "=================================== FAILURES ===================================\n"
	pyHeader        = "____________________________ test_scale_breaks _____________________________\n"
	pyKeptHeader    = "_ test_scale_breaks _\n"
	pyBody          = "\n    def test_scale_breaks():\n        total = scale(6, 7)\n>       assert total == 43\nE       assert 42 == 43\n\ntests/test_zz_broken.py:6: AssertionError\n"
	pyKeptBody      = "> assert total == 43\nE       assert 42 == 43\ntests/test_zz_broken.py:6: AssertionError\n"
	pyBanner        = "============================= test session starts ==============================\nplatform darwin -- Python 3.14.0, pytest-9.2.0, pluggy-1.7.0\nrootdir: /work/proj\nconfigfile: pytest.ini\nplugins: anyio-4.0.0\n"
	pySession       = pyBanner + "collected 41 items\n\n"
	pySummaryLn     = "=========================== short test summary info ============================\n"
	pyKeptSummaryLn = "== short test summary info ==\n"
	pyFailedSum     = "FAILED tests/test_zz_broken.py::test_scale_breaks - assert 42 == 43\n"
	pyWarnings      = "=============================== warnings summary ===============================\ntests/test_a.py::test_one\n  /work/proj/a.py:1: DeprecationWarning: old\n\n-- Docs: https://docs.pytest.org/en/stable/how-to/capture-warnings.html\n"
	pyStopping      = "!!!!!!!!!!!!!!!!!!!!!!!!!! stopping after 1 failures !!!!!!!!!!!!!!!!!!!!!!!!!!!\n"
)

// The runs of the polyglot benchmark: default, -q, -v, -x, skips and xfails,
// and a warnings summary. Each is checked against its exact output.
func TestCompressFailedPytestForms(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"default", pySession + "tests/test_a.py ....................                                      [ 48%]\ntests/test_zz_broken.py F                                                [100%]\n\n" +
			pyRule + pyHeader + pyBody + pySummaryLn + pyFailedSum + "========================= 1 failed, 40 passed in 0.03s =========================\n",
			"Pytest: 1 failed, 40 passed\n" + pyKeptHeader + pyKeptBody + pyKeptSummaryLn + pyFailedSum},
		{"quiet", "....................                                                     [ 97%]\nF                                                                        [100%]\n" +
			pyRule + pyHeader + pyBody + pySummaryLn + pyFailedSum + "1 failed, 40 passed in 0.03s\n",
			"Pytest: 1 failed, 40 passed\n" + pyKeptHeader + pyKeptBody + pyKeptSummaryLn + pyFailedSum},
		{"verbose", pyBanner + "collecting ... collected 41 items\n\n" +
			"tests/test_a.py::test_add_00 PASSED                                      [  2%]\ntests/test_a.py::test_add_01 SKIPPED (no db)                             [  4%]\ntests/test_a.py::test_add_02 XFAIL (known)                               [  7%]\n" +
			"tests/test_zz_broken.py::test_scale_breaks FAILED                        [100%]\n\n" +
			pyRule + pyHeader + pyBody + pySummaryLn + pyFailedSum + "=== 1 failed, 38 passed, 1 skipped, 1 xfailed in 0.03s ===\n",
			"Pytest: 1 failed, 38 passed, 1 skipped, 1 xfailed\n" + pyKeptHeader + pyKeptBody + pyKeptSummaryLn + pyFailedSum},
		{"stop at first failure", pySession + "tests/test_a.py ....F                                                   [ 12%]\n\n" +
			pyRule + pyHeader + pyBody + pySummaryLn + pyFailedSum + pyStopping + "========================= 1 failed, 4 passed in 0.03s =========================\n",
			"Pytest: 1 failed, 4 passed\n" + pyKeptHeader + pyKeptBody + pyKeptSummaryLn + pyFailedSum},
		{"verbose keeps a FAILED line with no FAILURES header", pyBanner + "collecting ... collected 3 items\n\n" +
			"tests/test_a.py::test_one PASSED                                         [ 33%]\ntests/test_a.py::test_odd FAILED                                         [ 66%]\n\n" +
			pyRule + pyHeader + pyBody + pySummaryLn + pyFailedSum + "=== 1 failed, 1 passed in 0.03s ===\n",
			"Pytest: 1 failed, 1 passed\ntests/test_a.py::test_odd FAILED\n" + pyKeptHeader + pyKeptBody + pyKeptSummaryLn + pyFailedSum},
		{"skip and xfail summary", pySession + "tests/test_a.py ..sx.F                                                   [100%]\n\n" +
			pyRule + pyHeader + pyBody + pySummaryLn + "SKIPPED [1] tests/test_a.py:3: needs db\nXFAIL tests/test_a.py::test_known - known bug\n" + pyFailedSum + "=== 1 failed, 3 passed, 1 skipped, 1 xfailed in 0.03s ===\n",
			"Pytest: 1 failed, 3 passed, 1 skipped, 1 xfailed\n" + pyKeptHeader + pyKeptBody + pyKeptSummaryLn + "SKIPPED [1] tests/test_a.py:3: needs db\nXFAIL tests/test_a.py::test_known - known bug\n" + pyFailedSum},
		{"warnings summary", pySession + "tests/test_a.py ..F                                                   [100%]\n\n" +
			pyRule + pyHeader + pyBody + pyWarnings + pySummaryLn + pyFailedSum + "=== 1 failed, 2 passed, 1 warning in 0.03s ===\n",
			"Pytest: 1 failed, 2 passed, 1 warning\n" + pyKeptHeader + pyKeptBody + pyWarnings + pyKeptSummaryLn + pyFailedSum},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := compressor.CompressFailed([]byte(c.in), compressor.FormatPytest)
			if !r.Applied {
				t.Fatalf("not compacted: reason=%q", r.Reason)
			}
			if string(r.Output) != c.want {
				t.Fatalf("output differs\n got: %q\nwant: %q", r.Output, c.want)
			}
		})
	}
}

// A collection error, an INTERNALERROR and a line from a plugin stay raw: the
// grammar does not know them, so every line is kept. A run with no test too.
func TestCompressFailedPytestKeepsUnknownRunsRaw(t *testing.T) {
	collect := pyBanner + "collected 0 items / 1 error\n\n" +
		"==================================== ERRORS ====================================\n" +
		"_________________________ ERROR collecting tests/test_x.py _____________________\n" +
		"ImportError: No module named 'nope'\n" +
		pySummaryLn + "ERROR tests/test_x.py\n!!!!!!!!!!!!!!!!!!!! Interrupted: 1 error during collection !!!!!!!!!!!!!!!!!!!!\n" +
		"=============================== 1 error in 0.04s ===============================\n"
	closing := "=== 1 failed, 2 passed in 0.03s ===\n"
	cases := map[string]string{
		"collection error": collect,
		"internal error":   pySession + "INTERNALERROR> Traceback (most recent call last):\n" + pyRule + pyHeader + pyBody + closing,
		"plugin line":      pySession + "Using --randomly-seed=123\n" + pyRule + pyHeader + pyBody + closing,
		"no tests ran":     pyBanner + "collected 0 items\n\n============================ no tests ran in 0.01s =============================\n",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			r := compressor.CompressFailed([]byte(in), compressor.FormatPytest)
			if r.Applied || string(r.Output) != in {
				t.Fatalf("must stay raw: applied=%v reason=%q", r.Applied, r.Reason)
			}
		})
	}
}

// A run where every test failed still sheds its session header and leads with
// the summary; a --tb=line run prints a traceback line the grammar does not
// know and stays raw.
func TestCompressFailedPytestAllFailedAndUnknown(t *testing.T) {
	in := readFixture(t, "pytest_fail_all.txt")
	r := compressor.CompressFailed(in, compressor.FormatPytest)
	if !r.Applied || !strings.HasPrefix(string(r.Output), "Pytest: ") || strings.Contains(string(r.Output), "test session starts") {
		t.Fatalf("all-failed run: applied=%v reason=%q output=%q", r.Applied, r.Reason, r.Output)
	}
	assertRaw(t, compressor.FormatPytest, readFixture(t, "pytest_fail_tb_line.txt"), "pytest_failed_run_unrecognized_line_preserved")
}

func TestCompressFailedPytestBenchmarkFactPreservation(t *testing.T) {
	raw := "..............................FFFF                                       [100%]\n" +
		"=================================== FAILURES ===================================\n" +
		"________________________________ test_broken_1 _________________________________\n" +
		"\n" +
		"    def test_broken_1():\n" +
		"        values = [calc.add(x, 1) for x in range(5)]\n" +
		">       assert values == [2, 3, 4, 5, 11]\n" +
		"E       assert [1, 2, 3, 4, 5] == [2, 3, 4, 5, 11]\n" +
		"E         At index 0 diff: 1 != 2\n" +
		"E         Use -v to get more diff\n" +
		"\n" +
		"test_fail.py:94: AssertionError\n" +
		"________________________________ test_broken_2 _________________________________\n" +
		"\n" +
		"    def test_broken_2():\n" +
		"        values = [calc.add(x, 1) for x in range(5)]\n" +
		">       assert values == [2, 3, 4, 5, 12]\n" +
		"E       assert [1, 2, 3, 4, 5] == [2, 3, 4, 5, 12]\n" +
		"E         At index 0 diff: 1 != 2\n" +
		"E         Use -v to get more diff\n" +
		"\n" +
		"test_fail.py:98: AssertionError\n" +
		"________________________________ test_broken_3 _________________________________\n" +
		"\n" +
		"    def test_broken_3():\n" +
		"        values = [calc.add(x, 1) for x in range(5)]\n" +
		">       assert values == [2, 3, 4, 5, 13]\n" +
		"E       assert [1, 2, 3, 4, 5] == [2, 3, 4, 5, 13]\n" +
		"E         At index 0 diff: 1 != 2\n" +
		"E         Use -v to get more diff\n" +
		"\n" +
		"test_fail.py:102: AssertionError\n" +
		"_________________________________ test_raises __________________________________\n" +
		"\n" +
		"    def test_raises():\n" +
		">       raise ValueError(\"config missing: db_url\")\n" +
		"E       ValueError: config missing: db_url\n" +
		"\n" +
		"test_fail.py:105: ValueError\n" +
		"=========================== short test summary info ============================\n" +
		"FAILED test_fail.py::test_broken_1 - assert [1, 2, 3, 4, 5] == [2, 3, 4, 5, 11]\n" +
		"FAILED test_fail.py::test_broken_2 - assert [1, 2, 3, 4, 5] == [2, 3, 4, 5, 12]\n" +
		"FAILED test_fail.py::test_broken_3 - assert [1, 2, 3, 4, 5] == [2, 3, 4, 5, 13]\n" +
		"FAILED test_fail.py::test_raises - ValueError: config missing: db_url\n" +
		"======================== 4 failed, 30 passed in 0.05s ==========================\n"

	r := compressor.CompressFailed([]byte(raw), compressor.FormatPytest)
	if !r.Applied {
		t.Fatalf("expected applied=true, reason=%q", r.Reason)
	}
	out := string(r.Output)

	facts := []string{
		"test_broken_1", "test_broken_2", "test_broken_3", "test_raises",
		"[2, 3, 4, 5, 11]", "[2, 3, 4, 5, 12]", "[2, 3, 4, 5, 13]",
		"ValueError: config missing: db_url",
		"test_fail.py:94", "test_fail.py:98", "test_fail.py:102", "test_fail.py:105",
	}
	for _, f := range facts {
		if !strings.Contains(out, f) {
			t.Errorf("missing fact %q in output:\n%s", f, out)
		}
	}

	reduction := float64(len(raw)-len(r.Output)) / float64(len(raw))
	if reduction < 0.40 {
		t.Errorf("expected at least 40%% reduction, got %.1f%% (%d -> %d)", reduction*100, len(raw), len(r.Output))
	}
}

// Each input is a run the grammar cannot read in full, or one with no failure
// signal: the output must come back byte for byte.
func TestCompressFailedPytestFailsOpen(t *testing.T) {
	in := readFixture(t, "pytest_fail.txt")
	cases := []struct {
		name   string
		input  []byte
		reason string
	}{
		{"CRLF", []byte(strings.ReplaceAll(string(in), "\n", "\r\n")), "pytest_failed_run_raw_preserved"},
		{"no final newline", bytes.TrimSuffix(in, []byte("\n")), "pytest_failed_run_raw_preserved"},
		{"cursor escape", mutate(t, in, "tests/test_auth.py", "\x1b[2Ktests/test_auth.py"), "pytest_failed_run_raw_preserved"},
		{"unknown line in the progress", mutate(t, in, "collected 25 items\n", "collected 25 items\nsomething odd\n"), "pytest_failed_run_unrecognized_line_preserved"},
		{"no final failure summary", mutate(t, in, "1 failed, 24 passed", "1 passed, 24 passed"), "pytest_failed_run_missing_summary"},
		{"no failure signal", []byte("=========== 3 passed in 0.01s ===========\n"), "pytest_failed_run_no_failure_section"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assertRaw(t, compressor.FormatPytest, c.input, c.reason)
		})
	}
}

// A traceback keeps the file:line of each outer frame and the innermost frame
// whole; captured output (under a short heading) and a collection error stay whole.
func TestCompressFailedPytestFrames(t *testing.T) {
	multi := pySession + "tests/test_a.py F\n\n" + pyRule +
		"_____________________________ test_charge ______________________________\n\n" +
		"    def test_charge():\n>       charge(5)\n\ntests/test_a.py:9: \n_ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _\n\n" +
		"    def charge(n):\n>       return check(n)\n\nsrc/pay.py:4: \n_ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _\n\n" +
		"    def check(n):\n>       raise ValueError(\"bad\")\nE       ValueError: bad\n\nsrc/pay.py:8: ValueError\n" +
		pySummaryLn + "FAILED tests/test_a.py::test_charge - ValueError: bad\n=== 1 failed in 0.01s ===\n"
	wantMulti := "Pytest: 1 failed\n_ test_charge _\ntests/test_a.py:9\nsrc/pay.py:4\n> raise ValueError(\"bad\")\nE       ValueError: bad\nsrc/pay.py:8\n" + pyKeptSummaryLn + "FAILED tests/test_a.py::test_charge - ValueError: bad\n"
	captured := pySession + "tests/test_a.py F\n\n" + pyRule + pyHeader + pyBody +
		"------------------------------ Captured stdout call ------------------------------\nhello\nworld\n" +
		pySummaryLn + pyFailedSum + "=== 1 failed in 0.01s ===\n"
	wantCaptured := "Pytest: 1 failed\n" + pyKeptHeader + pyKeptBody +
		"-- Captured stdout call --\nhello\nworld\n" + pyKeptSummaryLn + pyFailedSum
	errors := pySession + "\n=================================== ERRORS ====================================\n" +
		"_____________________ ERROR collecting tests/test_a.py _____________________\n" +
		"tests/test_a.py:1: in <module>\n    import nope\nE   ModuleNotFoundError: No module named 'nope'\n" +
		pySummaryLn + "ERROR tests/test_a.py\n!!!!!!!! Interrupted: 1 error during collection !!!!!!!!\n=== 1 error in 0.02s ===\n"
	wantErrors := "Pytest: 1 error\n=================================== ERRORS ====================================\n" +
		"_____________________ ERROR collecting tests/test_a.py _____________________\n" +
		"tests/test_a.py:1: in <module>\n    import nope\nE   ModuleNotFoundError: No module named 'nope'\n" +
		pyKeptSummaryLn + "ERROR tests/test_a.py\n!!!!!!!! Interrupted: 1 error during collection !!!!!!!!\n"
	for _, c := range []struct{ name, in, want string }{
		{"multi frame", multi, wantMulti},
		{"captured stdout", captured, wantCaptured},
		{"collection error", errors, wantErrors},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := compressor.CompressFailed([]byte(c.in), compressor.FormatPytest)
			if !r.Applied {
				t.Fatalf("not compacted: reason=%q", r.Reason)
			}
			if string(r.Output) != c.want {
				t.Fatalf("output differs\n got: %q\nwant: %q", r.Output, c.want)
			}
		})
	}
}
