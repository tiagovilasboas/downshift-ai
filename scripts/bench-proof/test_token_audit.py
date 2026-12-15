# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0

import copy
import json
import unittest

import token_audit as audit


class TokenAuditTest(unittest.TestCase):
    def setUp(self):
        self.baseline = json.loads(audit.BASELINE.read_text())
        self.rows = copy.deepcopy(self.baseline)

    def test_per_case_regression_cannot_hide_behind_another_improvement(self):
        self.rows["diff_git_show"]["emitted_tokens"] -= 50
        audit.check(self.rows, self.baseline)
        self.rows["log_go_test_v"]["emitted_tokens"] += 1
        with self.assertRaisesRegex(ValueError, "log_go_test_v"):
            audit.check(self.rows, self.baseline)

    def test_corpus_and_retrieval_drift(self):
        for field in ("sha256", "raw_tokens", "withheld_lines", "read_back_tokens"):
            with self.subTest(field=field):
                rows = copy.deepcopy(self.baseline)
                rows["diff_git_log_p"][field] = None
                with self.assertRaisesRegex(ValueError, field):
                    audit.check(rows, self.baseline)

    def test_missing_case(self):
        self.rows.pop("matches_grep_rn")
        with self.assertRaisesRegex(ValueError, "incomplete"):
            audit.check(self.rows, self.baseline)


if __name__ == "__main__":
    unittest.main()
