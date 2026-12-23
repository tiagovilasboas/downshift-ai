// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

// Order puts each agent after its parent, siblings in the order given, and sets
// its depth from that tree, as metrics/agent-tree.ts does. One whose parent is
// not listed hangs from the conversation, and a parent cycle is shown once, so
// no agent that was read disappears. A repeated id is kept once.
func Order(agents []Agent, conversation string) []Agent {
	listed := map[string]bool{}
	for _, a := range agents {
		listed[a.ID] = true
	}
	children := map[string][]Agent{}
	for _, a := range agents {
		if !listed[a.Parent] {
			a.Parent = conversation
		}
		children[a.Parent] = append(children[a.Parent], a)
	}
	seen := map[string]bool{conversation: true}
	var out []Agent
	var walk func(next []Agent, depth int)
	walk = func(next []Agent, depth int) {
		for _, a := range next {
			if seen[a.ID] {
				continue
			}
			seen[a.ID] = true
			a.Depth = depth
			out = append(out, a)
			walk(children[a.ID], depth+1)
		}
	}
	walk(children[conversation], 1)
	walk(agents, 1) // what is left is in a cycle
	return out
}
