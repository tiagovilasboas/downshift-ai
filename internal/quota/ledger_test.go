// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDraws(t *testing.T) {
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	r1, r2 := t0.Add(48*time.Hour), t0.Add(216*time.Hour)
	read := func(min int, session string, used float64, reset time.Time) LedgerEntry {
		return LedgerEntry{At: t0.Add(time.Duration(min) * time.Minute), Harness: "claude-code", Session: session,
			Windows: []LedgerWindow{{ID: "seven_day", Used: used, Reset: reset}}}
	}
	for _, tc := range []struct {
		name     string
		entries  []LedgerEntry
		points   float64
		sessions map[string]float64
	}{
		{"no readings", nil, 0, nil},
		{"reset is not negative", []LedgerEntry{read(0, "a", 90, r1), read(1, "a", 3, r2), read(2, "a", 5, r2)}, 2, map[string]float64{"a": 2}},
		{"concurrent stale readings add nothing", []LedgerEntry{read(0, "a", 40, r1), read(1, "b", 44, r1), read(2, "a", 40, r1), read(3, "b", 44, r1), read(4, "a", 45, r1)}, 5, map[string]float64{"a": 1, "b": 4}},
		{"old window reading ignored", []LedgerEntry{read(0, "a", 2, r2), read(1, "b", 99, r1), read(2, "a", 4, r2)}, 2, map[string]float64{"a": 2, "b": 0}},
		{"drop without reset time rebaselines", []LedgerEntry{read(0, "a", 80, time.Time{}), read(1, "a", 1, time.Time{}), read(2, "a", 6, time.Time{})}, 5, map[string]float64{"a": 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Draws(tc.entries, "claude-code", t0)
			if tc.entries == nil {
				if len(got) != 0 {
					t.Fatalf("got %+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Points != tc.points || len(got[0].Sessions) != len(tc.sessions) {
				t.Fatalf("got %+v", got)
			}
			for _, s := range got[0].Sessions {
				if s.Points != tc.sessions[s.Session] {
					t.Fatalf("session %s = %v", s.Session, s.Points)
				}
			}
		})
	}
}

func TestLedgerStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "quota.json")
	t.Setenv("DOWNSHIFT_QUOTA_FILE", path)
	ledger := filepath.Join(filepath.Dir(path), ledgerName)
	now := time.Now().UTC()
	if got, err := ReadLedger(now); err != nil || len(got) != 0 {
		t.Fatalf("empty ledger = %v, %v", got, err)
	}
	if err := os.WriteFile(ledger, []byte("not json\n{\"at\":"), 0600); err != nil {
		t.Fatal(err)
	}
	store := func(session string, used float64, at time.Time) {
		t.Helper()
		s := Snapshot{Version: 1, Harness: "claude-code", Source: "claude-statusline", ObservedAt: at, ExpiresAt: at.Add(time.Minute),
			Windows: []Window{window("seven_day", "harness", nil, &used, now.Add(time.Hour).Unix())}}
		if err := StoreSession(path, s, session); err != nil {
			t.Fatal(err)
		}
	}
	store("s1", 10, now)
	store("s2", 10, now.Add(time.Second))
	store("s1", 10, now.Add(2*time.Second)) // identical to s1's last: skipped
	store("s1", 11, now.Add(3*time.Second))
	got, err := ReadLedger(now)
	if err != nil || len(got) != 3 || got[0].Session == got[1].Session || got[0].Session == "s1" {
		t.Fatalf("ledger = %+v, %v", got, err)
	}

	if err := os.WriteFile(ledger, []byte(strings.Repeat("x", ledgerMaxBytes)+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	store("s1", 12, now.Add(4*time.Second))
	info, err := os.Stat(ledger)
	if got, _ := ReadLedger(now); err != nil || info.Size() > ledgerMaxBytes/2 || len(got) != 1 {
		t.Fatalf("not trimmed: %v %v %+v", info, err, got)
	}
}
