// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strconv"
	"strings"
)

const gitConfigCount = "GIT_CONFIG_COUNT"

// explicitBareRepoEnv adds safe.bareRepository=explicit (git 2.38 or later) to
// env as command-line config, after the entries the caller already passes in
// GIT_CONFIG_*. A count git cannot read is left alone: git then refuses to run.
func explicitBareRepoEnv(env []string) []string {
	count, out := 0, make([]string, 0, len(env)+3)
	for _, kv := range env {
		name, value, _ := strings.Cut(kv, "=")
		if !strings.EqualFold(name, gitConfigCount) {
			out = append(out, kv)
			continue
		}
		if value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 0 {
				return env
			}
			count = n
		}
	}
	i := strconv.Itoa(count)
	return append(out,
		"GIT_CONFIG_KEY_"+i+"=safe.bareRepository",
		"GIT_CONFIG_VALUE_"+i+"=explicit",
		gitConfigCount+"="+strconv.Itoa(count+1))
}
