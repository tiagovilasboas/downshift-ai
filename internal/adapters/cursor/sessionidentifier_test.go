// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package cursor_test

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/cursor"
)

func TestSessionIdentifier(t *testing.T) {
	const id = "bd265136-0000-4000-8000-000000000001"
	ev := cursor.Event{SessionID: id}
	if got := ev.SessionIdentifier(); got != id {
		t.Fatalf("SessionIdentifier() = %q, want %q", got, id)
	}
	// An older version names the conversation only by conversation_id.
	for name, c := range map[string]struct{ payload, want string }{
		"tool call, old": {`{"tool_name":"Shell","conversation_id":"c"}`, "c"},
		"tool call, new": {`{"tool_name":"Shell","conversation_id":"c","session_id":"s"}`, "s"},
		"shell, old":     {`{"hook_event_name":"beforeShellExecution","conversation_id":"c"}`, "c"},
		"shell, new":     {`{"hook_event_name":"beforeShellExecution","conversation_id":"c","session_id":"s"}`, "s"},
	} {
		ev, err := cursor.ParsePayload([]byte(c.payload))
		if err != nil {
			t.Fatal(err)
		}
		if got := ev.(interface{ SessionIdentifier() string }).SessionIdentifier(); got != c.want {
			t.Errorf("%s: session %q, want %q", name, got, c.want)
		}
	}
	var empty cursor.Event
	if got := empty.SessionIdentifier(); got != "" {
		t.Fatalf("empty event SessionIdentifier() = %q, want empty", got)
	}
}
