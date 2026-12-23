// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"encoding/json"
	"os"
	"path/filepath"

	"sort"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
)

// The roster of `downshift panel`. Claude Code writes a conversation to
// <projects>/<project>/<session>.jsonl and each subagent to
// <session>/subagents/agent-<id>.jsonl (workflow agents one folder deeper,
// under workflows/<run>/), with a .meta.json sibling. Parsing only: what is
// shown, and the stale rule, live in internal/agentpanel. No task list is
// read, so the panel says there is none yet.

const (
	rosterLatestWindow = 3 * 24 * time.Hour
	maxRosterAgents    = 512 // the newest ones, when a conversation has more
	maxRosterMeta      = 64 << 10
	// resumeSlack: a transcript with a turn this long after its meta file was
	// written was resumed, so the finished and stopped flags are old.
	resumeSlack = time.Minute
)

var rosterSessionID = lazyre.New(`^[0-9A-Za-z][0-9A-Za-z_-]{0,127}$`)

type agentMeta struct {
	AgentType     string `json:"agentType"`
	Description   string `json:"description"`
	SpawnDepth    int    `json:"spawnDepth"`
	ParentAgentID string `json:"parentAgentId"`
	Finished      bool   `json:"finished"`
	StoppedByUser bool   `json:"stoppedByUser"`
	ToolUseID     string `json:"toolUseId"`
	Model         string `json:"model"`
}

// projectDirs lists the project folders under every transcript root. A root
// may be a symlink; nothing below it is followed.
func projectDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var out []string
	for _, root := range TranscriptRoots(home, os.Getenv) {
		resolved, err := filepath.EvalSymlinks(root)
		if err != nil {
			continue
		}
		entries, _ := os.ReadDir(resolved)
		for _, e := range entries {
			if e.IsDir() {
				out = append(out, filepath.Join(resolved, e.Name()))
			}
		}
	}
	return out
}

// LatestConversation is the session whose own transcript was written last in
// the past three days, "" when none.
func LatestConversation(now time.Time) string {
	latest, newest := "", now.Add(-rosterLatestWindow)
	for _, dir := range projectDirs() {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			id, isLog := strings.CutSuffix(e.Name(), ".jsonl")
			if !isLog || !e.Type().IsRegular() || !rosterSessionID.MatchString(id) || strings.HasPrefix(id, "agent-") {
				continue
			}
			if st, err := e.Info(); err == nil && st.ModTime().After(newest) {
				latest, newest = id, st.ModTime()
			}
		}
	}
	return latest
}

// ReadRoster reads one conversation: the orchestrator's model and effort and
// its subagents in spawn order, a child under its parent.
func ReadRoster(conversation string, now time.Time) (agentpanel.Roster, bool) {
	if !rosterSessionID.MatchString(conversation) {
		return agentpanel.Roster{}, false
	}
	var parent string
	var parentMod time.Time
	var logs []transcriptFile
	for _, dir := range projectDirs() {
		p := filepath.Join(dir, conversation+".jsonl")
		if st, err := os.Lstat(p); err == nil && st.Mode().IsRegular() && st.ModTime().After(parentMod) {
			parent, parentMod = p, st.ModTime()
		}
		logs = append(logs, agentLogs(dir, conversation)...)
	}
	if parent == "" {
		return agentpanel.Roster{}, false
	}
	root := scanParent(parent)
	roster := agentpanel.Roster{Conversation: conversation, RootModel: root.model, RootEffort: root.effort,
		RootBusy: root.end == endOpen && !root.last.IsZero() && now.Sub(parentMod) <= agentpanel.StaleAfter}

	sort.Slice(logs, func(i, j int) bool { return logs[i].mtime.After(logs[j].mtime) })
	seen := map[string]bool{}
	var agents []agentpanel.Agent
	for _, l := range logs {
		id := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(l.path), "agent-"), ".jsonl")
		if seen[id] || len(agents) >= maxRosterAgents {
			continue
		}
		seen[id] = true
		if a, ok := rosterAgent(l.path, id, conversation); ok {
			agents = append(agents, a)
		}
	}
	roster.Agents = spawnOrder(agents, conversation)
	return roster, true
}

// agentLogs lists a session's subagent transcripts in one project folder.
func agentLogs(project, session string) []transcriptFile {
	base := filepath.Join(project, session)
	sub := filepath.Join(base, "subagents")
	if !realDir(base) || !realDir(sub) {
		return nil
	}
	dirs := []string{sub}
	if flows := filepath.Join(sub, "workflows"); realDir(flows) {
		runs, _ := os.ReadDir(flows)
		for _, r := range runs {
			if r.IsDir() {
				dirs = append(dirs, filepath.Join(flows, r.Name()))
			}
		}
	}
	var out []transcriptFile
	for _, dir := range dirs {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			name := e.Name()
			if !e.Type().IsRegular() || !strings.HasPrefix(name, "agent-") || filepath.Ext(name) != ".jsonl" {
				continue
			}
			if st, err := e.Info(); err == nil {
				out = append(out, transcriptFile{filepath.Join(dir, name), st.ModTime()})
			}
		}
	}
	return out
}

func realDir(path string) bool {
	st, err := os.Lstat(path)
	return err == nil && st.IsDir()
}

// readAgentMeta reads the sibling of a transcript and when it was written; a
// missing or broken one leaves the zero values.
func readAgentMeta(path string) (agentMeta, time.Time) {
	var m agentMeta
	raw, st, ok := readTail(path, maxRosterMeta)
	if !ok || json.Unmarshal(raw, &m) != nil {
		return agentMeta{}, time.Time{}
	}
	return m, st.ModTime()
}

func rosterAgent(path, id, conversation string) (agentpanel.Agent, bool) {
	log, st, ok := scanAgent(path)
	if !ok {
		return agentpanel.Agent{}, false
	}
	meta, metaMod := readAgentMeta(strings.TrimSuffix(path, ".jsonl") + ".meta.json")
	current := log.last.Sub(metaMod) <= resumeSlack
	a := agentpanel.Agent{
		ID: id, Parent: meta.ParentAgentID, Role: meta.AgentType, Task: meta.Description,
		Model: log.model, Effort: log.effort, Depth: max(meta.SpawnDepth, 1),
		Started: log.started, Touched: st.ModTime(), PeakContext: log.peak, Tools: log.tools,
		RequestedModel: meta.Model,
	}
	if meta.ToolUseID != "" {
		a.ToolUseKey = readout.ToolUseKey(meta.ToolUseID)
	}
	if a.Parent == "" {
		a.Parent = conversation
	}
	switch {
	case current && meta.StoppedByUser, log.end == endInterrupted:
		a.Status = agentpanel.Cancelled
	case log.end == endFailed:
		a.Status = agentpanel.Failed
	case current && meta.Finished, log.end == endTurn:
		a.Status = agentpanel.Completed
	default:
		// Nothing says it ended. agentpanel turns a silent one stale.
		a.Status = agentpanel.Running
		return a, true
	}
	if a.Ended = log.last; a.Ended.IsZero() {
		a.Ended = st.ModTime()
	}
	return a, true
}

// spawnOrder puts the agents oldest first, each child after its parent; one
// whose parent is not listed hangs from the conversation.
func spawnOrder(agents []agentpanel.Agent, conversation string) []agentpanel.Agent {
	listed := map[string]bool{}
	for _, a := range agents {
		listed[a.ID] = true
	}
	sort.SliceStable(agents, func(i, j int) bool {
		if !agents[i].Started.Equal(agents[j].Started) {
			return agents[i].Started.Before(agents[j].Started)
		}
		return agents[i].ID < agents[j].ID
	})
	children := map[string][]agentpanel.Agent{}
	for _, a := range agents {
		if !listed[a.Parent] {
			a.Parent = conversation
		}
		children[a.Parent] = append(children[a.Parent], a)
	}
	var out []agentpanel.Agent
	var walk func(string)
	walk = func(parent string) {
		next := children[parent]
		delete(children, parent) // a parent cycle is walked once
		for _, a := range next {
			out = append(out, a)
			walk(a.ID)
		}
	}
	walk(conversation)
	// a parent cycle is reached from no root: show its agents anyway
	for _, a := range agents {
		walk(a.Parent)
	}
	return out
}
