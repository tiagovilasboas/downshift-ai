// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package tools

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestWithAddedReportsReturnedBytes(t *testing.T) {
	mk := func(name, text string, err error) Tool {
		return Tool{Name: name, Handler: func(context.Context, json.RawMessage) (Result, error) {
			return Result{Text: text}, err
		}}
	}
	cases := []struct {
		name    string
		tool    Tool
		wantN   int
		wantRow bool
	}{
		{"result of N bytes", mk("providers", strings.Repeat("x", 1234), nil), 1234, true},
		{"error message is what the model reads", mk("apply", "", errors.New("bad arg")), 7, true},
		{"empty result adds nothing", mk("status", "", nil), 0, false},
		{"retrieve is netted by the retrieval log", mk(RetrieveTool, strings.Repeat("y", 500), nil), 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var rows []int
			var names []string
			ts := WithAdded([]Tool{c.tool}, func(tool, _ string, n int) { names = append(names, tool); rows = append(rows, n) })
			_, _ = ts[0].Handler(context.Background(), nil)
			if c.wantRow != (len(rows) == 1) || (c.wantRow && (rows[0] != c.wantN || names[0] != c.tool.Name)) {
				t.Fatalf("rows %v names %v, want one row of %d=%v", rows, names, c.wantN, c.wantRow)
			}
			if len(rows) > 1 {
				t.Fatalf("one call wrote %d rows", len(rows))
			}
		})
	}
}

func TestWithAddedNilRecordIsIdentity(t *testing.T) {
	in := []Tool{{Name: "x"}}
	if out := WithAdded(in, nil); &out[0] != &in[0] {
		t.Fatal("a nil record must return the tools unchanged")
	}
}
