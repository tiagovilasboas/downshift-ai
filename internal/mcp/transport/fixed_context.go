// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package transport

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// FixedBytes is the fixed context a server puts in its client's model
// context once per session: the instructions and the JSON of every tool
// definition, as tools/list sends them.
func FixedBytes(instructions string, defs []*mcp.Tool) int {
	n := len(instructions)
	if b, err := json.Marshal(defs); err == nil {
		n += len(b)
	}
	return n
}

// fixedContextOnce reports fixed bytes to report at the first tools/list that
// succeeds, with the client name the request carries.
func fixedContextOnce(fixed int, report func(string, int)) mcp.Middleware {
	var once sync.Once
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			res, err := next(ctx, method, req)
			if err == nil && method == "tools/list" {
				once.Do(func() { report(listClient(req), fixed) })
			}
			return res, err
		}
	}
}

// listClient is the clientInfo.name of a tools/list request, "" when none.
func listClient(req mcp.Request) (name string) {
	defer func() { _ = recover() }() // a malformed session must not stop the server
	r, ok := req.(*mcp.ListToolsRequest)
	if !ok || r == nil {
		return ""
	}
	if ci := r.ClientInfo(); ci != nil {
		return ci.Name
	}
	return ""
}
