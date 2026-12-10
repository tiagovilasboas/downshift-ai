// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

// claudeCodeToolDenyProtected are the Claude Code tools the doctor row
// `unused-tools` never offers for permissions.deny: they carry the session's
// own control flow or its core read/write loop.
var claudeCodeToolDenyProtected = []string{"Agent", "Task", "ToolSearch", "Skill", "AskUserQuestion",
	"ExitPlanMode", "Bash", "Read", "Edit", "Write", "Grep", "Glob"}
