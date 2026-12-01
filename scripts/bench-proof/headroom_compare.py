# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
"""Compare headroom with the Downshift and rtk outputs of a head_to_head.py --dump run.

Run it with the Python of a headroom install, which this script imports:

    head_to_head.py --suite all --dump DIR
    <headroom python> -I headroom_compare.py DIR

Each raw output goes through headroom.compress as one tool message, with
headroom telemetry off. Prints a per-command table and the totals."""
import os, sys, glob, json
os.environ.update(HEADROOM_TELEMETRY="off", HEADROOM_BEACON="off", DO_NOT_TRACK="1")
from headroom.compress import compress
d = sys.argv[1]
rows = []
tot = {"raw": 0, "downshift": 0, "rtk": 0, "headroom": 0}
wins = {"downshift": 0, "rtk": 0, "headroom": 0}
for rawf in sorted(glob.glob(os.path.join(d, "*-raw.txt"))):
    n = os.path.basename(rawf).split("-")[0]
    raw = open(rawf, "rb").read()
    if not raw.strip():
        continue
    out = {}
    for t in ("downshift", "rtk"):
        p = os.path.join(d, f"{n}-{t}.txt")
        out[t] = len(open(p, "rb").read()) if os.path.exists(p) else len(raw)
    text = raw.decode("utf-8", "replace")
    try:
        r = compress([{"role": "tool", "content": text}], model="claude-sonnet-4-5-20250929")
        c = r.messages[0].get("content", text)
        c = c if isinstance(c, str) else json.dumps(c)
        out["headroom"] = len(c.encode())
    except Exception as e:
        out["headroom"] = len(raw)
    tot["raw"] += len(raw)
    for k in out:
        tot[k] += out[k]
    best = min(out.values())
    winners = [k for k, v in out.items() if v == best]
    if len(winners) == 1:
        wins[winners[0]] += 1
    rows.append((n, len(raw), out["downshift"], out["rtk"], out["headroom"], ",".join(winners)))
print("| # | raw | downshift | rtk | headroom | smallest |")
for r in rows:
    print("| %s | %d | %d | %d | %d | %s |" % r)
print()
for k in ("downshift", "rtk", "headroom"):
    print(f"{k}: {tot[k]:,} bytes, cut {100*(1-tot[k]/tot['raw']):.1f}%, smallest alone {wins[k]}/{len(rows)}")
print(f"raw: {tot['raw']:,} bytes")
