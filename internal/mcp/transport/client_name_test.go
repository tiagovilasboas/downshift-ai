// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package transport

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/mcp/tools"
)

// whoami answers with the client name the transport put in the handler's
// context, so a test can see what the added-context wrapper would record.
func whoami() []tools.Tool {
	return []tools.Tool{{Name: "whoami", Handler: func(ctx context.Context, _ json.RawMessage) (tools.Result, error) {
		return tools.Result{Text: "client=" + tools.ClientFrom(ctx)}, nil
	}}}
}

// The handler sees clientInfo.name from the initialize handshake (legacy era)
// and from the per-request metadata (2026-07-28 era); none sent is "".
func TestHandlerSeesTheClientName(t *testing.T) {
	t.Run("initialize handshake", func(t *testing.T) {
		w := startWith(t, whoami())
		w.send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"claude-code","version":"2"}}}`)
		result(t, w.recv())
		w.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
		w.send(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`)
		if got := text(t, w.recv()); got != "client=claude-code" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("per-request metadata", func(t *testing.T) {
		w := startWith(t, whoami())
		meta := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{},"io.modelcontextprotocol/clientInfo":{"name":"codex-mcp-client","version":"1"}}`
		w.send(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"whoami","arguments":{},` + meta + `}}`)
		if got := text(t, w.recv()); got != "client=codex-mcp-client" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("no client info", func(t *testing.T) {
		w := startWith(t, whoami())
		w.send(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"whoami","arguments":{},` + modernMeta + `}}`)
		if got := text(t, w.recv()); got != "client=" {
			t.Fatalf("got %q", got)
		}
	})
}
