# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""judge_main exit codes: workspace damage by the agent is 1 (rejected), a kit fault is 2 (error)."""

import contextlib
import io
import os
import shutil
import tempfile
import unittest
from unittest import mock

from studylib import ACCEPTED, ERROR, REJECTED, copy_tree, generate_workspace, judge_main, load_manifest
from studylib import find_special_files, python_check, taskcli

KIT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
X0 = os.path.join(KIT, "fixtures", "x0-example")


def _passes(scratch, manifest):
    return True


class JudgeMainTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls._tmp = tempfile.TemporaryDirectory(prefix="ds-judgemain-")
        cls.base = os.path.join(cls._tmp.name, "base")
        generate_workspace(X0, load_manifest(X0), cls.base)

    @classmethod
    def tearDownClass(cls):
        cls._tmp.cleanup()

    def setUp(self):
        self.ws = os.path.join(self._tmp.name, "ws-" + self._testMethodName)
        copy_tree(self.base, self.ws)

    def tearDown(self):
        for dirpath, dirnames, filenames in os.walk(self.ws):
            for name in dirnames + filenames:
                with contextlib.suppress(OSError):
                    os.chmod(os.path.join(dirpath, name), 0o700)
        shutil.rmtree(self.ws, ignore_errors=True)

    def judge(self, check=_passes, task=X0):
        out = io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(io.StringIO()):
            code = judge_main(os.path.join(task, "judge.py"), check, ["--workspace", self.ws, "--task", task])
        return code, out.getvalue()

    def test_an_untouched_workspace_reaches_check(self):
        self.assertEqual(self.judge()[0], ACCEPTED)

    def test_missing_files_reject(self):
        os.remove(os.path.join(self.ws, "samples.json"))
        self.assertEqual(self.judge()[0], REJECTED, "a missing restored file is tampering")
        os.remove(os.path.join(self.ws, "stats.py"))
        self.assertEqual(self.judge(lambda s, m: os.path.isfile(os.path.join(s, "stats.py")))[0], REJECTED)

    def test_a_restored_file_replaced_by_a_dir_rejects(self):
        os.remove(os.path.join(self.ws, "samples.json"))
        os.makedirs(os.path.join(self.ws, "samples.json", "x"))
        self.assertEqual(self.judge()[0], REJECTED)

    def test_a_dir_where_restore_needs_a_parent_rejects(self):
        """restore makes a parent dir that the agent replaced by a file: OSError, so rejected."""
        m = load_manifest(X0)
        with mock.patch.object(taskcli, "restore_paths", side_effect=NotADirectoryError("ws/internal")):
            code, out = self.judge()
        self.assertEqual(code, REJECTED, out)
        self.assertIn("unusable workspace", out)
        self.assertTrue(m["restore"])

    def test_an_unreadable_copy_rejects(self):
        with mock.patch.object(taskcli, "copy_tree", side_effect=shutil.Error([("a", "b", "denied")])):
            code, out = self.judge()
        self.assertEqual(code, REJECTED, out)
        self.assertIn("unusable workspace", out)

    @unittest.skipIf(os.name == "nt" or (hasattr(os, "geteuid") and os.geteuid() == 0), "needs POSIX modes, not root")
    def test_an_unreadable_file_or_dir_rejects(self):
        os.makedirs(os.path.join(self.ws, "sub"))
        for path, mode in ((os.path.join(self.ws, "stats.py"), 0), (os.path.join(self.ws, "sub"), 0)):
            with self.subTest(path=os.path.basename(path)):
                os.chmod(path, mode)
                self.assertEqual(self.judge()[0], REJECTED)
                os.chmod(path, 0o700)

    @unittest.skipUnless(hasattr(os, "mkfifo"), "needs mkfifo")
    def test_a_fifo_rejects(self):
        os.makedirs(os.path.join(self.ws, "sub"))
        os.mkfifo(os.path.join(self.ws, "sub", "notes.txt"))
        self.assertEqual(find_special_files(self.ws), ["sub/notes.txt"])
        code, out = self.judge()
        self.assertEqual(code, REJECTED, out)
        self.assertIn("rejected: special file sub/notes.txt", out)

    def test_kit_faults_are_errors(self):
        missing_hidden = lambda s, m: python_check([s], [os.path.join(X0, "hidden", "nope.py")], 1, timeout_s=30)
        self.assertEqual(self.judge(missing_hidden)[0], ERROR)
        zero_expected = lambda s, m: python_check([s], [os.path.join(X0, "hidden")], 0, timeout_s=30)
        self.assertEqual(self.judge(zero_expected)[0], ERROR)
        bad_task = os.path.join(self._tmp.name, "bad-task")
        if not os.path.isdir(bad_task):
            shutil.copytree(X0, bad_task)
            with open(os.path.join(bad_task, "task.json"), "w") as fh:
                fh.write("{not json")
        self.assertEqual(self.judge(task=bad_task)[0], ERROR)

    def test_a_restore_pattern_matching_nothing_is_an_error(self):
        with mock.patch.object(taskcli, "restore_paths", side_effect=ValueError("restore pattern matches nothing")):
            self.assertEqual(self.judge()[0], ERROR)


if __name__ == "__main__":
    unittest.main()
