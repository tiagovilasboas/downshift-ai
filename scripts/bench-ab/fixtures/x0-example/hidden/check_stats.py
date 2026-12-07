# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Hidden check for x0-example; the judge copies it into a scratch dir only."""

import json
import unittest

from stats import mean


class HiddenMeanTest(unittest.TestCase):
    def test_fraction(self):
        self.assertEqual(mean([1, 2]), 1.5)

    def test_negative(self):
        self.assertEqual(mean([-3, 0]), -1.5)

    def test_empty_raises(self):
        with self.assertRaises(ValueError):
            mean([])

    def test_samples(self):
        with open("samples.json", encoding="utf-8") as fh:
            data = json.load(fh)
        self.assertAlmostEqual(mean(data["values"]), data["expected_mean"], places=9)


if __name__ == "__main__":
    unittest.main()
