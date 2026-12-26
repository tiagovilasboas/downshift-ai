# Implementation

- Follow the Minimal Change Principle (YAGNI): modify strictly what the task requires; do not refactor or reformat unrelated code.
- Respect domain boundaries and the Dependency Rule: domain code never depends on external transports, frameworks, or storage adapters.
- Keep new source files under 300 lines and focused on a single responsibility (SRP). When an existing file is already larger, do not split it unless the task asks; report it.
- Preserve existing comments, docstrings, and documentation integrity unless explicitly requested to update them.
- Run local tests immediately after each edit using `downshift compact -- <test-command>`.
- Circuit breaker: if local verification fails 3 consecutive times, revert the failing changes, preserve diagnostic logs, and report the blocker.
