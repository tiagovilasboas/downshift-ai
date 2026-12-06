// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package mainwork

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

const (
	nudgeStateFile        = "mainwork-nudge.json"
	nudgeOptOutEnv        = "DOWNSHIFT_MAINWORK_NUDGE"
	nudgeThresholdEnv     = "DOWNSHIFT_MAINWORK_NUDGE_THRESHOLD"
	defaultNudgeThreshold = 25
	maxNudgeSessions      = 200
)

const nudgeMessage = "downshift: this frontier session has run multiple read/search/shell calls without delegating. " +
	"Consider delegating multi-file exploration or shell checks to a small-tier subagent ([tier=small])."

type nudgeEntry struct {
	Count     int   `json:"count"`
	Nudged    bool  `json:"nudged,omitempty"`
	UpdatedAt int64 `json:"updated_at,omitempty"`
}

// ObserveAndNudge records a main-session tool call and, when a frontier main
// session crosses the mechanical-work threshold without delegating to a
// subagent, returns a calm one-time note suggesting delegation. Fail-open:
// errors return "".
func ObserveAndNudge(c Call, caps core.HarnessCapabilities) string {
	rec, ok := Build(c, caps, time.Now())
	if !ok {
		return ""
	}
	if p, err := Path(); err == nil {
		_ = Append(p, rec)
	}
	if !caps.CanReturnNote || !caps.MainWorkObserved() || c.Subagent || c.Session == "" || !caps.CategoryOf(c.Tool).IsMechanical() {
		return ""
	}
	if !nudgeEnabled() {
		return ""
	}
	statePath, err := paths.Join(nudgeStateFile)
	if err != nil {
		return ""
	}
	state := loadNudgeState(statePath)
	key := c.Harness + "/" + c.Session
	entry := state[key]
	if entry.Nudged {
		return ""
	}
	entry.Count++
	entry.UpdatedAt = time.Now().Unix()
	state[key] = entry
	if entry.Count < nudgeThreshold() {
		_ = saveNudgeState(statePath, state, key)
		return ""
	}
	if !isFrontierSession(c, rec) || hasSubagentDelegation(c.Harness, c.Session) {
		_ = saveNudgeState(statePath, state, key)
		return ""
	}
	entry.Nudged = true
	state[key] = entry
	_ = saveNudgeState(statePath, state, key)
	return nudgeMessage
}

func nudgeEnabled() bool {
	return strings.TrimSpace(os.Getenv(nudgeOptOutEnv)) != "0"
}

func nudgeThreshold() int {
	raw := strings.TrimSpace(os.Getenv(nudgeThresholdEnv))
	if raw == "" {
		return defaultNudgeThreshold
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return defaultNudgeThreshold
	}
	return n
}

func isFrontierSession(c Call, rec Record) bool {
	if c.SessionModel != "" {
		if telemetry.DirectionCatalog == nil {
			return false
		}
		_, tier, ok := telemetry.DirectionCatalog.Lookup(c.Harness, c.SessionModel)
		return ok && tier == telemetry.TierRankFrontier
	}
	frontier := sessionFrontier([]Record{rec})
	return frontier[c.Harness+"/"+c.Session]
}

func hasSubagentDelegation(harness, session string) bool {
	events, err := telemetry.ReadEvents()
	if err != nil {
		return true
	}
	for _, ev := range events {
		if ev.Harness == harness && ev.SessionID == session && telemetry.IsDecisionRow(ev) {
			return true
		}
	}
	return false
}

func loadNudgeState(p string) map[string]nudgeEntry {
	data, err := os.ReadFile(p)
	if err != nil {
		return map[string]nudgeEntry{}
	}
	var state map[string]nudgeEntry
	if json.Unmarshal(data, &state) != nil || state == nil {
		return map[string]nudgeEntry{}
	}
	return state
}

func saveNudgeState(p string, state map[string]nudgeEntry, keepKey string) error {
	pruneNudgeState(state, keepKey)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o600)
}

func pruneNudgeState(state map[string]nudgeEntry, keepKey string) {
	if len(state) <= maxNudgeSessions {
		return
	}
	type kv struct {
		key string
		ts  int64
	}
	items := make([]kv, 0, len(state))
	for k, v := range state {
		if k != keepKey {
			items = append(items, kv{key: k, ts: v.UpdatedAt})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ts < items[j].ts })
	excess := len(state) - maxNudgeSessions
	for i := 0; i < excess && i < len(items); i++ {
		delete(state, items[i].key)
	}
}
