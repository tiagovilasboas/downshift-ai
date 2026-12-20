// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/antigravity"
)

func TestReadTokenSteps_MultiTurnToolOutputs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "transcript_full.jsonl")
	lines := []string{
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","content":"inspect repo"}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","model":"gemini-4-neon-medium","input_tokens":33005,"cache_read_tokens":0,"output_tokens":479}`,
		`{"step_index":2,"source":"MODEL","type":"GENERIC","content":"` + strings.Repeat("a", 5000) + `"}`,
		`{"step_index":3,"source":"MODEL","type":"GENERIC","content":"` + strings.Repeat("b", 3000) + `"}`,
		`{"step_index":4,"source":"MODEL","type":"PLANNER_RESPONSE","model":"gemini-4-neon-medium","input_tokens":2000,"cache_read_tokens":33484,"output_tokens":200}`,
		`{"step_index":5,"source":"MODEL","type":"GENERIC","content":"` + strings.Repeat("c", 4500) + `"}`,
		`{"step_index":6,"source":"MODEL","type":"PLANNER_RESPONSE","model":"gemini-4-neon-medium","input_tokens":1800,"cache_read_tokens":35484,"output_tokens":100}`,
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := antigravity.ReadTokenSteps(path)
	if len(steps) != 2 {
		t.Fatalf("got %d steps, want 2: %+v", len(steps), steps)
	}
	if steps[0].ToolBytes != 8000 || steps[0].Tokens != 2000 || steps[0].Model != "gemini-4-neon-medium" || !steps[0].Usable() {
		t.Errorf("step[0] = %+v, want ToolBytes=8000 Tokens=2000 Model=gemini-4-neon-medium Usable=true", steps[0])
	}
	if steps[1].ToolBytes != 4500 || steps[1].Tokens != 1600 || steps[1].Model != "gemini-4-neon-medium" || !steps[1].Usable() {
		t.Errorf("step[1] = %+v, want ToolBytes=4500 Tokens=1600 Model=gemini-4-neon-medium Usable=true", steps[1])
	}
}

func TestReadTokenSteps_UserInputAndAttachmentsFlagged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "transcript.jsonl")
	lines := []string{
		`{"step_index":0,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":10000,"cache_read_tokens":0,"output_tokens":100}`,
		`{"step_index":1,"source":"USER_EXPLICIT","type":"USER_INPUT","content":"follow up"}`,
		`{"step_index":2,"source":"MODEL","type":"GENERIC","content":"` + strings.Repeat("x", 5000) + `"}`,
		`{"step_index":3,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":12500,"cache_read_tokens":0,"output_tokens":100}`,
		`{"step_index":4,"source":"SYSTEM_SDK","type":"SYSTEM_MESSAGE","content":"hook note"}`,
		`{"step_index":5,"source":"MODEL","type":"GENERIC","content":"` + strings.Repeat("y", 5000) + `"}`,
		`{"step_index":6,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":15000,"cache_read_tokens":0,"output_tokens":100}`,
		`{"step_index":7,"source":"SYSTEM","type":"CHECKPOINT"}`,
		`{"step_index":8,"source":"MODEL","type":"GENERIC","content":"` + strings.Repeat("z", 5000) + `"}`,
		`{"step_index":9,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":17500,"cache_read_tokens":0,"output_tokens":100}`,
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := antigravity.ReadTokenSteps(path)
	if len(steps) != 3 {
		t.Fatalf("got %d steps, want 3: %+v", len(steps), steps)
	}
	if !steps[0].UserText || steps[0].Usable() {
		t.Errorf("step[0] must have UserText=true and Usable=false: %+v", steps[0])
	}
	if !steps[1].Attachment || steps[1].Usable() {
		t.Errorf("step[1] must have Attachment=true and Usable=false: %+v", steps[1])
	}
	if !steps[2].Compact || steps[2].Usable() {
		t.Errorf("step[2] must have Compact=true and Usable=false: %+v", steps[2])
	}
}

func TestReadTokenSteps_DeduplicatesTranscriptWhenFullExists(t *testing.T) {
	dir := t.TempDir()
	compact := filepath.Join(dir, "transcript.jsonl")
	full := filepath.Join(dir, "transcript_full.jsonl")
	body := strings.Join([]string{
		`{"step_index":0,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":1000,"cache_read_tokens":0,"output_tokens":50}`,
		`{"step_index":1,"source":"MODEL","type":"GENERIC","content":"` + strings.Repeat("a", 5000) + `"}`,
		`{"step_index":2,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":3050,"cache_read_tokens":0,"output_tokens":50}`,
	}, "\n") + "\n"
	if err := os.WriteFile(compact, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if steps := antigravity.ReadTokenSteps(compact); len(steps) != 1 {
		t.Fatalf("without transcript_full.jsonl, got %d steps, want 1", len(steps))
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if steps := antigravity.ReadTokenSteps(compact); steps != nil {
		t.Fatalf("with transcript_full.jsonl present, transcript.jsonl must return nil, got %+v", steps)
	}
	if steps := antigravity.ReadTokenSteps(full); len(steps) != 1 {
		t.Fatalf("transcript_full.jsonl must still be read, got %d steps", len(steps))
	}
}

func TestReadTokenSteps_MalformedAndZeroTokens(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "transcript_full.jsonl")
	lines := []string{
		`not-json`,
		`{"step_index":0,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":1000,"cache_read_tokens":0,"output_tokens":50}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":0,"cache_read_tokens":0,"output_tokens":0}`,
		`{"step_index":2,"source":"MODEL","type":"GENERIC","content":"` + strings.Repeat("a", 5000) + `"}`,
		`{"step_index":3,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":3050,"cache_read_tokens":0,"output_tokens":50}`,
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := antigravity.ReadTokenSteps(path)
	if len(steps) != 1 {
		t.Fatalf("got %d steps, want 1: %+v", len(steps), steps)
	}
	if !steps[0].OffChain || steps[0].Usable() {
		t.Errorf("step after zero-token turn must be OffChain and not Usable: %+v", steps[0])
	}
	if got := antigravity.ReadTokenSteps(filepath.Join(dir, "missing.jsonl")); got != nil {
		t.Errorf("missing file must return nil, got %+v", got)
	}
}

func TestReadTokenSteps_ModelSwitchIsOffChain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "transcript_full.jsonl")
	lines := []string{
		`{"step_index":0,"source":"MODEL","type":"PLANNER_RESPONSE","model":"gemini-4-neon-medium","input_tokens":10000,"cache_read_tokens":0,"output_tokens":100}`,
		`{"step_index":1,"source":"MODEL","type":"GENERIC","content":"` + strings.Repeat("a", 5000) + `"}`,
		`{"step_index":2,"source":"MODEL","type":"PLANNER_RESPONSE","model":"gemini-4-carbon-medium","input_tokens":12500,"cache_read_tokens":0,"output_tokens":100}`,
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := antigravity.ReadTokenSteps(path)
	if len(steps) != 1 {
		t.Fatalf("got %d steps, want 1: %+v", len(steps), steps)
	}
	if !steps[0].OffChain || steps[0].Usable() || steps[0].Model != "gemini-4-carbon-medium" {
		t.Errorf("step across model switch = %+v, want OffChain=true Usable=false Model=gemini-4-carbon-medium", steps[0])
	}
}
