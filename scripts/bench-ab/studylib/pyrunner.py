# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Judge-owned unittest runner; judging.python_check copies it outside the workspace.

Run as `python -I -B pyrunner.py` with a JSON config on stdin: nonce, expected,
suites [{start, top, pattern}], code_dirs, cwd. Every stdlib module it needs is
imported before any workspace path is on sys.path, and the suites (judge-owned
copies) come before the code dirs, so a workspace unittest.py, json.py or test
module of the same name cannot stand in. Test output goes to stderr. The verdict
line `DS-VERDICT <nonce> <tests run>` is written to the original stdout only when
the loader found exactly `expected` tests and every one passed (no skip, no
expected failure). An early exit in the code under test leaves no verdict line.
"""

import json
import os
import sys
import unittest


def main() -> int:
    cfg = json.loads(sys.stdin.buffer.read().decode("utf-8"))
    verdict_fd = os.dup(1)
    os.dup2(2, 1)  # anything the tests print to stdout lands on stderr
    sys.path.extend(cfg["code_dirs"])
    os.chdir(cfg["cwd"])
    loader = unittest.TestLoader()
    suite = unittest.TestSuite()
    for s in cfg["suites"]:
        suite.addTests(loader.discover(start_dir=s["start"], pattern=s["pattern"], top_level_dir=s["top"]))
    found = suite.countTestCases()
    result = unittest.TextTestRunner(stream=sys.stderr, verbosity=1).run(suite)
    sys.stderr.flush()
    ok = (found == cfg["expected"] and result.testsRun == cfg["expected"] and result.wasSuccessful()
          and not result.skipped and not result.expectedFailures)
    if ok:
        os.write(verdict_fd, f"DS-VERDICT {cfg['nonce']} {result.testsRun}\n".encode("ascii"))
    else:
        sys.stderr.write(f"DS-FAIL found={found} expected={cfg['expected']} run={result.testsRun}\n")
        sys.stderr.flush()
    os._exit(0 if ok else 1)


if __name__ == "__main__":
    main()
