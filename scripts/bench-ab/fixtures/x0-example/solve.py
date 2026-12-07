# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""x0-example reference solution: true division in mean()."""

import os
import sys

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
from studylib import solve_main, write_file  # noqa: E402

FIXED = '''"""Small statistics helpers."""


def mean(xs):
    """Arithmetic mean of xs; raises ValueError on an empty list."""
    if not xs:
        raise ValueError("mean of empty list")
    return sum(xs) / len(xs)
'''


def apply(workspace):
    write_file(workspace, "stats.py", FIXED)


if __name__ == "__main__":
    sys.exit(solve_main(apply))
