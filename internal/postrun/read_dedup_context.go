// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"fmt"
	"path/filepath"
	"strings"
)

const (
	// readDedupContextMinBytes is the minimum Read payload size (4 KiB) for
	// attaching first/last context lines to a dedup reference header.
	readDedupContextMinBytes = 4 << 10
	readDedupContextLines    = 2
)

// formatDedupPointer builds the compact replacement for a content-verified
// duplicate Read result. Payloads >= readDedupContextMinBytes include the
// first and last context lines when doing so still saves at least half the raw
// bytes; smaller payloads keep the single-line reference header.
func formatDedupPointer(cleanPath, rawOutput, arg string, exact bool, cur, matched readSpan) string {
	base := filepath.Base(cleanPath)
	header := fmt.Sprintf("[downshift: unchanged %s lines %d-%d (%d B) already read in lines %d-%d this session; downshift retrieve %s]\n",
		base, cur.Start, cur.End, len(rawOutput), matched.Start, matched.End, arg)
	if exact {
		header = fmt.Sprintf("[downshift: unchanged %s (%d lines, %d B) already read in this session; downshift retrieve %s]\n",
			base, countLines(rawOutput), len(rawOutput), arg)
	}
	if len(rawOutput) < readDedupContextMinBytes {
		return header
	}
	ctx := extractContextEdges(rawOutput, readDedupContextLines)
	if ctx == "" {
		return header
	}
	withCtx := header + ctx
	if len(withCtx) >= len(rawOutput)/2 {
		return header
	}
	return withCtx
}

func extractContextEdges(raw string, edgeLines int) string {
	spans := splitLineSpans(raw)
	if len(spans) < edgeLines*2+1 {
		return ""
	}
	var b strings.Builder
	for i := 0; i < edgeLines; i++ {
		b.WriteString(raw[spans[i].start:spans[i].end])
	}
	if !strings.HasSuffix(b.String(), "\n") {
		b.WriteByte('\n')
	}
	b.WriteString("…\n")
	tailStart := len(spans) - edgeLines
	for i := tailStart; i < len(spans); i++ {
		b.WriteString(raw[spans[i].start:spans[i].end])
	}
	if !strings.HasSuffix(b.String(), "\n") {
		b.WriteByte('\n')
	}
	return b.String()
}
