#!/usr/bin/env python3
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas — https://github.com/tiagovilasboas/downshift-ai

import contextlib
import io
import os
import sys
import tempfile
import unittest
from unittest import mock

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import head_to_head
import polyglot


class MainErrorsTest(unittest.TestCase):
    def test_missing_binary_names_the_binary_not_the_commit(self):
        err = io.StringIO()
        with contextlib.redirect_stderr(err):
            rc = head_to_head.main(["--bin", "/nonexistent/downshift"])
        self.assertEqual(rc, 2)
        self.assertIn("/nonexistent/downshift", err.getvalue())
        self.assertNotIn("pinned commit", err.getvalue())


class SuiteSelectionTest(unittest.TestCase):
    def test_go_suite_keeps_the_18_rows_and_their_numbers(self):
        rows = head_to_head.suite_rows("go")
        self.assertEqual([i for i, _ in rows], list(range(1, 19)))
        self.assertEqual([r["cmd"] for _, r in rows], list(head_to_head.COMMANDS))
        self.assertEqual([r["fail"] for _, r in rows if r["fail"]], [head_to_head.FAILURE_LINE.pattern])

    def test_polyglot_rows_follow_the_go_rows(self):
        rows = head_to_head.suite_rows("polyglot")
        self.assertEqual(rows[0][0], 19)
        self.assertGreaterEqual(len(rows), 18)
        self.assertEqual(head_to_head.suite_rows("all"), head_to_head.suite_rows("go") + rows)

    def test_unknown_suite_is_rejected(self):
        with contextlib.redirect_stderr(io.StringIO()), self.assertRaises(SystemExit):
            head_to_head.main(["--suite", "rust"])

    def test_missing_tool_gives_a_skip_reason(self):
        spec = polyglot.row("x", "repo", needs=("no-such-tool-h2h",))
        self.assertIn("no-such-tool-h2h", head_to_head.skip_reason(spec, {"PATH": os.defpath}))
        self.assertEqual(head_to_head.skip_reason(polyglot.row("x", "repo"), {"PATH": os.defpath}), "")

    def test_unanswered_probe_gives_a_skip_reason(self):
        spec = polyglot.row("x", "repo", probe="docker")
        with mock.patch.dict(polyglot.PROBES, {"docker": lambda: False}):
            self.assertIn("unavailable", head_to_head.skip_reason(spec, {"PATH": os.defpath}))

    def test_skipped_row_renders_with_its_reason(self):
        report = {"commit": "c" * 40, "date": "2026-01-01", "tools": [{"name": "downshift", "version": "v"}],
                  "rows": [{"command": "tree", "number": 20, "skipped": "not on PATH: tree"}]}
        md = head_to_head.render_markdown(report)
        self.assertIn("| 20 | `tree` | - | skipped | not on PATH: tree |", md)


def tree_of(root: str) -> dict:
    out = {}
    for dirpath, _, names in os.walk(root):
        for name in names:
            path = os.path.join(dirpath, name)
            with open(path, "rb") as fh:
                out[os.path.relpath(path, root)] = fh.read()
    return out


class RecoverTest(unittest.TestCase):
    """recover() compares a recalled copy with raw from another run of the same command."""

    OUT = b"compact\n[retrieve abc]\n"

    def recover(self, raw: bytes, blob: bytes) -> str:
        tool = {"exe": "x", "recall": [], "pointer": head_to_head.re.compile(r"retrieve (\w+)")}
        with mock.patch.object(head_to_head.subprocess, "run", return_value=mock.Mock(stdout=blob)):
            return head_to_head.recover(tool, self.OUT, raw, {}, ".")

    def test_durations_and_thread_ids_do_not_count(self):
        raw = b"Finished in 0.06s\nthread 'a' (14513177) panicked\n  duration_ms: 0.59\n"
        blob = b"Finished in 0.02s\nthread 'a' (14513343) panicked\n  duration_ms: 0.55\n"
        self.assertEqual(self.recover(raw, blob), "byte-exact")

    def test_tap_summary_duration_does_not_count(self):
        self.assertEqual(self.recover(b"# duration_ms 41.216\n", b"# duration_ms 42.711583\n"), "byte-exact")

    def test_reordered_lines_are_reported_as_such(self):
        self.assertEqual(self.recover(b"a\nb\nc\n", b"a\nc\nb\n"), "same lines, order varies")

    def test_a_missing_line_is_not_exact(self):
        self.assertEqual(self.recover(b"a\nb\nc\n", b"a\nb\n"), "not exact")

    def test_a_changed_line_is_not_exact(self):
        self.assertEqual(self.recover(b"a\nb\nc\n", b"a\nb\nd\n"), "not exact")

    def test_a_changed_count_is_not_exact(self):
        self.assertEqual(self.recover(b"3 passed\n", b"2 passed\n"), "not exact")


class FixtureTest(unittest.TestCase):
    def test_generation_is_deterministic(self):
        with tempfile.TemporaryDirectory() as a, tempfile.TemporaryDirectory() as b:
            polyglot.generate(a)
            polyglot.generate(b)
            self.assertEqual(tree_of(a), tree_of(b))

    def test_fixture_sizes(self):
        with tempfile.TemporaryDirectory() as base:
            polyglot.generate(base)
            fx = os.path.join(base, polyglot.FIXTURES)

            def read(*p):
                with open(os.path.join(fx, *p), encoding="utf-8") as fh:
                    return fh.read()

            py = sum(read(polyglot.PYFAIL, "tests", f).count("def test_")
                     for f in os.listdir(os.path.join(fx, polyglot.PYFAIL, "tests")))
            self.assertEqual(py, 41)
            self.assertFalse(os.path.exists(os.path.join(fx, polyglot.PYPASS, "tests", "test_zz_broken.py")))
            self.assertEqual(read(polyglot.CRATE, "src", "lib.rs").count("#[test]"), 30)
            js = sum(read(polyglot.NODEPKG, "test", f).count("\ntest(")
                     for f in os.listdir(os.path.join(fx, polyglot.NODEPKG, "test")))
            self.assertEqual(js, 31)
            log = read(polyglot.CORPUS, "logs", "app.log")
            self.assertGreater(len(log), 15_000)
            self.assertEqual(log.count("ERROR"), 1)
            self.assertEqual(read(polyglot.MAKEDIR, "Makefile").count("echo "), 60)
            self.assertEqual(len(os.listdir(os.path.join(fx, polyglot.LINTMOD))), 9)
            self.assertEqual(read(polyglot.WEB, "index.html").count("<tr>"), 60)
            self.assertEqual(read(polyglot.BUNDIR, "package.json").count("file:./vendor/"), 6)

    def test_new_rows_use_probes_that_exist_and_carry_fail_patterns(self):
        rows = {r["cmd"]: r for r in polyglot.rows()}
        for r in rows.values():
            self.assertIn(r["probe"], ("", *polyglot.PROBES))
        self.assertTrue(rows["golangci-lint run"]["fail"])
        self.assertTrue(rows["eslint ."]["fail"])
        self.assertEqual(rows["git branch -a"]["cwd"], "repo")

    def test_failure_patterns_match_each_ecosystems_failure_lines(self):
        samples = {
            polyglot.PY_FAIL: ["FAILED tests/test_zz_broken.py::test_scale_breaks - assert 42 == 43", "E       assert 42 == 43"],
            polyglot.RS_FAIL: ["test tests::adds_wrongly ... FAILED", "thread 'x' panicked at src/lib.rs:41:9:"],
            polyglot.JS_FAIL: ["    not ok 1 - sums wrongly", "      expected: 5"],
            polyglot.GOLINT_FAIL: ["unit_00.go:6:10: Error return value of `os.Remove` is not checked (errcheck)"],
            polyglot.ESLINT_FAIL: ["   3:12  error  Expected '===' and instead saw '=='  eqeqeq"],
        }
        for pattern, lines in samples.items():
            found = head_to_head.failure_lines("\n".join(lines + ["ok 2 - fine"]).encode(),
                                               head_to_head.re.compile(pattern, head_to_head.re.M))
            self.assertEqual(len(found), len(lines), pattern)


if __name__ == "__main__":
    unittest.main()
