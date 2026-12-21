// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTranscriptContextTokens_LatestAssistantWins(t *testing.T) {
	p := writeJSONL(t, "s.jsonl",
		peakRow(t, "m1", 10, 500000, 0), // larger, but older
		`{"type":"user","message":{"content":"x"}}`,
		peakRow(t, "m2", 4, 1000, 6),
		`{"type":"assistant","isSidechain":true,"message":{"usage":{"input_tokens":99999}}}`,
		`{"type":"assistant","message":{"model":"<synthetic>","usage":{"input_tokens":0}}}`,
		`{"type":"user"}`,
	)
	got, ok := TranscriptContextTokens(p)
	if !ok || got != 1010 {
		t.Fatalf("got %d ok=%v, want 1010", got, ok)
	}
	if n, ok := (Event{TranscriptPath: p}).ContextTokens(); !ok || n != 1010 {
		t.Fatalf("Event.ContextTokens = %d ok=%v, want 1010", n, ok)
	}
}

func TestTranscriptContextTokens_FailsSoft(t *testing.T) {
	dir := t.TempDir()
	for name, p := range map[string]string{
		"missing":       filepath.Join(dir, "none.jsonl"),
		"empty path":    "",
		"not jsonl":     writeJSONL(t, "s.txt", peakRow(t, "m", 1, 1, 1)),
		"no assistant":  writeJSONL(t, "u.jsonl", `{"type":"user"}`),
		"directory":     func() string { d := filepath.Join(dir, "d.jsonl"); _ = os.Mkdir(d, 0o700); return d }(),
		"garbage lines": writeJSONL(t, "g.jsonl", "not json", `{"type":"assistant"`),
	} {
		if n, ok := TranscriptContextTokens(p); ok {
			t.Errorf("%s: got %d ok=true, want false", name, n)
		}
	}
}

// A transcript past the tail bound is read only at its end: an assistant line
// before the bound is not seen, and a huge non-assistant line does not stop the
// read before the latest assistant line.
func TestTranscriptContextTokens_ReadsOnlyTheBoundedTail(t *testing.T) {
	huge := `{"type":"user","message":{"content":"` + strings.Repeat("a", 2*contextTailBytes) + `"}}`
	p := writeJSONL(t, "big.jsonl", peakRow(t, "old", 1, 1, 1), huge)
	if n, ok := TranscriptContextTokens(p); ok {
		t.Fatalf("got %d from before the tail bound, want none", n)
	}
	big := `{"type":"user","message":{"content":"` + strings.Repeat("b", 2<<20) + `"}}`
	p = writeJSONL(t, "big2.jsonl", big, peakRow(t, "new", 7, 3, 0))
	if n, ok := TranscriptContextTokens(p); !ok || n != 10 {
		t.Fatalf("got %d ok=%v, want 10 after a 2 MiB line", n, ok)
	}
}
