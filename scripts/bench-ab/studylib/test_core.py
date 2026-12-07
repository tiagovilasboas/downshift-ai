# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Tests for hashing, the deterministic RNG and tool families."""

import os
import tempfile
import unittest

from studylib import (FAMILIES, Rng, sha256_bytes, sha256_file, size_band, tokens_from_bytes,
                      tool_family, tree_hashes, tree_sha256, write_file)


class HashingTest(unittest.TestCase):
    def test_sha256_bytes_known_vector(self):
        self.assertEqual(sha256_bytes(b"abc"), "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")

    def test_tree_keys_are_slash_paths_and_order_free(self):
        with tempfile.TemporaryDirectory() as a, tempfile.TemporaryDirectory() as b:
            write_file(a, "z/y.txt", "1\n")
            write_file(a, "a.txt", "2\n")
            write_file(b, "a.txt", "2\n")
            write_file(b, "z/y.txt", "1\n")
            self.assertEqual(sorted(tree_hashes(a)), ["a.txt", "z/y.txt"])
            self.assertEqual(tree_sha256(a), tree_sha256(b))
            self.assertEqual(tree_hashes(a)["a.txt"], sha256_file(os.path.join(a, "a.txt")))

    def test_tree_hash_sees_content_and_rename(self):
        with tempfile.TemporaryDirectory() as a:
            write_file(a, "f.txt", "x")
            before = tree_sha256(a)
            write_file(a, "f.txt", "y")
            self.assertNotEqual(before, tree_sha256(a))
            os.rename(os.path.join(a, "f.txt"), os.path.join(a, "g.txt"))
            self.assertNotEqual(before, tree_sha256(a))

    def test_write_file_keeps_lf_and_refuses_escape(self):
        with tempfile.TemporaryDirectory() as a:
            p = write_file(a, "d/x.txt", "l1\nl2\n")
            with open(p, "rb") as fh:
                self.assertEqual(fh.read(), b"l1\nl2\n")
            for bad in ("../x", "/abs", "a\\b"):
                with self.assertRaises(ValueError):
                    write_file(a, bad, "")


class RngTest(unittest.TestCase):
    def test_splitmix64_reference_vector(self):
        r = Rng(0)
        r._state = 0
        self.assertEqual(r.next_u64(), 0xE220A8397B1DCDAF)

    def test_frozen_sequences(self):
        # Changing any of these changes every generated workspace: never edit.
        r = Rng(7)
        self.assertEqual([r.next_u64(), r.next_u64()], [15299818559002601059, 15839335979461772782])
        r = Rng(7, "a")
        self.assertEqual([r.randint(1, 6) for _ in range(8)], [3, 6, 4, 3, 6, 4, 3, 1])
        items = list(range(6))
        Rng(7).shuffle(items)
        self.assertEqual(items, [4, 3, 0, 5, 2, 1])
        self.assertEqual(Rng(1).token(4), "a128cc91")

    def test_derive_is_independent_of_parent_draws(self):
        a, b = Rng(3), Rng(3)
        a.next_u64()
        self.assertEqual(a.derive("x").next_u64(), b.derive("x").next_u64())
        self.assertNotEqual(Rng(3, "x").next_u64(), Rng(3, "y").next_u64())

    def test_bounds_and_errors(self):
        r = Rng(11)
        self.assertTrue(all(0 <= r.randbelow(3) < 3 for _ in range(200)))
        self.assertEqual(sorted(r.sample(range(5), 5)), list(range(5)))
        for call in (lambda: r.randbelow(0), lambda: r.randint(2, 1), lambda: r.choice([]),
                     lambda: Rng(-1), lambda: Rng(True)):
            with self.assertRaises(ValueError):
                call()


class FamiliesTest(unittest.TestCase):
    def test_bash_commands(self):
        cases = {
            "go test -v -count=1 ./...": "bash:test",
            "cd pkg && go test ./... 2>&1 | tail -50": "bash:test",
            "python3 -m pytest -q": "bash:test",
            "GOFLAGS=-mod=mod make test": "bash:test",
            "npx vitest run": "bash:test",
            "make": "bash:build",
            "git log -p -3": "bash:vcs",
            "grep -rn foo . | head": "bash:search",
            "sed -n 1,40p app.log": "bash:read",
            "C:\\tools\\rg.exe foo": "bash:search",
            "echo hi": "bash:other",
            "git diff; go test ./x": "bash:test",
        }
        for cmd, want in cases.items():
            with self.subTest(cmd=cmd):
                self.assertEqual(tool_family("Bash", {"command": cmd}), want)

    def test_other_tools(self):
        for tool, want in (("Read", "read"), ("Grep", "grep"), ("Glob", "glob"), ("mcp__docs__get", "mcp"),
                           ("Task", "agent"), ("Agent", "agent"), ("Edit", "other")):
            self.assertEqual(tool_family(tool, {}), want)
        self.assertTrue(all(tool_family(t, {}) in FAMILIES for t in ("Read", "Bash", "X")))

    def test_tokens_and_bands(self):
        self.assertEqual([tokens_from_bytes(n) for n in (0, 1, 4, 5)], [0, 1, 1, 2])
        self.assertEqual([size_band(n) for n in (2047, 2048, 30719, 30720)], ["lt_2k", "2k_30k", "2k_30k", "gt_30k"])
        with self.assertRaises(ValueError):
            tokens_from_bytes(-1)


if __name__ == "__main__":
    unittest.main()
