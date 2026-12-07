# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Tests for the manifest validator and the workspace restore rule."""

import copy
import json
import os
import sys
import tempfile
import unittest

from studylib import (ManifestError, discover_tasks, entry_path, expand_argv, load_manifest, restore_paths,
                      validate_manifest, write_file)

KIT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
EXAMPLE = os.path.join(KIT, "fixtures", "x0-example")


def example() -> dict:
    with open(os.path.join(EXAMPLE, "task.json"), encoding="utf-8") as fh:
        return json.load(fh)


class ManifestTest(unittest.TestCase):
    def test_example_is_valid_and_discovered(self):
        self.assertEqual(validate_manifest(example(), EXAMPLE), [])
        self.assertIn(EXAMPLE, discover_tasks(os.path.join(KIT, "fixtures")))
        self.assertEqual(load_manifest(EXAMPLE)["id"], "x0-example")

    def test_old_fixtures_without_manifest_are_skipped(self):
        names = [os.path.basename(d) for d in discover_tasks(os.path.join(KIT, "fixtures"))]
        self.assertNotIn("debug-reverse", names)

    def test_each_broken_field_is_reported(self):
        cases = [
            ("schema", 2), ("id", "Bad_ID"), ("stratum", "huge"), ("prompt_file", "../p.md"),
            ("restore", []), ("timeout_s", 9999), ("target_levers", ["magic"]), ("extra", 1),
        ]
        for key, value in cases:
            with self.subTest(key=key):
                m = example()
                m[key] = value
                self.assertTrue(validate_manifest(m), key)

    def test_nested_fields(self):
        mutations = [
            lambda m: m["generator"].update(seed=-1),
            lambda m: m["generator"].update(workspace_sha256="abc"),
            lambda m: m["generator"].update(entry="/abs/gen.py"),
            lambda m: m["judge"].update(timeout_s=0),
            lambda m: m["visible_test"].update(argv=[]),
            lambda m: m["tool_output_profile"].update(families=["bash:nope"]),
            lambda m: m["tool_output_profile"].update(calls=[5, 1]),
            lambda m: m["tool_output_profile"].update(visible_test_bytes=2044),
            lambda m: m["tool_output_profile"].update(sizes={"Visible": 2044}),
            lambda m: m["tool_output_profile"].update(sizes={"visible_test": 0}),
            lambda m: m["licence"].update(generated="GPL-3.0"),
            lambda m: m["licence"].update(vendored=[{"path": "v.tgz", "source": "x", "sha256": "0" * 64,
                                                     "licence": "GPL-3.0"}]),
            lambda m: m.pop("solve"),
        ]
        for i, mutate in enumerate(mutations):
            with self.subTest(i=i):
                m = copy.deepcopy(example())
                mutate(m)
                self.assertTrue(validate_manifest(m))

    def test_profile_sizes_are_optional_named_ints(self):
        m = copy.deepcopy(example())
        m["tool_output_profile"]["sizes"] = {"visible_test": 2044, "branch_log_patch": 129000}
        self.assertEqual(validate_manifest(m), [])

    def test_files_and_dir_name_checked(self):
        with tempfile.TemporaryDirectory() as tmp:
            tdir = os.path.join(tmp, "other-name")
            os.makedirs(tdir)
            with open(os.path.join(tdir, "task.json"), "w", encoding="utf-8") as fh:
                json.dump(example(), fh)
            with self.assertRaises(ManifestError) as ctx:
                load_manifest(tdir)
            joined = " ".join(ctx.exception.errors)
            for needle in ("directory name", "prompt_file", "generator.entry"):
                self.assertIn(needle, joined)

    def test_sibling_entry_and_argv(self):
        m = example()
        m["generator"]["entry"] = "../h1-go-multipkg-fix/generate.py"
        self.assertEqual(validate_manifest(m), [])
        self.assertEqual(entry_path("/k/fixtures/h1q", m, "generator"),
                         os.path.normpath("/k/fixtures/h1-go-multipkg-fix/generate.py"))
        self.assertEqual(expand_argv(["{python}", "-m", "x"]), [sys.executable, "-m", "x"])


class RestoreTest(unittest.TestCase):
    def test_restore_reports_and_repairs(self):
        with tempfile.TemporaryDirectory() as ws, tempfile.TemporaryDirectory() as pr:
            for root in (ws, pr):
                write_file(root, "a_test.go", "ok\n")
                write_file(root, "pkg/b_test.go", "ok\n")
                write_file(root, "Makefile", "test:\n")
            write_file(ws, "pkg/b_test.go", "skipped\n")
            os.remove(os.path.join(ws, "Makefile"))
            self.assertEqual(restore_paths(ws, pr, ["*_test.go", "Makefile"]), ["Makefile", "pkg/b_test.go"])
            self.assertEqual(restore_paths(ws, pr, ["*_test.go", "Makefile"]), [])
            with self.assertRaises(ValueError):
                restore_paths(ws, pr, ["nothing.py"])


if __name__ == "__main__":
    unittest.main()
