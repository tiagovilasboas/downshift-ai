// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// The repeat-read pointer says "already read in this session". It must hold
// only for the agent that saw the text: a subagent never gets a pointer to
// content only its parent (or a sibling) read.

func agentRun(t *testing.T, in hookport.ToolOutput, agent string) Result {
	t.Helper()
	keep, _ := seenKeep(t)
	caps := allCaps
	if in.VerboseKind == VerboseKindMCP {
		caps = mcpCaps
	}
	return Compact(caps, in, Options{Keep: keep, Balanced: true, Session: sessA, Agent: agent})
}

type agentCase struct {
	name string
	in   func(t *testing.T) hookport.ToolOutput
	// pointer reports whether res replaced the output with a pointer.
	pointer func(r Result) bool
}

func agentCases() []agentCase {
	return []agentCase{
		{"read tool", func(t *testing.T) hookport.ToolOutput {
			p := filepath.Join(t.TempDir(), "a.go")
			content := makeFileContent(30)
			if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			return hookport.ToolOutput{Category: core.CategoryRead, Content: content, HasContent: true,
				ToolInput: readInputJSON(t, map[string]any{"file_path": p})}
		}, func(r Result) bool { return r.Replaced && strings.Contains(r.Output.Content, "already read") }},
		{"shell cat", func(t *testing.T) hookport.ToolOutput {
			return shellRead("cat a.go", strings.Repeat("package x // some file text\n", 200))
		}, func(r Result) bool { return r.Replaced && strings.Contains(r.Output.Stdout, "unchanged") }},
		{"mcp doc", func(t *testing.T) hookport.ToolOutput {
			return mcpDocOutput("mcp__datadog__load_datadog_skill", `{"name":"rum"}`, strings.Repeat("Static schema reference line.\n", 30))
		}, func(r Result) bool { return r.Replaced && strings.Contains(r.Output.Content, "already loaded") }},
	}
}

func TestAgentScope_ChildDoesNotInheritParentRead(t *testing.T) {
	for _, c := range agentCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(paths.EnvStateDir, t.TempDir())
			in := c.in(t)
			if r := agentRun(t, in, ""); c.pointer(r) {
				t.Fatalf("parent first read must pass: %+v", r)
			}
			r := agentRun(t, in, "a1")
			if c.pointer(r) || r.Compacted {
				t.Fatalf("child's first read must get the content, not a pointer: %+v", r)
			}
			if !c.pointer(agentRun(t, in, "a1")) {
				t.Fatal("the same agent reading twice must get a pointer")
			}
			if !c.pointer(agentRun(t, in, "")) {
				t.Fatal("the main session's repeat must stay a pointer")
			}
		})
	}
}

func TestAgentScope_AgentsDoNotSeeEachOther(t *testing.T) {
	for _, c := range agentCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(paths.EnvStateDir, t.TempDir())
			in := c.in(t)
			agentRun(t, in, "a1")
			if r := agentRun(t, in, "a2"); c.pointer(r) {
				t.Fatalf("a2 must not see a1's read: %+v", r)
			}
		})
	}
}
