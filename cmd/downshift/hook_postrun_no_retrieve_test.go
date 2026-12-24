// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Through the shared runner: the same page is cut for an agent that can run
// `downshift retrieve` and reaches the built-in web-fetch agent whole.
func TestPostRun_FetchedPageWholeForAgentWithoutShell(t *testing.T) {
	var page strings.Builder
	for i := 0; i < 300; i++ {
		fmt.Fprintf(&page, "Paragraph %04d of the fetched page, with enough text to pass the threshold.\n", i)
	}
	for _, tc := range []struct {
		agentType string
		wantCut   bool
	}{{"general-purpose", true}, {"web-fetch", false}} {
		t.Run(tc.agentType, func(t *testing.T) {
			state := postRunEnv(t, true)
			t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
			var payload map[string]any
			if err := json.Unmarshal(postPayload(t, "WebFetch", map[string]any{"url": "https://example.test"},
				map[string]any{"result": page.String(), "code": 200}), &payload); err != nil {
				t.Fatal(err)
			}
			payload["cwd"], payload["agent_id"], payload["agent_type"] = t.TempDir(), "agent-1", tc.agentType
			raw, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			_, updated := honorAnswer(t, portFor("claude-code"), raw)
			if cut := updated != nil; cut != tc.wantCut {
				t.Fatalf("page cut = %v, want %v", cut, tc.wantCut)
			}
			rows := execRows(t, state)
			if len(rows) != 1 || rows[0].Compacted != tc.wantCut {
				t.Fatalf("rows = %+v, want one with compacted=%v", rows, tc.wantCut)
			}
			if !tc.wantCut && rows[0].Passthrough != execwrap.PassthroughNoRetrieve {
				t.Errorf("passthrough = %q, want %q", rows[0].Passthrough, execwrap.PassthroughNoRetrieve)
			}
		})
	}
}
