// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import (
	"bufio"
	"io"
	"os"
	"slices"
	"sync"
)

const (
	maxRosterLine = 1 << 20 // a longer line is skipped, not decoded
	maxScanCache  = 2048
	scanMarkSize  = 512 // bytes before the offset that tell growth from a rewrite
)

// scanCache lets the redrawing panel read only what a transcript gained since
// the last refresh: every refresh looks at each recent conversation.
var (
	scanMu    sync.Mutex
	scanCache = map[string]scanEntry{}
)

// scanEntry is what the first offset bytes (whole lines) of a transcript say.
type scanEntry struct {
	offset int64
	mark   string // the bytes just before offset
	info   transcriptInfo
}

// scanTranscript reads f from where the cache left it; st is its state when
// opened. A file that shrank or was rewritten is read again from the start. A
// last line still without its newline counts now and is read again next time.
func scanTranscript(f *os.File, st os.FileInfo) transcriptInfo {
	scanMu.Lock()
	defer scanMu.Unlock()
	entry := scanCache[f.Name()]
	if st.Size() < entry.offset || scanMark(f, entry.offset) != entry.mark {
		entry = scanEntry{}
	}
	if st.Size() == entry.offset {
		return entry.info
	}
	if _, err := f.Seek(entry.offset, io.SeekStart); err != nil {
		return entry.info
	}
	rd := bufio.NewReaderSize(f, maxRosterLine)
	skipping := false
	for n := int64(0); ; {
		line, err := rd.ReadSlice('\n')
		n += int64(len(line))
		if err == bufio.ErrBufferFull {
			skipping = true
			continue
		}
		if err != nil {
			entry.info.children = slices.Clip(entry.info.children) // the reply may append its own
			if len(scanCache) >= maxScanCache {
				clear(scanCache)
			}
			entry.mark = scanMark(f, entry.offset)
			scanCache[f.Name()] = entry
			if !skipping {
				applyTranscriptLine(&entry.info, line)
			}
			return entry.info
		}
		if !skipping {
			applyTranscriptLine(&entry.info, line)
		}
		entry.offset += n
		n, skipping = 0, false
	}
}

// scanMark returns the bytes just before offset, "" when they cannot be read.
func scanMark(f *os.File, offset int64) string {
	b := make([]byte, min(offset, scanMarkSize))
	if _, err := f.ReadAt(b, offset-int64(len(b))); err != nil {
		return ""
	}
	return string(b)
}
