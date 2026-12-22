// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"os"
	"strings"
)

// cleanEnv is base without any GIT_* variable. A repository hook exports
// GIT_DIR and friends, and GIT_CONFIG_* can name a config file: any of them
// inherited by the runner's git calls, the agent or the check would point git
// at a repository or config other than the throwaway checkout's.
func cleanEnv(base []string) []string {
	out := make([]string, 0, len(base))
	for _, kv := range base {
		if len(kv) >= 4 && strings.EqualFold(kv[:4], "GIT_") { // Windows names ignore case
			continue
		}
		out = append(out, kv)
	}
	return out
}

// processEnv is the environment every child of the runner gets. PWD is dir: an
// explicit Env makes os/exec stop setting PWD for cmd.Dir. ceiling is the
// run's temp dir, which git's search for a repository never enters, so a
// checkout whose .git was deleted does not resolve to a repository around it.
func processEnv(dir, ceiling string) []string {
	var out []string
	for _, kv := range cleanEnv(os.Environ()) {
		if !strings.HasPrefix(kv, "PWD=") {
			out = append(out, kv)
		}
	}
	return append(out, "PWD="+dir, "GIT_CEILING_DIRECTORIES="+ceiling)
}
