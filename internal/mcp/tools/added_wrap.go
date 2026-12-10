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

// AddedFunc receives the tool name and the byte length of one result a tool
// returned to the model.
type AddedFunc func(tool string, n int)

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
				record(name, n)
			}
			return res, err
		}
	}
	return out
}
