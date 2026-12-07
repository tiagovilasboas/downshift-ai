# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""No answers in the workspace: what the agent can see must not carry the task's secrets.

Secret files: judge and solve entries and every non-empty file under hidden/.
Secret strings: hidden/secrets.json, a JSON list of strings of 8+ characters
(answers, keys, hidden inputs a generator derives files from).
"""

import json
import os

from .hashing import sha256_file, tree_hashes
from .manifest import entry_path

SECRETS_FILE = "secrets.json"
MIN_SECRET_LEN = 8


def secret_strings(task_dir: str) -> list:
    """The strings of <task>/hidden/secrets.json ([] when absent); ValueError on a bad file."""
    path = os.path.join(task_dir, "hidden", SECRETS_FILE)
    if not os.path.isfile(path):
        return []
    with open(path, encoding="utf-8") as fh:
        data = json.load(fh)
    if not isinstance(data, list) or any(not isinstance(s, str) or len(s) < MIN_SECRET_LEN for s in data):
        raise ValueError(f"{path}: must be a list of strings of {MIN_SECRET_LEN}+ characters")
    return data


def secret_hashes(task_dir: str, manifest: dict) -> dict:
    """{sha256: name} of the judge, solve and every non-empty hidden/ file."""
    out = {}
    for role in ("judge", "solve"):
        out[sha256_file(entry_path(task_dir, manifest, role))] = manifest[role]["entry"]
    hidden = os.path.join(task_dir, "hidden")
    if os.path.isdir(hidden):
        for rel, digest in tree_hashes(hidden).items():
            if "__pycache__" not in rel.split("/") and os.path.getsize(os.path.join(hidden, *rel.split("/"))):
                out[digest] = "hidden/" + rel
    return out


def leak_report(root: str, task_dir: str, manifest: dict) -> list:
    """Sorted '<path>: <what>' lines for each file under root that leaks a secret.

    root is a workspace or any dir the agent can read (for example the bundle
    an MCP stub serves). A file leaks when its bytes equal a secret file or
    contain a secret string. [] means clean.
    """
    hashes = secret_hashes(task_dir, manifest)
    needles = [s.encode("utf-8") for s in secret_strings(task_dir)]
    out = []
    for rel, digest in tree_hashes(root).items():
        if digest in hashes:
            out.append(f"{rel}: copy of {hashes[digest]}")
            continue
        with open(os.path.join(root, *rel.split("/")), "rb") as fh:
            data = fh.read()
        if any(n in data for n in needles):
            out.append(f"{rel}: contains a hidden/{SECRETS_FILE} string")
    return sorted(out)
