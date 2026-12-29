#!/usr/bin/env python3
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
"""Attack the hooks of a freshly built binary in a throwaway HOME.

Usage: python3 .claude/skills/verify/hostile.py <path-to-downshift-binary>
Exit 0 when every case holds, 1 otherwise. Nothing outside a temp dir is touched.
"""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import time

HARNESSES = ["claude-code", "cursor", "codex", "antigravity", "kirocrew", "opencode"]
CANARY = "zq9canary7task"
DEADLINE = 10  # seconds; the hook promises a 2 s read, the rest is process start
TASK = "rename the variable userId to accountId " + CANARY


def spawn(tool, key, **extra):
    return json.dumps(dict({"hook_event_name": "PreToolUse", "tool_name": tool,
                            "session_id": "verify-1", "tool_use_id": "call-verify-1",
                            "tool_input": {key: TASK}}, **extra)).encode()


# One real spawn shape per harness, as in cmd/downshift/conformance_drivers_test.go.
VALID = {
    "claude-code": spawn("Task", "prompt"),
    "cursor": spawn("Task", "task", hook_event_name="preToolUse"),
    "codex": spawn("spawn_agent", "message"),
    "antigravity": json.dumps({"toolCall": {"name": "invoke_subagent",
                                            "args": {"Subagents": [{"Prompt": TASK}]}}}).encode(),
    "kirocrew": spawn("spawn_run", "task", hook_event_name="preToolUse"),
    "opencode": json.dumps({"v": 1, "kind": "route", "harness": {"id": "opencode", "version": "2.0.32"},
                            "event": "subagent_spawn_intent", "agent": "general",
                            "correlation": {"child": "0a" * 16, "parent": "f0" * 16},
                            "model": {"providerID": "opencode", "id": "verify-model", "variant": "default"},
                            "taskText": TASK, "tsUtc": "2026-01-01T00:00:00Z"}).encode(),
}
SAMPLE = VALID["claude-code"]

# Inputs the hook cannot act on: it must not rewrite anything.
BROKEN = {
    "empty": b"",
    "not json": b"not json " + CANARY.encode(),
    "truncated json": SAMPLE[: len(SAMPLE) // 2],
    "wrong types": b'{"tool_name":7,"tool_input":[1,2]}',
    "deep nesting": b'{"tool_input":' + b"[" * 100000 + b"]" * 100000 + b"}",
    "over 1 MiB": json.dumps({"tool_name": "Task", "tool_input": {"prompt": CANARY * 100000}}).encode(),
}
REWRITE_KEYS = ("updatedInput", "updated_input", "modifiedArgs", "reasoning_effort")


def run(binary, harness, env, payload, stall=False):
    """Returns (exit code or None on hang, stdout, stderr, seconds)."""
    start = time.monotonic()
    proc = subprocess.Popen([binary, harness], env=env, stdin=subprocess.PIPE,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    try:
        if stall:  # send half a payload and never close stdin
            proc.stdin.write(payload)
            proc.stdin.flush()
            proc.wait(timeout=DEADLINE)
            out, err = proc.stdout.read(), proc.stderr.read()
        else:
            out, err = proc.communicate(payload, timeout=DEADLINE)
    except subprocess.TimeoutExpired:
        proc.kill()
        proc.wait()
        return None, b"", b"", time.monotonic() - start
    finally:
        if stall:
            try:
                proc.stdin.close()
            except OSError:
                pass
    return proc.returncode, out, err, time.monotonic() - start


def problems(code, out, err, must_not_rewrite, ok_codes=(0,)):
    found = []
    if code is None:
        return ["hung past %d s" % DEADLINE]
    if code not in ok_codes:
        found.append("exit %d" % code)
    if b"panic:" in err or b"goroutine " in err:
        found.append("panic on stderr")
    text = out.decode("utf-8", "replace").strip()
    if text:
        try:
            json.loads(text)
        except ValueError:
            found.append("stdout is not JSON: %r" % text[:80])
    if must_not_rewrite and any(k in text for k in REWRITE_KEYS):
        found.append("rewrote a broken input: %r" % text[:120])
    return found


def leaks(root):
    hits = []
    for base, _, files in os.walk(root):
        for name in files:
            path = os.path.join(base, name)
            with open(path, "rb") as fh:
                if CANARY.encode() in fh.read():
                    hits.append(os.path.relpath(path, root))
    return hits


def logged(state, harness):
    """Whether the event log has a row for this harness."""
    try:
        with open(os.path.join(state, "events.jsonl"), encoding="utf-8") as fh:
            return any('"harness":"%s"' % harness in line for line in fh)
    except OSError:
        return False


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    binary = os.path.abspath(sys.argv[1])
    failed = total = 0
    home = tempfile.mkdtemp()  # not TemporaryDirectory: a detached refresh may still write
    try:
        env = {"HOME": home, "USERPROFILE": home, "PATH": os.path.dirname(binary),
               "DOWNSHIFT_STATE_DIR": os.path.join(home, "state"),
               "DOWNSHIFT_CONTROL_SHARE": "0"}
        if "SYSTEMROOT" in os.environ:
            env["SYSTEMROOT"] = os.environ["SYSTEMROOT"]
        for harness in HARNESSES:
            cases = [(name, data, True, False) for name, data in BROKEN.items()]
            cases.append(("stalled stdin", SAMPLE[:40], True, True))
            cases.append(("valid task", VALID[harness], False, False))
            cases.append(("same task again", VALID[harness], False, False))
            for name, data, must_not_rewrite, stall in cases:
                total += 1
                code, out, err, secs = run(binary, harness, env, data, stall)
                # kirocrew has no rewrite channel: exit 2 blocks a valid spawn
                # and names the model to respawn with.
                ok = (0, 2) if harness == "kirocrew" and not must_not_rewrite else (0,)
                found = problems(code, out, err, must_not_rewrite, ok)
                if found:
                    failed += 1
                    print("FAIL %s / %s (%.1fs): %s" % (harness, name, secs, "; ".join(found)))
        for harness in HARNESSES:  # proof the valid payload was processed
            total += 1
            if not logged(env["DOWNSHIFT_STATE_DIR"], harness):
                failed += 1
                print("FAIL %s: the valid payload wrote no event row" % harness)
        total += 1
        hits = leaks(home)
        if hits:
            failed += 1
            print("FAIL task text written to disk: " + ", ".join(hits))
        written = sum(len(files) for _, _, files in os.walk(home))
    finally:
        shutil.rmtree(home, ignore_errors=True)
    print("%d/%d cases held (%d state files scanned)" % (total - failed, total, written))
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
