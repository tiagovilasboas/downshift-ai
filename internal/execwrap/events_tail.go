// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"time"
)

// MaxEventsScanBytes bounds ReadEventsSince: 64 MiB of exec-events.jsonl is
// months of rows for a busy harness, far past any window a caller asks for,
// and keeps one scan well under a second on a cold disk.
const MaxEventsScanBytes int64 = 64 << 20

const eventsScanChunk = 256 << 10

// ReadEventsSince reads the exec event log at path backwards and returns, in
// file order, the rows written at or after since. Writers append concurrently,
// so rows are only roughly ordered: it stops after a chunk whose dated rows are
// all older than since, at the start of the file, or after maxBytes (<= 0
// means MaxEventsScanBytes). Rows without a parseable ts are kept; a row over
// MaxLogLine is skipped. A missing or unreadable file yields nil.
func ReadEventsSince(path string, since time.Time, maxBytes int64) []Event {
	if maxBytes <= 0 {
		maxBytes = MaxEventsScanBytes
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil
	}
	size, pos := fi.Size(), fi.Size()
	var out []Event
	var carry []byte // the head of a line whose start lies before pos
	for pos > 0 && size-pos < maxBytes {
		n := min(int64(eventsScanChunk), pos, maxBytes-(size-pos))
		pos -= n
		buf := make([]byte, n, n+int64(len(carry)))
		if _, err := f.ReadAt(buf, pos); err != nil && err != io.EOF {
			break
		}
		lines := bytes.Split(append(buf, carry...), []byte{'\n'})
		first := 0
		carry = nil
		if pos > 0 {
			if len(lines[0]) <= MaxLogLine {
				carry = lines[0]
			}
			first = 1
		}
		var allOlder bool
		out, allOlder = appendNewer(out, lines[first:], since)
		if allOlder {
			break
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// appendNewer decodes lines last to first onto out, dropping rows older than
// since. It reports whether lines held an older row and no newer dated one:
// the scan has passed the window.
func appendNewer(out []Event, lines [][]byte, since time.Time) ([]Event, bool) {
	var older, newer bool
	for i := len(lines) - 1; i >= 0; i-- {
		line := bytes.TrimSpace(lines[i])
		if len(line) == 0 || len(line) > MaxLogLine {
			continue
		}
		var ev Event
		if json.Unmarshal(line, &ev) != nil {
			continue
		}
		if t, err := time.Parse(time.RFC3339Nano, ev.TS); err == nil {
			if t.Before(since) {
				older = true
				continue
			}
			newer = true
		}
		out = append(out, ev)
	}
	return out, older && !newer
}
