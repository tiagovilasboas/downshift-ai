// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package sensor

import (
	"os"
	"sort"
	"time"
)

// sessionMaxAge drops a session whose last tool result is older than this;
// sessionMaxCount keeps only the most recently seen sessions.
const (
	sessionMaxAge   = 30 * 24 * time.Hour
	sessionMaxCount = 500
)

// pruneSessions removes sessions not seen within sessionMaxAge and, past
// sessionMaxCount, the least recently seen ones. It reports whether anything
// was removed. Both the write path and Sweep apply it.
func pruneSessions(data map[string]SessionObservation, now time.Time) bool {
	before := len(data)
	for k, obs := range data {
		if now.Sub(obs.LastSeen) > sessionMaxAge {
			delete(data, k)
		}
	}
	if len(data) > sessionMaxCount {
		keys := make([]string, 0, len(data))
		for k := range data {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return data[keys[i]].LastSeen.After(data[keys[j]].LastSeen) })
		for _, k := range keys[sessionMaxCount:] {
			delete(data, k)
		}
	}
	return len(data) != before
}

// Sweep applies the session policy and the compaction-log retention without a
// new record, so an idle sensor does not keep stale data. A missing file is
// not an error; nothing is created.
func (s *Store) Sweep(now time.Time) error {
	if _, err := os.Stat(s.path); err == nil {
		err := s.withStateLock(func() error {
			s.mu.Lock()
			defer s.mu.Unlock()
			data, err := s.loadAll()
			if err != nil || !pruneSessions(data, now) {
				return err
			}
			return s.saveAll(data)
		})
		if err != nil {
			return err
		}
	}
	if _, err := os.Stat(s.compactionPath); err != nil {
		return nil
	}
	return withPathLock(s.compactionPath, func() error { return retainCompaction(s.compactionPath, now) })
}
