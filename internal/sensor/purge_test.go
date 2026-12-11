// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package sensor

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPruneSessions(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	many := func(n int, age time.Duration) map[string]SessionObservation {
		m := map[string]SessionObservation{}
		for i := range n {
			m[fmt.Sprintf("s%04d", i)] = SessionObservation{LastSeen: now.Add(-age - time.Duration(i)*time.Second)}
		}
		return m
	}
	cases := []struct {
		name    string
		data    map[string]SessionObservation
		want    int
		changed bool
		kept    string
	}{
		{"fresh kept", many(3, day), 3, false, "s0000"},
		{"expired dropped", map[string]SessionObservation{"old": {LastSeen: now.Add(-31 * day)}, "new": {LastSeen: now.Add(-29 * day)}}, 1, true, "new"},
		{"cap keeps most recent", many(sessionMaxCount+7, day), sessionMaxCount, true, "s0000"},
		{"empty", map[string]SessionObservation{}, 0, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := pruneSessions(tc.data, now)
			if changed != tc.changed || len(tc.data) != tc.want {
				t.Fatalf("changed=%v len=%d, want %v %d", changed, len(tc.data), tc.changed, tc.want)
			}
			if _, ok := tc.data[tc.kept]; tc.kept != "" && !ok {
				t.Fatalf("%s dropped", tc.kept)
			}
		})
	}
}

func TestStoreSweepDropsStaleSessionsAndCreatesNothing(t *testing.T) {
	dir := t.TempDir()
	s := &Store{path: filepath.Join(dir, "context-sensor.json"), compactionPath: filepath.Join(dir, compactionLogName)}
	now := time.Now().UTC()
	if err := s.Sweep(now); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.path); !os.IsNotExist(err) {
		t.Fatalf("sweep created the store: %v", err)
	}
	data := map[string]SessionObservation{
		"old": {SessionHash: "old", LastSeen: now.Add(-40 * 24 * time.Hour)},
		"new": {SessionHash: "new", LastSeen: now.Add(-time.Hour)},
	}
	if err := s.saveAll(data); err != nil {
		t.Fatal(err)
	}
	if err := s.Sweep(now); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetSummary()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["old"]; ok || len(got) != 1 {
		t.Fatalf("sessions after sweep: %v", got)
	}
}
