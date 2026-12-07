# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""A judged command that hangs, or leaves a grandchild behind, never outlives the judge."""

import os
import sys
import tempfile
import time
import unittest

from studylib import command_check, python_check, run_capped, write_file

MARGIN_S = 10
# argv[1]: pid file; argv[2]: "wait" to hang after spawning, anything else to exit 0.
SPAWNER = ("import os, subprocess, sys, time\n"
           "g = subprocess.Popen([sys.executable, '-c', 'import time\\nwhile True: time.sleep(1)'])\n"
           "with open(sys.argv[1], 'w') as fh:\n    fh.write(f'{os.getpid()} {g.pid}')\n"
           "print('spawned', flush=True)\n"
           "while sys.argv[2] == 'wait':\n    time.sleep(1)\n")


def pid_alive(pid: int) -> bool:
    """True while pid runs (a zombie counts as alive on POSIX until its parent reaps it)."""
    if os.name == "nt":
        import ctypes
        k = ctypes.windll.kernel32
        h = k.OpenProcess(0x1000, False, pid)  # PROCESS_QUERY_LIMITED_INFORMATION
        if not h:
            return False
        code = ctypes.c_ulong()
        ok = k.GetExitCodeProcess(h, ctypes.byref(code))
        k.CloseHandle(h)
        return bool(ok) and code.value == 259  # STILL_ACTIVE
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        return True
    return True


def survivors(pids, grace_s: float = 5) -> list:
    """The pids still alive after grace_s (an orphan's reaping by init takes a moment)."""
    deadline = time.monotonic() + grace_s
    while True:
        alive = [p for p in pids if pid_alive(p)]
        if not alive or time.monotonic() > deadline:
            return alive
        time.sleep(0.1)


def read_pids(path: str) -> list:
    with open(path) as fh:
        return [int(x) for x in fh.read().split()]


class RunCappedTreeTest(unittest.TestCase):
    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory(prefix="ds-proctree-")
        self.tmp = self._tmp.name
        self.script = write_file(self.tmp, "spawner.py", SPAWNER)
        self.pidfile = os.path.join(self.tmp, "pids")

    def tearDown(self):
        self._tmp.cleanup()

    def test_timeout_kills_child_and_grandchild_and_does_not_block(self):
        start = time.monotonic()
        code, out, _ = run_capped([sys.executable, "-I", self.script, self.pidfile, "wait"], cwd=self.tmp,
                                  timeout_s=3)
        self.assertLess(time.monotonic() - start, 3 + MARGIN_S)
        self.assertIsNone(code)
        self.assertIn("spawned", out, "output written before the kill is kept")
        self.assertEqual(survivors(read_pids(self.pidfile)), [])

    @unittest.skipIf(os.name == "nt", "Windows cannot find the tree of an exited process")
    def test_a_grandchild_left_by_a_normal_exit_is_killed(self):
        start = time.monotonic()
        code, _, _ = run_capped([sys.executable, "-I", self.script, self.pidfile, "exit"], cwd=self.tmp,
                                timeout_s=30)
        self.assertLess(time.monotonic() - start, MARGIN_S, "a grandchild holding stdout must not block")
        self.assertEqual(code, 0)
        self.assertEqual(survivors(read_pids(self.pidfile)), [])

    @unittest.skipIf(os.name == "nt", "Windows cannot find the tree of an exited process")
    def test_a_left_grandchild_is_killed_without_waitid(self):
        saved = getattr(os, "waitid", None)
        if saved is not None:  # take the reaping path macOS Python 3.12 takes
            del os.waitid
        try:
            code, _, _ = run_capped([sys.executable, "-I", self.script, self.pidfile, "exit"], cwd=self.tmp,
                                    timeout_s=30)
        finally:
            if saved is not None:
                os.waitid = saved
        self.assertEqual(code, 0)
        self.assertEqual(survivors(read_pids(self.pidfile)), [])

    def test_command_check_rejects_on_timeout_and_leaves_nothing(self):
        start = time.monotonic()
        v = command_check([sys.executable, "-I", self.script, self.pidfile, "wait"], cwd=self.tmp, timeout_s=3,
                          parse=lambda out: {}, required=["x"])
        self.assertLess(time.monotonic() - start, 3 + MARGIN_S)
        self.assertFalse(v)
        self.assertIn("timed out", v.reason)
        self.assertEqual(survivors(read_pids(self.pidfile)), [])

    def test_python_check_rejects_on_timeout_and_leaves_nothing(self):
        code = os.path.join(self.tmp, "code")
        hidden = os.path.join(self.tmp, "hidden")
        spawn = SPAWNER.replace("sys.argv[1]", repr(self.pidfile)).replace("sys.argv[2]", "'wait'")
        write_file(code, "calc.py", "def add(a, b):\n    return a + b\n\n" + spawn)
        write_file(hidden, "check_calc.py", "import unittest\nfrom calc import add\n\n\nclass T(unittest.TestCase):\n"
                                            "    def test_add(self):\n        self.assertEqual(add(1, 2), 3)\n")
        start = time.monotonic()
        v = python_check([code], [hidden], 1, timeout_s=3, pattern="check_*.py")
        self.assertLess(time.monotonic() - start, 3 + MARGIN_S)
        self.assertFalse(v)
        self.assertIn("timed out", v.reason)
        self.assertEqual(survivors(read_pids(self.pidfile)), [])


if __name__ == "__main__":
    unittest.main()
