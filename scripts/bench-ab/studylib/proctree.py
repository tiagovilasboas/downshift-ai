# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Runs a judged command as a process tree that never outlives the judge.

The child starts in its own process group (POSIX: a new session; Windows: a new
process group). On timeout the whole tree is killed (POSIX killpg, Windows
taskkill /T /F, then Popen.kill). On POSIX the group is also killed after a
normal exit, while the leader is still an unreaped zombie where os.waitid
exists; without it (macOS before Python 3.13) the leader is reaped first, and a
pgid that still has a live member cannot be reused. Output goes to temp files, not pipes: a grandchild that keeps
a handle open can never block the judge, and every wait is bounded.
"""

import os
import signal
import subprocess
import tempfile
import time

_REAP_S = 10  # bound on any wait after a kill


def run_tree(argv: list, *, cwd: str, timeout_s: float, env: dict, stdin: bytes = b""):
    """Returns (exit code or None on timeout, stdout bytes, stderr bytes)."""
    with tempfile.TemporaryFile() as fin, tempfile.TemporaryFile() as fout, tempfile.TemporaryFile() as ferr:
        fin.write(stdin)
        fin.seek(0)
        p = subprocess.Popen(argv, cwd=cwd, env=env, stdin=fin, stdout=fout, stderr=ferr, **_group_kwargs())
        try:
            exited = _wait_unreaped(p, timeout_s)
        finally:
            if os.name == "nt":
                if p.poll() is None:
                    _kill_windows_tree(p)
            else:
                # Unreaped (waitid peek), the pgid is still ours. Already reaped (no
                # waitid, as on macOS before Python 3.13), a pgid with a live member
                # cannot be reused, and an empty one gives ESRCH.
                _killpg(p.pid)
            try:
                p.wait(timeout=_REAP_S)
            except subprocess.TimeoutExpired:
                pass
        fout.seek(0)
        ferr.seek(0)
        return (p.returncode if exited else None), fout.read(), ferr.read()


def _group_kwargs() -> dict:
    if os.name == "nt":
        return {"creationflags": subprocess.CREATE_NEW_PROCESS_GROUP}
    return {"start_new_session": True}


def _wait_unreaped(p, timeout_s: float) -> bool:
    """True when p exited before the deadline; on POSIX with waitid it stays unreaped."""
    deadline = time.monotonic() + timeout_s
    pause = 0.005
    peek = os.name != "nt" and hasattr(os, "waitid")
    while True:
        if peek:
            if os.waitid(os.P_PID, p.pid, os.WEXITED | os.WNOWAIT | os.WNOHANG) is not None:
                return True
        elif p.poll() is not None:
            return True
        left = deadline - time.monotonic()
        if left <= 0:
            return False
        time.sleep(min(pause, left))
        pause = min(pause * 2, 0.1)


def _killpg(pgid: int) -> None:
    try:
        os.killpg(pgid, signal.SIGKILL)
    except OSError:  # group already gone (ESRCH), or only zombies left (EPERM on macOS)
        pass


def _kill_windows_tree(p) -> None:
    try:
        subprocess.run(["taskkill", "/T", "/F", "/PID", str(p.pid)], stdin=subprocess.DEVNULL,
                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=_REAP_S)
    except (OSError, subprocess.SubprocessError):
        pass
    try:
        p.kill()
    except OSError:
        pass
