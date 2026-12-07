# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""run_study_tests.build_suite loads package and task tests without writing any __pycache__."""

import importlib.util
import os
import sys
import tempfile
import unittest

from studylib import write_file

KIT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TEST = "import unittest\n\n\nclass T(unittest.TestCase):\n    def test_x(self):\n        pass\n"


def _load_runner():
    spec = importlib.util.spec_from_file_location("ds_run_study_tests", os.path.join(KIT, "run_study_tests.py"))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


class BuildSuiteTest(unittest.TestCase):
    def setUp(self):
        self.saved_flag, self.saved_path = sys.dont_write_bytecode, list(sys.path)
        sys.dont_write_bytecode = True
        self.runner = _load_runner()

    def tearDown(self):
        sys.dont_write_bytecode = self.saved_flag
        sys.path[:] = self.saved_path
        for name in [n for n in sys.modules if n.startswith(("dsfakepkg", "studytask_t1_"))]:
            del sys.modules[name]

    def test_no_pycache_in_task_or_package_dirs(self):
        with tempfile.TemporaryDirectory(prefix="ds-runner-") as kit:
            write_file(kit, "dsfakepkg/__init__.py", "")
            write_file(kit, "dsfakepkg/test_p.py", TEST)
            write_file(kit, "fixtures/t1/task.json", "{}\n")
            write_file(kit, "fixtures/t1/test_t1.py", TEST)
            sys.dont_write_bytecode = False
            suite = self.runner.build_suite(kit)
            self.assertEqual(suite.countTestCases(), 2)
            self.assertTrue(sys.dont_write_bytecode)
            caches = [d for d, dirs, _ in os.walk(kit) for x in dirs if x == "__pycache__"]
            self.assertEqual(caches, [])


if __name__ == "__main__":
    unittest.main()
