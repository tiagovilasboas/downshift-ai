// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package transport

import (
	"sync"
	"testing"
)

// The fixed context (instructions and tool definitions) is reported once per
// server process, at the first tools/list, with the client's name, and its
// size covers both parts.
func TestFixedContextIsReportedOnceAtToolsList(t *testing.T) {
	var mu sync.Mutex
	var calls []int
	var client string
	info := Info{Name: "downshift-test", Version: "0.0.1", Instructions: "call providers first",
		OnFixedContext: func(c string, n int) { mu.Lock(); defer mu.Unlock(); calls = append(calls, n); client = c }}
	w := startInfo(t, info, whoami())
	w.send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"claude-code","version":"2"}}}`)
	result(t, w.recv())
	w.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	for id := 2; id <= 3; id++ {
		w.send(`{"jsonrpc":"2.0","id":` + string(rune('0'+id)) + `,"method":"tools/list"}`)
		result(t, w.recv())
	}
	mu.Lock()
	defer mu.Unlock()
	if len(calls) != 1 {
		t.Fatalf("reported %d times, want once", len(calls))
	}
	if client != "claude-code" {
		t.Errorf("client = %q", client)
	}
	if min := len("call providers first") + len(`"name":"whoami"`); calls[0] < min {
		t.Errorf("fixed bytes %d, want at least instructions plus a definition (%d)", calls[0], min)
	}
}
