// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode_test

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
)

func TestParseToolOutput_AgentID(t *testing.T) {
	for payload, want := range map[string]string{
		`{"session_id":"s","agent_id":"a1","tool_name":"Read","tool_response":{"content":"x"}}`: "a1",
		`{"session_id":"s","tool_name":"Read","tool_response":{"content":"x"}}`:                 "",
	} {
		out, ok := claudecode.ParseToolOutput([]byte(payload))
		if !ok || out.Agent != want {
			t.Fatalf("agent = %q ok=%v, want %q for %s", out.Agent, ok, want, payload)
		}
	}
}
