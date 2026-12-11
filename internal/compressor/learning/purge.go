// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package learning

import (
	"os"
	"sort"
	"time"
)

// entryMaxAge drops a command pattern not seen for this long; maxEntries keeps
// only the most recently seen patterns.
const (
	entryMaxAge = 90 * 24 * time.Hour
	maxEntries  = 1000
)

// entrySeen is when an entry was last seen; an unreadable time is the zero
// time, so the entry counts as expired.
func entrySeen(e *Entry) time.Time {
	t, _ := time.Parse(time.RFC3339, e.LastSeen)
	return t
}

// pruneEntries removes entries not seen within entryMaxAge and, past
// maxEntries, the least recently seen ones. It reports whether anything was
// removed. Record and Sweep both apply it.
func pruneEntries(store *Store, now time.Time) bool {
	before := len(store.Entries)
	for k, e := range store.Entries {
		if e == nil || now.Sub(entrySeen(e)) > entryMaxAge {
			delete(store.Entries, k)
		}
	}
	if len(store.Entries) > maxEntries {
		keys := make([]string, 0, len(store.Entries))
		for k := range store.Entries {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			return entrySeen(store.Entries[keys[i]]).After(entrySeen(store.Entries[keys[j]]))
		})
		for _, k := range keys[maxEntries:] {
			delete(store.Entries, k)
		}
	}
	return len(store.Entries) != before
}

// Sweep applies the entry policy without a new observation, so patterns of an
// idle store still expire. A missing store is left missing; a busy lock skips
// this sweep.
func Sweep(now time.Time) error {
	p, err := StorePath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(p); err != nil {
		return nil
	}
	storeMu.Lock()
	defer storeMu.Unlock()
	unlock, ok := lockStore()
	if !ok {
		return nil
	}
	defer unlock()
	store, err := load()
	if err != nil || !pruneEntries(store, now) {
		return err
	}
	store.UpdatedAt = now.UTC().Format(time.RFC3339)
	return save(store)
}
