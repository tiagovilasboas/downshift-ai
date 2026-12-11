// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
)

// MaxLogLine is the longest log line the reader keeps. A record is a few
// hundred bytes and the hook caps its input at 1 MiB, so a longer line is not a
// record: it is skipped and counted, and the scan goes on.
const MaxLogLine = 1 << 20

// ReadStats says how complete a log read was: lines that were not records
// (malformed or over MaxLogLine) and files that could not be read. A total built
// from a read with either count above zero is partial.
type ReadStats struct {
	SkippedLines int `json:"skipped_lines"`
	FailedFiles  int `json:"failed_files"`
}

// Partial reports whether anything was skipped or unreadable.
func (s ReadStats) Partial() bool { return s.SkippedLines > 0 || s.FailedFiles > 0 }

// Add folds o into s.
func (s ReadStats) Add(o ReadStats) ReadStats {
	return ReadStats{SkippedLines: s.SkippedLines + o.SkippedLines, FailedFiles: s.FailedFiles + o.FailedFiles}
}

// scanLog calls fn for every line of the log in chronological order from the
// oldest rotated generation (.3) through the newest (.1) to the current file.
// A rotation between reads can under-count for a moment, never double count.
// A missing file is empty, not an error. An unreadable file does not stop the
// later ones; the first error is returned after the whole scan.
func scanLog(path string, fn func(line []byte)) error {
	_, err := scanLogStats(path, fn)
	return err
}

// scanLogStats is scanLog that also counts the over-long lines it skipped and
// the files it could not read.
func scanLogStats(path string, fn func(line []byte)) (ReadStats, error) {
	var st ReadStats
	var first error
	files := make([]string, 0, maxRotatedGenerations+1)
	for gen := maxRotatedGenerations; gen >= 1; gen-- {
		files = append(files, rotatedPath(path, gen))
	}
	files = append(files, path)
	for _, f := range files {
		skipped, err := scanFile(f, fn)
		st.SkippedLines += skipped
		if err != nil {
			st.FailedFiles++
			if first == nil {
				first = err
			}
		}
	}
	return st, first
}

// scanFile feeds fn every line of one file and returns how many over-long
// lines it skipped. A read error ends this file only.
func scanFile(path string, fn func(line []byte)) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 64<<10)
	var line []byte
	skipped := 0
	tooLong := false
	for {
		chunk, err := r.ReadSlice('\n')
		if !tooLong {
			if len(line)+len(chunk) > MaxLogLine {
				tooLong, line = true, line[:0]
			} else {
				line = append(line, chunk...)
			}
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if err == nil || (errors.Is(err, io.EOF) && (tooLong || len(line) > 0)) {
			if tooLong {
				skipped++
			} else if l := bytes.TrimRight(line, "\r\n"); len(l) > 0 {
				fn(l)
			}
			line, tooLong = line[:0], false
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return skipped, nil
			}
			return skipped, err
		}
	}
}
