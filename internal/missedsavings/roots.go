// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import "path/filepath"

// claudeRoots is the projects directory under CLAUDE_CONFIG_DIR, when set and
// not the default, then ~/.claude/projects.
func claudeRoots(home, configDir string) []string {
	def := filepath.Join(home, ".claude", "projects")
	if configDir != "" {
		if own := filepath.Join(configDir, "projects"); filepath.Clean(own) != filepath.Clean(def) {
			return []string{own, def}
		}
	}
	return []string{def}
}
