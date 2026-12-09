// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"fmt"
	"path"
	"path/filepath"

	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

// Tier agents are custom subagents setup writes for a harness that picks the
// child model from an agent definition: Markdown with YAML frontmatter, one
// file per agent. The target declares the folder and the agents
// (Target.Agents). No "tools" key is written: a misspelled tool name can hang
// the subagent, and without the key the harness decides.

// Agents is where a harness reads user subagents (relative to HOME) and the
// ones setup writes there.
type Agents struct {
	Dir  string
	List []Agent
}

// Agent is one subagent definition. Model is the harness's own tier alias, not
// a model id. Name and Description are plain YAML scalars.
type Agent struct {
	Name        string
	Description string
	Model       string
	Prompt      string
}

// dest is the agent's file, relative to HOME and /-separated.
func (a Agents) dest(g Agent) string { return path.Join(a.Dir, g.Name+".md") }

// render is the whole file. The ownership marker is a YAML comment, so it
// stays out of the system prompt.
func (g Agent) render() []byte {
	return fmt.Appendf(nil, "---\n# %s, which rewrites it. Edit nothing here.\nname: %s\ndescription: %s\nmodel: %s\nsubagent: true\n---\n\n%s\n",
		configfile.OwnedPhrase, g.Name, g.Description, g.Model, g.Prompt)
}

// planAgents plans the target's tier agents. A file of the same name that
// setup did not write is skipped: it does not stop the rest of the target.
func planAgents(o Options, t Target) []Plan {
	if t.Agents == nil {
		return nil
	}
	var plans []Plan
	for _, g := range t.Agents.List {
		dest := filepath.Join(o.Home, filepath.FromSlash(t.Agents.dest(g)))
		p := planWholeFile(o, t, dest, g.render())
		if p.Err != nil {
			p.Skip, p.Err = p.Err.Error(), nil
		}
		plans = append(plans, p)
	}
	return plans
}

// agentPathsFor lists the target's agent files that have a setup backup.
func agentPathsFor(o Options, t Target) []HarnessFilePath {
	if t.Agents == nil {
		return nil
	}
	var dests []string
	for _, g := range t.Agents.List {
		dests = append(dests, t.Agents.dest(g))
	}
	return backedUpFiles(o, t, dests)
}
