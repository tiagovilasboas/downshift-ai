// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/mcp/tools"
	"github.com/tiagovilasboas/downshift-ai/internal/routing/policy"
)

func TestMcpToolsFor(t *testing.T) {
	workerTools := []string{"delegate", "collect", "cancel", "diff", "send", "steer", "release"}
	readWorkerTools := []string{"delegate", "collect", "cancel", "send", "steer", "release"}

	tests := []struct {
		name      string
		mode      string
		wantCount int
		wantHas   []string
		wantNot   []string
	}{
		{
			name:      "empty mode registers info tools only",
			mode:      "",
			wantCount: 6,
			wantNot:   workerTools,
		},
		{
			name:      "off mode registers info tools only",
			mode:      policy.WorkersOff,
			wantCount: 6,
			wantNot:   workerTools,
		},
		{
			name:      "read mode omits diff",
			mode:      policy.WorkersRead,
			wantCount: 12,
			wantHas:   readWorkerTools,
			wantNot:   []string{"diff"},
		},
		{
			name:      "write mode includes all worker tools",
			mode:      policy.WorkersWrite,
			wantCount: 13,
			wantHas:   workerTools,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := mcpToolsFor(tools.Deps{}, policy.Workers{Mode: tc.mode})
			if len(got) != tc.wantCount {
				t.Fatalf("mode %q: got %d tools, want %d", tc.mode, len(got), tc.wantCount)
			}
			names := make(map[string]bool, len(got))
			for _, tool := range got {
				names[tool.Name] = true
			}
			for _, want := range tc.wantHas {
				if !names[want] {
					t.Errorf("mode %q: missing tool %q", tc.mode, want)
				}
			}
			for _, forbid := range tc.wantNot {
				if names[forbid] {
					t.Errorf("mode %q: unexpected tool %q", tc.mode, forbid)
				}
			}
		})
	}
}
