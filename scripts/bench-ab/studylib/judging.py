# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Hardened hidden checks: tasks call these instead of trusting an exit code.

python_check runs judge-owned test copies with a judge-owned runner in a fresh
`python -I -B` and accepts only on a per-run nonce verdict; command_check runs a
command and requires named results from its parsed output. A Verdict is truthy
when accepted. Infra failures (missing interpreter or tool) raise, so judge_main
turns them into exit 2; agent-caused failures (timeout, crash, missing result)
are a rejected Verdict.
"""

import json
import os
import secrets
import shutil
import subprocess
import sys
import tempfile

from .workspace import clean_env

_RUNNER = os.path.join(os.path.dirname(os.path.abspath(__file__)), "pyrunner.py")
_TAIL = 2000


class Verdict:
    """accepted (bool), reason (one line) and detail (output tail)."""

    def __init__(self, accepted: bool, reason: str, detail: str = ""):
        self.accepted, self.reason, self.detail = accepted, reason, detail[-_TAIL:]

    def __bool__(self) -> bool:
        return self.accepted

    def __repr__(self) -> str:
        return f"Verdict({self.accepted!r}, {self.reason!r})"


def run_capped(argv: list, *, cwd: str, timeout_s: int, env: dict | None = None, stdin: bytes = b""):
    """Runs argv; returns (exit code or None on timeout, stdout text, stderr text), UTF-8 with errors replaced."""
    try:
        p = subprocess.run(argv, cwd=cwd, env=clean_env() if env is None else env, input=stdin,
                           capture_output=True, timeout=timeout_s)
    except subprocess.TimeoutExpired as exc:
        return None, _text(exc.stdout), _text(exc.stderr)
    return p.returncode, _text(p.stdout), _text(p.stderr)


def _text(raw) -> str:
    return (raw or b"").decode("utf-8", errors="replace").replace("\r\n", "\n")


def _copy_suite(src: str, dst_root: str, pattern: str) -> dict:
    """Copies a test file or dir into dst_root; returns the runner's {start, top, pattern}."""
    os.makedirs(dst_root)
    ignore = shutil.ignore_patterns("__pycache__", "*.pyc", "*.pyo")
    if os.path.isfile(src):
        shutil.copyfile(src, os.path.join(dst_root, os.path.basename(src)))
        return {"start": dst_root, "top": dst_root, "pattern": os.path.basename(src)}
    if not os.path.isdir(src):
        raise FileNotFoundError(f"test suite not found: {src}")
    dst = os.path.join(dst_root, os.path.basename(os.path.normpath(src)))
    shutil.copytree(src, dst, ignore=ignore)
    if os.path.isfile(os.path.join(dst, "__init__.py")):
        return {"start": dst, "top": dst_root, "pattern": pattern}
    return {"start": dst, "top": dst, "pattern": pattern}


def python_check(code_dirs: list, suites: list, expected: int, *, timeout_s: int,
                 cwd: str | None = None, pattern: str = "test*.py") -> Verdict:
    """Runs unittest suites against the code in code_dirs; accepts on a nonce verdict only.

    suites: judge-owned test files or dirs (the task's hidden/ files, or visible
    tests taken from the pristine tree). Each is copied to a private temp dir
    first; a dir loads modules matching pattern. code_dirs (the scratch copy, or
    parts of it) go after the stdlib and the suites on sys.path. expected is the
    exact test count. cwd defaults to the private dir; pass the scratch dir only
    when tests open workspace files by relative path.
    """
    if int(expected) < 1:
        raise ValueError("python_check needs expected >= 1")
    nonce = secrets.token_hex(16)
    with tempfile.TemporaryDirectory(prefix="ds-hidden-") as priv:
        runner = os.path.join(priv, "runner", "pyrunner.py")
        os.makedirs(os.path.dirname(runner))
        shutil.copyfile(_RUNNER, runner)
        cfg = {"nonce": nonce, "expected": int(expected), "cwd": os.path.abspath(cwd or priv),
               "code_dirs": [os.path.abspath(d) for d in code_dirs],
               "suites": [_copy_suite(os.path.abspath(s), os.path.join(priv, f"s{i}"), pattern)
                          for i, s in enumerate(suites)]}
        code, out, err = run_capped([sys.executable, "-I", "-B", runner], cwd=priv, timeout_s=timeout_s,
                                    stdin=json.dumps(cfg).encode("utf-8"))
    if code is None:
        return Verdict(False, f"hidden check timed out after {timeout_s}s", err)
    if code == 0 and f"DS-VERDICT {nonce} {int(expected)}" in out.splitlines():
        return Verdict(True, f"{expected} hidden tests passed", err)
    return Verdict(False, f"hidden check failed (exit {code}, no verdict)", err)


def command_check(argv: list, *, cwd: str, timeout_s: int, parse, required, env: dict | None = None) -> Verdict:
    """Runs argv and requires each name in required to report "pass".

    parse(stdout) -> {name: status}, status one of pass, fail, skip (or another
    string, which is not a pass). Accepts only when the exit code is 0, no
    result is "fail" and every required name is "pass": a zero-test run, an
    early exit or a missing result all reject.
    """
    required = list(required)
    code, out, err = run_capped(argv, cwd=cwd, timeout_s=timeout_s, env=env)
    if code is None:
        return Verdict(False, f"{argv[0]} timed out after {timeout_s}s", err)
    results = parse(out)
    failed = sorted(n for n, s in results.items() if s == "fail")
    missing = sorted(n for n in required if results.get(n) != "pass")
    if code != 0 or failed or missing:
        why = f"exit {code}; failed {failed[:5]}; not passed {missing[:5]}"
        return Verdict(False, why, out[-_TAIL // 2:] + err)
    return Verdict(True, f"{len(required)} required results passed", err)
