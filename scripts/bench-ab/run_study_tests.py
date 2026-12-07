#!/usr/bin/env python3
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Runs every study-kit test offline: python3 -I scripts/bench-ab/run_study_tests.py

Collects test_*.py from each package directly under scripts/bench-ab (a dir
with __init__.py: studylib, capture, replay, ...) and from each task dir under
fixtures/ that has a task.json. test_ab.py is not included (it needs Go).
"""

import importlib.util
import os
import sys
import unittest

KIT = os.path.dirname(os.path.abspath(__file__))


def build_suite(kit: str = KIT) -> unittest.TestSuite:
    """Loads the tests; no module it loads writes a __pycache__ (task dirs must stay as generated)."""
    sys.dont_write_bytecode = True
    if kit not in sys.path:
        sys.path.insert(0, kit)
    loader = unittest.TestLoader()
    suite = unittest.TestSuite()
    for name in sorted(os.listdir(kit)):
        pkg = os.path.join(kit, name)
        if os.path.isfile(os.path.join(pkg, "__init__.py")):
            suite.addTests(loader.discover(start_dir=pkg, pattern="test_*.py", top_level_dir=kit))
    fixtures = os.path.join(kit, "fixtures")
    for task in sorted(os.listdir(fixtures)):
        tdir = os.path.join(fixtures, task)
        if not os.path.isfile(os.path.join(tdir, "task.json")):
            continue
        for fname in sorted(os.listdir(tdir)):
            if fname.startswith("test_") and fname.endswith(".py"):
                mod_name = "studytask_" + task.replace("-", "_") + "_" + fname[:-3]
                spec = importlib.util.spec_from_file_location(mod_name, os.path.join(tdir, fname))
                mod = importlib.util.module_from_spec(spec)
                spec.loader.exec_module(mod)
                suite.addTests(loader.loadTestsFromModule(mod))
    return suite


def main(argv=None) -> int:
    verbosity = 2 if "-v" in (argv if argv is not None else sys.argv[1:]) else 1
    result = unittest.TextTestRunner(verbosity=verbosity).run(build_suite())
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    sys.exit(main())
