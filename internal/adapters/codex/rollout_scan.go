// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
)

// scanned is what the panel needs from one rollout: the last turn's model and
// effort, its lifecycle, the latest plan and the peak context. Message and
// tool text is never kept.
type scanned struct {
	model, effort string
	status        string
	start, finish time.Time
	touched       time.Time
	plan          []agentpanel.Task
	peak          int64    // the largest last_token_usage.input_tokens; 0 = none seen
	days          []string // the day folders of its turns, oldest first
}

// scanCache lets a long-lived reader (`downshift panel --stream`) read only
// what a rollout gained since the last refresh.
var (
	scanMu    sync.Mutex
	scanCache = map[string]scanEntry{}
)

type scanEntry struct {
	offset int64
	state  scanned
}

// scan reads path from where the cache left it. A file that shrank or was
// replaced is read again from the start.
func scan(path string) scanned {
	st, err := os.Stat(path)
	if err != nil {
		return scanned{}
	}
	scanMu.Lock()
	entry, ok := scanCache[path]
	scanMu.Unlock()
	if !ok || st.Size() < entry.offset {
		entry = scanEntry{}
	}
	if st.Size() > entry.offset {
		entry = readFrom(path, entry)
		scanMu.Lock()
		if len(scanCache) >= maxCachedRollouts {
			pruneMissing(scanCache)
		}
		scanCache[path] = entry
		scanMu.Unlock()
	}
	entry.state.touched = st.ModTime()
	return entry.state
}

// pruneMissing drops the entries of files that no longer exist and evicts the
// oldest entries by modification time down to half the cap. The caller holds its lock.
func pruneMissing[V any](cache map[string]V) {
	type item struct {
		path string
		mod  time.Time
	}
	var live []item
	for p := range cache {
		st, err := os.Stat(p)
		if err != nil {
			delete(cache, p)
			continue
		}
		live = append(live, item{p, st.ModTime()})
	}
	if len(cache) < maxCachedRollouts {
		return
	}
	sort.Slice(live, func(i, j int) bool {
		if !live[i].mod.Equal(live[j].mod) {
			return live[i].mod.Before(live[j].mod)
		}
		return live[i].path < live[j].path
	})
	target := maxCachedRollouts / 2
	for _, it := range live {
		if len(cache) <= target {
			break
		}
		delete(cache, it.path)
	}
}

var lifecycleMarks = [][]byte{
	[]byte(`"turn_context"`), []byte(`"task_started"`), []byte(`"task_complete"`),
	[]byte(`"turn_aborted"`), []byte(`"task_failed"`), []byte(`"update_plan"`),
	[]byte(`"token_count"`),
}

func readFrom(path string, entry scanEntry) scanEntry {
	f, err := os.Open(path)
	if err != nil {
		return entry
	}
	defer f.Close()
	if _, err := f.Seek(entry.offset, io.SeekStart); err != nil {
		return entry
	}
	r := bufio.NewReaderSize(f, 64<<10)
	for {
		line, n, err := readLine(r)
		if err != nil {
			return entry // an unfinished last line is read again next time
		}
		entry.offset += int64(n)
		if line == nil || !hasAny(line, lifecycleMarks) {
			continue
		}
		apply(&entry.state, line)
	}
}

// readLine returns one whole line and its length with the newline. A line
// over maxLineScan is consumed and counted but not held: line is nil.
func readLine(r *bufio.Reader) ([]byte, int, error) {
	var buf []byte
	n := 0
	for {
		chunk, err := r.ReadSlice('\n')
		if err != nil && err != bufio.ErrBufferFull {
			return nil, 0, err
		}
		n += len(chunk)
		if n <= maxLineScan {
			buf = append(buf, chunk...)
		} else {
			buf = nil
		}
		if err == nil {
			return buf, n, nil
		}
	}
}

func hasAny(line []byte, marks [][]byte) bool {
	for _, m := range marks {
		if bytes.Contains(line, m) {
			return true
		}
	}
	return false
}

func apply(s *scanned, line []byte) {
	var rec struct {
		Timestamp string `json:"timestamp"`
		Type      string `json:"type"`
		Payload   struct {
			Type      string `json:"type"`
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
			Model     string `json:"model"`
			Effort    string `json:"effort"`
			Info      *struct {
				Last struct {
					Input int64 `json:"input_tokens"`
				} `json:"last_token_usage"`
			} `json:"info"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &rec) != nil {
		return
	}
	at, _ := time.Parse(time.RFC3339Nano, rec.Timestamp)
	if day := at.Local().Format(dayFolder); !at.IsZero() && !slices.Contains(s.days, day) {
		s.days = append(slices.Clip(s.days), day) // a copy: cached states share it
	}
	p := rec.Payload
	switch {
	case rec.Type == "turn_context":
		if p.Model != "" {
			s.model = p.Model
		}
		if p.Effort != "" {
			s.effort = p.Effort
		}
	case rec.Type == "event_msg" && lifecycle[p.Type] != "":
		s.status = lifecycle[p.Type]
		if s.status == agentpanel.Running {
			s.start, s.finish = at, time.Time{}
		} else {
			s.finish = at
		}
	case rec.Type == "event_msg" && p.Type == "token_count" && p.Info != nil:
		// Codex's input_tokens already counts the cached part
		// (cached_input_tokens is a subset), so it is the whole context sent.
		if n := p.Info.Last.Input; n >= 0 && n <= contextpeak.MaxTokens {
			s.peak = max(s.peak, n)
		}
	case p.Type == "function_call" && p.Name == "update_plan":
		if plan, ok := planOf(p.Arguments); ok {
			s.plan = stampTouched(s.plan, plan, at)
		}
	}
}

// stampTouched keeps when each step last changed its status or text.
func stampTouched(before, after []agentpanel.Task, at time.Time) []agentpanel.Task {
	for i := range after {
		after[i].Touched = at
		if i < len(before) && before[i].Status == after[i].Status && before[i].Label == after[i].Label {
			after[i].Touched = before[i].Touched
		}
	}
	return after
}

// planOf reads update_plan's arguments: steps with a known status only,
// printable text cut to 80 characters.
func planOf(args string) ([]agentpanel.Task, bool) {
	var a struct {
		Plan []struct {
			Step   string `json:"step"`
			Status string `json:"status"`
		} `json:"plan"`
	}
	if json.Unmarshal([]byte(args), &a) != nil {
		return nil, false
	}
	out := make([]agentpanel.Task, 0, len(a.Plan))
	for _, st := range a.Plan {
		status, ok := planStatus[st.Status]
		label := agentpanel.Clean(st.Step, 80)
		if !ok || label == "" {
			continue
		}
		out = append(out, agentpanel.Task{Label: label, Status: status})
	}
	return out, true
}
