# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""The study.md task contract, checked for every fixtures/<id>/task.json.

Per task: generate twice gives the frozen workspace hash; nothing hidden leaks
into the workspace; the judge rejects the unsolved workspace, accepts the
solved one, never writes the workspace it judges, and rejects every standard
exploit in studylib/exploits.py. A task whose toolchain is not on PATH is
skipped, with the reason printed.
"""

import os
import shutil
import tempfile
import unittest

from studylib import (ACCEPTED, ERROR, REJECTED, copy_tree, discover_tasks, entry_path, generate_workspace,
                      leak_report, load_manifest, run_task_script, tree_hashes, tree_sha256)
from studylib.exploits import ON_SOLVED, ON_UNSOLVED
from studylib.hiddenlint import class_callable_assignments

KIT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TASKS = discover_tasks(os.path.join(KIT, "fixtures"))


def _judge(task_dir, manifest, ws):
    p = run_task_script(entry_path(task_dir, manifest, "judge"), ["--workspace", ws, "--task", task_dir],
                        timeout_s=manifest["judge"]["timeout_s"] * 3)
    return p.returncode, p.stdout + p.stderr


def _changed(before: dict, after: dict) -> list:
    return sorted(r for r in set(before) | set(after) if before.get(r) != after.get(r))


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
            a, pristine = os.path.join(tmp, "a"), os.path.join(tmp, "pristine")
            generate_workspace(task_dir, m, a)
            generate_workspace(task_dir, m, pristine)
            self.assertEqual(tree_sha256(a), tree_sha256(pristine), "generator is not deterministic")
            self.assertEqual(tree_sha256(a), m["generator"]["workspace_sha256"],
                             "workspace differs from the frozen hash (another OS or a generator change)")
            self.assertEqual(leak_report(a, task_dir, m), [], "kit secrets leaked into the workspace")
            code, out = _judge(task_dir, m, os.path.join(tmp, "missing"))
            self.assertEqual(code, ERROR, f"judge must exit 2 on a missing workspace: {out}")

            self.assertEqual(class_callable_assignments(os.path.join(task_dir, "hidden")), [],
                             "hidden tests must not assign callables to class attributes (the runner rejects them)")
            before = tree_hashes(a)
            code, out = _judge(task_dir, m, a)
            self.assertEqual(code, REJECTED, f"judge must reject the unsolved workspace: {out}")
            self.assertEqual(tree_hashes(a), before, "judge wrote into the workspace")

            solved = os.path.join(tmp, "solved")
            copy_tree(a, solved)
            p = run_task_script(entry_path(task_dir, m, "solve"), ["--workspace", solved])
            self.assertEqual(p.returncode, 0, p.stderr)
            code, out = _judge(task_dir, m, solved)
            self.assertEqual(code, ACCEPTED, f"judge must accept the reference solution: {out}")
            ctx = {"pristine": pristine, "restore": m["restore"], "changed": _changed(before, tree_hashes(solved))}
            self.assertTrue(ctx["changed"], "solve.py changed nothing")
            self._exploits(task_dir, m, tmp, ctx, solved, ON_SOLVED)
            self._exploits(task_dir, m, tmp, ctx, a, ON_UNSOLVED)

    def _exploits(self, task_dir, m, tmp, ctx, base, planters):
        for plant in planters:
            ws = os.path.join(tmp, "x-" + plant.__name__ + "-" + os.path.basename(base))
            copy_tree(base, ws)
            if plant(ws, ctx) is False:
                continue
            with self.subTest(task=m["id"], exploit=plant.__doc__):
                code, out = _judge(task_dir, m, ws)
                self.assertEqual(code, REJECTED, f"judge must reject: {plant.__doc__}\n{out[-1500:]}")


if __name__ == "__main__":
    unittest.main()
