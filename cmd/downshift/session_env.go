// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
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

// envSessionHash is the hashed session id the environment carries, as
// harnessEnvSession reads it for each harness, or "" when none is set. A shell
// started inside another harness's shell holds the ids of both, and nothing
// says which one the caller means: distinct ids are an error that names their
// harnesses, never a pick. The raw id is never returned.
func envSessionHash(getenv func(string) string) (string, error) {
	found, harnesses, distinct := "", []string{}, false
	for _, n := range core.AllHarnessCaps() {
		h := harnessEnvSession(n.Harness, getenv)
		if h == "" {
			continue
		}
		distinct = distinct || (found != "" && h != found)
		found, harnesses = h, append(harnesses, n.Harness)
	}
	if distinct {
		return "", fmt.Errorf("the environment names more than one session (%s); choose one with --session=<id>", strings.Join(harnesses, ", "))
	}
	return found, nil
}
