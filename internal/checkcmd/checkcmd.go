// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package checkcmd says whether a shell command is a check: a test runner, a
// linter or a type checker. It is the one allowlist that both the subagent
// verification (SubagentStop) and the main-session turn verdicts of
// `downshift discover` read, so the two count the same commands.
package checkcmd

import "github.com/tiagovilasboas/downshift-ai/internal/lazyre"

// checkCommand is deliberately a short allowlist; an unrecognised command is
// not a check.
var checkCommand = lazyre.New(`(?:^|[\s;&|(])(?:go\s+(?:test|vet)|pytest|python3?\s+-m\s+(?:pytest|unittest)|npm\s+(?:run\s+)?(?:test|lint)|pnpm\s+(?:run\s+)?(?:test|lint)|yarn\s+(?:test|lint)|vitest|jest|cargo\s+(?:test|clippy)|tsc|eslint|ruff|golangci-lint|make\s+(?:test|lint|check))(?:\s|$)`)

// IsCheck reports whether command runs a recognised test, lint or type check.
func IsCheck(command string) bool { return checkCommand.MatchString(command) }
