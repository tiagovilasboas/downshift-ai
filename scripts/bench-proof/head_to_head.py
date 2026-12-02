#!/usr/bin/env python3
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas — https://github.com/tiagovilasboas/downshift-ai
"""Head-to-head output-compaction benchmark: Downshift against other tools.

Runs a fixed list of read-only commands in a throwaway clone of this repository
checked out at PINNED_COMMIT: once raw, and once per tool in the form that
tool's own rewrite prints. It counts bytes (stdout+stderr; tokens~ = bytes/4)
and checks the exit code, the failure lines of a failing test and whether the
original output can be recovered. No network, no LLM call; HOME and the
Downshift state dir are temp dirs, so no tool's own history is touched.
"""

from __future__ import annotations

import argparse
import datetime
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))  # `python3 -I` leaves the script dir off sys.path
import families  # noqa: E402
import polyglot  # noqa: E402

REPO =os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
DEFAULT_BIN = os.path.abspath(os.environ.get("DOWNSHIFT_BIN", os.path.join(REPO, "downshift")))
DEFAULT_OUT = os.path.join(REPO, "dist", "bench-h2h.md")  # dist/ is git-ignored
PINNED_COMMIT = "3357e60c8c30c82b61a05e1c69a082ee8ae83efc"
FIXTURE = os.path.join("scripts", "bench-proof", "testdata", "failing")
FAILING = "go test ./scripts/bench-proof/testdata/failing"
COMMANDS = (
    "git status",
    "git log -20",
    "git log -p -3",
    "git show HEAD --stat",
    "git show HEAD",
    "git diff HEAD~3",
    "ls -la",
    "ls -la internal/execwrap",
    "find internal -name '*_test.go'",
    'grep -rn "func Test" internal/compressor',
    'grep -n "func " internal/execwrap/policy.go',
    "cat go.mod",
    "sed -n 1,200p internal/postrun/postrun.go",
    "go vet ./internal/compressor",
    "go test ./internal/lazyre",
    FAILING,
    'cd internal && ls -la && grep -rn "TODO" compressor | head -20',
    "git status && git log -5",
)
FAILURE_LINE = re.compile(r"--- FAIL|_test\.go:\d+:")
TIMING = re.compile(rb"\d+\.\d+s")
# Values that change on every run of the same command: durations, test-thread ids. Raw comes from one run and
# the recalled copy from another, so recovery compares with these removed (see recover()).
RUN_NOISE = re.compile(rb"\d+\.\d+s|duration_ms:? [\d.]+|\(\d{3,}\)")
TIMEOUT = 60
SUITES = ("go", "polyglot", "all")
SCRUBBED_ENV_PREFIXES = ("DOWNSHIFT_", "RTK_", "KIRO", "CLAUDE", "CODEX_", "CURSOR_", "OPENCODE", "ANTIGRAVITY_")


def downshift_rewrite(tool: dict, cmd: str, env: dict, cwd: str) -> str:
    """The command Downshift's own PreToolUse hook would run, or "" when it leaves cmd alone."""
    payload = {"hook_event_name": "PreToolUse", "session_id": "bench-h2h", "cwd": cwd,
               "tool_name": "Bash", "tool_input": {"command": cmd}}
    p = subprocess.run([tool["exe"], "claude-code"], input=json.dumps(payload), capture_output=True,
                       text=True, env=env, cwd=cwd, timeout=TIMEOUT)
    try:
        return json.loads(p.stdout)["hookSpecificOutput"]["updatedInput"]["command"]
    except (ValueError, KeyError, TypeError):
        return ""


def rtk_rewrite(tool: dict, cmd: str, env: dict, cwd: str) -> str:
    """`rtk rewrite` prints the hook form; exit 0 and 3 are both a rewrite, 1 is none."""
    p = subprocess.run([tool["exe"], "rewrite", cmd], capture_output=True, text=True, env=env, cwd=cwd, timeout=TIMEOUT)
    return p.stdout.strip() if p.returncode in (0, 3) else ""


DOWNSHIFT = {"name": "downshift", "version": ["version"], "rewrite": downshift_rewrite, "recall": ["retrieve"],
             "pointer": re.compile(r"downshift retrieve((?: --session=[0-9a-f]+)? [0-9a-f]{12})")}
# A competitor is one entry: binary name on PATH, version argv, rewrite function,
# the recovery pointer its output prints and the argv that follows it up.
COMPETITORS = (
    {"name": "rtk", "version": ["--version"], "rewrite": rtk_rewrite, "recall": ["recall", "--full"],
     "pointer": re.compile(r"rtk recall ([0-9a-f]{16})")},
)


def detect_tools(bin_path: str) -> list[dict]:
    tools = [dict(DOWNSHIFT, exe=bin_path)]
    tools += [dict(c, exe=exe) for c in COMPETITORS if (exe := shutil.which(c["name"]))]
    for tool in tools:
        p = subprocess.run([tool["exe"], *tool["version"]], capture_output=True, text=True, timeout=TIMEOUT)
        tool["version_text"] = p.stdout.strip() or "unknown"
    return tools


def prepare(base: str) -> tuple[str, dict]:
    """Clone the repo at PINNED_COMMIT, add the failing fixture, and build an isolated environment."""
    clone = os.path.join(base, "repo")
    git = ["git", "-c", "advice.detachedHead=false"]
    subprocess.run(git + ["clone", "--quiet", "--no-checkout", REPO, clone], check=True, timeout=TIMEOUT)
    subprocess.run(git + ["-C", clone, "checkout", "--quiet", "--detach", PINNED_COMMIT], check=True, timeout=TIMEOUT)
    shutil.copytree(os.path.join(REPO, FIXTURE), os.path.join(clone, FIXTURE))
    env = {k: v for k, v in os.environ.items() if not k.startswith(SCRUBBED_ENV_PREFIXES)}
    for key in ("GOPATH", "GOCACHE", "GOMODCACHE"):  # keep Go offline under the temp HOME
        env[key] = subprocess.run(["go", "env", key], capture_output=True, text=True, timeout=TIMEOUT).stdout.strip()
    real_home = os.path.expanduser("~")  # cargo and rustup keep their toolchains there
    env.setdefault("CARGO_HOME", os.path.join(real_home, ".cargo"))
    env.setdefault("RUSTUP_HOME", os.path.join(real_home, ".rustup"))
    env.update(CARGO_NET_OFFLINE="true", PYTHONDONTWRITEBYTECODE="1", NO_COLOR="1", npm_config_update_notifier="false")
    home = os.path.join(base, "home")
    env.update(HOME=home, XDG_DATA_HOME=os.path.join(home, "data"), XDG_CONFIG_HOME=os.path.join(home, "config"),
               XDG_CACHE_HOME=os.path.join(home, "cache"), DOWNSHIFT_STATE_DIR=os.path.join(base, "state"),
               DOWNSHIFT_CONTROL_SHARE="0")
    os.makedirs(home)
    return clone, env


def sh(cmd: str, env: dict, cwd: str) -> tuple[int, bytes]:
    try:
        p = subprocess.run(cmd, shell=True, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                           stdin=subprocess.DEVNULL, timeout=TIMEOUT)
        return p.returncode, p.stdout
    except subprocess.TimeoutExpired:
        return 124, b"[bench: timeout]\n"


def failure_lines(raw: bytes, pattern=FAILURE_LINE) -> list[str]:
    """The failure lines of raw. A pattern with a group names the part of the line
    that identifies the failure (prettier's path after its "[warn] " prefix), so
    only that part must survive; otherwise the whole stripped line must."""
    out = []
    for ln in raw.decode("utf-8", "replace").splitlines():
        m = pattern.search(ln)
        if m:
            out.append((m.group(1) if pattern.groups else ln).strip())
    return out


def suite_rows(suite: str) -> list[tuple[int, dict]]:
    """(number, row) pairs. The Go rows are 1-18 and polyglot rows start at 19, whichever suite runs."""
    go = [(i, polyglot.row(c, "repo", fail=FAILURE_LINE.pattern if c == FAILING else ""))
          for i, c in enumerate(COMMANDS, 1)]
    poly = list(enumerate(polyglot.rows() + families.rows(), len(COMMANDS) + 1))
    return {"go": go, "polyglot": poly, "all": go + poly}[suite]


def skip_reason(spec: dict, env: dict) -> str:
    """Why a row cannot run here, or "" when it can."""
    missing = [n for n in spec["needs"] if not shutil.which(n, path=env.get("PATH"))]
    if missing:
        return "not on PATH: " + ", ".join(missing)
    if spec["probe"] and not {**polyglot.PROBES, **families.PROBES}[spec["probe"]]():
        return f"{spec['probe']} unavailable (probe failed or took over {polyglot.PROBE_TIMEOUT} s)"
    return ""


def recover(tool: dict, out: bytes, raw: bytes, env: dict, cwd: str) -> str:
    """How the original comes back: follow every pointer the output prints and compare with raw.

    raw and the recalled copy come from two runs of the command, so durations and thread ids (RUN_NOISE) are
    removed from both sides. byte-exact means one recalled blob is raw, or the recalled blobs are pieces of raw
    and the output still shows every other raw line (a chain where one command was cut and the other left
    whole). "same lines, order varies" means one blob has exactly raw's lines in another order (parallel tests
    print in scheduler order). A blob with a missing, extra or changed line is "not exact".
    """
    clean = lambda b: RUN_NOISE.sub(b"", b)
    raw_n = clean(raw)
    if clean(out) == raw_n:
        return "unchanged"
    refs = list(dict.fromkeys(tool["pointer"].findall(out.decode("utf-8", "replace"))))
    if not refs:
        return "no pointer"
    blobs = [clean(subprocess.run([tool["exe"], *tool["recall"], *ref.split()], capture_output=True, env=env,
                                  cwd=cwd, timeout=TIMEOUT).stdout) for ref in refs]
    if raw_n in blobs:
        return "byte-exact"
    rest = raw_n
    for blob in blobs:
        if not blob or blob not in rest:
            break
        rest = rest.replace(blob, b"", 1)
    else:
        shown = clean(out).splitlines()
        if all(ln in shown for ln in rest.splitlines()):
            return "byte-exact"
    if any(sorted(b.splitlines()) == sorted(raw_n.splitlines()) for b in blobs):
        return "same lines, order varies"
    return "not exact"


def measure(tool: dict, spec: dict, raw_rc: int, raw: bytes, env: dict, cwd: str) -> dict:
    cmd, fail = spec["cmd"], re.compile(spec["fail"] or r"(?!)", re.M)
    form = tool["rewrite"](tool, cmd, env, cwd)
    if not form or form == cmd:
        return {"rewritten": False, "form": "", "bytes": len(raw), "exit_kept": True, "recover": "not rewritten",
                "failure_kept": len(failure_lines(raw, fail)), "output": raw}
    if spec["prep"]:
        sh(spec["prep"], env, cwd)
    rc, out = sh(form, env, cwd)
    # raw and out are two runs: durations and thread ids differ (RUN_NOISE), not the failure.
    text = RUN_NOISE.sub(b"", out).decode("utf-8", "replace")
    kept = sum(1 for ln in failure_lines(RUN_NOISE.sub(b"", raw), fail) if ln in text)
    return {"rewritten": True, "form": form, "bytes": len(out), "exit_kept": rc == raw_rc,
            "recover": recover(tool, out, raw, env, cwd), "failure_kept": kept, "output": out}


def run_all(bin_path: str, dump: str = "", suite: str = "all") -> dict:
    if not os.path.isfile(bin_path):
        raise FileNotFoundError(f"downshift binary not found at {bin_path} (run `make build` first)")
    tools = detect_tools(bin_path)
    base = tempfile.mkdtemp(prefix="ds-h2h-")
    server = None
    try:
        clone, env = prepare(base)
        if suite != "go":
            polyglot.generate(base)
            families.generate(base)
            server = polyglot.serve(base)
        rows = []
        for idx, spec in suite_rows(suite):
            cmd, cwd = spec["cmd"], os.path.join(base, spec["cwd"])
            reason = skip_reason(spec, env)
            if reason:
                rows.append({"command": cmd, "skipped": reason, "number": idx})
                continue
            if spec["prep"]:  # a build that must run in full each time, not a warm cache
                sh(spec["prep"], env, cwd)
            else:
                sh(cmd, env, cwd)  # warm the Go build and test caches, so raw and tools see the same run
            raw_rc, raw = sh(cmd, env, cwd)
            fail = re.compile(spec["fail"] or r"(?!)", re.M)
            row = {"command": cmd, "number": idx, "raw_bytes": len(raw), "raw_exit": raw_rc,
                   "failure_lines": len(failure_lines(raw, fail)), "tools": {}}
            if dump:
                os.makedirs(dump, exist_ok=True)
                with open(os.path.join(dump, f"{idx:02d}-raw.txt"), "wb") as fh:
                    fh.write(raw)
            for tool in tools:
                m = measure(tool, spec, raw_rc, raw, env, cwd)
                output = m.pop("output")
                if dump:
                    os.makedirs(dump, exist_ok=True)
                    with open(os.path.join(dump, f"{idx:02d}-{tool['name']}.txt"), "wb") as fh:
                        fh.write(output)
                row["tools"][tool["name"]] = m
            rows.append(row)
    finally:
        if server:
            server.kill()
            server.wait()
        polyglot.SERVER_UP = False
        shutil.rmtree(base, ignore_errors=True)
    return {"commit": PINNED_COMMIT, "date": datetime.date.today().isoformat(),
            "tools": [{"name": t["name"], "version": t["version_text"]} for t in tools], "rows": rows}


def cut(raw: int, n: int) -> str:
    return f"{100.0 * (raw - n) / raw:.1f}%" if raw else "0.0%"


def render_markdown(report: dict) -> str:
    names = [t["name"] for t in report["tools"]]
    all_rows = report["rows"]
    rows = [r for r in all_rows if "skipped" not in r]
    lines = [
        "# Head to head: output compaction", "",
        f"Commit `{report['commit'][:12]}`, run on {report['date']}. Versions: "
        + "; ".join(f"`{t['version']}`" for t in report["tools"]) + ".",
        "Bytes are stdout+stderr as the agent reads them, markers included. Tokens~ are bytes/4, not a tokenizer.",
        "`not rewritten` means the tool's own rewrite left the command alone, so its raw bytes count.", "",
        "| # | Command | Raw bytes | " + " | ".join(f"{n} bytes (cut)" for n in names) + " | Smallest |",
        "|--:|---|--:|" + "--:|" * len(names) + "---|",
    ]
    wins = dict.fromkeys(names, 0)
    for row in all_rows:
        idx = row["number"]
        if "skipped" in row:
            cmd = row["command"].replace("|", "\\|")
            lines.append(f"| {idx} | `{cmd}` | - | " + " | ".join("skipped" for _ in names) + f" | {row['skipped']} |")
            continue
        sizes = {n: row["tools"][n]["bytes"] for n in names}
        best = [n for n in names if sizes[n] == min(sizes.values())]
        winner = best[0] if len(best) == 1 and len(names) > 1 else ""
        if winner:
            wins[winner] += 1
        cells = [f"{sizes[n]:,} ({cut(row['raw_bytes'], sizes[n]) if row['tools'][n]['rewritten'] else 'not rewritten'})"
                 for n in names]
        cmd = row["command"].replace("|", "\\|")
        lines.append(f"| {idx} | `{cmd}` | {row['raw_bytes']:,} | " + " | ".join(cells)
                     + f" | {winner or ('tie' if len(names) > 1 else '-')} |")
    raw_total = sum(r["raw_bytes"] for r in rows)
    fail_total = sum(r["failure_lines"] for r in rows)
    lines += ["", "## Totals", "",
              "| Tool | Bytes | Tokens~ | Cut | Rewritten | Smallest alone | Exit code kept | Failure lines kept |",
              "|---|--:|--:|--:|--:|--:|--:|--:|", f"| raw | {raw_total:,} | {raw_total // 4:,} | - | - | - | - | - |"]
    for n in names:
        ms = [r["tools"][n] for r in rows]
        total = sum(m["bytes"] for m in ms)
        kept = sum(r["tools"][n]["failure_kept"] for r in rows if r["failure_lines"])
        lines.append(f"| {n} | {total:,} | {total // 4:,} | {cut(raw_total, total)} | "
                     f"{sum(m['rewritten'] for m in ms)}/{len(rows)} | {wins[n]}/{len(rows)} | "
                     f"{sum(m['exit_kept'] for m in ms)}/{len(rows)} | {kept}/{fail_total} |")
    lines += ["", "## Exit code and recovery of the original", "",
              "`byte-exact`: the pointers the output prints return the raw bytes, durations and thread ids aside (raw is a separate run). `same lines, order varies`: the same lines in another order (parallel tests). `not exact`: they return something else.",
              "`no pointer`: the output was changed and names no way back. `unchanged`: nothing was cut.", "",
              "| # | Raw exit | " + " | ".join(f"{n} exit kept | {n} original" for n in names) + " |",
              "|--:|--:|" + "---|---|" * len(names)]
    for row in rows:
        idx = row["number"]
        cells = [f"{'yes' if row['tools'][n]['exit_kept'] else 'NO'} | {row['tools'][n]['recover']}" for n in names]
        lines.append(f"| {idx} | {row['raw_exit']} | " + " | ".join(cells) + " |")
    return "\n".join(lines) + "\n"


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description="Head-to-head output-compaction benchmark (Downshift and tools on PATH).")
    ap.add_argument("--bin", default=DEFAULT_BIN, help="Path to compiled downshift binary")
    ap.add_argument("--json", action="store_true", help="Emit machine-readable JSON instead of Markdown")
    ap.add_argument("--write", default=DEFAULT_OUT, help="Markdown results file (default: dist/bench-h2h.md)")
    ap.add_argument("--dump", default="", help="Directory to save each tool's output per command, for inspection")
    ap.add_argument("--suite", choices=SUITES, default="all", help="go (18 repo commands), polyglot (fixture projects) or all")
    args = ap.parse_args(argv)
    try:
        report = run_all(os.path.abspath(args.bin), args.dump, args.suite)
    except FileNotFoundError as exc:
        missing = exc.filename or str(exc)
        print(f"error: executable not found: {missing} ({exc})", file=sys.stderr)
        return 2
    except subprocess.CalledProcessError as exc:
        print(f"error: {exc} (the pinned commit must exist in this clone)", file=sys.stderr)
        return 2
    md = render_markdown(report)
    os.makedirs(os.path.dirname(os.path.abspath(args.write)), exist_ok=True)
    with open(args.write, "w", encoding="utf-8") as fh:
        fh.write(md)
    print(json.dumps(report, indent=2) if args.json else md, end="" if not args.json else "\n")
    return 0


if __name__ == "__main__":
    sys.exit(main())
