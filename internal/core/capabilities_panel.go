// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

// PanelCaps is what `downshift panel` needs to know about a harness beyond its
// reader. Embedded in HarnessCapabilities.
type PanelCaps struct {
	// ShellEnvIsThread means ShellEnv holds the id of the conversation the
	// shell belongs to, which is preferred over SessionEnv.
	ShellEnvIsThread bool
}

// codexPanel: CODEX_THREAD_ID is the thread of the shell, CODEX_SESSION_ID the
// session it shares with its children.
var codexPanel = PanelCaps{ShellEnvIsThread: true}

// ConversationEnvs lists the variables that hold the conversation id in a
// command run from the harness, the preferred one first.
func (c HarnessCapabilities) ConversationEnvs() []string {
	var out []string
	if c.ShellEnvIsThread && c.ShellEnv != "" {
		out = append(out, c.ShellEnv)
	}
	if c.SessionEnv != "" {
		out = append(out, c.SessionEnv)
	}
	return out
}
