# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Hardened hidden check for Go tasks: `go test -json`, parsed by the judge.

go_check rejects a scratch tree with a go.mod or go.work other than the root
go.mod, or whose `go list ./...` differs from pristine's; then runs go test -json
on pristine's package list and requires every expected test to report pass, no
test or package to fail, and exit 0. A TestMain that forces exit 0 still leaves
the failing test's "fail" event; an init or TestMain that exits before the tests
leaves no "pass" event; both reject.

Every go command go_check runs uses a fresh GOCACHE in a judge temp dir, so a
build cache the agent could write never feeds the judge. go test gets
-timeout=max(1, timeout_s - 90)s, so cmd/go kills a hung test binary itself;
run_capped kills the whole tree at timeout_s anyway.
"""

import json
import os
import tempfile

from .judging import Verdict, command_check, run_capped
from .workspace import clean_env

_MODULE_FILES = ("go.mod", "go.work")


def go_env(extra: dict | None = None) -> dict:
    """clean_env plus a Go env that ignores host config and never hits the network."""
    env = clean_env()
    env.update({"GOENV": "off", "GOFLAGS": "", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOPROXY": "off"})
    env.update(extra or {})
    return env


def stray_modules(root: str) -> list:
    """Sorted '/'-paths of every go.mod or go.work under root except the root go.mod."""
    out = []
    for dirpath, dirnames, filenames in os.walk(root):
        dirnames.sort()
        for name in filenames:
            rel = os.path.relpath(os.path.join(dirpath, name), root).replace(os.sep, "/")
            if name in _MODULE_FILES and rel != "go.mod":
                out.append(rel)
    return sorted(out)


def go_packages(root: str, *, timeout_s: int = 120, env: dict | None = None) -> list | None:
    """Sorted import paths of `go list ./...` in root, or None when go list fails."""
    code, out, _ = run_capped(["go", "list", "./..."], cwd=root, timeout_s=timeout_s, env=env or go_env())
    if code != 0:
        return None
    return sorted(line.strip() for line in out.splitlines() if line.strip())


def parse_go_test_json(stdout: str) -> dict:
    """{"<pkg> <Test>": status, "<pkg>": status} from go test -json; the last pass/fail/skip wins.

    Non-JSON lines (build errors) are ignored; a package that did not build
    reports "fail" through its own event.
    """
    out = {}
    for line in stdout.splitlines():
        try:
            ev = json.loads(line)
        except ValueError:
            continue
        if not isinstance(ev, dict) or ev.get("Action") not in ("pass", "fail", "skip"):
            continue
        key = ev.get("Package", "") + (" " + ev["Test"] if ev.get("Test") else "")
        out[key] = ev["Action"]
    return out


def go_check(scratch: str, pristine: str, expected: dict, *, timeout_s: int, env: dict | None = None) -> Verdict:
    """expected: {import path: [test names]}; every name must pass (subtests as 'TestX/case').

    Runs on scratch (the judge's copy, hidden _test.go files already written in);
    pristine fixes the package list. env's GOCACHE is always replaced by a
    private temp dir.
    """
    with tempfile.TemporaryDirectory(prefix="ds-gocache-") as cache:
        env = dict(env or go_env())
        env["GOCACHE"] = cache
        return _go_check(scratch, pristine, expected, timeout_s=timeout_s, env=env)


def _go_check(scratch: str, pristine: str, expected: dict, *, timeout_s: int, env: dict) -> Verdict:
    stray = stray_modules(scratch)
    if stray:
        return Verdict(False, "extra module files: " + ", ".join(stray[:5]))
    want = go_packages(pristine, env=env)
    if want is None:
        raise RuntimeError("go list failed on the pristine workspace")
    got = go_packages(scratch, env=env)
    if got != want:
        return Verdict(False, "package list differs from pristine")
    unknown = sorted(set(expected) - set(want))
    if unknown:
        raise ValueError(f"expected tests in packages that do not exist: {unknown}")
    required = sorted([p for p in expected if expected[p]] + [f"{p} {t}" for p, ts in expected.items() for t in ts])
    if not required:
        raise ValueError("go_check needs at least one expected test")
    t = int(timeout_s)
    go_timeout = f"-timeout={max(1, t // 2, t - 90)}s"
    return command_check(["go", "test", "-json", "-count=1", go_timeout, *want], cwd=scratch, timeout_s=timeout_s,
                         parse=parse_go_test_json, required=required, env=env)
