#!/usr/bin/env python3
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas — https://github.com/tiagovilasboas/downshift-ai

import contextlib
import io
import os
import sys
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import head_to_head


class MainErrorsTest(unittest.TestCase):
    def test_missing_binary_names_the_binary_not_the_commit(self):
        err = io.StringIO()
        with contextlib.redirect_stderr(err):
            rc = head_to_head.main(["--bin", "/nonexistent/downshift"])
        self.assertEqual(rc, 2)
        self.assertIn("/nonexistent/downshift", err.getvalue())
        self.assertNotIn("pinned commit", err.getvalue())


if __name__ == "__main__":
    unittest.main()
