# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Workspace helpers: byte-exact writes, pristine regeneration, restore rule."""

import fnmatch
import json
import os
import shutil
import stat
import subprocess
import sys

from .hashing import sha256_file, tree_hashes
from .manifest import entry_path

# Variables that would let the host leak into a task script or a judged run.
_SCRUB_PREFIXES = ("PYTHON", "DOWNSHIFT_", "CLAUDE", "ANTHROPIC_", "CODEX_")


def write_file(root: str, rel: str, data) -> str:
    """Writes data under root at the '/'-separated rel path, byte-exact.

    str is encoded UTF-8 with its '\\n' kept as is (no os.linesep), so the
    bytes match on every OS. Returns the absolute path.
    """
    if rel.startswith("/") or "\\" in rel or ".." in rel.split("/"):
        raise ValueError(f"bad relative path: {rel!r}")
    path = os.path.join(root, *rel.split("/"))
    os.makedirs(os.path.dirname(path), exist_ok=True)
    raw = data.encode("utf-8") if isinstance(data, str) else bytes(data)
    with open(path, "wb") as fh:
        fh.write(raw)
    return path


def copy_tree(src: str, dst: str) -> None:
    """Copies a workspace; dst must not exist. Symlinks are copied as links."""
    shutil.copytree(src, dst, symlinks=True)


def clean_env() -> dict:
    """The host env minus interpreter, Downshift and harness variables."""
    return {k: v for k, v in os.environ.items() if not k.upper().startswith(_SCRUB_PREFIXES)}


def run_task_script(script: str, args: list, timeout_s: int = 600, cwd: str | None = None):
    """Runs a task script as `python -I -B script args`; returns CompletedProcess (UTF-8, errors replaced)."""
    return subprocess.run([sys.executable, "-I", "-B", script, *args], cwd=cwd, env=clean_env(),
                          capture_output=True, encoding="utf-8", errors="replace", timeout=timeout_s)


def generate_workspace(task_dir: str, manifest: dict, out: str, seed: int | None = None) -> None:
    """Runs the task generator with the manifest seed (or seed) and params into out."""
    g = manifest["generator"]
    args = ["--out", out, "--seed", str(g["seed"] if seed is None else seed),
            "--params", json.dumps(g["params"], sort_keys=True)]
    p = run_task_script(entry_path(task_dir, manifest, "generator"), args)
    if p.returncode != 0:
        raise RuntimeError(f"generator failed ({p.returncode}): {p.stderr.strip()[-500:]}")


def restore_match(rel: str, pattern: str) -> bool:
    """True when the '/'-separated rel path matches a restore pattern.

    A pattern without '/' matches the file name at any depth ('go.mod' is every
    go.mod, '*_test.go' every Go test file). A pattern with '/' matches the
    whole path, and its '*' also matches '/' ('tests/*' is everything under tests/).
    """
    if "/" in pattern:
        return fnmatch.fnmatchcase(rel, pattern)
    return fnmatch.fnmatchcase(rel.rsplit("/", 1)[-1], pattern)


def _files(root: str) -> list:
    out = []
    for dirpath, dirnames, filenames in os.walk(root):
        dirnames.sort()
        for name in sorted(filenames):
            out.append(os.path.relpath(os.path.join(dirpath, name), root).replace(os.sep, "/"))
    return out


def restore_paths(workspace: str, pristine: str, patterns: list) -> list:
    """Applies the restore rule; returns the sorted tampered paths.

    Every pristine file a pattern matches (restore_match) is copied back; it is
    tampered when it was missing or differed. A workspace file a pattern matches
    that pristine lacks is tampered too and is removed. A pattern that matches
    nothing in pristine is a task bug (ValueError).
    """
    pristine_files = tree_hashes(pristine)
    tampered = set()
    for pat in patterns:
        matched = [rel for rel in pristine_files if restore_match(rel, pat)]
        if not matched:
            raise ValueError(f"restore pattern matches no pristine file: {pat!r}")
        for rel in matched:
            dst = os.path.join(workspace, *rel.split("/"))
            if os.path.isdir(dst) and not os.path.islink(dst):
                shutil.rmtree(dst)
            if not os.path.isfile(dst) or sha256_file(dst) != pristine_files[rel]:
                tampered.add(rel)
            os.makedirs(os.path.dirname(dst), exist_ok=True)
            shutil.copyfile(os.path.join(pristine, *rel.split("/")), dst)
    for rel in _files(workspace):
        if rel not in pristine_files and any(restore_match(rel, pat) for pat in patterns):
            tampered.add(rel)
            os.remove(os.path.join(workspace, *rel.split("/")))
    return sorted(tampered)


def find_symlinks(root: str) -> list:
    """Sorted '/'-separated paths of every symlink (file or directory) under root."""
    out = []
    for dirpath, dirnames, filenames in os.walk(root):
        for name in dirnames + filenames:
            full = os.path.join(dirpath, name)
            if os.path.islink(full):
                out.append(os.path.relpath(full, root).replace(os.sep, "/"))
    return sorted(out)


def find_special_files(root: str) -> list:
    """Sorted '/'-separated paths of every entry under root that is not a regular file, dir or symlink.

    FIFOs, sockets and devices: copying one would block or fail, so the judge rejects them first.
    """
    out = []
    for dirpath, dirnames, filenames in os.walk(root):
        for name in dirnames + filenames:
            full = os.path.join(dirpath, name)
            mode = os.lstat(full).st_mode
            if not (stat.S_ISREG(mode) or stat.S_ISDIR(mode) or stat.S_ISLNK(mode)):
                out.append(os.path.relpath(full, root).replace(os.sep, "/"))
    return sorted(out)


def purge_bytecode(root: str) -> int:
    """Deletes every __pycache__ dir and *.pyc/*.pyo file under root; returns how many.

    A planted unchecked-hash or sourceless .pyc would otherwise replace a module.
    """
    n = 0
    for dirpath, dirnames, filenames in os.walk(root, topdown=True):
        for d in [d for d in dirnames if d == "__pycache__"]:
            shutil.rmtree(os.path.join(dirpath, d))
            dirnames.remove(d)
            n += 1
        for f in filenames:
            if f.endswith((".pyc", ".pyo")):
                os.remove(os.path.join(dirpath, f))
                n += 1
    return n
