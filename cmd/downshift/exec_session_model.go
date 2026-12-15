// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/codex"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

var execModelReaders = map[string]func(string) string{
	"codex-jsonl": codex.ExecModel,
}

// Never attribute a row from another hook session to the shell's model.
func execSessionModel(harness, session string) string {
	caps, ok := core.CapsFor(harness)
	if !ok || session == "" || harnessEnvSession(harness, os.Getenv) != session {
		return ""
	}
	if read := execModelReaders[caps.ContextLogFormat]; read != nil {
		if thread := os.Getenv(caps.ShellEnv); thread != "" {
			return read(thread)
		}
		return read(os.Getenv(caps.SessionEnv))
	}
	return envModel(harness)
}
