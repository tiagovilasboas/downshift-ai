# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Task manifest (fixtures/<id>/task.json): load, validate, discover."""

import json
import os
import re
import sys

from .families import FAMILIES

SCHEMA_VERSION = 1
MANIFEST_NAME = "task.json"
STRATA = ("heavy", "secondary", "realistic", "ordinary", "example")
LEVERS = ("compactor", "balanced", "postrun", "ccr", "mcp", "routing", "none")
LICENCES = ("MIT", "BSD-2-Clause", "BSD-3-Clause", "Apache-2.0")
MAX_RUN_TIMEOUT_S = 2700  # the 45-minute run cap of the protocol
_ID = re.compile(r"^[a-z0-9][a-z0-9-]*$")
_SHA = re.compile(r"^[0-9a-f]{64}$")
_ENTRY = re.compile(r"^(\.\./[a-z0-9][a-z0-9-]*/)?[A-Za-z0-9_]+\.py$")
_PROFILE_KEYS = {"families", "calls", "tool_bytes", "sizes"}
_SIZE_NAME = re.compile(r"^[a-z0-9_]+$")
_KEYS = {"schema", "id", "title", "stratum", "prompt_file", "generator", "visible_test", "judge",
         "solve", "restore", "timeout_s", "target_levers", "tool_output_profile", "toolchain", "licence"}


class ManifestError(ValueError):
    """Raised by load_manifest; .errors lists every problem found."""

    def __init__(self, path: str, errors: list):
        super().__init__(f"{path}: " + "; ".join(errors))
        self.errors = errors


def load_manifest(task_dir: str) -> dict:
    """Reads and validates <task_dir>/task.json; raises ManifestError."""
    path = os.path.join(task_dir, MANIFEST_NAME)
    try:
        with open(path, encoding="utf-8") as fh:
            data = json.load(fh)
    except (OSError, ValueError) as exc:
        raise ManifestError(path, [f"unreadable: {exc}"]) from exc
    errors = validate_manifest(data, task_dir)
    if errors:
        raise ManifestError(path, errors)
    return data


def discover_tasks(fixtures_dir: str) -> list:
    """Task dirs under fixtures_dir that hold a task.json, sorted by name."""
    out = []
    for name in sorted(os.listdir(fixtures_dir)):
        d = os.path.join(fixtures_dir, name)
        if os.path.isfile(os.path.join(d, MANIFEST_NAME)):
            out.append(d)
    return out


def entry_path(task_dir: str, manifest: dict, role: str) -> str:
    """Absolute script path for role 'generator', 'judge' or 'solve'."""
    return os.path.normpath(os.path.join(task_dir, *manifest[role]["entry"].split("/")))


def expand_argv(argv: list, python: str = "") -> list:
    """Replaces the '{python}' token with the running interpreter."""
    exe = python or sys.executable
    return [exe if a == "{python}" else a for a in argv]


def validate_manifest(data, task_dir: str | None = None) -> list:
    """Every schema problem as a message; [] means valid.

    With task_dir, also checks the id matches the directory name and that the
    prompt, entry scripts and vendored files exist.
    """
    if not isinstance(data, dict):
        return ["manifest is not an object"]
    e = []
    _need(e, data, "schema", int)
    if data.get("schema") not in (None, SCHEMA_VERSION):
        e.append(f"schema must be {SCHEMA_VERSION}")
    e += [f"unknown key {k}" for k in sorted(set(data) - _KEYS)]
    if _need(e, data, "id", str) and not _ID.match(data["id"]):
        e.append("id must match [a-z0-9][a-z0-9-]*")
    _need(e, data, "title", str)
    if _need(e, data, "stratum", str) and data["stratum"] not in STRATA:
        e.append(f"stratum must be one of {STRATA}")
    if _need(e, data, "prompt_file", str):
        _relpath(e, "prompt_file", data["prompt_file"])
    _check_generator(e, data.get("generator"))
    for role in ("judge", "solve"):
        _check_entry(e, role, data.get(role))
    j = data.get("judge")
    if isinstance(j, dict) and not _posint(j.get("timeout_s")):
        e.append("judge.timeout_s must be a positive int")
    _check_visible(e, data.get("visible_test"))
    if _need(e, data, "restore", list):
        if not data["restore"]:
            e.append("restore must list at least one test or config file")
        for p in data["restore"]:
            _relpath(e, "restore", p)
    if not _posint(data.get("timeout_s")) or data["timeout_s"] > MAX_RUN_TIMEOUT_S:
        e.append(f"timeout_s must be an int in 1..{MAX_RUN_TIMEOUT_S}")
    if _need(e, data, "target_levers", list) and (not data["target_levers"] or any(x not in LEVERS for x in data["target_levers"])):
        e.append(f"target_levers must be a non-empty subset of {LEVERS}")
    _check_profile(e, data.get("tool_output_profile"))
    if _need(e, data, "toolchain", dict) and any(not isinstance(v, str) for v in data["toolchain"].values()):
        e.append("toolchain values must be version strings")
    _check_licence(e, data.get("licence"))
    if task_dir and not e:
        e += _check_files(data, task_dir)
    return e


def _need(e, data, key, typ) -> bool:
    v = data.get(key)
    if v is None or not isinstance(v, typ) or isinstance(v, bool):
        e.append(f"{key} missing or not {typ.__name__}")
        return False
    return True


def _posint(v) -> bool:
    return isinstance(v, int) and not isinstance(v, bool) and v > 0


def _relpath(e, key, p):
    if not isinstance(p, str) or not p or p.startswith("/") or "\\" in p or ":" in p or ".." in p.split("/"):
        e.append(f"{key}: {p!r} must be a relative '/'-separated path without '..'")


def _check_entry(e, role, v):
    if not isinstance(v, dict) or not isinstance(v.get("entry"), str) or not _ENTRY.match(v["entry"]):
        e.append(f"{role}.entry must be 'name.py' or '../<task-id>/name.py'")


def _check_generator(e, g):
    _check_entry(e, "generator", g)
    if not isinstance(g, dict):
        return
    s = g.get("seed")
    if not isinstance(s, int) or isinstance(s, bool) or s < 0:
        e.append("generator.seed must be a non-negative int")
    if not isinstance(g.get("params"), dict):
        e.append("generator.params must be an object")
    if not isinstance(g.get("workspace_sha256"), str) or not _SHA.match(g["workspace_sha256"]):
        e.append("generator.workspace_sha256 must be 64 lower-case hex chars")


def _check_visible(e, v):
    if not isinstance(v, dict) or not isinstance(v.get("argv"), list) or not v["argv"] or any(not isinstance(a, str) for a in v["argv"]):
        e.append("visible_test.argv must be a non-empty list of strings")
        return
    _relpath(e, "visible_test.cwd", v.get("cwd", "."))


def _check_profile(e, p):
    if not isinstance(p, dict):
        e.append("tool_output_profile must be an object")
        return
    fams = p.get("families")
    if not isinstance(fams, list) or not fams or any(f not in FAMILIES for f in fams):
        e.append("tool_output_profile.families must be a non-empty subset of FAMILIES")
    for key in ("calls", "tool_bytes"):
        r = p.get(key)
        if not (isinstance(r, list) and len(r) == 2 and all(_posint(x) for x in r) and r[0] <= r[1]):
            e.append(f"tool_output_profile.{key} must be [min, max] positive ints")
    e += [f"unknown key tool_output_profile.{k}" for k in sorted(set(p) - _PROFILE_KEYS)]
    sizes = p.get("sizes", {})
    if not isinstance(sizes, dict) or any(not _SIZE_NAME.match(str(k)) or not _posint(v) for k, v in sizes.items()):
        e.append("tool_output_profile.sizes must map [a-z0-9_]+ names to positive ints")


def _check_licence(e, lic):
    if not isinstance(lic, dict) or lic.get("generated") not in LICENCES:
        e.append(f"licence.generated must be one of {LICENCES}")
        return
    vend = lic.get("vendored", [])
    if not isinstance(vend, list):
        e.append("licence.vendored must be a list")
        return
    for i, v in enumerate(vend):
        if not isinstance(v, dict) or v.get("licence") not in LICENCES or not isinstance(v.get("source"), str) \
                or not _SHA.match(str(v.get("sha256", ""))):
            e.append(f"licence.vendored[{i}] needs path, source, sha256 and an allowed licence")
        else:
            _relpath(e, f"licence.vendored[{i}].path", v.get("path"))


def _check_files(data, task_dir) -> list:
    e = []
    if os.path.basename(os.path.normpath(task_dir)) != data["id"]:
        e.append("id must equal the task directory name")
    if not os.path.isfile(os.path.join(task_dir, *data["prompt_file"].split("/"))):
        e.append("prompt_file not found")
    for role in ("generator", "judge", "solve"):
        if not os.path.isfile(entry_path(task_dir, data, role)):
            e.append(f"{role}.entry not found")
    for v in data["licence"].get("vendored", []):
        if not os.path.isfile(os.path.join(task_dir, *v["path"].split("/"))):
            e.append(f"vendored file not found: {v['path']}")
    return e
