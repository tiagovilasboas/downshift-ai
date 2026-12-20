// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/quota"
)

// cliQuotaCollectors maps a harness id to its read-only CLI quota collector.
// Harnesses without an entry fall back to TranscriptQuota (if declared).
var cliQuotaCollectors = map[string]func(context.Context, time.Duration) (quota.Snapshot, error){
	"antigravity": quota.CollectAntigravity,
}
