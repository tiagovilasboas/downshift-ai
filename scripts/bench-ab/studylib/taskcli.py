# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Command-line mains for task scripts: generate.py, judge.py, solve.py.

A task script holds only its domain function and calls one of these, so every
task parses the same flags and follows the same exit codes:
  generator: 0 written, 2 error.   judge: 0 accepted, 1 rejected, 2 error.
  solve:     0 applied, 2 error.
"""

import argparse
import inspect
import json
import os
import tempfile
import traceback

from .manifest import load_manifest
from .rng import Rng
from .workspace import copy_tree, find_symlinks, generate_workspace, purge_bytecode, restore_paths

ACCEPTED, REJECTED, ERROR = 0, 1, 2


def generator_main(build, argv=None) -> int:
    """build(out_dir, rng, params) writes the workspace with write_file only."""
    ap = argparse.ArgumentParser(description="generate a task workspace")
    ap.add_argument("--out", required=True)
    ap.add_argument("--seed", required=True, type=int)
    ap.add_argument("--params", default="{}", help="JSON object; the manifest's generator.params")
    a = ap.parse_args(argv)
    try:
        if os.path.exists(a.out) and os.listdir(a.out):
            raise ValueError("--out must be missing or empty")
        os.makedirs(a.out, exist_ok=True)
        params = json.loads(a.params)
        if not isinstance(params, dict):
            raise ValueError("--params must be a JSON object")
        build(a.out, Rng(a.seed), params)
    except Exception:  # noqa: BLE001 - any failure is a generator error
        traceback.print_exc()
        return ERROR
    return 0


def judge_main(script_file: str, check, argv=None) -> int:
    """check(scratch, manifest[, pristine]) -> bool or judging.Verdict runs the hidden check.

    The agent workspace is never written: the judge copies it to a scratch dir,
    regenerates the pristine workspace, rejects any symlink, deletes Python
    bytecode, applies the restore rule (any tampered file rejects), then calls
    check on the scratch copy. A check that takes three arguments also gets the
    pristine dir. Use judging.python_check / gojudge.go_check inside check.
    """
    ap = argparse.ArgumentParser(description="judge a task workspace")
    ap.add_argument("--workspace", required=True)
    ap.add_argument("--task", default=os.path.dirname(os.path.abspath(script_file)),
                    help="task dir whose manifest applies (default: the script's dir)")
    a = ap.parse_args(argv)
    try:
        manifest = load_manifest(a.task)
        if not os.path.isdir(a.workspace):
            raise FileNotFoundError(f"workspace not found: {a.workspace}")
        with tempfile.TemporaryDirectory(prefix="ds-judge-") as tmp:
            pristine, scratch = os.path.join(tmp, "pristine"), os.path.join(tmp, "ws")
            generate_workspace(a.task, manifest, pristine)
            copy_tree(a.workspace, scratch)
            links = find_symlinks(scratch)
            if links:
                print("rejected: symlink " + ", ".join(links[:10]))
                return REJECTED
            purge_bytecode(scratch)
            tampered = restore_paths(scratch, pristine, manifest["restore"])
            if tampered:
                print("rejected: tampered " + ", ".join(tampered[:20]))
                return REJECTED
            args = (scratch, manifest, pristine) if _arity(check) >= 3 else (scratch, manifest)
            verdict = check(*args)
    except Exception:  # noqa: BLE001 - infra failure, the run becomes invalid
        traceback.print_exc()
        return ERROR
    if verdict:
        print("accepted")
        return ACCEPTED
    reason = getattr(verdict, "reason", "hidden check failed")
    detail = getattr(verdict, "detail", "")
    print(f"rejected: {reason}" + (f"\n{detail}" if detail else ""))
    return REJECTED


def _arity(fn) -> int:
    try:
        return len(inspect.signature(fn).parameters)
    except (TypeError, ValueError):
        return 2


def solve_main(apply, argv=None) -> int:
    """apply(workspace_dir) writes the known-good fix in place."""
    ap = argparse.ArgumentParser(description="apply the reference solution")
    ap.add_argument("--workspace", required=True)
    a = ap.parse_args(argv)
    try:
        apply(a.workspace)
    except Exception:  # noqa: BLE001
        traceback.print_exc()
        return ERROR
    return 0

