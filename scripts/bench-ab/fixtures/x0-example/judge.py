# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""x0-example judge: hidden/check_stats.py plus the visible test, through the hardened runner."""

import os
import sys

TASK_DIR = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(os.path.dirname(TASK_DIR)))
from studylib import judge_main, python_check  # noqa: E402

HIDDEN_TESTS = 4
VISIBLE_TESTS = 1


def check(scratch, manifest, pristine):
    # The tests open samples.json by relative path, so cwd is the scratch copy;
    # -I keeps cwd off sys.path, and the code dir comes after the stdlib.
    return python_check([scratch],
                        [os.path.join(TASK_DIR, "hidden", "check_stats.py"), os.path.join(pristine, "test_stats.py")],
                        HIDDEN_TESTS + VISIBLE_TESTS, timeout_s=manifest["judge"]["timeout_s"], cwd=scratch)


if __name__ == "__main__":
    sys.exit(judge_main(__file__, check))
