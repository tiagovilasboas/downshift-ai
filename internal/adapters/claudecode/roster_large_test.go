// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A transcript past the read limit still shows how it ended and on which model.
func TestScanAgentReadsTheEndOfALargeTranscript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent-big.jsonl")
	turn := func(at, model, stop string) string {
		return `{"type":"assistant","isSidechain":true,"timestamp":"2026-12-23T10:00:` + at + `Z","message":{"model":"` + model + `","stop_reason":"` + stop + `","content":[]}}` + "\n"
	}
	filler := `{"type":"user","isSidechain":true,"message":{"content":"` + strings.Repeat("x", 64<<10) + `"}}` + "\n"
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_, _ = f.WriteString(turn("01", "first-model", "tool_use"))
	for size := 0; size < maxTranscriptBytes+(2<<20); size += len(filler) {
		if _, err := f.WriteString(filler); err != nil {
			t.Fatal(err)
		}
	}
	_, _ = f.WriteString(turn("59", "last-model", "end_turn"))
	log, _, ok := scanAgent(path)
	if !ok || log.end != endTurn || log.model != "last-model" || log.started.Second() != 1 || log.last.Second() != 59 {
		t.Errorf("ok %v, log = %+v", ok, log)
	}
}
