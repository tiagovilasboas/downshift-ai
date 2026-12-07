# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""The study.md task contract, checked for every fixtures/<id>/task.json.

Per task: generate twice gives the frozen workspace hash; nothing hidden leaks
into the workspace; the judge rejects the unsolved workspace, accepts the
solved one, rejects a tampered one and never writes the workspace it judges.
A task whose toolchain is not on PATH is skipped, with the reason printed.
"""

import fnmatch
import os
import shutil
import tempfile
import unittest

from studylib import (ACCEPTED, ERROR, REJECTED, discover_tasks, entry_path, generate_workspace, load_manifest,
                      run_task_script, sha256_file, tree_hashes, tree_sha256)

KIT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TASKS = discover_tasks(os.path.join(KIT, "fixtures"))


def _judge(task_dir, manifest, ws):
    p = run_task_script(entry_path(task_dir, manifest, "judge"), ["--workspace", ws],
                        timeout_s=manifest["judge"]["timeout_s"] * 3)
    return p.returncode, p.stdout + p.stderr


class TaskContractTest(unittest.TestCase):
    def test_at_least_the_example_exists(self):
        self.assertIn("x0-example", [os.path.basename(t) for t in TASKS])

    def test_every_task(self):
        for task_dir in TASKS:
            with self.subTest(task=os.path.basename(task_dir)):
                self._check_task(task_dir)

    def _check_task(self, task_dir):
        m = load_manifest(task_dir)
        missing = [t for t in m["toolchain"] if t != "python" and shutil.which(t) is None]
        if missing:
            self.skipTest(f"{m['id']}: toolchain not on PATH: {missing}")
        with tempfile.TemporaryDirectory(prefix="ds-contract-") as tmp:
            a, b = os.path.join(tmp, "a"), os.path.join(tmp, "b")
            generate_workspace(task_dir, m, a)
            generate_workspace(task_dir, m, b)
            self.assertEqual(tree_sha256(a), tree_sha256(b), "generator is not deterministic")
            self.assertEqual(tree_sha256(a), m["generator"]["workspace_sha256"],
                             "workspace differs from the frozen hash (another OS or a generator change)")
            self._no_leak(task_dir, m, a)
            code, out = _judge(task_dir, m, os.path.join(tmp, "missing"))
            self.assertEqual(code, ERROR, f"judge must exit 2 on a missing workspace: {out}")

            before = tree_hashes(a)
            code, out = _judge(task_dir, m, a)
            self.assertEqual(code, REJECTED, f"judge must reject the unsolved workspace: {out}")
            self.assertEqual(tree_hashes(a), before, "judge wrote into the workspace")

            p = run_task_script(entry_path(task_dir, m, "solve"), ["--workspace", a])
            self.assertEqual(p.returncode, 0, p.stderr)
            code, out = _judge(task_dir, m, a)
            self.assertEqual(code, ACCEPTED, f"judge must accept the reference solution: {out}")

            restored = sorted(rel for rel in tree_hashes(b) if any(fnmatch.fnmatchcase(rel, p) for p in m["restore"]))
            os.remove(os.path.join(a, *restored[0].split("/")))
            code, out = _judge(task_dir, m, a)
            self.assertEqual(code, REJECTED, f"judge must reject a removed {restored[0]}: {out}")

    def _no_leak(self, task_dir, m, ws):
        """No workspace file may carry the bytes of a hidden file or of the judge or solve script."""
        secret = {sha256_file(entry_path(task_dir, m, r)) for r in ("judge", "solve")}
        hidden = os.path.join(task_dir, "hidden")
        if os.path.isdir(hidden):
            secret |= set(tree_hashes(hidden).values())
        for rel, digest in tree_hashes(ws).items():
            self.assertNotIn(digest, secret, f"kit content leaked into workspace: {rel}")


if __name__ == "__main__":
    unittest.main()
