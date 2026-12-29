// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package skills embeds the skills `downshift setup` installs into a harness's
// skills directory. The SKILL.md files stay the single source: the Claude Code
// plugin reads them in place, setup writes the same bytes.
package skills

import "embed"

// Audit is the read-only inspection skill; its folder name is its skill name.
const Audit = "downshift-audit"

// Orchestrator is the playbook the lead session follows when it delegates.
const Orchestrator = "downshift-orchestrator"

// Effort is the advice that matches reasoning and verification effort to stakes.
const Effort = "downshift-effort"

// Ponytail is the lazy-senior-dev coding philosophy: the smallest complete change.
const Ponytail = "ponytail"

// AgentDesktop steers desktop-app work to the agent-desktop CLI over screenshots.
const AgentDesktop = "agent-desktop"

// Upshift runs one user-typed turn on the strong model after a failed delivery.
const Upshift = "upshift"

// FS holds every embedded skill, one folder each. Setup installs all of
// them by default. Installed is not active: Ponytail starts only when asked for.
//
//go:embed agent-desktop downshift-audit downshift-effort downshift-orchestrator ponytail upshift
var FS embed.FS
