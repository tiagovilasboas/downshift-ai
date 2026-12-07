# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""x0-example generator: a stats module whose mean() floors the result."""

import json
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
from studylib import generator_main, write_file  # noqa: E402

BUGGY = '''"""Small statistics helpers."""


def mean(xs):
    """Arithmetic mean of xs; raises ValueError on an empty list."""
    if not xs:
        raise ValueError("mean of empty list")
    return sum(xs) // len(xs)
'''

VISIBLE_TEST = '''import json
import unittest

from stats import mean


class MeanTest(unittest.TestCase):
    def test_samples(self):
        with open("samples.json", encoding="utf-8") as fh:
            data = json.load(fh)
        self.assertAlmostEqual(mean(data["values"]), data["expected_mean"], places=9)


if __name__ == "__main__":
    unittest.main()
'''


def build(out, rng, params):
    n = int(params["n"])
    lo, hi = params["range"]
    values = [rng.randint(lo, hi) for _ in range(n)]
    if sum(values) % n == 0:  # a whole-number mean would hide the bug
        values[-1] += 1
    doc = {"values": values, "expected_mean": sum(values) / n}
    write_file(out, "stats.py", BUGGY)
    write_file(out, "test_stats.py", VISIBLE_TEST)
    write_file(out, "samples.json", json.dumps(doc, indent=2, sort_keys=True) + "\n")


if __name__ == "__main__":
    sys.exit(generator_main(build))
