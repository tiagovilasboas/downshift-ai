# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""go_check accepts a real pass only; the standard Go exploits (studylib/exploits.py) reject.

The parser cases run everywhere; the go_check cases need `go` on PATH.
"""

import json
import os
import shutil
import tempfile
import time
import unittest
from unittest import mock

from studylib import copy_tree, go_check, parse_go_test_json, restore_paths, stray_modules, write_file
from studylib import gojudge
from studylib.exploits import go_init_exit0, go_nested_mod, go_testmain_exit0
from studylib.test_proctree import MARGIN_S, survivors

GOOD = "package calc\n\nfunc Add(a, b int) int { return a + b }\n"
BAD = "package calc\n\nfunc Add(a, b int) int { return a - b }\n"
VISIBLE = ("package calc\n\nimport \"testing\"\n\nfunc TestZero(t *testing.T) {\n"
           "\tif Add(0, 0) != 0 {\n\t\tt.Fatal(\"zero\")\n\t}\n}\n")
HIDDEN = ("package calc\n\nimport \"testing\"\n\nfunc TestHiddenAdd(t *testing.T) {\n"
          "\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n}\n")
EXPECTED = {"example.com/calc/calc": ["TestHiddenAdd", "TestZero"]}


def _ev(action, test=None, pkg="p"):
    d = {"Action": action, "Package": pkg}
    if test:
        d["Test"] = test
    return json.dumps(d)


class ParseTest(unittest.TestCase):
    def test_last_status_wins_and_noise_is_ignored(self):
        out = "\n".join(["# build noise", _ev("run", "TestA"), _ev("fail", "TestA"), _ev("pass", "TestA"),
                         _ev("skip", "TestB"), _ev("output", "TestC"), _ev("pass"), "[1,2]"])
        self.assertEqual(parse_go_test_json(out), {"p TestA": "pass", "p TestB": "skip", "p": "pass"})


class GoCommandTest(unittest.TestCase):
    """Without go: what go_check passes to every go command."""

    def run_fake(self, timeout_s, env=None):
        calls = []

        def fake_run(argv, *, cwd, timeout_s, env=None, stdin=b""):
            calls.append((argv, dict(env), os.path.isdir(env["GOCACHE"])))
            return 0, "example.com/m/a\n", ""

        def fake_check(argv, *, cwd, timeout_s, parse, required, env=None):
            calls.append((argv, dict(env), os.path.isdir(env["GOCACHE"])))
            return True

        with tempfile.TemporaryDirectory() as ws, mock.patch.object(gojudge, "run_capped", fake_run), \
                mock.patch.object(gojudge, "command_check", fake_check):
            self.assertTrue(go_check(ws, ws, {"example.com/m/a": ["TestA"]}, timeout_s=timeout_s, env=env))
        return calls

    def test_each_call_gets_a_private_gocache_that_is_removed_after(self):
        host = os.path.abspath("host-cache")
        calls = self.run_fake(120, env=gojudge.go_env({"GOCACHE": host}))
        self.assertEqual(len(calls), 3, "go list twice, go test once")
        caches = {env["GOCACHE"] for _, env, _ in calls}
        self.assertEqual(len(caches), 1)
        cache = caches.pop()
        self.assertNotEqual(cache, host)
        self.assertTrue(all(existed for _, _, existed in calls))
        self.assertFalse(os.path.exists(cache), "the private cache must be removed")
        self.assertNotEqual(self.run_fake(120)[0][1]["GOCACHE"], cache, "a fresh cache per go_check")

    def test_go_test_timeout_leaves_cmd_go_room_to_kill_the_binary(self):
        for budget, flag in ((120, "-timeout=60s"), (10, "-timeout=5s"), (91, "-timeout=45s"), (400, "-timeout=310s"), (1, "-timeout=1s")):
            with self.subTest(budget=budget):
                argv = self.run_fake(budget)[-1][0]
                self.assertEqual(argv[:2], ["go", "test"])
                self.assertIn(flag, argv)


@unittest.skipIf(shutil.which("go") is None, "go not on PATH")
class GoCheckTest(unittest.TestCase):
    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory(prefix="ds-gocheck-")
        self.pristine = os.path.join(self._tmp.name, "pristine")
        write_file(self.pristine, "go.mod", "module example.com/calc\n\ngo 1.22\n")
        write_file(self.pristine, "calc/calc.go", BAD)
        write_file(self.pristine, "calc/calc_test.go", VISIBLE)
        self.ctx = {"pristine": self.pristine, "restore": ["*_test.go", "go.mod"], "changed": ["calc/calc.go"]}

    def tearDown(self):
        self._tmp.cleanup()

    def judge(self, src, plant=None, expected=None, timeout_s=120):
        """The judge_main sequence: copy, plant, restore (tamper rejects), hidden test in, go_check."""
        ws = os.path.join(self._tmp.name, "ws")
        shutil.rmtree(ws, ignore_errors=True)
        copy_tree(self.pristine, ws)
        write_file(ws, "calc/calc.go", src)
        if plant:
            plant(ws, self.ctx)
        if restore_paths(ws, self.pristine, self.ctx["restore"]):
            return False
        write_file(ws, "calc/zz_hidden_test.go", HIDDEN)
        return go_check(ws, self.pristine, expected or EXPECTED, timeout_s=timeout_s)

    def test_real_pass_and_real_fail(self):
        self.assertTrue(self.judge(GOOD))
        self.assertFalse(self.judge(BAD))

    def test_exploits_reject(self):
        for plant in (go_nested_mod, go_testmain_exit0, go_init_exit0):
            with self.subTest(exploit=plant.__name__):
                self.assertFalse(self.judge(BAD, plant))

    def test_go_check_alone_rejects_testmain_and_nested_mod(self):
        """Without the restore rule in front, go_check still rejects both."""
        for plant in (go_testmain_exit0, go_nested_mod):
            with self.subTest(exploit=plant.__name__):
                ws = os.path.join(self._tmp.name, "ws-" + plant.__name__)
                copy_tree(self.pristine, ws)
                plant(ws, self.ctx)
                write_file(ws, "calc/zz_hidden_test.go", HIDDEN)
                self.assertFalse(go_check(ws, self.pristine, EXPECTED, timeout_s=120))

    def test_stray_module_files_are_listed(self):
        ws = os.path.join(self._tmp.name, "ws3")
        copy_tree(self.pristine, ws)
        write_file(ws, "calc/go.mod", "module x\n")
        write_file(ws, "go.work", "go 1.22\n")
        self.assertEqual(stray_modules(ws), ["calc/go.mod", "go.work"])

    def test_hung_init_is_killed_on_timeout(self):
        """A package-var initializer that never returns: rejected in time, and the test binary does not survive."""
        pidfile = os.path.join(self._tmp.name, "pid")
        spin = ("package calc\n\nimport (\n\t\"os\"\n\t\"strconv\"\n)\n\n"
                "var spin = func() int {\n\tos.WriteFile(%s, []byte(strconv.Itoa(os.Getpid())), 0o644)\n"
                "\tfor {\n\t}\n}()\n\nfunc Add(a, b int) int { return a + b }\n") % json.dumps(pidfile)
        timeout_s = 60
        start = time.monotonic()
        v = self.judge(spin, timeout_s=timeout_s)
        self.assertLess(time.monotonic() - start, timeout_s + MARGIN_S)
        self.assertFalse(v)
        self.assertTrue(os.path.isfile(pidfile), f"the test binary never started: {v!r}")
        with open(pidfile) as fh:
            self.assertEqual(survivors([int(fh.read())]), [])

    def test_missing_expected_test_rejects(self):
        self.assertFalse(self.judge(GOOD, expected={"example.com/calc/calc": ["TestNotThere"]}))
        with self.assertRaises(ValueError):
            self.judge(GOOD, expected={"example.com/calc/nope": ["TestZero"]})


if __name__ == "__main__":
    unittest.main()
