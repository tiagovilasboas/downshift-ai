# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""hiddenlint flags callables assigned to class attributes and nothing else."""

import tempfile
import unittest

from studylib.hiddenlint import class_callable_assignments
from studylib.workspace import write_file

BAD = ("import unittest\n\nclass T(unittest.TestCase):\n    @classmethod\n    def setUpClass(cls):\n"
       "        cls.op = staticmethod(add)\n        cls.f = lambda self: 1\n        cls.g = functools.partial(add, 1)\n")
OK = ("import unittest\n\nclass T(unittest.TestCase):\n    @classmethod\n    def setUpClass(cls):\n"
      "        cls.data = [1, 2]\n        cls.name = 'x'\n        cls.fn = add\n    def test(self):\n        self.x = lambda: 1\n")


class HiddenLintTest(unittest.TestCase):
    def test_flags_callable_class_attributes(self):
        with tempfile.TemporaryDirectory() as d:
            write_file(d, "sub/check_a.py", BAD)
            self.assertEqual(class_callable_assignments(d), ["sub/check_a.py:6", "sub/check_a.py:7", "sub/check_a.py:8"])

    def test_data_and_instance_attributes_pass(self):
        with tempfile.TemporaryDirectory() as d:
            write_file(d, "check_a.py", OK)
            self.assertEqual(class_callable_assignments(d), [])


if __name__ == "__main__":
    unittest.main()
