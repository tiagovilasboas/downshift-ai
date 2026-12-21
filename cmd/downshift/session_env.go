// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// sessionHashOf turns a raw session id or its hash into the hash the hooks
// store; "" stays "".
func sessionHashOf(id string) string {
	id = strings.TrimSpace(id)
	if id == "" || telemetry.ValidSessionHash(id) {
		return id
	}
	return telemetry.HashSessionID(id)
}

// envSessionHash is the hashed session id from the environment variable some
// harness declares (HarnessCapabilities.SessionEnv), or "" when none is set.
// The raw id is never returned.
func envSessionHash() string { return envSessionHashFrom(os.Getenv) }

// envSessionHashFrom is envSessionHash over an injected getenv. A value that
// already is a session hash is returned as is.
func envSessionHashFrom(getenv func(string) string) string {
	for _, n := range core.AllHarnessCaps() {
		if n.Caps.SessionEnv == "" {
			continue
		}
		if raw := strings.TrimSpace(getenv(n.Caps.SessionEnv)); raw != "" {
			if telemetry.ValidSessionHash(raw) {
				return raw
			}
			if h := telemetry.HashSessionID(raw); h != "" {
				return h
			}
		}
	}
	return ""
}
