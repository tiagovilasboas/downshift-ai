#!/usr/bin/env python3
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
"""Tokenize four fixed CLI outputs, then verify the cost of a full read-back."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile

import run as proof

CASES = {
    "diff_git_log_p": "git log -p",
    "diff_git_show": "git show",
    "log_go_test_v": "go test -v ./...",
    "matches_grep_rn": "grep -rn example .",
}
BASELINE = Path(__file__).with_name("token_baseline.json")


def require(condition, message):
    if not condition:
        raise ValueError(message)


def replay(binary, command, raw, root, exit_code=0):
    name = command.split()[0]
    exe = root / name
    exe.write_text('#!/bin/sh\n/bin/cat fixture.txt || exit 125\nexit %d\n' % exit_code)
    exe.chmod(0o700)
    (root / "fixture.txt").write_bytes(raw)
    state = root / "state"
    env = dict(HOME=str(root), PATH=str(root), DOWNSHIFT_STATE_DIR=str(state),
               CODEX_THREAD_ID="audit", CODEX_SESSION_ID="audit", LC_ALL="C")

    def invoke(*args):
        return subprocess.run([binary, *args], env=env, cwd=root,
                              capture_output=True, timeout=30)

    result = invoke("compactor", "--harness=codex", "--", *command.split())
    require(result.returncode == exit_code, f"{command} changed its exit code")
    emitted = result.stdout + result.stderr
    events = [e for e in proof.read_exec_events(state) if e.get("entry") == "direct"]
    require(len(events) == 1, f"{command} expected one direct event")
    event = events[0]
    require(event["raw_bytes"] == len(raw), f"{command} raw accounting mismatch")
    require(event["emitted_bytes"] + event.get("added_bytes", 0) == len(emitted),
            f"{command} emitted accounting mismatch")
    return emitted, event, invoke


def measure(binary, case, command, encoding):
    raw = (Path(proof.BALANCED_DIR) / (case + ".txt")).read_bytes()
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        emitted, event, invoke = replay(binary, command, raw, root)
        session, kept = proof.parse_retrieve_marker(emitted.decode())
        require(kept and kept == event.get("kept"), f"{case} missing or invalid marker")
        flags = ["--session=" + session] if session else []
        result = invoke("retrieve", *flags, kept)
        restored = result.stdout
        ok, reason = proof.verify_ccr_retrieve(raw, restored)
        require(result.returncode == 0 and ok, f"{case} read-back failed ({reason})")
        read = json.loads((root / "state/exec-retrievals.jsonl").read_text())
        require(read["bytes"] == len(restored) and read["kept"] == kept,
                f"{case} retrieval accounting mismatch")

    before, after, read_back = [len(encoding.encode_ordinary(data.decode()))
                                for data in (raw, emitted, restored)]
    return dict(sha256=hashlib.sha256(raw).hexdigest(), raw_tokens=before,
                emitted_tokens=after, read_back_tokens=read_back,
                withheld_lines=restored.count(proof.CCR_REDACTED_LINE),
                gross_tokens=before - after, after_full_read_tokens=before - after - read_back)


def check(rows, baseline):
    require(rows.keys() == baseline.keys() == CASES.keys(), "incomplete fixture set")
    for name, row in rows.items():
        expected = baseline[name]
        for field in ("sha256", "raw_tokens", "withheld_lines", "read_back_tokens"):
            require(row[field] == expected[field], f"{name} changed {field}")
        require(row["emitted_tokens"] <= expected["emitted_tokens"],
                f"{name} emitted more tokens than the reviewed baseline")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    parser.add_argument("--measure-only", action="store_true")
    args = parser.parse_args()
    import tiktoken
    encoding = tiktoken.get_encoding("o200k_base")
    binary = args.binary.resolve(strict=True)
    rows = {key: measure(binary, key, cmd, encoding) for key, cmd in CASES.items()}
    fields = ("raw_tokens", "emitted_tokens", "gross_tokens", "read_back_tokens",
              "after_full_read_tokens")
    totals = {k: sum(row[k] for row in rows.values()) for k in fields}
    print(json.dumps(dict(encoding=encoding.name, fixtures=rows, totals=totals), indent=2))
    raw, critical = proof.build_failing_go_test()
    with tempfile.TemporaryDirectory() as tmp:
        output, _, _ = replay(binary, CASES["log_go_test_v"], raw.encode(), Path(tmp), 1)
        require(all(line.encode() in output for line in critical), "lost Go failure evidence")
    if not args.measure_only:
        check(rows, json.loads(BASELINE.read_text()))


if __name__ == "__main__":
    main()
