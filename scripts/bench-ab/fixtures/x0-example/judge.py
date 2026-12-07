# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""x0-example judge: runs hidden/check_stats.py against a scratch copy."""

import os
import shutil
import subprocess
import sys

TASK_DIR = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(os.path.dirname(TASK_DIR)))
from studylib import clean_env, judge_main  # noqa: E402


def check(scratch, manifest):
    shutil.copyfile(os.path.join(TASK_DIR, "hidden", "check_stats.py"), os.path.join(scratch, "check_stats.py"))
    try:
        p = subprocess.run([sys.executable, "-B", "-m", "unittest", "-q", "check_stats"], cwd=scratch,
                           env=clean_env(), capture_output=True, text=True, timeout=manifest["judge"]["timeout_s"])
    except subprocess.TimeoutExpired:
        return False
    return p.returncode == 0


if __name__ == "__main__":
    sys.exit(judge_main(__file__, check))
