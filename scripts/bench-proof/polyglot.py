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
import socket
import subprocess
import tempfile
import time

PYFAIL, PYPASS, CRATE, NODEPKG, CORPUS, MAKEDIR, DIFFDIR = "pyfail", "pypass", "crate", "nodepkg", "corpus", "makedir", "diffdir"
LINTMOD, ESLINTDIR, BUNDIR, WEB = "lintmod", "eslintdir", "bundir", "web"
FIXTURES = "fixtures"
PORT = 18765  # local static server for the curl and wget rows; loopback only, no internet
SERVER_UP = False
# Lint rows: both tools rewrite each issue row (moved columns, grouped by file),
# so a literal issue line never survives either one and would only count as
# lost. The failure line both must keep is the run's issue count.
GOLINT_FAIL = r"^\d+ issues?[.:]"
ESLINT_FAIL = r"^\s*\u2716 \d+ problems?"
BIG_LOG_FAILURE = "2026-01-01T00:00:00Z ERROR deploy failed: migration 0042 did not apply"
BIG_LOG_FAIL = r"ERROR deploy failed"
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


def lint_module(root: str) -> None:
    """A Go module with deliberate lint findings (unchecked errors, unused code) for golangci-lint."""
    write(os.path.join(root, "go.mod"), "module h2hlint\n\ngo 1.21\n")
    for i in range(8):
        body = 'package h2hlint\n\nimport "os"\n\n'
        for n in range(4):
            body += (f"func open{i:02d}x{n}(p string) {{\n\tf, _ := os.Open(p)\n\tos.Remove(p)\n\t_ = f\n}}\n\n"
                     f"func Keep{i:02d}x{n}() int {{\n\treturn {i * 4 + n}\n}}\n\n")
        write(os.path.join(root, f"unit_{i:02d}.go"), body)


def eslint_project(root: str) -> None:
    """JavaScript files that break three core rules, with a config that imports nothing."""
    write(os.path.join(root, "eslint.config.js"),
          'module.exports = [{\n  files: ["**/*.js"],\n  languageOptions: {sourceType: "commonjs", globals: {require: "readonly", module: "writable"}},\n'
          '  rules: {"no-unused-vars": "error", "no-undef": "error", "eqeqeq": "error"},\n}];\n')
    for i in range(6):
        body = ""
        for n in range(5):
            body += f"const unused{n} = {i + n};\nfunction check{n}(a) {{\n  return a == {n} || missing{n}(a);\n}}\n\n"
        write(os.path.join(root, "src", f"mod{i}.js"), body + "module.exports = {};\n")


def bun_package(root: str) -> None:
    """A package whose dependencies are local file: packages, so bun installs without a registry."""
    deps = {}
    for i in range(6):
        name = f"h2h-dep-{i}"
        write(os.path.join(root, "vendor", name, "package.json"), f'{{"name": "{name}", "version": "1.{i}.0"}}\n')
        write(os.path.join(root, "vendor", name, "index.js"), "module.exports = {};\n")
        deps[name] = f"file:./vendor/{name}"
    items = ",\n    ".join(f'"{k}": "{v}"' for k, v in deps.items())
    write(os.path.join(root, "package.json"),
          f'{{\n  "name": "h2h-bun",\n  "version": "1.0.0",\n  "dependencies": {{\n    {items}\n  }}\n}}\n')


def web_page(root: str) -> None:
    rows = "".join(f"    <tr><td>item-{i:03d}</td><td>{i * 7 % 101}</td></tr>\n" for i in range(60))
    write(os.path.join(root, "index.html"),
          "<!doctype html>\n<html>\n<head><title>h2h fixture</title></head>\n<body>\n  <h1>Fixture page</h1>\n"
          f"  <table>\n{rows}  </table>\n</body>\n</html>\n")
    # A log past the wrappers' hold limits (3 MB), with one failure line in the middle.
    log = "".join(f"2026-01-01T00:00:00Z info request {i:06d} served in 12ms\n" for i in range(27000))
    write(os.path.join(root, "big.log"), log + BIG_LOG_FAILURE + "\n" + log)


def serve(base: str):
    """Start a local-only static server on PORT over fixtures/web; None when it cannot bind."""
    global SERVER_UP
    proc = subprocess.Popen(["python3", "-m", "http.server", str(PORT), "--bind", "127.0.0.1", "--directory",
                             os.path.join(base, FIXTURES, WEB)], stdin=subprocess.DEVNULL,
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    for _ in range(20):
        if proc.poll() is not None:
            break
        try:
            socket.create_connection(("127.0.0.1", PORT), timeout=0.2).close()
            SERVER_UP = True
            return proc
        except OSError:
            time.sleep(0.1)
    proc.kill()
    return None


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
    lint_module(os.path.join(root, LINTMOD))
    eslint_project(os.path.join(root, ESLINTDIR))
    bun_package(os.path.join(root, BUNDIR))
    web_page(os.path.join(root, WEB))


def _answers(argv: list[str]) -> bool:
    try:
        return subprocess.run(argv, capture_output=True, stdin=subprocess.DEVNULL, timeout=PROBE_TIMEOUT).returncode == 0
    except (subprocess.TimeoutExpired, OSError):
        return False


def _golangci_lint_runs() -> bool:
    """golangci-lint can be on PATH yet built with an older Go than the toolchain, and then it only reports a
    "Running error". Lint a one-file module and require a normal run (exit 0 or 1)."""
    with tempfile.TemporaryDirectory() as tmp:
        write(os.path.join(tmp, "go.mod"), "module probe\n\ngo 1.21\n")
        write(os.path.join(tmp, "p.go"), 'package probe\n\nimport "os"\n\nvar _ = os.Args\n')
        try:
            p = subprocess.run(["golangci-lint", "run"], cwd=tmp, capture_output=True, text=True,
                               stdin=subprocess.DEVNULL, timeout=60)
        except (subprocess.TimeoutExpired, OSError):
            return False
        return p.returncode in (0, 1) and "Running error" not in p.stdout + p.stderr


PROBES = {
    "pytest-module": lambda: _answers(["python3", "-c", "import pytest"]),
    "docker": lambda: _answers(["docker", "info", "--format", "{{.ServerVersion}}"]),
    "kubectl": lambda: _answers(["kubectl", "get", "namespaces", "--request-timeout=2s"]),
    "golangci-lint": _golangci_lint_runs,
    "eslint": lambda: _answers(["eslint", "--version"]),
    "bun": lambda: _answers(["bun", "--version"]),
    "local-http": lambda: SERVER_UP,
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
        row("du -sh *", f"{FIXTURES}/{CORPUS}", ("du",)),
        row("du -h -d1", f"{FIXTURES}/{CORPUS}", ("du",)),
        row("git branch -a", "repo", ("git",)),
        row("git log --oneline -n 200", "repo", ("git",)),
        row("golangci-lint run", f"{FIXTURES}/{LINTMOD}", ("golangci-lint",), probe="golangci-lint", fail=GOLINT_FAIL),
        row("eslint .", f"{FIXTURES}/{ESLINTDIR}", ("eslint",), probe="eslint", fail=ESLINT_FAIL),
        row("bun pm ls", f"{FIXTURES}/{BUNDIR}", ("bun",), probe="bun", prep="bun install --no-progress"),
        row(f"curl -s http://127.0.0.1:{PORT}/index.html", FIXTURES, ("curl",), probe="local-http"),
        row(f"wget -qO- http://127.0.0.1:{PORT}/index.html", FIXTURES, ("wget",), probe="local-http"),
        row(f"curl -s http://127.0.0.1:{PORT}/big.log", FIXTURES, ("curl",), probe="local-http", fail=BIG_LOG_FAIL),
    ]
