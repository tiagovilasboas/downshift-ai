// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/transcript"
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

func TestTranscriptContextTokens_CompactionEndsTheReading(t *testing.T) {
	const boundary = `{"type":"system","subtype":"compact_boundary","isSidechain":false,"content":"Conversation compacted"}`
	p := writeJSONL(t, "c.jsonl", peakRow(t, "m1", 10, 500000, 0), boundary, `{"type":"user","message":{"content":"summary"}}`)
	if n, ok := TranscriptContextTokens(p); ok {
		t.Fatalf("got %d right after a compaction, want unknown", n)
	}
	p = writeJSONL(t, "c2.jsonl", peakRow(t, "m1", 10, 500000, 0), boundary, peakRow(t, "m2", 4, 1000, 6))
	if n, ok := TranscriptContextTokens(p); !ok || n != 1010 {
		t.Fatalf("got %d ok=%v after the compaction, want 1010", n, ok)
	}
	side := `{"type":"system","subtype":"compact_boundary","isSidechain":true}`
	quoted := `{"type":"user","subtype":"compact_boundary","message":{"content":"x"}}`
	p = writeJSONL(t, "c3.jsonl", peakRow(t, "m1", 4, 1000, 6), side, quoted)
	if n, ok := TranscriptContextTokens(p); !ok || n != 1010 {
		t.Fatalf("got %d ok=%v, want 1010: only the main thread's own boundary counts", n, ok)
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

// A transcript reached through a symlink is not read.
func TestTranscriptContextTokens_DoesNotFollowSymlinks(t *testing.T) {
	target := writeJSONL(t, "real.jsonl", peakRow(t, "m1", 4, 1000, 6))
	link := filepath.Join(t.TempDir(), "link.jsonl")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks not available: %v", err)
	}
	if n, ok := TranscriptContextTokens(link); ok {
		t.Fatalf("got %d through a symlink, want none", n)
	}
}

// A transcript past the tail bound is read only at its end: an assistant line
// before the bound is not seen, and a huge non-assistant line does not stop the
// read before the latest assistant line.
func TestTranscriptContextTokens_ReadsOnlyTheBoundedTail(t *testing.T) {
	huge := `{"type":"user","message":{"content":"` + strings.Repeat("a", 2*transcript.CountTailBytes) + `"}}`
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

func TestTranscriptContextTokens_IgnoresOverflowedUsage(t *testing.T) {
	huge := `{"type":"assistant","message":{"usage":{"input_tokens":1010,"cache_read_input_tokens":9223372036854775807,"cache_creation_input_tokens":9223372036854775807}}}`
	p := writeJSONL(t, "o.jsonl", peakRow(t, "m1", 4, 1000, 6), huge)
	if n, ok := TranscriptContextTokens(p); !ok || n != 1010 {
		t.Fatalf("got %d ok=%v, want the row before the broken one (1010)", n, ok)
	}
}

// 4 MiB of 300-byte assistant rows, the densest tail a session writes.
func BenchmarkTranscriptContextTokens(b *testing.B) {
	row := `{"type":"assistant","message":{"usage":{"input_tokens":4,"cache_read_input_tokens":1000},"x":"`
	row += strings.Repeat("a", 300-len(row)-4) + `"}}` + "\n"
	p := filepath.Join(b.TempDir(), "s.jsonl")
	if err := os.WriteFile(p, []byte(strings.Repeat(row, transcript.CountTailBytes/len(row)+1)), 0o600); err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if n, ok := TranscriptContextTokens(p); !ok || n != 1004 {
			b.Fatalf("got %d ok=%v", n, ok)
		}
	}
}
