// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// tsLog builds an invented chain: each line's parentUuid is the previous uuid.
type tsLog struct {
	lines []fcObj
	last  string
}

func (g *tsLog) add(l fcObj) *tsLog {
	uuid := "u" + string(rune('a'+len(g.lines)))
	if _, ok := l["uuid"]; !ok {
		l["uuid"], l["parentUuid"] = uuid, g.last
	}
	g.last = l["uuid"].(string)
	g.lines = append(g.lines, l)
	return g
}

func tsTurn(id string, in, out int) fcObj {
	usage := fcObj{"input_tokens": 1, "cache_creation_input_tokens": in - 101, "cache_read_input_tokens": 100, "output_tokens": out}
	content := []fcObj{fcObj{"type": "tool_use", "name": "Bash", "input": fcObj{"command": fcMarker}}}
	return fcObj{"type": "assistant", "message": fcObj{"id": id, "content": content, "usage": usage}}
}

func tsResult(content any) fcObj {
	block := fcObj{"type": "tool_result", "tool_use_id": "t", "content": content}
	return fcObj{"type": "user", "message": fcObj{"role": "user", "content": []fcObj{block}}}
}

func TestReadTokenSteps(t *testing.T) {
	text := fcMarker + strings.Repeat("x", 8000-len(fcMarker)) // 8000 bytes
	accent := strings.Repeat("é", 2500)                        // 5000 bytes, 2500 characters
	g := &tsLog{}
	g.add(tsTurn("m1", 1000, 50)).add(tsTurn("m1", 1000, 80)) // one response, two lines
	g.add(tsResult(text)).add(tsTurn("m2", 5080, 40))         // clean: 8000 bytes, 4000 tokens
	g.add(tsResult([]fcObj{fcObj{"type": "text", "text": accent}})).add(tsTurn("m3", 7620, 30))
	g.add(tsResult(text)).add(fcObj{"type": "attachment", "rendered": []fcObj{fcObj{"text": fcMarker}}, "attachment": fcObj{"type": "file"}})
	g.add(tsTurn("m4", 12000, 30))
	g.add(tsResult(text)).add(fcObj{"type": "attachment", "attachment": fcObj{"type": "hook_success"}}).add(tsTurn("m5", 16000, 10))
	g.add(fcObj{"type": "user", "message": fcObj{"role": "user", "content": fcMarker}}).add(tsResult(text)).add(tsTurn("m6", 20000, 10))
	g.add(tsResult(text)).add(fcObj{"type": "system", "subtype": "compact_boundary"}).add(tsTurn("m7", 24000, 10))
	g.add(tsResult([]fcObj{fcObj{"type": "text", "text": text}, fcObj{"type": "image"}})).add(tsTurn("m8", 28000, 10))
	g.add(tsResult(text))
	g.add(fcObj{"type": "assistant", "uuid": "elsewhere", "parentUuid": "nowhere", "message": tsTurn("m9", 32000, 10)["message"]})
	path := filepath.Join(t.TempDir(), "s.jsonl")
	fcWrite(t, path, g.lines, true)

	got := ReadTokenSteps(path)
	want := []tokencalib.Step{
		{ToolBytes: 8000, Tokens: 4000},
		{ToolBytes: 5000, Tokens: 2500},
		{ToolBytes: 8000, Tokens: 4350, Attachment: true},
		{ToolBytes: 8000, Tokens: 3970},
		{ToolBytes: 8000, Tokens: 3990, UserText: true},
		{ToolBytes: 8000, Tokens: 3990, Compact: true},
		{ToolBytes: 8000, Tokens: 3990, Image: true},
		{ToolBytes: 8000, Tokens: 3990, OffChain: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d steps %+v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("step %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
	raw, _ := json.Marshal(got)
	if strings.Contains(string(raw), fcMarker) || strings.Contains(string(raw), "PROMPT") {
		t.Fatalf("text leaked into the steps: %s", raw)
	}
	if ReadTokenSteps(filepath.Join(t.TempDir(), "missing.jsonl")) != nil {
		t.Fatal("missing file must give no steps")
	}
}
