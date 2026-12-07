# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Shared contract library for the full-stack token study (see ../study.md).

Stdlib only. Task scripts, capture and replay import it; none of them may
redefine what lives here.
"""

from .families import FAMILIES, size_band, tokens_from_bytes, tool_family
from .hashing import sha256_bytes, sha256_file, tree_hashes, tree_sha256
from .manifest import (
    ManifestError,
    discover_tasks,
    entry_path,
    expand_argv,
    load_manifest,
    validate_manifest,
)
from .rng import Rng
from .taskcli import ACCEPTED, ERROR, REJECTED, generator_main, judge_main, solve_main
from .workspace import (
    clean_env,
    copy_tree,
    generate_workspace,
    restore_paths,
    run_task_script,
    write_file,
)

__all__ = [
    "FAMILIES", "size_band", "tokens_from_bytes", "tool_family",
    "sha256_bytes", "sha256_file", "tree_hashes", "tree_sha256",
    "ManifestError", "discover_tasks", "entry_path", "expand_argv", "load_manifest", "validate_manifest",
    "Rng",
    "ACCEPTED", "REJECTED", "ERROR", "generator_main", "judge_main", "solve_main",
    "clean_env", "copy_tree", "generate_workspace", "restore_paths", "run_task_script", "write_file",
]
