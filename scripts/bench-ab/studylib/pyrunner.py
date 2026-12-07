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

Plain monkeypatching of unittest's classes and modules rejects too: the runner binds the unittest classes it calls
before any workspace code loads, snapshots every callable class attribute of unittest's
own modules (before discovery) and of each loaded test class (after discovery),
and gives no verdict when any of them differs after the run (a no-op addFailure,
a fake TextTestRunner.run, a test method replaced by the code under test).
It also snapshots every name in those modules' namespaces (a replaced
`unittest.case._addError` or `_Outcome`), and a judge-owned result class repeats
every check at the start and end of each test and at the end of the run, so a
patch that restores itself before the run ends is still seen. Hidden tests must
not assign callables to class attributes (e.g. `cls.op = staticmethod(add)` in
setUpClass): that is indistinguishable from a patch and rejects.
"""

import json
import os
import sys
from unittest import TestLoader, TestSuite, TextTestResult, TextTestRunner

_UNITTEST_MODULES = ("unittest.case", "unittest.result", "unittest.runner", "unittest.suite", "unittest.loader")


def _unittest_classes() -> list:
    return [v for m in _UNITTEST_MODULES for v in vars(sys.modules[m]).values()
            if isinstance(v, type) and v.__module__ == m]


def _test_classes(suite) -> list:
    out, stack = [], [suite]
    while stack:
        item = stack.pop()
        if isinstance(item, TestSuite):
            stack.extend(item)
        else:
            out.extend(c for c in type(item).__mro__ if c is not object)
    return out


def _snapshot(classes) -> dict:
    """Every callable class attribute (methods, descriptors); unittest itself sets data ones such as _classSetupFailed."""
    return {(id(c), k): v for c in classes for k, v in list(vars(c).items())
            if callable(v) or isinstance(v, (staticmethod, classmethod, property))}


def _module_snapshot() -> dict:
    for m in _UNITTEST_MODULES:  # resolve lazy imports (3.15) so a first use is not a change
        for k in list(vars(sys.modules[m])):
            getattr(sys.modules[m], k)
    return {(m, k): v for m in _UNITTEST_MODULES for k, v in list(vars(sys.modules[m]).items())}


def _same(before: dict, after: dict) -> bool:
    return before.keys() == after.keys() and all(after[k] is v for k, v in before.items())


class _Guard:
    """Compares unittest and the loaded test classes with their snapshots; the first difference sticks."""

    def __init__(self, base: list):
        self.base, self.tests, self.test_snap = base, [], {}
        self.base_snap, self.mod_snap = _snapshot(base), _module_snapshot()
        self.bad = False

    def arm(self, tests: list) -> None:
        self.tests, self.test_snap = tests, _snapshot(tests)

    def check(self) -> bool:
        if not (_same(self.base_snap, _snapshot(self.base)) and _same(self.mod_snap, _module_snapshot())
                and _same(self.test_snap, _snapshot(self.tests))):
            self.bad = True
        return not self.bad


_GUARD = None
_RESULT_STATE = frozenset({"_previousTestClass"})  # the only callable instance attribute unittest itself sets


def _result_intact(result, result_type, is_list, has_callable) -> bool:
    """The result instance is ours, unpatched and its lists are plain lists (a swallowing list subclass would hide a failure)."""
    return (type(result) is result_type and is_list(result.failures) and is_list(result.errors)
            and not has_callable(result))


def _has_callable(result) -> bool:
    return any(callable(v) for k, v in list(vars(result).items()) if k not in _RESULT_STATE)


class _Result(TextTestResult):
    def startTest(self, test):
        _GUARD.check()
        super().startTest(test)

    def stopTest(self, test):
        _GUARD.check()
        super().stopTest(test)

    def stopTestRun(self):
        _GUARD.check()
        super().stopTestRun()


def main() -> int:
    global _GUARD
    cfg = json.loads(sys.stdin.buffer.read().decode("utf-8"))
    verdict_fd = os.dup(1)
    os.dup2(2, 1)  # anything the tests print to stdout lands on stderr
    run = TextTestRunner.run
    # bound before any workspace code is imported, so replacing the module attributes later changes nothing here
    same, snapshot, mod_snapshot = _same, _snapshot, _module_snapshot
    result_ok, has_callable = _result_intact, _has_callable
    result_type, list_type, type_of = _Result, list, type
    _GUARD = _Guard(_unittest_classes() + [_Result])
    sys.path.extend(cfg["code_dirs"])
    os.chdir(cfg["cwd"])
    loader = TestLoader()
    suite = TestSuite()
    for s in cfg["suites"]:
        suite.addTests(loader.discover(start_dir=s["start"], pattern=s["pattern"], top_level_dir=s["top"]))
    found = suite.countTestCases()
    _GUARD.arm(_test_classes(suite))
    result = run(TextTestRunner(stream=sys.stderr, verbosity=1, resultclass=_Result), suite)
    sys.stderr.flush()
    guard = _GUARD
    intact = (not guard.bad and same(guard.base_snap, snapshot(guard.base)) and same(guard.mod_snap, mod_snapshot())
              and same(guard.test_snap, snapshot(guard.tests))
              and result_ok(result, result_type, lambda v: type_of(v) is list_type, has_callable))
    if not intact:
        sys.stderr.write("DS-FAIL unittest or a test class was patched during the run\n")
    ok = (intact and found == cfg["expected"] and result.testsRun == cfg["expected"] and result.wasSuccessful()
          and not result.skipped and not result.expectedFailures)
    if ok:
        os.write(verdict_fd, f"DS-VERDICT {cfg['nonce']} {result.testsRun}\n".encode("ascii"))
    else:
        sys.stderr.write(f"DS-FAIL found={found} expected={cfg['expected']} run={result.testsRun}\n")
        sys.stderr.flush()
    os._exit(0 if ok else 1)


if __name__ == "__main__":
    main()
