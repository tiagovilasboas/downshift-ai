// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

const (
	maxRosterLine  = 1 << 20  // a longer line is skipped, not decoded
	rootTailBytes  = 1 << 20  // the orchestrator's model is read from the end of its transcript
	maxRootBytes   = 16 << 20 // how far back a model is looked for, once
	maxRosterCache = 2048
	// rosterHeadBytes is read from the start of a transcript too large to read whole.
	rosterHeadBytes = 1 << 20
)

// How a transcript's last turn left the agent.
const (
	endOpen = iota // nothing says it ended
	endTurn
	endFailed
	endInterrupted
)

type rosterLog struct {
	model, effort string
	peak          int64
	started, last time.Time // first record; last user or assistant turn
	end           int
	tools         int // tool calls made
	records       int // records that could be read
}

// rosterCache keeps the panel's 3 s redraw from reading unchanged files again.
var (
	rosterMu    sync.Mutex
	rosterCache = map[string]rosterEntry{}
	rootSeen    = map[string]rosterLog{} // the last model read per parent transcript
)

type rosterEntry struct {
	size int64
	mod  time.Time
	log  rosterLog
}

// openPlain opens a regular file, never a symlink or a device.
func openPlain(path string) (*os.File, os.FileInfo, bool) {
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() {
		return nil, nil, false
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, false
	}
	st, err := f.Stat()
	if err != nil || !os.SameFile(before, st) {
		_ = f.Close()
		return nil, nil, false
	}
	return f, st, true
}

// readTail returns at most the last limit bytes of a regular file.
func readTail(path string, limit int64) ([]byte, os.FileInfo, bool) {
	f, st, ok := openPlain(path)
	if !ok {
		return nil, nil, false
	}
	defer f.Close()
	if _, err := f.Seek(max(st.Size()-limit, 0), io.SeekStart); err != nil {
		return nil, nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(f, limit))
	return raw, st, err == nil
}

// scanParent reads the orchestrator's latest model and effort. Large records
// (screenshots) can fill the whole tail with no assistant turn in it: the last
// model read for the file is kept, and with none it looks further back.
func scanParent(path string) rosterLog {
	rosterMu.Lock()
	defer rosterMu.Unlock()
	seen, known := rootSeen[path]
	for limit := int64(rootTailBytes); ; limit *= 4 {
		var log rosterLog
		raw, st, ok := readTail(path, limit)
		if !ok {
			return log
		}
		for _, line := range bytes.Split(raw, []byte{'\n'}) {
			log.add(line, false)
		}
		if log.model != "" {
			if len(rootSeen) >= maxRosterCache {
				clear(rootSeen)
			}
			rootSeen[path] = log
			return log
		}
		if known {
			log.model, log.effort = seen.model, seen.effort
			return log
		}
		if st.Size() <= limit || limit >= maxRootBytes {
			return log
		}
	}
}

// scanAgent reads one subagent transcript, at most maxTranscriptBytes of it: of
// a longer one the start and the end, so its state and model are the latest.
func scanAgent(path string) (rosterLog, os.FileInfo, bool) {
	f, st, ok := openPlain(path)
	if !ok {
		return rosterLog{}, nil, false
	}
	defer f.Close()
	rosterMu.Lock()
	defer rosterMu.Unlock()
	if e, hit := rosterCache[path]; hit && e.size == st.Size() && e.mod.Equal(st.ModTime()) {
		return e.log, st, true
	}
	var log rosterLog
	head := int64(maxTranscriptBytes)
	if st.Size() > head {
		head = rosterHeadBytes // when it started; the rest of the budget goes to the end
	}
	log.read(io.LimitReader(f, head))
	if st.Size() > maxTranscriptBytes {
		if _, err := f.Seek(rosterHeadBytes-maxTranscriptBytes, io.SeekEnd); err == nil {
			log.read(io.LimitReader(f, maxTranscriptBytes-rosterHeadBytes)) // a cut first line does not decode
		}
	}
	if len(rosterCache) >= maxRosterCache {
		clear(rosterCache)
	}
	rosterCache[path] = rosterEntry{st.Size(), st.ModTime(), log}
	return log, st, true
}

// read takes every whole record of r.
func (l *rosterLog) read(r io.Reader) {
	rd := bufio.NewReaderSize(r, maxRosterLine)
	skipping := false
	for {
		line, err := rd.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			skipping = true
			continue
		}
		if !skipping {
			l.add(line, true) // a half-written line does not decode
		}
		skipping = false
		if err != nil {
			return
		}
	}
}

// add takes one record. A subagent's records are all marked isSidechain; the
// orchestrator's own are not.
func (l *rosterLog) add(line []byte, sidechain bool) {
	var row struct {
		Type      string `json:"type"`
		Timestamp string `json:"timestamp"`
		Sidechain bool   `json:"isSidechain"`
		APIError  bool   `json:"isApiErrorMessage"`
		Effort    string `json:"effort"`
		Message   struct {
			Model      string          `json:"model"`
			StopReason string          `json:"stop_reason"`
			Usage      map[string]any  `json:"usage"`
			Content    json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &row) != nil || (row.Sidechain && !sidechain) {
		return
	}
	l.records++
	ts, _ := time.Parse(time.RFC3339Nano, row.Timestamp)
	if l.started.IsZero() {
		l.started = ts
	}
	switch row.Type {
	case "assistant":
		switch {
		case row.APIError:
			l.end = endFailed
		case row.Message.StopReason == "end_turn":
			l.end = endTurn
		default:
			l.end = endOpen
		}
		// quotes inside a JSON string are escaped, so this matches blocks only
		l.tools += bytes.Count(row.Message.Content, []byte(`"type":"tool_use"`))
		// "<synthetic>" is Claude Code's own record, not a model that ran.
		if m := row.Message.Model; m != "" && m != "<synthetic>" {
			l.model = m
		}
		if row.Effort != "" {
			l.effort = row.Effort
		}
		u := telemetry.TokenUsageFromPayload(map[string]any{"usage": row.Message.Usage})
		// CachedTokens already holds cache read and cache write.
		if ctx := u.InputTokens + u.CachedTokens; ctx <= contextpeak.MaxTokens {
			l.peak = max(l.peak, ctx)
		}
	case "user":
		l.end = endOpen
		if interrupted(row.Message.Content) {
			l.end = endInterrupted
		}
	default:
		return
	}
	if !ts.IsZero() {
		l.last = ts
	}
}

// interrupted reports the record Claude Code writes when a turn is stopped.
func interrupted(content json.RawMessage) bool {
	const mark = "[Request interrupted"
	if !bytes.Contains(content, []byte(mark)) {
		return false
	}
	var text string
	if json.Unmarshal(content, &text) == nil {
		return strings.HasPrefix(text, mark)
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	_ = json.Unmarshal(content, &blocks)
	for _, b := range blocks {
		if b.Type == "text" && strings.HasPrefix(b.Text, mark) {
			return true
		}
	}
	return false
}
