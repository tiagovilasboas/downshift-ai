// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// logSteeringForExec charges the installed steering of a harness whose own
// hooks never reached logInstalledSteeringOnce, from the first compact run
// of a session Downshift can see. It claims the same per-session marker as
// the hook paths, so a session that already has a steering row is never
// charged twice. The session is the hook's --session hash, else the one
// harnessEnvSession finds; with neither there is nothing to deduplicate on
// and nothing is logged. Only byte counts are stored.
func logSteeringForExec(harness, session string, getenv func(string) string) {
	if session == "" {
		session = harnessEnvSession(harness, getenv)
	}
	if session == "" {
		return
	}
	logInstalledSteeringOnce(harness, session)
}

// harnessEnvSession is the hash of the id harness exports in its declared
// SessionEnv (data in HarnessCapabilities), or "" when the harness declares
// none or the variable is empty.
func harnessEnvSession(harness string, getenv func(string) string) string {
	caps, ok := core.CapsFor(harness)
	if !ok || caps.SessionEnv == "" {
		return ""
	}
	id := getenv(caps.SessionEnv)
	if id == "" && execModelReaders[caps.ContextLogFormat] != nil && caps.ShellEnv != "" {
		id = getenv(caps.ShellEnv)
	}
	if id == "" {
		return ""
	}
	return telemetry.HashSessionID(id)
}
