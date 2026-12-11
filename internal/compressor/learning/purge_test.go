// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package learning

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPruneEntries(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	at := func(age time.Duration) *Entry { return &Entry{LastSeen: now.Add(-age).Format(time.RFC3339)} }
	many := func(n int) map[string]*Entry {
		m := map[string]*Entry{}
		for i := range n {
			m[fmt.Sprintf("e%04d", i)] = at(day + time.Duration(i)*time.Second)
		}
		return m
	}
	cases := []struct {
		name    string
		entries map[string]*Entry
		want    int
		changed bool
		kept    string
	}{
		{"fresh kept", map[string]*Entry{"a": at(89 * day)}, 1, false, "a"},
		{"unseen 90 days dropped", map[string]*Entry{"a": at(91 * day), "b": at(day)}, 1, true, "b"},
		{"unreadable time dropped", map[string]*Entry{"a": {LastSeen: "bad"}, "b": at(day)}, 1, true, "b"},
		{"cap keeps most recent", many(maxEntries + 3), maxEntries, true, "e0000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &Store{Entries: tc.entries}
			changed := pruneEntries(s, now)
			if changed != tc.changed || len(s.Entries) != tc.want {
				t.Fatalf("changed=%v len=%d, want %v %d", changed, len(s.Entries), tc.changed, tc.want)
			}
			if _, ok := s.Entries[tc.kept]; !ok {
				t.Fatalf("%s dropped", tc.kept)
			}
		})
	}
}

func TestSweepExpiresIdleStore(t *testing.T) {
	p := filepath.Join(t.TempDir(), StoreFileName)
	SetStorePath(p)
	t.Cleanup(func() { SetStorePath("") })
	now := time.Now().UTC()
	if err := Sweep(now); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("sweep created the store: %v", err)
	}
	s := emptyStore()
	old, fresh := signatureOf([]string{"npm", "audit"}), signatureOf([]string{"pip", "show"})
	s.Entries[old.Hash] = &Entry{Signature: old, Count: 1, LastSeen: now.Add(-100 * 24 * time.Hour).Format(time.RFC3339)}
	s.Entries[fresh.Hash] = &Entry{Signature: fresh, Count: 1, LastSeen: now.Format(time.RFC3339)}
	if err := save(s); err != nil {
		t.Fatal(err)
	}
	if err := Sweep(now); err != nil {
		t.Fatal(err)
	}
	got, err := load()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.Entries[fresh.Hash]; !ok || len(got.Entries) != 1 {
		t.Fatalf("entries after sweep: %v", got.Entries)
	}
}
