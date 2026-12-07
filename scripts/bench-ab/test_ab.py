#!/usr/bin/env python3
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai

import json
import os
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import run_ab
import score_ab


class BenchABUnitTest(unittest.TestCase):
    def test_dry_run_verifies_baseline_fails(self):
        tasks = run_ab.load_tasks("all")
        recs = run_ab.run_pair(tasks, harness="claude", reps=1, bin_path="/usr/local/bin/downshift", model="", dry_run=True)
        self.assertEqual(len(recs), 2 * len(tasks))
        self.assertTrue(all(r["dry_run"] and r["baseline_fails"] for r in recs))
        off_cmds = [r["command"] for r in recs if r["arm"] == "off"]
        self.assertTrue(all("--disable-all-hooks" not in c and "--settings" in c for c in off_cmds))
        self.assertTrue(all("--permission-mode" in c and "acceptEdits" in c for c in off_cmds))

    def test_off_arm_settings_disable_every_hook(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = os.path.join(tmp, "off.json")
            run_ab.write_claude_off_settings(path)
            with open(path, encoding="utf-8") as fh:
                cfg = json.load(fh)
        self.assertTrue(cfg["disableAllHooks"])
        self.assertEqual(cfg["hooks"], {})
        self.assertEqual(cfg["permissions"], {"allow": ["Bash"]})

    def test_verbose_task_present(self):
        ids = [t["id"] for t in run_ab.load_tasks("all")]
        self.assertIn("debug-verbose-suite", ids)

    def test_permission_mode_configurable(self):
        cmd_default = run_ab.build_cli_command("claude", "on", "hi", "/tmp/s.json", "")
        self.assertIn("--permission-mode", cmd_default)
        self.assertIn("acceptEdits", cmd_default)

        cmd_bypass = run_ab.build_cli_command("claude", "on", "hi", "/tmp/s.json", "", permission_mode="bypassPermissions")
        self.assertIn("bypassPermissions", cmd_bypass)

        cmd_none = run_ab.build_cli_command("claude", "on", "hi", "/tmp/s.json", "", permission_mode="none")
        self.assertNotIn("--permission-mode", cmd_none)

    def test_claude_hooks_wire_full_v030_post_tool_use_matchers(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = os.path.join(tmp, "settings.json")
            run_ab.write_claude_hooks_settings(path, "/usr/local/bin/downshift")
            with open(path, encoding="utf-8") as fh:
                cfg = json.load(fh)
        post = cfg["hooks"]["PostToolUse"]
        matchers = [entry["matcher"] for entry in post]
        self.assertEqual(matchers, ["Bash", "Read", "Grep", "Glob", "WebFetch", "Agent|Task"])
        for entry in post:
            self.assertEqual(entry["hooks"][0]["command"], "/usr/local/bin/downshift claude-code-post-tool-use")

    def test_extract_usage_claude_and_codex_lines(self):
        raw = '{"type":"result","usage":{"input_tokens":1200,"output_tokens":300,"cache_read_input_tokens":48000,"cache_creation_input_tokens":500}}\n'
        u = run_ab.extract_usage(raw)
        self.assertEqual(u, {"input": 1200, "output": 300, "cache_read": 48000, "cache_write": 500})

    def test_score_calculations_and_markdown(self):
        u = {"input": 1000, "output": 500, "cache_read": 98000, "cache_write": 1000}
        self.assertAlmostEqual(score_ab.cache_hit_pct(u), 98.0, places=2)
        self.assertEqual(score_ab.billable_tokens(u), 2500)
        md = score_ab.render_table(
            [
                {
                    "task": "debug-reverse",
                    "arm": "off",
                    "accepted": True,
                    "model": "sonnet",
                    "usage": u,
                    "compacted_runs": 0,
                    "compactor_cut_bytes": 0,
                    "retrieved_bytes": 0,
                },
                {
                    "task": "debug-reverse",
                    "arm": "on",
                    "accepted": True,
                    "model": "sonnet",
                    "usage": {"input": 600, "output": 400, "cache_read": 98000, "cache_write": 700},
                    "compacted_runs": 1,
                    "compactor_cut_bytes": 12400,
                    "retrieved_bytes": 0,
                },
            ]
        )
        self.assertIn("Cache Hit %", md)
        self.assertIn("98.0%", md)
        self.assertIn("12,400 B", md)
        self.assertIn("**overall**", md)
        self.assertIn("Stratified Bootstrap (95% CI, 10,000 resamples, seed `20261029`)", md)
        self.assertIn("+32.0%", md)
        self.assertNotIn("USD", md)
        header, sep = md.splitlines()[:2]
        self.assertEqual(header.count("|"), sep.count("|"))

    def test_stratified_bootstrap_ci_deterministic_and_accurate(self):
        records = []
        # Task A: off mean = 1000, on mean = 700; Task B: off mean = 2000, on mean = 1400
        # Combined billable savings = 1 - (700 + 1400) / (1000 + 2000) = 0.30 exactly.
        # Cache read delta: off mean sum = 30000, on mean sum = 27000 -> -0.10 exactly.
        for val_off, val_on, cr_off, cr_on in [
            (950, 680, 9800, 8800),
            (1000, 700, 10000, 9000),
            (1050, 720, 10200, 9200),
        ]:
            records.append(
                {
                    "task": "task-a",
                    "arm": "off",
                    "accepted": True,
                    "usage": {"input": val_off, "output": 0, "cache_write": 0, "cache_read": cr_off},
                    "compactor_cut_bytes": 0,
                }
            )
            records.append(
                {
                    "task": "task-a",
                    "arm": "on",
                    "accepted": True,
                    "usage": {"input": val_on, "output": 0, "cache_write": 0, "cache_read": cr_on},
                    "compactor_cut_bytes": 4096,
                }
            )
        for val_off, val_on, cr_off, cr_on in [
            (1900, 1350, 19500, 17500),
            (2000, 1400, 20000, 18000),
            (2100, 1450, 20500, 18500),
        ]:
            records.append(
                {
                    "task": "task-b",
                    "arm": "off",
                    "accepted": True,
                    "usage": {"input": val_off, "output": 0, "cache_write": 0, "cache_read": cr_off},
                    "compactor_cut_bytes": 0,
                }
            )
            records.append(
                {
                    "task": "task-b",
                    "arm": "on",
                    "accepted": True,
                    "usage": {"input": val_on, "output": 0, "cache_write": 0, "cache_read": cr_on},
                    "compactor_cut_bytes": 8192,
                }
            )

        s1 = score_ab.summarize(records)
        s2 = score_ab.summarize(records)
        self.assertEqual(s1["billable_savings_ci"], s2["billable_savings_ci"])
        self.assertEqual(s1["cache_read_delta_ci"], s2["cache_read_delta_ci"])

        bill_ci = s1["billable_savings_ci"]
        self.assertAlmostEqual(bill_ci["point"], 0.30, places=6)
        self.assertEqual(bill_ci["resamples"], 10_000)
        self.assertEqual(bill_ci["seed"], 20261029)
        self.assertGreater(bill_ci["ci_low"], 0.20)
        self.assertLessEqual(bill_ci["ci_low"], bill_ci["point"])
        self.assertGreaterEqual(bill_ci["ci_high"], bill_ci["point"])
        self.assertLess(bill_ci["ci_high"], 0.40)

        cr_ci = s1["cache_read_delta_ci"]
        self.assertAlmostEqual(cr_ci["point"], -0.10, places=6)
        self.assertLessEqual(cr_ci["ci_low"], cr_ci["point"])
        self.assertGreaterEqual(cr_ci["ci_high"], cr_ci["point"])

        overall_on = s1["overall"]["on"]
        self.assertEqual(overall_on["compacted_runs"], 6)
        self.assertEqual(overall_on["bytes_saved"], 3 * (4096 + 8192))
        self.assertEqual(overall_on["acceptance"], 1.0)
        self.assertEqual(overall_on["billable_tokens"], 3 * (700 + 1400))
        self.assertEqual(overall_on["cache_reads"], 3 * (9000 + 18000))

    def test_stratified_bootstrap_handles_dry_run_zeros(self):
        dry = [
            {"task": "t1", "arm": "off", "accepted": None, "usage": {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0}},
            {"task": "t1", "arm": "on", "accepted": None, "usage": {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0}},
        ]
        summary = score_ab.summarize(dry)
        self.assertIsNone(summary["billable_savings_ci"])
        self.assertIsNone(summary["cache_read_delta_ci"])
        md = score_ab.render_table(dry)
        self.assertIn("n/a (insufficient paired baseline)", md)


if __name__ == "__main__":
    unittest.main()
