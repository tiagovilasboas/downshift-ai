#!/usr/bin/env python3
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas — https://github.com/tiagovilasboas/downshift-ai
"""More command families for the polyglot suite: prettier, npm/pnpm list, go build/vet/test, uv pip list.

Same contract as polyglot.py: fixtures from fixed counters only (no timestamps, no network), rows built
with polyglot.row. The package-manager rows install from local file: packages or local wheels in their
prep step, offline; a tool that cannot run here fails its probe and the row is skipped.
"""

from __future__ import annotations

import base64
import hashlib
import os
import zipfile

import polyglot
from polyglot import FIXTURES, row, write

PRETTIERDIR, NPMDIR, PNPMDIR, GOBUILD, GOVET, GOTEST, UVDIR = (
    "prettierdir", "npmdir", "pnpmdir", "gobuild", "govet", "gotest", "uvdir")
# The path is the failure; the "[warn] " prefix and the closing advice are not.
PRETTIER_FAIL = r"^\[warn\] (\S+\.\w+)$"
GO_ERR_FAIL = r"^\S+\.go:\d+:\d+: "
GO_TEST_FAIL = r"--- FAIL|_test\.go:\d+:"
DEPS = 10
WHEELS = 18


def prettier_project(root: str) -> None:
    """JS and TS files with cramped spacing and double quotes, so prettier --check lists each one."""
    for i in range(8):
        ext = "ts" if i % 2 else "js"
        typ = ": number" if ext == "ts" else ""
        body = "".join(f'const value{n}={{a:{i},b:[{n},{n + 1},{n + 2}],c:"text-{n}"}}\n'
                       f"function pick{n}(x{typ}){{return x+value{n}.b[0]}}\n" for n in range(4))
        write(os.path.join(root, "src", f"part{i}.{ext}"), body)
    write(os.path.join(root, "src", "clean.js"), 'export const ready = "yes";\n')


def file_deps_package(root: str, name: str) -> None:
    """A package whose dependencies are local file: packages, so npm and pnpm install without a registry."""
    deps = {}
    for i in range(DEPS):
        dep = f"h2h-local-{i:02d}"
        write(os.path.join(root, "vendor", dep, "package.json"),
              f'{{"name": "{dep}", "version": "2.{i}.0", "main": "index.js"}}\n')
        write(os.path.join(root, "vendor", dep, "index.js"), "module.exports = {};\n")
        deps[dep] = f"file:./vendor/{dep}"
    items = ",\n    ".join(f'"{k}": "{v}"' for k, v in deps.items())
    write(os.path.join(root, "package.json"),
          f'{{\n  "name": "{name}",\n  "version": "1.0.0",\n  "private": true,\n'
          f'  "dependencies": {{\n    {items}\n  }}\n}}\n')


def go_build_module(root: str) -> None:
    """Three packages that each fail to compile once, next to two that build."""
    write(os.path.join(root, "go.mod"), "module h2hbuild\n\ngo 1.21\n")
    broken = {"alpha": "\treturn undefinedName + n\n", "beta": '\treturn n + "one"\n'}
    for pkg in ("alpha", "beta", "gamma", "delta", "omega"):
        head = f"package {pkg}\n\n" + ('import "strings"\n\n' if pkg == "gamma" else "")
        body = broken.get(pkg, "\treturn n * 2\n")
        write(os.path.join(root, pkg, f"{pkg}.go"), head + f"func Double(n int) int {{\n{body}}}\n")


def go_vet_module(root: str) -> None:
    """Code that compiles but trips three vet analyzers: printf, assign and unreachable."""
    write(os.path.join(root, "go.mod"), "module h2hvet\n\ngo 1.21\n")
    write(os.path.join(root, "report.go"),
          'package h2hvet\n\nimport "fmt"\n\nfunc Report(name string, n int) int {\n'
          '\tfmt.Printf("%d items for %s\\n", name, n)\n\tn = n\n\treturn n\n\tfmt.Println("done")\n\treturn 0\n}\n')
    write(os.path.join(root, "ok.go"), "package h2hvet\n\nfunc Twice(n int) int {\n\treturn n * 2\n}\n")


def go_test_module(root: str) -> None:
    """Thirty passing tests and one failing, in one package, for go test -v."""
    write(os.path.join(root, "go.mod"), "module h2htest\n\ngo 1.21\n")
    write(os.path.join(root, "calc.go"), "package h2htest\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n")
    body = 'package h2htest\n\nimport "testing"\n'
    for n in range(30):
        body += (f"\nfunc TestAdd{n:02d}(t *testing.T) {{\n\tif got := Add({n}, 1); got != {n + 1} {{\n"
                 f'\t\tt.Fatalf("Add({n}, 1) = %d", got)\n\t}}\n}}\n')
    body += ('\nfunc TestAddWrongly(t *testing.T) {\n\tif got := Add(2, 2); got != 5 {\n'
             '\t\tt.Errorf("Add(2, 2) = %d, want 5", got)\n\t}\n}\n')
    write(os.path.join(root, "calc_test.go"), body)


def _wheel(path: str, dist: str, version: str) -> None:
    """A minimal pure-Python wheel with fixed zip timestamps, so its bytes never change."""
    pkg = dist.replace("-", "_")
    info = f"{pkg}-{version}.dist-info"
    files = {f"{pkg}/__init__.py": f'VERSION = "{version}"\n',
             f"{info}/METADATA": f"Metadata-Version: 2.1\nName: {dist}\nVersion: {version}\n",
             f"{info}/WHEEL": "Wheel-Version: 1.0\nGenerator: h2h\nRoot-Is-Purelib: true\nTag: py3-none-any\n"}
    record = ""
    for name, text in files.items():
        digest = base64.urlsafe_b64encode(hashlib.sha256(text.encode()).digest()).rstrip(b"=").decode()
        record += f"{name},sha256={digest},{len(text.encode())}\n"
    files[f"{info}/RECORD"] = record + f"{info}/RECORD,,\n"
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with zipfile.ZipFile(path, "w") as zf:
        for name, text in files.items():
            zf.writestr(zipfile.ZipInfo(name, date_time=(2026, 1, 1, 0, 0, 0)), text)


def uv_project(root: str) -> None:
    """Local wheels that uv installs into a fresh venv with --offline: no index, no network."""
    for i in range(WHEELS):
        dist, version = f"h2h-wheel-{i:02d}", f"0.{i}.{i % 3}"
        _wheel(os.path.join(root, "wheels", f"{dist.replace('-', '_')}-{version}-py3-none-any.whl"), dist, version)


def generate(base: str) -> None:
    """Write the fixtures of these rows under base/fixtures."""
    root = os.path.join(base, FIXTURES)
    prettier_project(os.path.join(root, PRETTIERDIR))
    file_deps_package(os.path.join(root, NPMDIR), "h2h-npm")
    file_deps_package(os.path.join(root, PNPMDIR), "h2h-pnpm")
    go_build_module(os.path.join(root, GOBUILD))
    go_vet_module(os.path.join(root, GOVET))
    go_test_module(os.path.join(root, GOTEST))
    uv_project(os.path.join(root, UVDIR))


PROBES = {
    "prettier": lambda: polyglot._answers(["prettier", "--version"]),
    "pnpm": lambda: polyglot._answers(["pnpm", "--version"]),
    "uv": lambda: polyglot._answers(["uv", "--version"]),
}


def rows() -> list[dict]:
    fx = lambda d: f"{FIXTURES}/{d}"  # noqa: E731
    uv_prep = "uv venv -q --offline --allow-existing .venv && uv pip install -q --offline wheels/*.whl"
    return [
        row("prettier --check .", fx(PRETTIERDIR), ("prettier",), probe="prettier", fail=PRETTIER_FAIL),
        row("npm ls", fx(NPMDIR), ("npm", "node"), prep="npm install --offline --no-audit --no-fund --silent"),
        row("pnpm list", fx(PNPMDIR), ("pnpm",), probe="pnpm", prep="pnpm install --offline --silent"),
        row("go build ./...", fx(GOBUILD), ("go",), fail=GO_ERR_FAIL),
        row("go vet ./...", fx(GOVET), ("go",), fail=GO_ERR_FAIL),
        row("go test -v ./...", fx(GOTEST), ("go",), fail=GO_TEST_FAIL),
        row("uv pip list", fx(UVDIR), ("uv",), probe="uv", prep=uv_prep),
    ]
