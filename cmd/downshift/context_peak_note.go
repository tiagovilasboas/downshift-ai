// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

const (
	contextPeakStateFile   = "context-peak-nudge.json"
	contextPeakMaxSessions = 200
)

// contextPeakEntry is the last threshold step a session was told about. It
// holds a number and a time, never text or a path.
type contextPeakEntry struct {
	Band      int64 `json:"band"`
	UpdatedAt int64 `json:"updated_at,omitempty"`
}

// contextPeakNoteFor computes the orchestrator context-peak note for ev when
// contextpeak.NudgeOn() is true, tokens exceed the threshold, and the band
// (tokens / threshold) has not yet been recorded for harness/sessionHash.
// Fail-open: returns "" on any miss.
func contextPeakNoteFor[E any](harness, sessionHash string, ev E) string {
	sized, ok := any(ev).(interface{ ContextTokens() (int64, bool) })
	if !ok || sessionHash == "" || !contextpeak.NudgeOn() {
		return ""
	}
	n, ok := sized.ContextTokens()
	if !ok || !contextpeak.Over(n) {
		return ""
	}
	if !contextPeakBandIsNew(harness+"/"+sessionHash, n/contextpeak.Threshold()) {
		return ""
	}
	return contextpeak.OrchestratorNote(n)
}

// withContextPeakNote adds the orchestrator context note to a spawn answer. The
// adapter only exposes the context size (optional ContextTokens method) and the
// wire form of a note (optional WithNote method on its answer); the policy is
// here. The note is due once per session for each threshold step the context
// reaches (band = tokens / threshold). It is computed, and the step recorded,
// on every harness that reports the size; it reaches the model only where the
// harness can return a note (CanReturnNote). Fail-open: any miss returns out.
func withContextPeakNote[E any](harness, sessionHash string, ev E, out any) any {
	note := contextPeakNoteFor(harness, sessionHash, ev)
	if note == "" {
		return out
	}
	caps, _ := core.CapsFor(harness)
	noted, ok := out.(interface{ WithNote(string) any })
	if !caps.CanReturnNote || !ok {
		return out
	}
	return noted.WithNote(note)
}

// contextPeakBandIsNew records band for key and reports whether it is above
// the band last recorded. A state it cannot write never repeats a note: false.
func contextPeakBandIsNew(key string, band int64) bool {
	p, err := paths.Join(contextPeakStateFile)
	if err != nil {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return false
	}
	unlock, locked := lockContextPeakState(p)
	if !locked {
		return false
	}
	defer unlock()
	state := map[string]contextPeakEntry{}
	if data, err := os.ReadFile(p); err == nil && json.Unmarshal(data, &state) != nil {
		state = map[string]contextPeakEntry{}
	}
	if state == nil {
		state = map[string]contextPeakEntry{}
	}
	if state[key].Band >= band {
		return false
	}
	state[key] = contextPeakEntry{Band: band, UpdatedAt: time.Now().Unix()}
	pruneContextPeakState(state, key)
	data, err := json.Marshal(state)
	if err != nil {
		return false
	}
	return configfile.WriteAtomic(p, data, 0o600) == nil
}

// pruneContextPeakState keeps the most recent sessions, and always keep.
// UpdatedAt is only for this pruning.
func pruneContextPeakState(state map[string]contextPeakEntry, keep string) {
	if len(state) <= contextPeakMaxSessions {
		return
	}
	keys := make([]string, 0, len(state))
	for k := range state {
		if k != keep {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return state[keys[i]].UpdatedAt < state[keys[j]].UpdatedAt })
	excess := len(state) - contextPeakMaxSessions
	for i := 0; i < excess && i < len(keys); i++ {
		delete(state, keys[i])
	}
}
