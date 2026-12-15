// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// A subagent that called the advisor: the shape Claude Code 2.1.328 writes,
// numbers from a real subagent (one Opus call, 58,468 uncached input tokens).
// The call's line is repeated while streaming and counts once; its tokens stay
// out of the child's own counts.
func TestSubagentStop_RecordsAdvisorCallsApart(t *testing.T) {
	log, small, frontier, res := stopSetup(t)
	seedLaunch(t, log, small, frontier, res)
	advised := `{"type":"assistant","message":{"id":"msg_a","model":"claude-sonnet-5-5","content":[{"type":"text","text":"never stored"}],` +
		`"usage":{"input_tokens":3,"output_tokens":274,"cache_read_input_tokens":103415,"cache_creation_input_tokens":10725,"iterations":[` +
		`{"type":"message","input_tokens":2,"output_tokens":20,"cache_read_input_tokens":50000,"cache_creation_input_tokens":725},` +
		`{"type":"advisor_message","model":"claude-opus-5-5","input_tokens":58468,"output_tokens":680,"cache_read_input_tokens":0,"cache_creation_input_tokens":0},` +
		`{"type":"message","input_tokens":1,"output_tokens":254,"cache_read_input_tokens":53415,"cache_creation_input_tokens":10000}]}}}`
	rows := []string{`{"type":"user","message":{"content":"fix m.py"}}`, advised, advised}
	p := filepath.Join(t.TempDir(), "agent-"+stopAgent+".jsonl")
	if err := os.WriteFile(p, []byte(strings.Join(rows, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	claudecode.HandleSubagentStop(stopPayload(p), "test", res)
	got := usageEvents(t)
	if len(got) != 1 {
		t.Fatalf("usage events = %d, want 1", len(got))
	}
	ev := got[0]
	if *ev.InputTokens != 3 || *ev.OutputTokens != 274 || *ev.CachedTokens != 114140 {
		t.Errorf("child tokens = %d/%d/%d, want the message totals 3/274/114140", *ev.InputTokens, *ev.OutputTokens, *ev.CachedTokens)
	}
	want := []telemetry.AdvisorUsage{{Model: "claude-opus-5-5", Calls: 1, InputTokens: 58468, OutputTokens: 680}}
	if !reflect.DeepEqual(ev.Advisor, want) {
		t.Fatalf("advisor = %+v, want %+v", ev.Advisor, want)
	}
	raw, _ := os.ReadFile(log)
	if strings.Contains(string(raw), "never stored") || strings.Contains(string(raw), "fix m.py") {
		t.Error("transcript text reached the event log")
	}
}
