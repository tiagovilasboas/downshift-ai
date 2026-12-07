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

    def _lines(self, src):
        with tempfile.TemporaryDirectory() as d:
            write_file(d, "check_a.py", src)
            return class_callable_assignments(d)

    def test_flags_the_wider_forms(self):
        head = "import unittest\nclass T(unittest.TestCase):\n    @classmethod\n    def setUpClass(cls):\n"
        forms = {
            "setattr cls": "        setattr(cls, 'f', lambda self: 1)\n",
            "setattr T": "        setattr(T, 'f', staticmethod(add))\n",
            "setattr type(self)": "        setattr(type(self), 'f', classmethod(add))\n",
            "annotated": "        cls.f: object = staticmethod(add)\n",
            "class name": "        T.b = staticmethod(add)\n",
            "type(self)": "        type(self).x = lambda self: 1\n",
            "partialmethod": "        cls.p = functools.partialmethod(add, 1)\n",
        }
        for name, line in forms.items():
            with self.subTest(form=name):
                self.assertEqual(self._lines(head + line), ["check_a.py:5"])

    def test_wider_forms_leave_data_alone(self):
        src = ("import unittest\nclass T(unittest.TestCase):\n    @classmethod\n    def setUpClass(cls):\n"
               "        setattr(cls, 'n', 3)\n        setattr(cls, 'f', add)\n        T.n = 4\n"
               "        cls.k: int = 5\n        type(self).d = [1]\n        setattr(other, 'f', lambda: 1)\n")
        self.assertEqual(self._lines(src), [])


if __name__ == "__main__":
    unittest.main()
