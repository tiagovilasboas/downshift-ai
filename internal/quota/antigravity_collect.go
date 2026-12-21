// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"context"
	"fmt"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/discovery"
)

const agyQuotaTimeout = 20 * time.Second

// The binary resolution and the spawner are discovery's: one trusted-path
// check, one environment allowlist (no provider API keys reach agy) and one
// WaitDelay for every agy call Downshift makes.
var (
	agyQuotaResolveBin = discovery.ResolveAntigravityBin
	agyQuotaRunCLI     = discovery.RunAntigravity
)

// CollectAntigravity runs Antigravity's read-only `agy -p /usage --output-format json`
// command and parses the snapshot with the native antigravity-usage parser.
func CollectAntigravity(ctx context.Context, ttl time.Duration) (Snapshot, error) {
	bin, err := agyQuotaResolveBin()
	if err != nil {
		return Snapshot{}, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, agyQuotaTimeout)
		defer cancel()
	}
	out, err := agyQuotaRunCLI(ctx, bin, "-p", "/usage", "--output-format", "json")
	if err != nil {
		return Snapshot{}, fmt.Errorf("antigravity quota failed: %w", err)
	}
	return ParseNative("antigravity-usage", out, time.Now().UTC(), ttl)
}
