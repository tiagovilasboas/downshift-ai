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

func TestWorkerCutAndAddedChargeOneEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		fail       bool
	}{
		{"plain", strings.Repeat("a", 20000), false},
		{"escaped", strings.Repeat("\n", 20000), false},
		{"rejected", strings.Repeat("<", 20000), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, cuts := cutDeps(t, textProc{report: tc.body})
			added := 0
			tool := WithAdded([]Tool{{Name: "collect", Handler: d.collect}}, func(_, _ string, n int) { added += n })[0]
			result, err := tool.Handler(context.Background(), json.RawMessage(`{}`))
			if tc.fail {
				if err == nil || len(*cuts) != 0 || added != len(err.Error()) {
					t.Fatalf("rejected result: cuts=%v added=%d err=%v", *cuts, added, err)
				}
				return
			}
			if err != nil || len(*cuts) != 1 {
				t.Fatalf("cuts=%v err=%v", *cuts, err)
			}
			cut := (*cuts)[0]
			if cut.emitted+added != len(result.Text) || added <= 0 {
				t.Fatalf("cut emitted=%d added=%d result=%d", cut.emitted, added, len(result.Text))
			}
		})
	}
}

func TestRetrieveErrorIsAddedContext(t *testing.T) {
	n := 0
	tool := WithAdded([]Tool{retrieveTool()}, func(_, _ string, size int) { n += size })[0]
	result, err := tool.Handler(context.Background(), json.RawMessage(`{"id":"invalid"}`))
	if err != nil || !result.IsError || n != len(result.Text) {
		t.Fatalf("error=%v result=%+v added=%d", err, result, n)
	}
}
