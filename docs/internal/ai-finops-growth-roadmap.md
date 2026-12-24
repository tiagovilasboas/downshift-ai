# AI FinOps: maturity and growth roadmap

Downshift by Tiago Vilas Boas
https://github.com/tiagovilasboas/downshift-ai

Status: proposed maintainer roadmap, 2026-12-16. No new runtime features are required to start.

## P0 — Positioning and discovery (week 1)

- [ ] Review bilingual README and website copy: local AI FinOps, token optimization, context engineering, model policy and observability.
- [ ] Align title, description, social metadata, structured data, visible headings and language alternates; validate canonical URLs, robots and sitemap.
- [ ] Check live indexing in Search Console, impressions, clicks and query coverage; record GitHub stars, unique visitors and clones where authorized.
- [ ] Keep byte reduction, estimated tokens, quota units and actual spend separate. No centralized billing or guaranteed savings claims.

## P1 — Stabilize and validate (weeks 1–2)

- [ ] Freeze discretionary features; prioritize regressions, installation, upgrade, rollback and documentation.
- [ ] Run make check and make check-full; validate macOS/Linux/Windows and the documented harness matrix.
- [ ] Exercise Claude Code and Codex end-to-end; distinguish hook emission from honored rewrites, verify raw recovery, exit status, accounting overhead and unknown cases.
- [ ] Reconcile report/stats/session/export, including advisor calls and per-harness calibration.
- [ ] Define beta exit gates: no known critical regressions, reproducible smoke tests, documented limitations, external feedback.

## P2 — Competitive evidence (weeks 2–3)

- [ ] Compare pinned releases of native harness alone, Downshift, RTK and Headroom for overlapping capabilities; evaluate Forge and other observability tools separately after verifying their identity and current capabilities.
- [ ] Use identical tasks, model settings, isolated state, repeated runs and blinded acceptance checks. Publish methodology, raw aggregate results, failures and uncertainty.
- [ ] Primary measure: cost per accepted task where billing data exists; otherwise billable tokens by type and model. Secondary: net context savings, latency, retries, acceptance and cache usage.
- [ ] Include Downshift overhead and readbacks; no universal savings claims from fixture bytes.
- [ ] Publish independent reproduction instructions and invite external reviewers.

## P3 — Community and distribution (weeks 3–4)

- [ ] Recruit 10 external testers across Claude Code and Codex; target repeat use, not just installs.
- [ ] Publish bilingual evidence-led guides and a reproducible demo; prioritize English discoverability.
- [ ] Submit relevant community directories, share on Hacker News, Reddit and developer communities according to their rules; no automated engagement or purchased stars.
- [ ] Track weekly organic stars, search impressions, GitHub referrals, install/activation proxies where available, issues and retained testers. Establish baseline before targets; do not infer causality from star counts.

## Decision rule

Do not add features merely to match competitors. Prioritize defects that invalidate measurements or prevent adoption. Revisit feature work only after stability and external evidence gates. The product is a local CLI for coding agents, not an enterprise billing platform.
