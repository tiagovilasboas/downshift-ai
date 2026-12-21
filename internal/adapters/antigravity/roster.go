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
	"sort"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
)

const (
	rosterWindow       = 3 * 24 * time.Hour
	runningWindow      = 90 * time.Second
	maxTranscriptBytes = 16 << 20
	maxSubagents       = 256
	subagentMarker     = "Created the following subagent:"
)

type transcriptInfo struct {
	model    string
	peak     int64
	started  time.Time
	touched  time.Time
	children []string
}

func brainRoot() (string, bool) {
	if root := strings.TrimSpace(os.Getenv("DOWNSHIFT_ANTIGRAVITY_BRAIN_DIR")); root != "" {
		return root, true
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	return filepath.Join(home, ".gemini", "antigravity", "brain"), true
}

func validConversationID(id string) bool {
	return id != "" && id != "." && id != ".." &&
		!strings.ContainsAny(id, `/\`) &&
		filepath.Base(id) == id
}

func openRegularTranscript(root, id string) (*os.File, os.FileInfo, bool) {
	if !validConversationID(id) {
		return nil, nil, false
	}
	convDir := filepath.Join(root, id)
	for _, sub := range []string{"", ".system_generated", filepath.Join(".system_generated", "logs")} {
		if di, err := os.Lstat(filepath.Join(convDir, sub)); err != nil || !di.IsDir() {
			return nil, nil, false
		}
	}
	path := filepath.Join(convDir, ".system_generated", "logs", "transcript.jsonl")
	if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() {
		return nil, nil, false
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, false
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		_ = f.Close()
		return nil, nil, false
	}
	return f, st, true
}

// LatestConversation returns the most recently modified root conversation in
// the Antigravity brain directory within the recent window, skipping spawned
// subagent conversations.
func LatestConversation(now time.Time) string {
	root, ok := brainRoot()
	if !ok {
		return ""
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	cutoff := now.Add(-rosterWindow)
	type candidate struct {
		id   string
		mod  time.Time
		info transcriptInfo
	}
	var candidates []candidate
	childIDs := map[string]bool{}
	for _, entry := range entries {
		id := entry.Name()
		f, st, ok := openRegularTranscript(root, id)
		if !ok {
			continue
		}
		if st.ModTime().Before(cutoff) {
			_ = f.Close()
			continue
		}
		info := scanTranscript(f)
		_ = f.Close()
		for _, cid := range info.children {
			childIDs[cid] = true
		}
		candidates = append(candidates, candidate{id: id, mod: st.ModTime(), info: info})
	}
	sort.Slice(candidates, func(i, j int) bool {
		if !candidates[i].mod.Equal(candidates[j].mod) {
			return candidates[i].mod.After(candidates[j].mod)
		}
		return candidates[i].id < candidates[j].id
	})
	for _, c := range candidates {
		if !childIDs[c.id] {
			return c.id
		}
	}
	return ""
}

// ReadRoster reads one Antigravity conversation and its spawned subagents.
func ReadRoster(conversation string, now time.Time) (agentpanel.Roster, bool) {
	root, ok := brainRoot()
	if !ok {
		return agentpanel.Roster{}, false
	}
	f, _, ok := openRegularTranscript(root, conversation)
	if !ok {
		return agentpanel.Roster{}, false
	}
	parentInfo := scanTranscript(f)
	_ = f.Close()

	roster := agentpanel.Roster{
		Conversation: conversation,
		RootModel:    parentInfo.model,
	}
	seen := map[string]bool{conversation: true}
	for _, childID := range parentInfo.children {
		if seen[childID] {
			continue
		}
		seen[childID] = true
		if len(roster.Agents) >= maxSubagents {
			break
		}
		if a, ok := buildAgent(root, conversation, childID, now); ok {
			roster.Agents = append(roster.Agents, a)
		}
	}
	return roster, true
}

func buildAgent(root, parent, childID string, now time.Time) (agentpanel.Agent, bool) {
	f, st, ok := openRegularTranscript(root, childID)
	if !ok {
		return agentpanel.Agent{}, false
	}
	info := scanTranscript(f)
	_ = f.Close()

	touched := info.touched
	if touched.IsZero() {
		touched = st.ModTime()
	}
	a := agentpanel.Agent{
		ID:          childID,
		Parent:      parent,
		Model:       info.model,
		Depth:       1,
		Started:     info.started,
		Touched:     touched,
		PeakContext: info.peak,
	}
	if !touched.IsZero() {
		if age := now.Sub(touched); age >= 0 && age < runningWindow {
			a.Status = agentpanel.Running
		} else {
			a.Status = agentpanel.Completed
			ended := touched
			if ended.After(now) {
				ended = now
			}
			a.Ended = ended
		}
	} else {
		a.Status = agentpanel.Completed
	}
	return a, true
}

func scanTranscript(f *os.File) transcriptInfo {
	var info transcriptInfo
	rd := bufio.NewReaderSize(io.LimitReader(f, maxTranscriptBytes), 64<<10)
	for {
		line, err := rd.ReadBytes('\n')
		if len(line) > 0 {
			applyTranscriptLine(&info, line)
		}
		if err != nil {
			break
		}
	}
	return info
}

func applyTranscriptLine(info *transcriptInfo, line []byte) {
	line = bytes.TrimSpace(line)
	if len(line) == 0 {
		return
	}
	var row struct {
		Type            string `json:"type"`
		CreatedAt       string `json:"created_at"`
		Model           string `json:"model"`
		Content         string `json:"content"`
		InputTokens     int64  `json:"input_tokens"`
		CacheReadTokens int64  `json:"cache_read_tokens"`
	}
	if json.Unmarshal(line, &row) != nil {
		return
	}
	if ts, err := time.Parse(time.RFC3339Nano, row.CreatedAt); err == nil {
		if info.started.IsZero() || ts.Before(info.started) {
			info.started = ts
		}
		if info.touched.IsZero() || ts.After(info.touched) {
			info.touched = ts
		}
	}
	switch row.Type {
	case "PLANNER_RESPONSE":
		if m := strings.TrimSpace(row.Model); m != "" {
			info.model = m
		}
		if row.InputTokens >= 0 && row.CacheReadTokens >= 0 {
			if ctx := row.InputTokens + row.CacheReadTokens; ctx > info.peak {
				info.peak = ctx
			}
		}
	case "GENERIC":
		if strings.Contains(row.Content, subagentMarker) {
			info.children = append(info.children, extractSubagentIDs(row.Content)...)
		}
	}
}

func extractSubagentIDs(content string) []string {
	var ids []string
	rest := content
	for {
		idx := strings.Index(rest, subagentMarker)
		if idx < 0 {
			break
		}
		rest = rest[idx+len(subagentMarker):]
		brace := strings.IndexByte(rest, '{')
		if brace < 0 {
			break
		}
		var sub struct {
			ConversationID string `json:"conversationId"`
		}
		dec := json.NewDecoder(strings.NewReader(rest[brace:]))
		if err := dec.Decode(&sub); err == nil {
			if id := strings.TrimSpace(sub.ConversationID); validConversationID(id) {
				ids = append(ids, id)
			}
		}
		rest = rest[brace+1:]
	}
	return ids
}
