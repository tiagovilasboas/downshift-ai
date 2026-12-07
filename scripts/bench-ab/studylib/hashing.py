# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Content hashes for blobs, files and whole workspace trees."""

import hashlib
import os

_CHUNK = 1 << 16


def sha256_bytes(data: bytes) -> str:
    """Hex sha256 of raw bytes; the blob name in a capture."""
    return hashlib.sha256(data).hexdigest()


def sha256_file(path: str) -> str:
    """Hex sha256 of a file's bytes, read in binary (no newline translation)."""
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(_CHUNK), b""):
            h.update(chunk)
    return h.hexdigest()


def tree_hashes(root: str) -> dict:
    """Maps every regular file under root to its sha256.

    Keys are '/'-separated paths relative to root, so the map is the same on
    every OS. Directories and mtimes do not count; symlinks are refused.
    """
    out = {}
    for dirpath, dirnames, filenames in os.walk(root):
        dirnames.sort()
        for name in sorted(filenames):
            full = os.path.join(dirpath, name)
            if os.path.islink(full):
                raise ValueError(f"symlink in workspace: {name}")
            rel = os.path.relpath(full, root).replace(os.sep, "/")
            out[rel] = sha256_file(full)
    return out


def tree_sha256(root: str) -> str:
    """One sha256 for a whole tree: hash of the sorted 'path\\0sha\\n' lines."""
    h = hashlib.sha256()
    for rel, digest in sorted(tree_hashes(root).items()):
        h.update(rel.encode("utf-8") + b"\0" + digest.encode("ascii") + b"\n")
    return h.hexdigest()
