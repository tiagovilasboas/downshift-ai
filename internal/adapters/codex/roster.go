// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
)

// Codex writes one rollout per thread under sessions/YYYY/MM/DD. A subagent's
// first record (session_meta) names the conversation it belongs to
// (session_id), its parent, depth, role and the task name the orchestrator
// gave it (agent_path). Its lifecycle is the task_started / task_complete /
// turn_aborted events of its last turn. Parsing only: what is shown, and the
// stale rule, live in internal/agentpanel.

const (
	rosterDays  = 7       // a conversation's subagents are looked for this many days after it began, then on the days it was resumed
	maxLineScan = 1 << 20 // a record longer than this is skipped, not decoded
	maxMetaLine = 8 << 20 // session_meta carries the instructions; read it whole up to this
	dayFolder   = "2006/01/02"
)

var lifecycle = map[string]string{
	"task_started":  agentpanel.Running,
	"task_complete": agentpanel.Completed,
	"turn_aborted":  "interrupted",
	"task_failed":   agentpanel.Failed,
}

var planStatus = map[string]string{
	"pending": agentpanel.Pending, "in_progress": agentpanel.Running, "completed": agentpanel.Completed,
}

type rolloutMeta struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	Parent    string `json:"parent_thread_id"`
	Timestamp string `json:"timestamp"`
	Role      string `json:"agent_role"`
	Path      string `json:"agent_path"`
	// Source is "subagent" for a spawned thread: thread_source in recent
	// Codex, an object under source in some. A top-level thread's source is
	// a plain string ("vscode", "cli"), so it is not decoded as an object.
	ThreadSource string          `json:"thread_source"`
	Source       json.RawMessage `json:"source"`
}

func (m rolloutMeta) subagent() bool {
	return m.ThreadSource == "subagent" || bytes.Contains(m.Source, []byte(`"subagent"`))
}

func sessionsRoot() (string, bool) {
	root := os.Getenv("CODEX_HOME")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false
		}
		root = filepath.Join(home, ".codex")
	}
	return filepath.Join(root, "sessions"), true
}

// rolloutsFrom lists rollout paths in the day folders from start to now.
func rolloutsFrom(sessions string, start, now time.Time, days int) []string {
	var out []string
	for d := 0; d < days; d++ {
		day := start.AddDate(0, 0, d)
		if day.After(now.AddDate(0, 0, 1)) {
			break
		}
		out = append(out, rolloutsOn(sessions, day.Format(dayFolder))...)
	}
	return out
}

func rolloutsOn(sessions, day string) []string {
	found, _ := fs.Glob(os.DirFS(sessions), day+"/rollout-*.jsonl")
	for i, f := range found {
		found[i] = filepath.Join(sessions, filepath.FromSlash(f))
	}
	return found
}

// maxCachedRollouts caps metaCache and scanCache for a long-lived reader:
// past it, entries of deleted files go, and if that is not enough half the
// cache is evicted (a re-read costs one pass, never a wrong answer).
const maxCachedRollouts = 2048

var (
	metaMu    sync.Mutex
	metaCache = map[string]metaEntry{}
)

// metaEntry is a decoded session_meta, or a failed decode keyed on the size
// the file had then: an empty or half-written rollout is read again once it
// grows.
type metaEntry struct {
	meta rolloutMeta
	ok   bool
	size int64
}

// readMeta decodes a rollout's first record, its own session_meta, which
// never changes once written: a long-lived reader decodes each file once.
func readMeta(path string) (rolloutMeta, bool) {
	if !strings.HasSuffix(path, ".jsonl") {
		return rolloutMeta{}, false
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() {
		return rolloutMeta{}, false
	}
	metaMu.Lock()
	e, hit := metaCache[path]
	metaMu.Unlock()
	if hit && (e.ok || e.size == st.Size()) {
		return e.meta, e.ok
	}
	m, ok := decodeMeta(path)
	metaMu.Lock()
	if len(metaCache) >= maxCachedRollouts {
		pruneMissing(metaCache)
	}
	metaCache[path] = metaEntry{meta: m, ok: ok, size: st.Size()}
	metaMu.Unlock()
	scanMu.Lock()
	if len(scanCache) >= maxCachedRollouts {
		pruneMissing(scanCache)
	}
	scanMu.Unlock()
	return m, ok
}

func decodeMeta(path string) (rolloutMeta, bool) {
	if !strings.HasSuffix(path, ".jsonl") {
		return rolloutMeta{}, false
	}
	if st, err := os.Lstat(path); err != nil || !st.Mode().IsRegular() {
		return rolloutMeta{}, false
	}
	f, err := os.Open(path)
	if err != nil {
		return rolloutMeta{}, false
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
		return rolloutMeta{}, false
	}
	line, err := bufio.NewReaderSize(f, 64<<10).ReadSlice('\n')
	if err == bufio.ErrBufferFull {
		if _, err2 := f.Seek(0, io.SeekStart); err2 != nil {
			return rolloutMeta{}, false
		}
		r := bufio.NewReaderSize(f, maxMetaLine)
		line, err = r.ReadSlice('\n')
	}
	if err != nil && len(line) == 0 {
		return rolloutMeta{}, false
	}
	var rec struct {
		Type    string      `json:"type"`
		Payload rolloutMeta `json:"payload"`
	}
	if json.Unmarshal(bytes.TrimSpace(line), &rec) != nil || rec.Type != "session_meta" || !threadID.MatchString(rec.Payload.ID) {
		return rolloutMeta{}, false
	}
	return rec.Payload, true
}

// LatestConversation is the most recently written top-level Codex thread of
// the last three days, "" when none: what the band follows unless pinned.
func LatestConversation(now time.Time) string {
	sessions, ok := sessionsRoot()
	if !ok {
		return ""
	}
	paths := rolloutsFrom(sessions, now.AddDate(0, 0, -2), now, 3)
	type stamped struct {
		path string
		mod  time.Time
	}
	var files []stamped
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil {
			files = append(files, stamped{p, st.ModTime()})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod.After(files[j].mod) })
	for _, f := range files {
		if m, ok := readMeta(f.path); ok && m.Parent == "" && !m.subagent() && (m.SessionID == "" || m.SessionID == m.ID) {
			return m.ID
		}
	}
	return ""
}

// createdAt reads a UUIDv7 thread id's creation time.
func createdAt(id string) (time.Time, bool) {
	if !threadID.MatchString(id) || id[14] != '7' {
		return time.Time{}, false
	}
	ms, err := strconv.ParseInt(id[:8]+id[9:13], 16, 64)
	if err != nil {
		return time.Time{}, false
	}
	return time.UnixMilli(ms).UTC(), true
}

// ReadRoster reads one conversation: the orchestrator's model and effort,
// its subagents in spawn order (a child under its parent) and its plan.
func ReadRoster(conversation string, now time.Time) (agentpanel.Roster, bool) {
	sessions, ok := sessionsRoot()
	created, ok2 := createdAt(conversation)
	if !ok || !ok2 {
		return agentpanel.Roster{}, false
	}
	roster := agentpanel.Roster{Conversation: conversation}
	var root string
	var subs []rolloutMeta
	paths := map[string]string{}
	collect := func(rollouts []string) {
		for _, p := range rollouts {
			m, ok := readMeta(p)
			if !ok || (m.SessionID != conversation && m.ID != conversation) {
				continue
			}
			paths[m.ID] = p
			if m.ID == conversation {
				root = p
			} else {
				subs = append(subs, m)
			}
		}
	}
	collect(rolloutsFrom(sessions, created.AddDate(0, 0, -1), now, rosterDays+1))
	if root == "" {
		return agentpanel.Roster{}, false
	}
	rs := scan(root)
	searched := created.AddDate(0, 0, rosterDays-1).Format(dayFolder)
	for _, day := range rs.days {
		if day > searched {
			collect(rolloutsOn(sessions, day))
		}
	}
	roster.RootModel, roster.RootEffort, roster.Tasks = rs.model, rs.effort, rs.plan
	roster.RootBusy = rs.status == agentpanel.Running && now.Sub(rs.touched) <= agentpanel.StaleAfter
	sort.SliceStable(subs, func(i, j int) bool { return subs[i].Timestamp < subs[j].Timestamp })
	children := map[string][]rolloutMeta{}
	for _, m := range subs {
		children[m.Parent] = append(children[m.Parent], m)
	}
	seen := map[string]bool{conversation: true}
	var walk func(parent string, depth int)
	walk = func(parent string, depth int) {
		for _, m := range children[parent] {
			if seen[m.ID] {
				continue
			}
			seen[m.ID] = true
			roster.Agents = append(roster.Agents, agentOf(m, paths[m.ID], depth))
			walk(m.ID, depth+1)
		}
	}
	walk(conversation, 1)
	return roster, true
}

func agentOf(m rolloutMeta, path string, depth int) agentpanel.Agent {
	s := scan(path)
	a := agentpanel.Agent{
		ID: m.ID, Parent: m.Parent, Role: m.Role, Model: s.model, Effort: s.effort,
		Status: s.status, Depth: depth, Started: s.start, Ended: s.finish, Touched: s.touched,
		PeakContext: s.peak,
	}
	if i := strings.LastIndexByte(strings.TrimRight(m.Path, "/"), '/'); i >= 0 {
		a.Task = strings.TrimRight(m.Path, "/")[i+1:]
	}
	if a.Status == "" {
		a.Status = agentpanel.Pending
	}
	return a
}
