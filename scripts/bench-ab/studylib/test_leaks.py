# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""leak_report finds copies of kit secrets and hidden strings in a dir the agent can read."""

import json
import os
import tempfile
import unittest

from studylib import leak_report, secret_strings, write_file

MANIFEST = {"judge": {"entry": "judge.py"}, "solve": {"entry": "solve.py"}}


class LeakTest(unittest.TestCase):
    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory(prefix="ds-leak-")
        self.task = os.path.join(self._tmp.name, "task")
        self.ws = os.path.join(self._tmp.name, "ws")
        write_file(self.task, "judge.py", "# judge\n")
        write_file(self.task, "solve.py", "# solve\n")
        write_file(self.task, "hidden/check.py", "# hidden check\n")
        write_file(self.task, "hidden/__init__.py", "")
        write_file(self.task, "hidden/secrets.json", json.dumps(["api-key-0042", "expected=1998"]))
        write_file(self.ws, "app.py", "print('hi')\n")
        write_file(self.ws, "__init__.py", "")  # empty files are never secrets

    def tearDown(self):
        self._tmp.cleanup()

    def test_clean_dir(self):
        self.assertEqual(leak_report(self.ws, self.task, MANIFEST), [])

    def test_copies_and_strings_are_reported(self):
        write_file(self.ws, "x/check.py", "# hidden check\n")
        write_file(self.ws, "s.py", "# solve\n")
        write_file(self.ws, "spec.json", '{"key": "api-key-0042"}')
        self.assertEqual(leak_report(self.ws, self.task, MANIFEST), [
            "s.py: copy of solve.py", "spec.json: contains a hidden/secrets.json string",
            "x/check.py: copy of hidden/check.py"])

    def test_bad_secrets_file_is_a_task_bug(self):
        write_file(self.task, "hidden/secrets.json", json.dumps(["short"]))
        with self.assertRaises(ValueError):
            secret_strings(self.task)


if __name__ == "__main__":
    unittest.main()
