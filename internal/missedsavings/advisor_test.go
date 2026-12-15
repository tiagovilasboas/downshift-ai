// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// claudeAdvised is an assistant line in the shape Claude Code 2.1.328 writes
// for a turn that called the advisor (numbers from a real session): the
// executor's own iterations and one advisor_message with its model. The
// top-level usage holds the executor's tokens only.
func claudeAdvised(ago time.Duration, id, model string, in, out int64) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"message":{"id":%q,"model":"claude-sonnet-5-5",`+
		`"content":[{"type":"text","text":"PRIVATE answer"}],"usage":{"input_tokens":4,"cache_read_input_tokens":117514,"output_tokens":416,"iterations":[`+
		`{"input_tokens":2,"output_tokens":26,"cache_read_input_tokens":55945,"cache_creation_input_tokens":5624,"type":"message"},`+
		`{"input_tokens":%d,"output_tokens":%d,"cache_read_input_tokens":0,"cache_creation_input_tokens":0,"type":"advisor_message","model":%q},`+
		`{"input_tokens":2,"output_tokens":390,"cache_read_input_tokens":61569,"cache_creation_input_tokens":842,"type":"message"}]}}}`,
		stamp(ago), id, in, out, model)
}

func TestAdvisorCallsAreCountedOncePerMessage(t *testing.T) {
	home := t.TempDir()
	h := time.Hour
	first := claudeAdvised(h, "msg_1", "claude-opus-5-5", 63161, 1328)
	writeLines(t, filepath.Join(home, ".claude", "projects", "p", "s.jsonl"),
		claudeUserText(h, "fix the median"),
		first,
		first, // Claude Code repeats a response's usage on each of its lines
		claudeAdvised(h, "msg_2", "claude-opus-5-5", 67834, 1723),
		claudeAdvised(48*h, "msg_old", "claude-opus-5-5", 50000, 1000), // outside the window
	)
	// A resumed session copies the same message into another file.
	writeLines(t, filepath.Join(home, ".claude", "projects", "p", "resumed.jsonl"), first)
	writeLines(t, filepath.Join(home, ".claude", "projects", "p", "s", "subagents", "agent-1.jsonl"),
		claudeAdvised(h, "msg_sub", "claude-fable-5-2", 1000, 10))

	r := scan(t, home, HarnessClaudeCode, 24*h)
	want := Advisor{Calls: 3, InputTokens: 131995, OutputTokens: 3061, ByModel: []AdvisorModel{
		{Model: "claude-opus-5-5", Calls: 2, InputTokens: 130995, OutputTokens: 3051},
		{Model: "claude-fable-5-2", Calls: 1, InputTokens: 1000, OutputTokens: 10},
	}}
	if !reflect.DeepEqual(r.Total.Advisor, want) {
		t.Fatalf("advisor = %+v\nwant %+v", r.Total.Advisor, want)
	}
	raw, _ := json.Marshal(r)
	if strings.Contains(string(raw), "PRIVATE") || strings.Contains(string(raw), "median") {
		t.Error("message text reached the report")
	}
}

func TestNoAdvisorCallsGiveAnEmptyList(t *testing.T) {
	home := t.TempDir()
	writeLines(t, filepath.Join(home, ".claude", "projects", "p", "s.jsonl"),
		claudeUserText(time.Hour, "no advisor here"),
		// "advisor_message" as text is not an advisor call
		`{"type":"user","timestamp":"`+stamp(time.Hour)+`","message":{"content":"what is an advisor_message?"}}`,
	)
	r := scan(t, home, HarnessAll, 24*time.Hour)
	if r.Total.Advisor.Calls != 0 || r.Total.Advisor.ByModel == nil {
		t.Fatalf("advisor = %+v, want no calls and an empty list", r.Total.Advisor)
	}
	for _, s := range r.Harnesses {
		if s.Advisor.ByModel == nil {
			t.Errorf("%s: by_model is null in JSON", s.Harness)
		}
	}
}
