// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package transcript

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
)

// CountTailBytes bounds how much of a session transcript LastCount reads: the
// latest turn sits at the end, and a main session transcript grows without
// bound. It is wider than TailBytes because one tool result can be megabytes.
const CountTailBytes = 4 << 20

// lastCountChunk is the first block LastCount reads from the end; each further
// one doubles, so one long line is not copied over and over.
const lastCountChunk = 64 << 10

// LastCount returns the last count pick reports in the tail of a JSONL
// transcript, reading backwards and stopping there. pick sees one whole line at
// a time and returns ok for a line that carries a reading; 0 means the context
// before that line is gone (a compaction), so nothing is known. A value no
// model context can have (negative, overflowed) is no reading. ok is false when
// the path is not a regular .jsonl file or no reading stands (fail open). Only a
// count leaves this function.
func LastCount(path string, pick func(line []byte) (int64, bool)) (int64, bool) {
	if path == "" || filepath.Ext(path) != ".jsonl" {
		return 0, false
	}
	// Lstat first: opening a FIFO or device blocks until a writer appears, and
	// a symlink is not followed.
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
	read := func(line []byte) (int64, bool) {
		n, ok := pick(line)
		return n, ok && n >= 0 && n <= contextpeak.MaxTokens
	}
	limit := max(0, fi.Size()-CountTailBytes)
	var open []byte // the line whose start is not read yet
	for pos, size := fi.Size(), int64(lastCountChunk); pos > limit; size *= 2 {
		size = min(size, pos-limit)
		pos -= size
		block := make([]byte, size, size+int64(len(open)))
		if _, err := f.ReadAt(block, pos); err != nil {
			return 0, false
		}
		block = append(block, open...)
		for i := bytes.LastIndexByte(block, '\n'); i >= 0; i = bytes.LastIndexByte(block, '\n') {
			if n, ok := read(block[i+1:]); ok {
				return n, n > 0
			}
			block = block[:i]
		}
		open = block
	}
	if limit > 0 { // the line the tail starts in is partial
		return 0, false
	}
	n, ok := read(open)
	return n, ok && n > 0
}
