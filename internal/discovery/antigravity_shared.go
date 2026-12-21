// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import "context"

// The Antigravity quota collector (internal/quota) runs the same `agy` binary
// as AntigravityCLI. These wrappers let it reuse the trusted-path resolution,
// the environment allowlist, the WaitDelay and the bounded stdout of this
// package instead of a second, drifting copy.

// ResolveAntigravityBin returns the agy binary on PATH, or
// ~/.gemini/bin/agy, only when it lives on a trusted (non-temp, non-cwd) path.
func ResolveAntigravityBin() (string, error) { return resolveAntigravityBin() }

// RunAntigravity runs agy with the CLI environment allowlist (no provider API
// keys), a WaitDelay so a grandchild holding stdout cannot outlive ctx, and a
// bounded stdout.
func RunAntigravity(ctx context.Context, bin string, args ...string) ([]byte, error) {
	return runCLI(ctx, bin, args...)
}

// AntigravityJSON strips ANSI escapes from agy output and returns the bytes
// from the first line that opens a JSON object.
func AntigravityJSON(data []byte) ([]byte, error) {
	return extractJSONObject(agyANSI.ReplaceAll(data, nil))
}
