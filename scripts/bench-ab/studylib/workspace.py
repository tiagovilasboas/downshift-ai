# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Workspace helpers: byte-exact writes, pristine regeneration, restore rule."""

import fnmatch
import json
import os
import shutil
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
    """Runs a task script as `python -I script args`; returns CompletedProcess."""
    return subprocess.run([sys.executable, "-I", script, *args], cwd=cwd, env=clean_env(),
                          capture_output=True, text=True, timeout=timeout_s)


def generate_workspace(task_dir: str, manifest: dict, out: str, seed: int | None = None) -> None:
    """Runs the task generator with the manifest seed (or seed) and params into out."""
    g = manifest["generator"]
    args = ["--out", out, "--seed", str(g["seed"] if seed is None else seed),
            "--params", json.dumps(g["params"], sort_keys=True)]
    p = run_task_script(entry_path(task_dir, manifest, "generator"), args)
    if p.returncode != 0:
        raise RuntimeError(f"generator failed ({p.returncode}): {p.stderr.strip()[-500:]}")


def restore_paths(workspace: str, pristine: str, patterns: list) -> list:
    """Applies the restore rule; returns the sorted tampered paths.

    Each pattern is an fnmatch pattern over '/'-separated paths of the pristine
    tree ('*' also matches '/'). A matched file that is missing or differs in
    the workspace is tampered. Every matched file is copied back from pristine.
    A pattern that matches nothing in pristine is a task bug (ValueError).
    """
    pristine_files = tree_hashes(pristine)
    tampered = []
    for pat in patterns:
        matched = [rel for rel in pristine_files if fnmatch.fnmatchcase(rel, pat)]
        if not matched:
            raise ValueError(f"restore pattern matches no pristine file: {pat!r}")
        for rel in matched:
            dst = os.path.join(workspace, *rel.split("/"))
            if not os.path.isfile(dst) or sha256_file(dst) != pristine_files[rel]:
                tampered.append(rel)
            os.makedirs(os.path.dirname(dst), exist_ok=True)
            shutil.copyfile(os.path.join(pristine, *rel.split("/")), dst)
    return sorted(set(tampered))
