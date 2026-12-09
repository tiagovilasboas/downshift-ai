// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUndoTakesBackOnlyTheLastRun(t *testing.T) {
	for _, tc := range []struct {
		name        string
		all         bool
		wantOld     string
		wantNew     bool // the file the second run created is still there
		wantEarlier bool // the file only the first run wrote is still ours
		wantOldNote bool
	}{
		{"last run", false, "first", false, true, true},
		{"all", true, "first", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			earlier := filepath.Join(home, "earlier.json")
			shared := filepath.Join(home, "shared.json")
			added := filepath.Join(home, "added.json")
			put := func(path, content string) {
				if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			put(earlier, "user")
			put(shared, "user")
			var out strings.Builder
			o := Options{Home: home, Yes: true, All: tc.all, Out: &out, Err: &out}
			write := func(path, after string, at time.Time) {
				before, err := os.ReadFile(path)
				o.Now = func() time.Time { return at }
				p := Plan{Path: path, Existed: err == nil, Before: before, After: []byte(after), Bases: o.LinkBases()}
				if _, err := Write(p, o.runStamp()); err != nil {
					t.Fatal(err)
				}
			}
			first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			second := first.Add(time.Hour)
			write(earlier, "first", first)
			write(shared, "first", first)
			write(shared, "second", second)
			write(shared, "second again", second) // same run: the pre-run copy stays
			write(added, "second", second)

			targets := []Target{{Name: "a", File: "earlier.json"}, {Name: "b", File: "shared.json"}, {Name: "c", File: "added.json"}}
			if code := Undo(o, targets); code != 0 {
				t.Fatalf("exit %d\n%s", code, out.String())
			}
			if got, _ := os.ReadFile(shared); string(got) != tc.wantOld {
				t.Errorf("shared = %q, want %q", got, tc.wantOld)
			}
			if _, err := os.Stat(added); (err == nil) != tc.wantNew {
				t.Errorf("added exists = %v, want %v", err == nil, tc.wantNew)
			}
			if got, _ := os.ReadFile(earlier); (string(got) == "first") != tc.wantEarlier {
				t.Errorf("earlier = %q", got)
			}
			if got := strings.Contains(out.String(), "--undo --all"); got != tc.wantOldNote {
				t.Errorf("note about --all = %v\n%s", got, out.String())
			}
		})
	}
}
