// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"os"
	"strings"
)

// gitLocationVars point git at one repository. A git hook (pre-push, for
// one) exports them; inherited by the runner's git calls, the agent or the
// check, they would make every command act on that repository instead of the
// throwaway worktree: `git init` there even turns it bare.
var gitLocationVars = []string{
	"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR",
	"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_PREFIX",
	"GIT_NAMESPACE", "GIT_CEILING_DIRECTORIES", "GIT_DISCOVERY_ACROSS_FILESYSTEM",
}

// cleanEnv is base without the variables that pin git to a repository, so a
// command's cmd.Dir decides which repository git sees.
func cleanEnv(base []string) []string {
	out := make([]string, 0, len(base))
	for _, kv := range base {
		name, _, _ := strings.Cut(kv, "=")
		if !isGitLocationVar(name) {
			out = append(out, kv)
		}
	}
	return out
}

func isGitLocationVar(name string) bool {
	for _, v := range gitLocationVars {
		if strings.EqualFold(name, v) {
			return true
		}
	}
	return false
}

// processEnv is the environment every child of the runner gets, with PWD set
// to dir: an explicit Env makes os/exec stop setting PWD for cmd.Dir.
func processEnv(dir string) []string {
	env := cleanEnv(os.Environ())
	out := env[:0]
	for _, kv := range env {
		if !strings.HasPrefix(kv, "PWD=") {
			out = append(out, kv)
		}
	}
	if dir != "" {
		out = append(out, "PWD="+dir)
	}
	return out
}
