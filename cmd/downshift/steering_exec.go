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
// charged twice. The session is the hook's --session hash, else the hash of
// the id the harness exports in its declared SessionEnv (data in
// HarnessCapabilities); with neither there is nothing to deduplicate on and
// nothing is logged. Only byte counts are stored.
func logSteeringForExec(harness, session string, getenv func(string) string) {
	if session == "" {
		caps, ok := core.CapsFor(harness)
		if !ok || caps.SessionEnv == "" {
			return
		}
		id := getenv(caps.SessionEnv)
		if id == "" {
			return
		}
		session = telemetry.HashSessionID(id)
	}
	logInstalledSteeringOnce(harness, session)
}
