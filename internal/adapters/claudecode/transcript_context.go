// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// contextTailBytes bounds how much of a session transcript the context read
// takes: the latest assistant message sits at the end, and a main session
// transcript grows without bound.
const contextTailBytes = 4 << 20

// TranscriptContextTokens is the context the latest assistant message of a
// Claude Code transcript read: input + cache read + cache write of its usage.
// For the main session transcript that is the orchestrator's current context.
// Only the last contextTailBytes are read. ok is false when the path is not a
// regular .jsonl file or its tail holds no assistant usage (fail-soft: the
// hook never fails on it). Only counts leave this function, never content.
func TranscriptContextTokens(path string) (int64, bool) {
	if path == "" || filepath.Ext(path) != ".jsonl" {
		return 0, false
	}
	// Lstat first: opening a FIFO or device blocks until a writer appears.
	if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() {
		return 0, false
	}
	f, err := os.Open(path)
	if err != nil {
		return 0, false
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return 0, false
	}
	if off := fi.Size() - contextTailBytes; off > 0 {
		if _, err := f.Seek(off, io.SeekStart); err != nil {
			return 0, false
		}
	}
	// ReadBytes, not a Scanner: one tool-result line past the scanner's token
	// limit would stop the scan before the latest assistant line.
	rd := bufio.NewReaderSize(io.LimitReader(f, contextTailBytes), 1<<20)
	var last int64
	found := false
	for {
		line, err := rd.ReadBytes('\n')
		if n, ok := lineContextTokens(line); ok {
			last, found = n, true
		}
		if err != nil {
			break
		}
	}
	return last, found
}

// lineContextTokens is the context one transcript line reports, when it is a
// main-thread assistant line with usage. The first line after a mid-file seek
// is partial and fails to decode; it is skipped.
func lineContextTokens(line []byte) (int64, bool) {
	if !bytes.Contains(line, []byte(`"assistant"`)) {
		return 0, false
	}
	var row struct {
		Type        string `json:"type"`
		IsSidechain bool   `json:"isSidechain"`
		Message     struct {
			Usage map[string]any `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &row) != nil || row.Type != "assistant" || row.IsSidechain || row.Message.Usage == nil {
		return 0, false
	}
	u := telemetry.TokenUsageFromPayload(map[string]any{"usage": row.Message.Usage})
	// CachedTokens already holds cache read + cache write.
	n := u.InputTokens + u.CachedTokens
	return n, n > 0
}

// ContextTokens is the optional method shared hook code reads (by interface
// assertion, as with ProjectDir): the orchestrator's current context, from the
// transcript_path the payload carries. Claude Code hands every hook the main
// session's transcript, even for a spawn made inside a subagent.
func (ev Event) ContextTokens() (int64, bool) {
	return TranscriptContextTokens(ev.TranscriptPath)
}
