# Review Loop

- Shape: implementer (tier mid) → gate → reviewer (tier mid, fresh context) → back to the implementer only with the failures. Add a critic (tier frontier, effort medium) only for high-risk changes: money, permissions, data, parsing external input, security.
- The gate is an executable signal: the repository's test or check command (`make check`, `go test ./...`, `npm test`) exiting 0. A reviewer's verdict is a second signal, never the gate alone; loops without external feedback can make the result worse.
- The reviewer sees only the diff, the acceptance criteria and the gate output, never the implementer's reasoning. It answers `approve` or a list of findings with `path:line` and one-line evidence.
- The critic reads the same diff and gate output and argues against shipping; it reports blockers only, not style.
- At most 3 rounds. Stop early when the gate fails twice with the same error, when a round adds no progress, or when the change grows past its slice; then report the state and the open findings instead of looping.
- Each round sends the implementer only the failing gate lines and the findings, not the whole transcript, so its context stays small.
- Never merge from the loop: a passing round ends with a report; merging stays with the person.
- Use when: the change has a test or check command and a clear acceptance criterion.
- Do NOT use when: there is no executable gate (the loop is then optional and unproven), the change is a one-line edit, or quota status reports strain.
- Saves (tokens only): failures are fixed with the gate output instead of a second full pass; fresh reviewer contexts stay small.
