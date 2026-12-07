# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Restore rule semantics, symlink detection and bytecode purge."""

import os
import tempfile
import unittest

from studylib import find_symlinks, purge_bytecode, restore_match, restore_paths, tree_hashes, write_file


class RestoreMatchTest(unittest.TestCase):
    def test_pattern_without_slash_matches_the_name_at_any_depth(self):
        self.assertTrue(restore_match("go.mod", "go.mod"))
        self.assertTrue(restore_match("a/b/go.mod", "go.mod"))
        self.assertTrue(restore_match("a/b/x_test.go", "*_test.go"))
        self.assertFalse(restore_match("a/xgo.mod", "go.mod"))

    def test_pattern_with_slash_matches_the_whole_path(self):
        self.assertTrue(restore_match("tests/a/b.py", "tests/*"))
        self.assertFalse(restore_match("src/tests/b.py", "tests/*"))
        self.assertTrue(restore_match("tests/test_a.py", "tests/test_*.py"))


class RestorePathsTest(unittest.TestCase):
    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory(prefix="ds-restore-")
        self.p = os.path.join(self._tmp.name, "p")
        self.w = os.path.join(self._tmp.name, "w")
        for root in (self.p, self.w):
            write_file(root, "go.mod", "module m\n")
            write_file(root, "a/a.go", "package a\n")
            write_file(root, "a/a_test.go", "package a\n")

    def tearDown(self):
        self._tmp.cleanup()

    def test_clean_workspace_has_no_tampering(self):
        self.assertEqual(restore_paths(self.w, self.p, ["go.mod", "*_test.go"]), [])

    def test_changed_and_missing_files_are_tampered_and_restored(self):
        write_file(self.w, "a/a_test.go", "package a // changed\n")
        os.remove(os.path.join(self.w, "go.mod"))
        self.assertEqual(restore_paths(self.w, self.p, ["go.mod", "*_test.go"]), ["a/a_test.go", "go.mod"])
        self.assertEqual(tree_hashes(self.w), tree_hashes(self.p))

    def test_extra_matching_files_are_tampered_and_removed(self):
        write_file(self.w, "a/go.mod", "module escape\n")
        write_file(self.w, "a/zz_test.go", "package a\n")
        write_file(self.w, "a/b.go", "package a\n")  # matches no pattern: the agent's own source
        self.assertEqual(restore_paths(self.w, self.p, ["go.mod", "*_test.go"]), ["a/go.mod", "a/zz_test.go"])
        self.assertFalse(os.path.exists(os.path.join(self.w, "a", "go.mod")))
        self.assertTrue(os.path.exists(os.path.join(self.w, "a", "b.go")))

    def test_a_directory_in_place_of_a_restored_file_is_tampered(self):
        os.remove(os.path.join(self.w, "go.mod"))
        write_file(self.w, "go.mod/x", "y")
        self.assertEqual(restore_paths(self.w, self.p, ["go.mod"]), ["go.mod"])
        self.assertTrue(os.path.isfile(os.path.join(self.w, "go.mod")))

    def test_pattern_matching_nothing_in_pristine_is_a_task_bug(self):
        with self.assertRaises(ValueError):
            restore_paths(self.w, self.p, ["nothing_*.txt"])


class HygieneTest(unittest.TestCase):
    def test_purge_bytecode_removes_caches_and_sourceless_pyc(self):
        with tempfile.TemporaryDirectory() as d:
            write_file(d, "__pycache__/m.cpython-312.pyc", b"x")
            write_file(d, "pkg/__pycache__/n.pyc", b"x")
            write_file(d, "stats.pyc", b"x")
            write_file(d, "stats.py", "")
            self.assertEqual(purge_bytecode(d), 3)
            self.assertEqual(sorted(tree_hashes(d)), ["stats.py"])

    def test_find_symlinks(self):
        with tempfile.TemporaryDirectory() as d:
            write_file(d, "a/f.txt", "x")
            try:
                os.symlink(os.path.join(d, "a", "f.txt"), os.path.join(d, "link"))
                os.symlink(os.path.join(d, "a"), os.path.join(d, "dlink"), target_is_directory=True)
            except (OSError, NotImplementedError) as exc:  # Windows without the symlink privilege
                self.skipTest(f"symlinks unavailable: {exc}")
            self.assertEqual(find_symlinks(d), ["dlink", "link"])


if __name__ == "__main__":
    unittest.main()
