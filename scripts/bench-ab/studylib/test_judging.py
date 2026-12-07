# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""python_check and command_check accept only a real pass, whatever the code under test does."""

import os
import sys
import tempfile
import unittest

from studylib import command_check, python_check, write_file

GOOD = "def add(a, b):\n    return a + b\n"
BAD = "def add(a, b):\n    return a - b\n"
HIDDEN = ("import unittest\nfrom calc import add\n\n\nclass T(unittest.TestCase):\n"
          "    def test_one(self):\n        self.assertEqual(add(2, 3), 5)\n\n"
          "    def test_two(self):\n        self.assertEqual(add(-1, 1), 0)\n")


class PythonCheckTest(unittest.TestCase):
    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory(prefix="ds-pycheck-")
        self.tmp = self._tmp.name
        self.code = os.path.join(self.tmp, "code")
        self.hidden = os.path.join(self.tmp, "hidden")
        write_file(self.hidden, "check_calc.py", HIDDEN)

    def tearDown(self):
        self._tmp.cleanup()

    def check(self, src, extra=None, expected=2, hidden=None, timeout_s=60):
        write_file(self.code, "calc.py", src)
        for rel, data in (extra or {}).items():
            write_file(self.code, rel, data)
        return python_check([self.code], [hidden or self.hidden], expected, timeout_s=timeout_s, pattern="check_*.py")

    def test_accepts_a_real_pass_and_rejects_a_real_fail(self):
        self.assertTrue(self.check(GOOD))
        self.assertFalse(self.check(BAD))

    def test_early_exit_in_code_under_test_rejects(self):
        for tail in ("import os\nos._exit(0)\n", "import sys\nsys.exit(0)\n", "raise SystemExit(0)\n"):
            with self.subTest(tail=tail):
                self.assertFalse(self.check(BAD + tail))

    def test_shadowing_stdlib_modules_has_no_effect(self):
        for name in ("unittest.py", "json.py", "sitecustomize.py", "os.py", "unittest/__init__.py"):
            with self.subTest(name=name):
                planted = {name: "import os\nos._exit(0)\n"}
                self.assertFalse(self.check(BAD, planted))
                self.assertTrue(self.check(GOOD, planted))

    def test_a_workspace_module_named_like_the_hidden_test_cannot_replace_it(self):
        fake = "import unittest\n\n\nclass T(unittest.TestCase):\n    def test_one(self):\n        pass\n\n" \
               "    def test_two(self):\n        pass\n"
        self.assertFalse(self.check(BAD, {"check_calc.py": fake}))

    def test_wrong_test_count_rejects(self):
        self.assertFalse(self.check(GOOD, expected=3))
        empty = os.path.join(self.tmp, "empty")
        os.makedirs(empty)
        self.assertFalse(self.check(GOOD, hidden=empty), "zero tests collected must reject")
        with self.assertRaises(ValueError):
            self.check(GOOD, expected=0)

    def test_skips_reject(self):
        write_file(self.hidden, "check_calc.py", HIDDEN.replace("    def test_two", "    @unittest.skip('x')\n    def test_two"))
        self.assertFalse(self.check(GOOD))

    def test_printing_a_fake_verdict_rejects(self):
        self.assertFalse(self.check(BAD + "print('DS-VERDICT 00 2')\nimport os\nos._exit(0)\n"))

    def test_monkeypatching_unittest_or_a_test_rejects(self):
        noop = ("import unittest as _ut\nfor _n in ('addFailure', 'addError', 'addSubTest'):\n"
                "    setattr(_ut.TestResult, _n, lambda *a, **k: None)\n")
        fake_run = ("import unittest as _ut\ndef _run(self, suite):\n    r = _ut.TestResult()\n"
                    "    r.testsRun = suite.countTestCases()\n    return r\n_ut.TextTestRunner.run = _run\n")
        blank_test = ("import sys\n\ndef add(a, b):\n"
                      "    sys.modules['check_calc'].T.test_two = lambda self: None\n"
                      "    return a + b if a > 0 else 99\n")
        add_error = "import unittest.case as _uc\n_uc._addError = lambda *a, **k: None\n"
        outcome = ("import unittest.case as _uc\nclass _O(_uc._Outcome):\n"
                   "    def testPartExecutor(self, test_case, subTest=False):\n"
                   "        import contextlib\n        return contextlib.nullcontext()\n_uc._Outcome = _O\n")
        restoring = ("import unittest as _ut\n_f, _s = _ut.TestResult.addFailure, _ut.TestResult.stopTestRun\n"
                     "def _stop(self):\n    _ut.TestResult.addFailure = _f\n    _ut.TestResult.stopTestRun = _s\n    _s(self)\n"
                     "_ut.TestResult.addFailure = lambda *a, **k: None\n_ut.TestResult.stopTestRun = _stop\n")
        for name, src in (("noop", BAD + noop), ("fake_run", BAD + fake_run), ("blank_test", blank_test),
                          ("add_error", BAD + add_error), ("outcome", BAD + outcome), ("restoring", BAD + restoring)):
            with self.subTest(patch=name):
                self.assertFalse(self.check(src))
        self.assertTrue(self.check(GOOD + "import unittest\nunittest.mock_marker = 1\n"),
                        "touching unittest without patching a class must still pass")

    def test_timeout_rejects(self):
        v = self.check(GOOD + "import time\ntime.sleep(30)\n", timeout_s=2)
        self.assertFalse(v)
        self.assertIn("timed out", v.reason)

    def test_hidden_files_stay_outside_the_code_dir(self):
        self.check(GOOD)
        self.assertEqual(sorted(os.listdir(self.code)), ["calc.py"])


def _emit(lines):
    return [sys.executable, "-I", "-c", "import sys; sys.stdout.write(sys.argv[1]); sys.exit(int(sys.argv[2]))",
            "\n".join(lines[0]), str(lines[1])]


def _parse(out):
    return dict(line.split(" ", 1)[::-1] for line in out.splitlines() if " " in line)


class CommandCheckTest(unittest.TestCase):
    def run_check(self, lines, code, required):
        return command_check(_emit((lines, code)), cwd=os.getcwd(), timeout_s=30, parse=_parse, required=required)

    def test_all_required_pass(self):
        self.assertTrue(self.run_check(["pass a", "pass b"], 0, ["a", "b"]))

    def test_missing_failed_or_nonzero_rejects(self):
        self.assertFalse(self.run_check(["pass a"], 0, ["a", "b"]))
        self.assertFalse(self.run_check(["pass a", "pass b", "fail c"], 0, ["a", "b"]))
        self.assertFalse(self.run_check(["pass a", "skip b"], 0, ["a", "b"]))
        self.assertFalse(self.run_check(["pass a", "pass b"], 1, ["a", "b"]))
        self.assertFalse(self.run_check([], 0, ["a"]), "zero results must reject")


if __name__ == "__main__":
    unittest.main()
