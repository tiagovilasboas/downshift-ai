// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

type fcObj = map[string]any

const fcMarker = "PROMPT-MARKER-7"

func fcTool(name string, deferred bool) fcObj {
	t := fcObj{"name": name, "description": "invented tool", "input_schema": fcObj{"type": "object"}}
	if deferred {
		t["defer_loading"] = true
	}
	return t
}

func fcShapeLine() fcObj {
	return fcObj{
		"type": "api-request-shape", "shapeHash": "h1", "timestamp": "2026-01-02T03:04:05Z",
		"shape": fcObj{
			"system": []fcObj{fcObj{"type": "text", "text": strings.Repeat("s", 100)}},
			"tools": []fcObj{
				fcTool("Bash", false), fcTool("mcp__srvA__t1", false), fcTool("mcp__srvB__t2", true),
				fcTool("mcp__plugin_downshift_downshift__providers", false),
			},
		},
	}
}

func fcAssistant(id string, in, create, read int) fcObj {
	content := []fcObj{fcObj{"type": "tool_use", "name": "Bash", "input": fcObj{"command": fcMarker}}}
	usage := fcObj{"input_tokens": in, "cache_creation_input_tokens": create, "cache_read_input_tokens": read}
	return fcObj{"type": "assistant", "message": fcObj{"id": id, "content": content, "usage": usage}}
}

func fcWrite(t *testing.T, path string, lines []fcObj, junk bool) {
	t.Helper()
	var b strings.Builder
	for i, l := range lines {
		raw, err := json.Marshal(l)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(raw)
		b.WriteString("\n")
		if junk && i == 0 {
			b.WriteString("{not json assistant" + "\n")
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

func fcFull() []fcObj {
	return []fcObj{
		fcObj{"type": "user", "timestamp": "2026-01-02T03:04:04Z", "message": fcObj{"role": "user", "content": fcMarker}},
		fcAtt("instructions", fcObj{"files": []fcObj{fcObj{"path": "/x/PATH-MARKER-9", "content": fcMarker}}}),
		fcAtt("skill_listing", fcObj{"content": strings.Repeat("k", 50), "names": []string{"NAME-MARKER-3"}}),
		fcAtt("deferred_tools_delta", fcObj{"addedLines": []string{"aa", "bbb"}, "addedNames": []string{"NAME-MARKER-3"}}),
		fcAtt("mcp_instructions_delta", fcObj{"addedBlocks": []string{"cccc"}}),
		fcAtt("agent_listing_delta", fcObj{"addedLines": []string{"d"}}),
		fcAtt("prompt_snapshot", fcObj{"systemPrompt": strings.Repeat("z", 999)}),
		fcShapeLine(),
		fcObj{"type": "api-request", "id": "r1", "shapeHash": "h1"},
		fcAssistant("m1", 10, 1000, 500),
		fcAssistant("m1", 99, 99, 99),
		fcObj{"type": "api-request", "id": "r2", "shapeHash": "h1"},
		fcAssistant("m2", 20, 0, 1500),
	}
}

func fcShapeChars(t *testing.T) int64 {
	t.Helper()
	l := fcShapeLine()["shape"].(fcObj)
	n := 100
	for _, tool := range l["tools"].([]fcObj) {
		if tool["defer_loading"] == nil {
			raw, _ := json.Marshal(tool)
			n += len(raw)
		}
	}
	return int64(n)
}

func TestReadFixedContext(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "s.jsonl")
	fcWrite(t, path, fcFull(), true)
	got, ok := ReadFixedContext(path)
	if !ok || !got.Logged || got.Subagent {
		t.Fatalf("ok=%v session=%+v", ok, got)
	}
	kinds := map[fixedcontext.Kind]string{}
	for _, p := range got.Parts {
		kinds[p.Kind] += p.Owner
	}
	want := map[fixedcontext.Kind]string{
		fixedcontext.KindSystem: "", fixedcontext.KindBuiltinTools: "",
		fixedcontext.KindMCPTools: "srvA", fixedcontext.KindOwnTools: "downshift",
	}
	if len(got.Parts) != 4 || len(kinds) != 4 || kinds[fixedcontext.KindMCPTools] != want[fixedcontext.KindMCPTools] ||
		kinds[fixedcontext.KindOwnTools] != want[fixedcontext.KindOwnTools] {
		t.Fatalf("parts = %+v (deferred srvB must be absent)", got.Parts)
	}
	if got.Turns != 2 || got.InputSide != 1510+1520 || got.FirstTurnInput != 1510 {
		t.Fatalf("one message id counts once: turns=%d input=%d first=%d", got.Turns, got.InputSide, got.FirstTurnInput)
	}
	if got.PrefixChars != 2*fcShapeChars(t) {
		t.Fatalf("PrefixChars = %d, want %d", got.PrefixChars, 2*fcShapeChars(t))
	}
	if got.OtherChars != 2*len(fcMarker)+2+60 {
		t.Fatalf("OtherChars = %d", got.OtherChars)
	}
	raw, err := json.Marshal(got)
	if err != nil || strings.Contains(string(raw), fcMarker) || strings.Contains(string(raw), "PATH-MARKER-9") || strings.Contains(string(raw), "NAME-MARKER-3") {
		t.Fatalf("session leaks prompt text: %v", err)
	}
}

func TestReadFixedContextDegrades(t *testing.T) {
	dir := t.TempDir()
	noShape := fcWithout(fcFull(), "api-request-shape", "api-request")
	plain := filepath.Join(dir, "plain.jsonl")
	fcWrite(t, plain, noShape, false)
	if got, ok := ReadFixedContext(plain); !ok || got.Logged || got.Turns != 2 || len(got.Parts) != 0 {
		t.Fatalf("no shape keeps usage: ok=%v %+v", ok, got)
	}
	sub := filepath.Join(dir, "proj", "subagents", "agent.jsonl")
	fcWrite(t, sub, fcFull(), false)
	if got, ok := ReadFixedContext(sub); !ok || !got.Subagent {
		t.Fatalf("subagents path: ok=%v %+v", ok, got)
	}
	empty := filepath.Join(dir, "empty.jsonl")
	fcWrite(t, empty, fcWithout(fcFull(), "assistant"), false)
	if _, ok := ReadFixedContext(empty); ok {
		t.Fatal("a log without usage must not be ok")
	}
	if _, ok := ReadFixedContext(filepath.Join(dir, "missing.jsonl")); ok {
		t.Fatal("a missing file must not be ok")
	}
}

func fcAtt(kind string, body fcObj) fcObj {
	body["type"] = kind
	return fcObj{"type": "attachment", "attachment": body}
}

func fcWithout(lines []fcObj, types ...string) []fcObj {
	var out []fcObj
	for _, l := range lines {
		drop := false
		for _, ty := range types {
			drop = drop || l["type"] == ty
		}
		if !drop {
			out = append(out, l)
		}
	}
	return out
}

func fcWithFirst(extra fcObj) []fcObj {
	return append([]fcObj{extra}, fcFull()...)
}

func TestReadFixedContextFreshness(t *testing.T) {
	dir := t.TempDir()
	twoUsers := append([]fcObj{fcFull()[0]}, fcFull()...)
	cases := map[string][]fcObj{
		"fresh":            fcFull(),
		"derived from":     fcWithFirst(fcObj{"type": "derived-from", "sessions": []string{"a"}}),
		"summary":          fcWithFirst(fcObj{"type": "summary", "summary": "old"}),
		"compact boundary": fcWithFirst(fcObj{"type": "system", "subtype": "compact_boundary"}),
		"compact summary":  fcWithFirst(fcObj{"type": "user", "isCompactSummary": true, "message": fcObj{"content": "s"}}),
		"two user turns":   twoUsers,
		"prior assistant":  fcWithFirst(fcObj{"type": "assistant", "message": fcObj{"id": "m0"}}),
	}
	for name, lines := range cases {
		path := filepath.Join(dir, strings.ReplaceAll(name, " ", "_")+".jsonl")
		fcWrite(t, path, lines, false)
		got, ok := ReadFixedContext(path)
		if !ok || !got.Logged || got.Fresh != (name == "fresh") {
			t.Errorf("%s: ok=%v logged=%v fresh=%v", name, ok, got.Logged, got.Fresh)
		}
	}
}
