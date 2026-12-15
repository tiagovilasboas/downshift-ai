// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package tools

import (
	"context"
	"encoding/json"
)

// RetrieveTool is the name of the tool whose result is a read-back of kept
// output. Successful reads are already netted by the retrieval log.
const RetrieveTool = "retrieve"

// AddedFunc receives the tool name, the calling client's name (clientInfo.name,
// "" when the client sent none) and the added bytes of the tool result.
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

// WithAdded reports only bytes not already charged by a successful
// retrieval or a worker cut. JSON framing, escaping and errors still count.
// A nil record returns the tools unchanged. The input slice is not modified.
func WithAdded(ts []Tool, record AddedFunc) []Tool {
	if record == nil {
		return ts
	}
	out := make([]Tool, len(ts))
	for i, t := range ts {
		out[i] = t
		if t.Handler == nil {
			continue
		}
		name, inner := t.Name, t.Handler
		out[i].Handler = func(ctx context.Context, args json.RawMessage) (Result, error) {
			res, err := inner(ctx, args)
			if name == RetrieveTool && err == nil && !res.IsError {
				return res, nil
			}
			n := len(res.Text) - res.cutBytes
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
