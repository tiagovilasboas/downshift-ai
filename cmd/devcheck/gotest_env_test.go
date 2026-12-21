// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"slices"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// A gate run under `downshift compact` tests with the same environment as a
// direct run, so both share one Go test cache and match CI.
func TestTestEnvDropsCompactDepth(t *testing.T) {
	if execDepthEnv != execwrap.DepthEnv {
		t.Fatalf("execDepthEnv = %q, execwrap.DepthEnv = %q: keep them in step", execDepthEnv, execwrap.DepthEnv)
	}
	got := testEnv([]string{"HOME=/h", execwrap.DepthEnv + "=1", "DOWNSHIFT_EXEC_DEPTHX=2", "PATH=/bin"})
	want := []string{"HOME=/h", "DOWNSHIFT_EXEC_DEPTHX=2", "PATH=/bin"}
	if !slices.Equal(got, want) {
		t.Fatalf("testEnv = %q, want %q", got, want)
	}
}
