// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// builtinAgentsWithoutShell are Claude Code's built-in subagent types that read
// web pages or MCP results and have no shell. web-fetch has only WebFetch and is
// how Claude Code reads a page for the main conversation (tools reference, "The
// web-fetch subagent", read 2026-12-23).
var builtinAgentsWithoutShell = map[string]bool{"web-fetch": true}

// agentCannotRetrieve reports an agent type known to have no tool that can run
// `downshift retrieve`. A definition file decides before the built-in table, as
// in Claude Code; a type with neither is not known, so it reports false.
func agentCannotRetrieve(cwd, agentType string) bool {
	if agentType == "" {
		return false
	}
	def := lookupAgentDefinition(cwd, agentType)
	if !def.Found {
		return builtinAgentsWithoutShell[agentType]
	}
	return !def.canRetrieve()
}

// canRetrieve reads the definition's tool lists: `tools` absent means every
// tool, and `disallowedTools` removes a tool listed in both. A denied shell
// counts as no way back unless `tools` names the retrieve MCP tool.
func (d agentDefinition) canRetrieve() bool {
	for _, t := range d.DisallowedTools {
		if isShellTool(t) {
			return anyTool(d.Tools, isRetrieveMCPTool)
		}
	}
	return len(d.Tools) == 0 || anyTool(d.Tools, func(t string) bool {
		return t == "*" || isShellTool(t) || isRetrieveMCPTool(t)
	})
}

func anyTool(tools []string, match func(string) bool) bool {
	for _, t := range tools {
		if match(t) {
			return true
		}
	}
	return false
}

// isShellTool matches a shell tool, with or without a specifier (`Bash(git *)`).
func isShellTool(entry string) bool {
	name, _, _ := strings.Cut(entry, "(")
	return core.ClaudeCodeCaps.CategoryOf(name) == core.CategoryShell
}

// isRetrieveMCPTool matches Downshift's retrieve tool, or its whole MCP server,
// registered by setup (`mcp__downshift__`) or by the plugin.
func isRetrieveMCPTool(entry string) bool {
	return strings.HasPrefix(entry, "mcp__") && strings.Contains(entry, "downshift") &&
		(strings.HasSuffix(entry, "__retrieve") || strings.HasSuffix(entry, "__*"))
}

// toolList splits a frontmatter tool list: `A, B(x), C` or `[A, "B"]`.
func toolList(v string) []string {
	var out []string
	for _, t := range strings.Split(strings.Trim(v, "[]"), ",") {
		if t = strings.Trim(strings.TrimSpace(t), `"'`); t != "" {
			out = append(out, t)
		}
	}
	return out
}
