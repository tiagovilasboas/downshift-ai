---
name: agent-desktop
description: >
  Operate a desktop app through its accessibility tree instead of screenshots.
  Use when the task is computer use, operating, driving or clicking a desktop
  or native app, GUI automation, or taking a screenshot of an app. Not for
  browsers or web pages.
---

# agent-desktop

For a desktop app, use `agent-desktop` (accessibility tree, refs) through Downshift's compactor, not screenshot-based computer use.

1. Check `agent-desktop` is on PATH (`command -v agent-desktop`).
2. Read: `downshift compact -- agent-desktop snapshot --app <App> -i` or `downshift compact -- agent-desktop find ...`. Subcommand first; no global flag before it.
3. Act with plain `agent-desktop click|type|set-value ...` on the refs from the read. Never wrap actions.
4. Read again after every action to confirm what changed. A repeat read comes back as a short delta.

## Fall back

Use the harness's own computer use only when `agent-desktop` is not on PATH, or the app exposes no accessibility tree (snapshot empty or failed). Tell the user which case it was.

## Never

- Never drive a browser window (Chrome, Safari, Firefox, Edge, Arc) with `agent-desktop` or computer-use clicks. Web pages go through the harness's browser tools, for example Claude in Chrome.
- Never use `agent-desktop` to get around an app-tier restriction the harness sets (read-only or click-only apps, terminals, IDEs). Respect the tier.

## If it is missing

Tell the user `agent-desktop` is an optional companion and Downshift does not install it. Docs: https://github.com/tiagovilasboas/downshift-ai/blob/main/docs/guides/agent-desktop.md

Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
