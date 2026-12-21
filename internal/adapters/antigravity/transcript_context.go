// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

// contextTailBytes bounds how much of an Antigravity session transcript the
// context read takes: the latest PLANNER_RESPONSE sits at the end, and a
// session transcript grows without bound.
const contextTailBytes = 4 << 20

// TranscriptContextTokens returns the latest valid PLANNER_RESPONSE turn's
// input_tokens + cache_read_tokens from an Antigravity transcript. Only the
// last contextTailBytes are read (discarding the partial first line when seeked
// past offset 0). ok is false when the path is empty, not a regular .jsonl
// file, or its tail holds no positive-token PLANNER_RESPONSE turn. Only counts
// leave this function, never text or content.
func TranscriptContextTokens(path string) (int64, bool) {
	if path == "" || filepath.Ext(path) != ".jsonl" {
		return 0, false
	}
	// Lstat first: reject symlinks and avoid blocking on a FIFO or device.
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
	seeked := false
	if off := fi.Size() - contextTailBytes; off > 0 {
		if _, err := f.Seek(off, io.SeekStart); err != nil {
			return 0, false
		}
		seeked = true
	}
	// ReadBytes, not a Scanner: one large tool-result line past a scanner's
	// token limit would stop the scan before the latest PLANNER_RESPONSE line.
	rd := bufio.NewReaderSize(io.LimitReader(f, contextTailBytes), 1<<20)
	if seeked {
		if _, err := rd.ReadBytes('\n'); err != nil {
			return 0, false
		}
	}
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

// lineContextTokens returns input_tokens + cache_read_tokens when line is a
// valid PLANNER_RESPONSE row with a positive total.
func lineContextTokens(line []byte) (int64, bool) {
	if !bytes.Contains(line, []byte(`"PLANNER_RESPONSE"`)) {
		return 0, false
	}
	var row struct {
		Type            string `json:"type"`
		InputTokens     int64  `json:"input_tokens"`
		CacheReadTokens int64  `json:"cache_read_tokens"`
	}
	if json.Unmarshal(line, &row) != nil || row.Type != "PLANNER_RESPONSE" {
		return 0, false
	}
	if row.InputTokens < 0 || row.CacheReadTokens < 0 {
		return 0, false
	}
	n := row.InputTokens + row.CacheReadTokens
	return n, n > 0
}
