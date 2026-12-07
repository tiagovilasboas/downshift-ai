# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Tool families, size bands and the bytes-to-tokens rule.

Capture writes the family of each tool call with tool_family(); replay and the
report group by it. One definition, so both sides agree.
"""

import ntpath
import re
import shlex

FAMILIES = (
    "bash:test", "bash:build", "bash:vcs", "bash:search", "bash:read", "bash:other",
    "read", "grep", "glob", "mcp", "agent", "other",
)

# Bash families in priority order: a compound command takes the first that matches.
_PRIORITY = ("bash:test", "bash:build", "bash:vcs", "bash:search", "bash:read")
_TEST_RUNNERS = {"pytest", "vitest", "jest", "phpunit", "playwright", "cypress", "tsc", "mocha", "unittest"}
_TEST_SUBCMDS = {"go": {"test", "vet"}, "cargo": {"test"}, "npm": {"test"}, "pnpm": {"test"},
                 "yarn": {"test"}, "dart": {"test"}, "flutter": {"test"}, "make": {"test", "check"},
                 "gradle": {"test"}, "mvn": {"test"}, "npx": _TEST_RUNNERS}
_BUILD = {"make", "go", "cargo", "npm", "pnpm", "yarn", "gradle", "mvn", "next"}
_SEARCH = {"grep", "rg", "ag", "find", "fd", "ack"}
_READ = {"cat", "head", "tail", "sed", "awk", "less", "more", "wc", "ls", "tree", "nl", "jq"}
_SKIP = {"cd", "time", "env", "sudo", "nice", "command"}
_SPLIT = re.compile(r"&&|\|\||;|\n")
_ASSIGN = re.compile(r"^[A-Za-z_][A-Za-z0-9_]*=")
_BANDS = ((2 * 1024, "lt_2k"), (30 * 1024, "2k_30k"))


def tokens_from_bytes(nbytes: int) -> int:
    """The study's token estimate for raw bytes: ceil(bytes / 4)."""
    if nbytes < 0:
        raise ValueError("negative byte count")
    return (nbytes + 3) // 4


def size_band(nbytes: int) -> str:
    """'lt_2k' (< 2 KiB), '2k_30k' (< 30 KiB) or 'gt_30k'."""
    for limit, name in _BANDS:
        if nbytes < limit:
            return name
    return "gt_30k"


def tool_family(tool: str, tool_input: dict | None = None) -> str:
    """Family of one tool call, from its name and (for Bash) its command."""
    if tool == "Bash":
        return _bash_family(str((tool_input or {}).get("command", "")))
    if tool in ("Read", "NotebookRead"):
        return "read"
    if tool == "Grep":
        return "grep"
    if tool in ("Glob", "LS"):
        return "glob"
    if tool.startswith("mcp__"):
        return "mcp"
    if tool in ("Agent", "Task"):
        return "agent"
    return "other"


def _bash_family(command: str) -> str:
    found = {_segment_family(seg) for seg in _SPLIT.split(command)}
    for fam in _PRIORITY:
        if fam in found:
            return fam
    return "bash:other"


def _segment_family(segment: str) -> str:
    first = segment.split("|", 1)[0]
    try:  # non-posix mode keeps Windows backslashes; quotes are stripped below
        words = shlex.split(first, posix=False)
    except ValueError:
        words = first.split()
    words = [w.strip("'\"") for w in words if not _ASSIGN.match(w)]
    while words and words[0] in _SKIP:
        words = words[2:] if words[0] == "cd" else words[1:]
    if not words:
        return "bash:other"
    prog = ntpath.basename(words[0]).lower()
    for suffix in (".exe", ".cmd"):
        prog = prog[: -len(suffix)] if prog.endswith(suffix) else prog
    sub = words[1] if len(words) > 1 else ""
    if prog.startswith("python") and sub == "-m" and len(words) > 2:
        prog, sub = words[2], (words[3] if len(words) > 3 else "")
    if prog in _TEST_RUNNERS or sub in _TEST_SUBCMDS.get(prog, ()):
        return "bash:test"
    if prog in _BUILD:
        return "bash:build"
    if prog == "git":
        return "bash:vcs"
    if prog in _SEARCH:
        return "bash:search"
    if prog in _READ:
        return "bash:read"
    return "bash:other"
