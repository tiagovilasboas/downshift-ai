#!/usr/bin/env python3
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas — https://github.com/tiagovilasboas/downshift-ai
"""Polyglot suite of the head-to-head benchmark: offline fixture projects and the command rows.

Every fixture is generated from fixed seeds and counters (no timestamps, no network, no package
install), so two runs write the same files. A row is a dict: cmd, cwd (relative to the temp base),
needs (executables on PATH), probe (an optional name from PROBES), prep (shell run before every
execution instead of the one warm-up), fail (regex of the lines that must survive a failing run).
"""

from __future__ import annotations

import os
import random
import subprocess

PYFAIL, PYPASS, CRATE, NODEPKG, CORPUS, MAKEDIR, DIFFDIR = "pyfail", "pypass", "crate", "nodepkg", "corpus", "makedir", "diffdir"
FIXTURES = "fixtures"
PY_FAIL = r"^FAILED |^E\s+assert|test_\w+\.py:\d+"
RS_FAIL = r"FAILED|panicked at|left:|right:"
JS_FAIL = r"^\s*not ok|AssertionError|expected:|actual:"
LOG_FAIL = r"ERROR"
PROBE_TIMEOUT = 2


def write(path: str, text: str) -> None:
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(text)


def python_package(root: str, failing: bool) -> None:
    write(os.path.join(root, "calc.py"), "def add(a, b):\n    return a + b\n\n\ndef scale(a, k):\n    return a * k\n")
    for f in range(4):
        body = "from calc import add\n"
        for i in range(10):
            n = f * 10 + i
            body += f"\n\ndef test_add_{n:02d}():\n    assert add({n}, {n + 1}) == {2 * n + 1}\n"
        write(os.path.join(root, "tests", f"test_group_{f}.py"), body)
    if failing:
        write(os.path.join(root, "tests", "test_zz_broken.py"),
              "from calc import scale\n\n\ndef test_scale_breaks():\n    total = scale(6, 7)\n    assert total == 43\n")
    write(os.path.join(root, "conftest.py"), "")  # puts the package root on sys.path


def rust_crate(root: str) -> None:
    write(os.path.join(root, "Cargo.toml"), '[package]\nname = "h2h_crate"\nversion = "0.1.0"\nedition = "2021"\n')
    src = "pub fn add(a: i64, b: i64) -> i64 {\n    let unused = 3;\n    a + b\n}\n\n#[cfg(test)]\nmod tests {\n    use super::add;\n"
    for n in range(29):
        src += f"\n    #[test]\n    fn adds_{n:02d}() {{\n        assert_eq!(add({n}, 1), {n + 1});\n    }}\n"
    src += "\n    #[test]\n    fn adds_wrongly() {\n        assert_eq!(add(2, 2), 5);\n    }\n}\n"
    write(os.path.join(root, "src", "lib.rs"), src)


def node_package(root: str) -> None:
    write(os.path.join(root, "package.json"),
          '{\n  "name": "h2h-node",\n  "version": "1.0.0",\n  "scripts": {"test": "node --test"}\n}\n')
    write(os.path.join(root, "sum.js"), "exports.sum = (a, b) => a + b;\n")
    for f in range(3):
        body = "const test = require('node:test');\nconst assert = require('node:assert');\nconst { sum } = require('../sum');\n"
        for i in range(10):
            n = f * 10 + i
            body += f"\ntest('sums {n:02d}', () => {{\n  assert.strictEqual(sum({n}, 1), {n + 1});\n}});\n"
        if f == 2:
            body += "\ntest('sums wrongly', () => {\n  assert.strictEqual(sum(2, 2), 5);\n});\n"
        write(os.path.join(root, "test", f"group{f}.test.js"), body)


def corpus(root: str) -> None:
    rng = random.Random(20261130)
    words = "alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu".split()
    for i in range(120):
        lines = [" ".join(rng.choice(words) for _ in range(rng.randint(3, 9))) for _ in range(rng.randint(5, 80))]
        write(os.path.join(root, f"file_{i:03d}.txt"), "\n".join(lines) + "\n")
    log = []
    for i in range(260):
        level = rng.choice(("INFO", "INFO", "DEBUG", "WARN"))
        log.append(f"2026-01-01T00:{i // 60:02d}:{i % 60:02d}Z {level} worker-{rng.randint(1, 4)} "
                   f"handled request {i:05d} in {rng.randint(1, 90)}ms")
    log.insert(173, "2026-01-01T00:02:53Z ERROR worker-2 upstream refused connection to db-primary:5432")
    write(os.path.join(root, "logs", "app.log"), "\n".join(log) + "\n")


def makefile(root: str) -> None:
    body = "all: step\n\nstep:\n" + "".join(f"\techo building unit {i:02d} of the generated project\n" for i in range(60))
    write(os.path.join(root, "Makefile"), body)


def diff_trees(root: str) -> None:
    """Two versions of a small source tree: edits in most files, one file removed, one added."""
    rng = random.Random(20261201)
    for i in range(12):
        lines = [f"def handler_{i:02d}_{n:03d}(request):\n    return render(request, 'page_{n:03d}.html')\n" for n in range(40)]
        write(os.path.join(root, "old", "app", f"views_{i:02d}.py"), "\n".join(lines))
        if i == 11:
            continue
        new = list(lines)
        for n in rng.sample(range(40), 3 if i % 3 else 0):
            new[n] = new[n].replace("render(", "render_cached(")
        write(os.path.join(root, "new", "app", f"views_{i:02d}.py"), "\n".join(new))
    write(os.path.join(root, "new", "app", "urls.py"), "urlpatterns = []\n")


def generate(base: str) -> None:
    """Write every fixture under base/fixtures."""
    root = os.path.join(base, FIXTURES)
    python_package(os.path.join(root, PYFAIL), failing=True)
    python_package(os.path.join(root, PYPASS), failing=False)
    rust_crate(os.path.join(root, CRATE))
    node_package(os.path.join(root, NODEPKG))
    corpus(os.path.join(root, CORPUS))
    makefile(os.path.join(root, MAKEDIR))
    diff_trees(os.path.join(root, DIFFDIR))


def _answers(argv: list[str]) -> bool:
    try:
        return subprocess.run(argv, capture_output=True, stdin=subprocess.DEVNULL, timeout=PROBE_TIMEOUT).returncode == 0
    except (subprocess.TimeoutExpired, OSError):
        return False


PROBES = {
    "pytest-module": lambda: _answers(["python3", "-c", "import pytest"]),
    "docker": lambda: _answers(["docker", "info", "--format", "{{.ServerVersion}}"]),
    "kubectl": lambda: _answers(["kubectl", "get", "namespaces", "--request-timeout=2s"]),
}


def row(cmd: str, cwd: str, needs: tuple = (), probe: str = "", prep: str = "", fail: str = "") -> dict:
    return {"cmd": cmd, "cwd": cwd, "needs": needs, "probe": probe, "prep": prep, "fail": fail}


def rows() -> list[dict]:
    py, ok = f"{FIXTURES}/{PYFAIL}", f"{FIXTURES}/{PYPASS}"
    rs, js = f"{FIXTURES}/{CRATE}", f"{FIXTURES}/{NODEPKG}"
    touch = "touch src/lib.rs"
    return [
        row("pytest", py, ("pytest",), fail=PY_FAIL),
        row("pytest -q", py, ("pytest",), fail=PY_FAIL),
        row("pytest -x", py, ("pytest",), fail=PY_FAIL),
        row("python3 -m pytest -x", py, ("python3",), probe="pytest-module", fail=PY_FAIL),
        row("pytest -v", py, ("pytest",), fail=PY_FAIL),
        row("pytest", ok, ("pytest",)),
        row("pytest -q", ok, ("pytest",)),
        row("cargo build", rs, ("cargo",), prep=touch),
        row("cargo test", rs, ("cargo",), prep=touch, fail=RS_FAIL),
        row("cargo clippy", rs, ("cargo", "cargo-clippy"), prep=touch),
        row("npm test", js, ("npm", "node"), fail=JS_FAIL),
        row("node --test", js, ("node",), fail=JS_FAIL),
        row('rg -n "def test_" .', py, ("rg",)),
        row("git log --stat -5", "repo", ("git",)),
        row("git diff --stat HEAD~5", "repo", ("git",)),
        row("wc -l file_*.txt", f"{FIXTURES}/{CORPUS}", ("wc",)),
        row("cat logs/app.log", f"{FIXTURES}/{CORPUS}", ("cat",), fail=LOG_FAIL),
        row("tree", py, ("tree",)),
        row("make", f"{FIXTURES}/{MAKEDIR}", ("make",)),
        row("docker ps -a", FIXTURES, ("docker",), probe="docker"),
        row("kubectl get pods -A", FIXTURES, ("kubectl",), probe="kubectl"),
        row("diff -ru old new", f"{FIXTURES}/{DIFFDIR}", ("diff",)),
    ]
