// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package tools

import (
	"context"
	"encoding/json"
)

// RetrieveTool is the name of the tool whose result is a read-back of kept
// output. Its bytes are already netted by the retrieval log, so the added
// context wrapper leaves it out.
const RetrieveTool = "retrieve"

// AddedFunc receives the tool name, the calling client's name (clientInfo.name,
// "" when the client sent none) and the byte length of one result a tool
// returned to the model.
type AddedFunc func(tool, client string, n int)

type clientKey struct{}

// WithClient returns ctx carrying the MCP client name the transport read from
// the request, so the added-context wrapper can name the caller.
func WithClient(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, clientKey{}, name)
}

// ClientFrom is the client name WithClient stored, "" when none.
func ClientFrom(ctx context.Context) string {
	name, _ := ctx.Value(clientKey{}).(string)
	return name
}

// WithAdded wraps every tool except retrieve so that each call reports the
// bytes it returned (the result text, or the error message the model reads
// instead). The caller owns where the count goes; this package never imports
// the ledger. A nil record returns the tools unchanged. The input slice is
// not modified.
func WithAdded(ts []Tool, record AddedFunc) []Tool {
	if record == nil {
		return ts
	}
	out := make([]Tool, len(ts))
	for i, t := range ts {
		out[i] = t
		if t.Name == RetrieveTool || t.Handler == nil {
			continue
		}
		name, inner := t.Name, t.Handler
		out[i].Handler = func(ctx context.Context, args json.RawMessage) (Result, error) {
			res, err := inner(ctx, args)
			n := len(res.Text)
			if err != nil {
				n = len(err.Error())
			}
			if n > 0 {
				record(name, ClientFrom(ctx), n)
			}
			return res, err
		}
	}
	return out
}
