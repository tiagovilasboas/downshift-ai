<!-- Copyright (c) 2026 Tiago Vilas Boas. SPDX-License-Identifier: Apache-2.0 -->

# Security Policy

## Reporting vulnerabilities

This project runs as a PreToolUse hook inside AI coding agents (Claude Code, Grok Build (formerly Cursor), Codex, Antigravity, KiroCrew). If you discover a security vulnerability, please report it privately to avoid immediate public disclosure.

**Do not open a public GitHub issue for security vulnerabilities.**

### Reporting process

1. Prefer **[GitHub Private Vulnerability Reporting](https://github.com/tiagovilasboas/downshift-ai/security/advisories/new)** (Security → Advisories → Report a vulnerability).
2. Alternatively, contact the maintainer via the channels listed on [github.com/tiagovilasboas](https://github.com/tiagovilasboas) with subject **Downshift security**.
3. Include:
   - A clear description of the vulnerability.
   - Steps to reproduce (if applicable).
   - Potential impact.
   - Suggested fix (if you have one).
4. Allow **7 days** for an initial response, and **30 days** for a fix and release.

## Scope

Security vulnerabilities in `downshift` include:

- **Privilege escalation** — routing logic that bypasses or circumvents hook execution controls.
- **Model & token injection** — unauthorized mutation of `updated_input.model` or `reasoning_effort` fields.
- **Event log leakage** — paths, prompts, or API keys exposed in `~/.downshift/events.jsonl`.
- **Catalog injection** — malformed or untrusted catalog entries that cause denial of service or bypass safety guards.
- **Hook runtime isolation** — failure to run isolated from the parent harness process, or unexpected process access.

## Out of scope

- Vulnerabilities in upstream harnesses (Claude Code, Cursor, Codex, etc.) that ignore the hook's rewrite.
- Vulnerabilities in LLM providers' APIs (Anthropic, OpenRouter, etc.).
- Configuration mistakes (e.g., insecure file permissions on `~/.downshift/`).
- Dependency vulnerabilities in `go` stdlib or the build toolchain (report to Go team).

## Fixed and disclosed vulnerabilities

None reported or fixed as of 2026-10-06. See [releases](https://github.com/tiagovilasboas/downshift-ai/releases) for patch history.

## Building and testing

```bash
# Run the full test suite with `-race`
go test -race ./...

# Run security checks
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...

# Format code
gofmt -w .

# Lint (install golangci-lint)
golangci-lint run
```

## Code review

All pull requests undergo:
- Automated testing (race detector, coverage).
- Manual code review (routing logic, catalog handling, event serialization).
- Security checks (govulncheck, gofmt, vet).

See [CONTRIBUTING.md](../CONTRIBUTING.md) for the contribution workflow.

## Dependencies

`downshift` has a small set of direct Go dependencies, listed in `go.mod`:

- `charm.land/bubbletea/v2`
- `charm.land/lipgloss/v2`
- `github.com/charmbracelet/x/term`
- `github.com/mattn/go-isatty`
- `github.com/modelcontextprotocol/go-sdk`
- `github.com/pelletier/go-toml/v2`

Every other module in `go.mod` is marked `// indirect`: transitive dependencies of these, or modules only the lefthook tool directive pulls in. The module graph selects each version and `go.sum` records its checksum. `github.com/evilmartians/lefthook/v2` is a development tool (`tool` directive), not part of the binary. Release builds use `CGO_ENABLED=0`, so the binary is statically linked.

```bash
# View dependency graph
go mod graph
```

The Python tests and benchmark scripts under `tests/` and `scripts/` use only the standard library, except the optional `scripts/bench-proof/headroom_compare.py` named below. CI runs two Python suites with no install step: `python3 -m unittest discover -s tests/ds04_observer_contract` on Python 3.12, and the end-to-end battery `scripts/e2e/battery.py` (`make e2e`) on the runner's `python3`. The other Python tests are not run in CI. The two optional scripts import third-party packages: `docs/design/architecture-diagram.py` (matplotlib, numpy) and `scripts/bench-proof/headroom_compare.py` (headroom, run with that tool's own Python). There is no `requirements.txt`.

## License implications

Downshift is published under the Apache License, Version 2.0. See [LICENSE](../LICENSE).

Security patches are released for supported versions under the same licence terms.

---

**Last updated:** 2026-10-06  
**Maintainer:** Tiago Vilas Boas
