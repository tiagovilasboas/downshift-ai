// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/transcript"
)

func writeTranscript(t *testing.T, name string, lines ...string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	body := strings.Join(lines, "\n")
	if body != "" {
		body += "\n"
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTranscriptContextTokens_LatestPlannerResponseWins(t *testing.T) {
	p := writeTranscript(t, "transcript.jsonl",
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","content":"inspect"}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":50000,"cache_read_tokens":200000,"output_tokens":100}`,
		`{"step_index":2,"source":"MODEL","type":"GENERIC","content":"tool output"}`,
		`{"step_index":3,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":1200,"cache_read_tokens":3400,"output_tokens":50}`,
		`{"step_index":4,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":0,"cache_read_tokens":0,"output_tokens":0}`,
		`{"step_index":5,"source":"MODEL","type":"GENERIC","content":"more"}`,
	)
	got, ok := TranscriptContextTokens(p)
	if !ok || got != 4600 {
		t.Fatalf("TranscriptContextTokens = (%d, %v), want (4600, true)", got, ok)
	}
	if n, ok := (Event{TranscriptPath: p}).ContextTokens(); !ok || n != 4600 {
		t.Fatalf("Event.ContextTokens = (%d, %v), want (4600, true)", n, ok)
	}
}

func TestTranscriptContextTokens_ReadsEvenWhenFullExists(t *testing.T) {
	dir := t.TempDir()
	compact := filepath.Join(dir, "transcript.jsonl")
	full := filepath.Join(dir, "transcript_full.jsonl")
	if err := os.WriteFile(compact, []byte(`{"type":"PLANNER_RESPONSE","input_tokens":1500,"cache_read_tokens":500}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(`{"type":"PLANNER_RESPONSE","input_tokens":9999,"cache_read_tokens":0}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, ok := TranscriptContextTokens(compact); !ok || got != 2000 {
		t.Fatalf("TranscriptContextTokens(transcript.jsonl) = (%d, %v), want (2000, true)", got, ok)
	}
}

func TestTranscriptContextTokens_FailsSoft(t *testing.T) {
	dir := t.TempDir()
	target := writeTranscript(t, "real.jsonl", `{"type":"PLANNER_RESPONSE","input_tokens":100,"cache_read_tokens":50}`)
	link := filepath.Join(dir, "link.jsonl")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	subdir := filepath.Join(dir, "dir.jsonl")
	if err := os.Mkdir(subdir, 0o700); err != nil {
		t.Fatal(err)
	}

	cases := map[string]string{
		"empty path":      "",
		"missing":         filepath.Join(dir, "missing.jsonl"),
		"not jsonl":       writeTranscript(t, "s.txt", `{"type":"PLANNER_RESPONSE","input_tokens":100,"cache_read_tokens":0}`),
		"symlink":         link,
		"directory":       subdir,
		"empty file":      writeTranscript(t, "empty.jsonl"),
		"no planner line": writeTranscript(t, "generic.jsonl", `{"type":"GENERIC","content":"x"}`),
		"zero token turn": writeTranscript(t, "zero.jsonl", `{"type":"PLANNER_RESPONSE","input_tokens":0,"cache_read_tokens":0}`),
		"negative tokens": writeTranscript(t, "neg.jsonl", `{"type":"PLANNER_RESPONSE","input_tokens":-10,"cache_read_tokens":50}`),
		"malformed lines": writeTranscript(t, "bad.jsonl", `not json`, `{"type":"PLANNER_RESPONSE"`),
	}
	for name, p := range cases {
		if n, ok := TranscriptContextTokens(p); ok || n != 0 {
			t.Errorf("%s: got (%d, %v), want (0, false)", name, n, ok)
		}
	}
}

func TestTranscriptContextTokens_TailTruncationAndPartialFirstLine(t *testing.T) {
	// Turn before the 4 MiB tail bound followed by a huge non-planner line: must not be read.
	huge := `{"type":"GENERIC","content":"` + strings.Repeat("a", 2*transcript.CountTailBytes) + `"}`
	p := writeTranscript(t, "before_tail.jsonl",
		`{"type":"PLANNER_RESPONSE","input_tokens":123,"cache_read_tokens":456}`,
		huge,
	)
	if n, ok := TranscriptContextTokens(p); ok || n != 0 {
		t.Fatalf("got (%d, %v) from before tail bound, want (0, false)", n, ok)
	}

	// File > 4 MiB where the seek lands mid-line inside an earlier line, followed by a valid turn in the tail.
	pad := `{"type":"GENERIC","content":"` + strings.Repeat("b", transcript.CountTailBytes) + `"}`
	midTurn := `{"type":"PLANNER_RESPONSE","input_tokens":700,"cache_read_tokens":300}`
	// Ensure the seek lands inside midTurn by putting >4 MiB after midTurn's prefix,
	// or put a 3 MiB pad before and a 2 MiB line after midTurn? If pad is 3 MiB and midTurn
	// is at offset 3 MiB, and another 2 MiB line follows, total is ~5 MiB so off is ~1 MiB (inside pad).
	// To test discarding a partial first line when seeked past offset 0:
	// Put a line spanning across the exact seek boundary (total - transcript.CountTailBytes) whose tail
	// happens to look like JSON if not discarded, followed by a valid PLANNER_RESPONSE.
	tailPad := `{"type":"GENERIC","content":"` + strings.Repeat("c", 2<<20) + `"}`
	// Line 1 has 3 MiB of prefix + a fake PLANNER_RESPONSE JSON suffix right at the end,
	// so after seeking to (total - 4 MiB) inside Line 1, the fake suffix would be in the
	// remainder if not discarded, wait - line 1 starts with `{"type":"GENERIC"...`, so the
	// remainder isn't valid JSON unless it started with `{`. Put a newline? No, single line!
	// Even better: if Line 1 contains `{"type":"PLANNER_RESPONSE","input_tokens":99999}` inside
	// a raw non-JSON prefix, wait - `{"type":"PLANNER_RESPONSE",...}` wouldn't be valid JSON
	// unless the seek landed on `{`. Either way, total = 3 MiB + 2 MiB + ~80B > 4 MiB.
	p = writeTranscript(t, "tail_valid.jsonl",
		pad,
		midTurn,
		tailPad,
		`{"type":"PLANNER_RESPONSE","input_tokens":800,"cache_read_tokens":200}`,
	)
	if n, ok := TranscriptContextTokens(p); !ok || n != 1000 {
		t.Fatalf("got (%d, %v), want (1000, true)", n, ok)
	}

	// Seek lands right on the `{` of a partial first line's suffix; discarding
	// the partial first line skips it so it cannot be misread as a complete row.
	suffix := `{"type":"PLANNER_RESPONSE","input_tokens":999}`
	filler := `{"type":"GENERIC","content":"` + strings.Repeat("c", transcript.CountTailBytes-len(suffix)-len(`{"type":"GENERIC","content":""}`)-2) + `"}`
	p2 := writeTranscript(t, "partial_boundary.jsonl", strings.Repeat("x", 1024)+suffix, filler)
	if n, ok := TranscriptContextTokens(p2); ok || n != 0 {
		t.Fatalf("partial first line must be discarded, got (%d, %v)", n, ok)
	}
}
