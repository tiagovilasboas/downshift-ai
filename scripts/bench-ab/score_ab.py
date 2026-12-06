#!/usr/bin/env python3
# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Score paired Off vs Downshift A/B JSON results into Markdown or JSON.

Implements the stratified bootstrap 95% confidence interval from
docs/evidence/compaction-token-study-protocol-2026-11-16.md (10,000 resamples,
deterministic seed 20261029, stdlib random only).
"""

from __future__ import annotations

import argparse
import json
import random
import sys
from typing import Callable

BOOTSTRAP_RESAMPLES = 10_000
BOOTSTRAP_SEED = 20261029

# List-rate reference (USD / 1M tokens, Anthropic API catalog rates in docs/guides/evidence.md).
# Used ONLY for reproducible reference comparison; never a subscription plan invoice.
LIST_RATES_PER_M = {
    "haiku": {"input": 1.00, "output": 5.00, "cache_read": 0.10, "cache_write": 1.25},
    "sonnet": {"input": 2.00, "output": 10.00, "cache_read": 0.10, "cache_write": 2.50},
    "opus": {"input": 4.00, "output": 20.00, "cache_read": 0.20, "cache_write": 5.00},
}


def tier_rates(model: str) -> dict[str, float]:
    m = (model or "").lower()
    if "haiku" in m:
        return LIST_RATES_PER_M["haiku"]
    if "opus" in m:
        return LIST_RATES_PER_M["opus"]
    return LIST_RATES_PER_M["sonnet"]


def cache_hit_pct(usage: dict) -> float:
    cr = int(usage.get("cache_read", 0))
    cw = int(usage.get("cache_write", 0))
    inp = int(usage.get("input", 0))
    denom = cr + cw + inp
    if denom <= 0:
        return 0.0
    return 100.0 * cr / denom


def billable_tokens(usage: dict) -> int:
    return int(usage.get("input", 0)) + int(usage.get("output", 0)) + int(usage.get("cache_write", 0))


def cache_read_tokens(usage: dict) -> int:
    return int(usage.get("cache_read", 0))


def is_compacted_run(rec: dict) -> bool:
    return int(rec.get("compacted_runs", 0)) > 0 or int(rec.get("compactor_cut_bytes", 0)) > 0


def list_rate_usd(usage: dict, model: str = "sonnet") -> float:
    r = tier_rates(model)
    return (
        int(usage.get("input", 0)) * r["input"]
        + int(usage.get("output", 0)) * r["output"]
        + int(usage.get("cache_read", 0)) * r["cache_read"]
        + int(usage.get("cache_write", 0)) * r["cache_write"]
    ) / 1_000_000.0


def _aggregate_group(items: list[dict]) -> dict:
    evaluated = [x for x in items if x.get("accepted") is not None]
    accepted = sum(1 for x in evaluated if x["accepted"])
    bill = sum(billable_tokens(x.get("usage") or {}) for x in items)
    cr = sum(cache_read_tokens(x.get("usage") or {}) for x in items)
    cw = sum(int((x.get("usage") or {}).get("cache_write", 0)) for x in items)
    inp = sum(int((x.get("usage") or {}).get("input", 0)) for x in items)
    hit = cache_hit_pct({"input": inp, "cache_read": cr, "cache_write": cw})
    usd = sum(list_rate_usd(x.get("usage") or {}, x.get("model", "sonnet")) for x in items)
    bytes_saved = sum(int(x.get("compactor_cut_bytes", 0)) for x in items)
    ret = sum(int(x.get("retrieved_bytes", 0)) for x in items)
    compacted_runs = sum(1 for x in items if is_compacted_run(x))
    return {
        "runs": len(items),
        "accepted": accepted,
        "evaluated": len(evaluated),
        "acceptance": (accepted / len(evaluated)) if evaluated else None,
        "billable_tokens": bill,
        "cache_reads": cr,
        "cache_hit_pct": hit,
        "list_rate_usd": usd,
        "compacted_runs": compacted_runs,
        "bytes_saved": bytes_saved,
        "retrieved_bytes": ret,
    }


def stratified_bootstrap_ci(
    records: list[dict],
    value_fn: Callable[[dict], float],
    *,
    mode: str = "savings",
    resamples: int = BOOTSTRAP_RESAMPLES,
    seed: int = BOOTSTRAP_SEED,
) -> dict[str, float | int] | None:
    """Stratified percentile 95% CI resampling with replacement per task x arm cell.

    mode='savings': 1 - sum_task mean(on) / sum_task mean(off)
    mode='delta':   (sum_task mean(on) - sum_task mean(off)) / sum_task mean(off)
    """
    if mode not in ("savings", "delta"):
        raise ValueError(f"unsupported bootstrap mode {mode!r}")
    cells: dict[str, dict[str, list[float]]] = {}
    for rec in records:
        arm = rec.get("arm")
        if arm in ("off", "on"):
            cells.setdefault(rec["task"], {"off": [], "on": []})[arm].append(float(value_fn(rec)))

    paired_tasks = sorted(t for t, arms in cells.items() if arms["off"] and arms["on"])
    if not paired_tasks or resamples <= 0:
        return None

    def compute_stat(off_sum: float, on_sum: float) -> float | None:
        if off_sum <= 0.0:
            return None
        if mode == "delta":
            return (on_sum - off_sum) / off_sum
        return 1.0 - (on_sum / off_sum)

    off_obs = sum(sum(cells[t]["off"]) / len(cells[t]["off"]) for t in paired_tasks)
    on_obs = sum(sum(cells[t]["on"]) / len(cells[t]["on"]) for t in paired_tasks)
    point = compute_stat(off_obs, on_obs)
    if point is None:
        return None

    strata = [
        (cells[t]["off"], len(cells[t]["off"]), cells[t]["on"], len(cells[t]["on"]))
        for t in paired_tasks
    ]
    rng = random.Random(seed)
    samples: list[float] = []
    for _ in range(resamples):
        off_boot = 0.0
        on_boot = 0.0
        for offs, n_off, ons, n_on in strata:
            off_boot += sum(offs[rng.randrange(n_off)] for _ in range(n_off)) / n_off
            on_boot += sum(ons[rng.randrange(n_on)] for _ in range(n_on)) / n_on
        val = compute_stat(off_boot, on_boot)
        if val is not None:
            samples.append(val)

    if not samples:
        return None
    samples.sort()
    lo_idx = int(0.025 * (len(samples) - 1))
    hi_idx = int(0.975 * (len(samples) - 1))
    return {
        "point": point,
        "ci_low": samples[lo_idx],
        "ci_high": samples[hi_idx],
        "resamples": len(samples),
        "seed": seed,
        "tasks": len(paired_tasks),
    }


def summarize(
    records: list[dict],
    *,
    resamples: int = BOOTSTRAP_RESAMPLES,
    seed: int = BOOTSTRAP_SEED,
) -> dict:
    per_task_raw: dict[str, dict[str, list[dict]]] = {}
    overall_raw: dict[str, list[dict]] = {}
    for rec in records:
        per_task_raw.setdefault(rec["task"], {}).setdefault(rec["arm"], []).append(rec)
        overall_raw.setdefault(rec["arm"], []).append(rec)

    per_task = {
        task: {arm: _aggregate_group(items) for arm, items in sorted(arms.items())}
        for task, arms in sorted(per_task_raw.items())
    }
    overall = {arm: _aggregate_group(items) for arm, items in sorted(overall_raw.items())}

    bill_fn = lambda r: billable_tokens(r.get("usage") or {})
    cr_fn = lambda r: cache_read_tokens(r.get("usage") or {})
    accepted_records = [r for r in records if r.get("accepted") is True]

    return {
        "per_task": per_task,
        "overall": overall,
        "billable_savings_ci": stratified_bootstrap_ci(
            records, bill_fn, mode="savings", resamples=resamples, seed=seed
        ),
        "accepted_billable_savings_ci": stratified_bootstrap_ci(
            accepted_records, bill_fn, mode="savings", resamples=resamples, seed=seed
        ),
        "cache_read_delta_ci": stratified_bootstrap_ci(
            records, cr_fn, mode="delta", resamples=resamples, seed=seed
        ),
    }


def _format_row(label: str, arm: str, agg: dict) -> str:
    acc_str = f"{agg['accepted']}/{agg['evaluated']}" if agg["evaluated"] > 0 else "dry-run"
    comp_str = f"{agg['compacted_runs']}/{agg['runs']}"
    return (
        f"| {label} | {arm} | {acc_str} | {agg['billable_tokens']:,} | {agg['cache_reads']:,} | "
        f"{agg['cache_hit_pct']:.1f}% | ${agg['list_rate_usd']:.4f} | {comp_str} | "
        f"{agg['bytes_saved']:,} B | {agg['retrieved_bytes']:,} B |"
    )


def _format_ci_pct(ci: dict | None) -> str:
    if ci is None:
        return "n/a (insufficient paired baseline)"
    return f"{ci['point'] * 100:+.1f}% (95% CI [{ci['ci_low'] * 100:+.1f}%, {ci['ci_high'] * 100:+.1f}%])"


def render_table(
    records: list[dict],
    *,
    resamples: int = BOOTSTRAP_RESAMPLES,
    seed: int = BOOTSTRAP_SEED,
) -> str:
    summary = summarize(records, resamples=resamples, seed=seed)
    lines = [
        "| Task | Arm | Acceptance | Billable Tokens | Cache Reads | Cache Hit % | List-Rate Est. (USD) | Compacted Runs | Bytes Saved | CCR Retrieved |",
        "|---|---|--:|--:|--:|--:|--:|--:|--:|--:|",
    ]
    for task, arms in summary["per_task"].items():
        for arm, agg in arms.items():
            lines.append(_format_row(task, arm, agg))
    for arm, agg in summary["overall"].items():
        lines.append(_format_row("**overall**", arm, agg))

    lines.extend(
        [
            "",
            f"### Stratified Bootstrap (95% CI, {resamples:,} resamples, seed `{seed}`)",
            f"- **Billable-token savings (all runs):** {_format_ci_pct(summary['billable_savings_ci'])}",
            f"- **Cache-read delta (all runs):** {_format_ci_pct(summary['cache_read_delta_ci'])}",
            f"- **Billable-token savings (accepted only):** {_format_ci_pct(summary['accepted_billable_savings_ci'])}",
            "",
            "_Note: List-Rate Est. (USD) applies reference API list rates from `docs/guides/evidence.md` for comparison; it is not a subscription plan invoice._",
        ]
    )
    return "\n".join(lines) + "\n"


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description="Render Off vs Downshift A/B JSON results to Markdown or JSON.")
    ap.add_argument("results_json", help="Path to results JSON written by run_ab.py")
    ap.add_argument("--json", action="store_true", dest="as_json", help="Emit structured JSON summary")
    ap.add_argument("--resamples", type=int, default=BOOTSTRAP_RESAMPLES, help="Bootstrap resample count")
    ap.add_argument("--seed", type=int, default=BOOTSTRAP_SEED, help="Deterministic RNG seed")
    args = ap.parse_args(argv)
    with open(args.results_json, encoding="utf-8") as fh:
        records = json.load(fh)
    if args.as_json:
        print(json.dumps(summarize(records, resamples=args.resamples, seed=args.seed), indent=2))
    else:
        print(render_table(records, resamples=args.resamples, seed=args.seed), end="")
    return 0


if __name__ == "__main__":
    sys.exit(main())
