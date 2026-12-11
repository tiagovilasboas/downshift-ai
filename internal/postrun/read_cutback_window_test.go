// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// ageReadCuts moves every stored cut back by d, as if the cut had been taken
// that long ago.
func ageReadCuts(t *testing.T, state string, d time.Duration) {
	t.Helper()
	dir := filepath.Join(state, readCutSubdir)
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		t.Fatalf("no read-cuts record: %v", err)
	}
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var snap readSnapshot
		if err := json.Unmarshal(data, &snap); err != nil || snap.Cut == nil {
			t.Fatalf("record %s holds no cut: %v", e.Name(), err)
		}
		snap.At -= int64(d)
		snap.Cut.At -= int64(d)
		out, _ := json.Marshal(snap)
		if err := os.WriteFile(p, out, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func readBackChunk(from, to int) string {
	var b strings.Builder
	for i := from; i <= to; i++ {
		fmt.Fprintf(&b, "%6d\t    \"pkg-%04d\": { \"version\": \"1.0.%d\" },\n", i, i, i%10)
	}
	return b.String()
}

// A re-read long after the cut (past the 10-minute read-dedup window) is
// still a cost of the cut and must be netted, while the file is unchanged.
func TestReadBack_NettedAfterDedupWindow(t *testing.T) {
	tests := []struct {
		name     string
		age      time.Duration
		edit     func(t *testing.T, file, body string)
		wantRows int
	}{
		{"two hours later, unchanged", 2 * time.Hour, nil, 1},
		{"a day later, touched but same bytes", 24 * time.Hour, func(t *testing.T, file, _ string) {
			later := time.Now().Add(time.Hour)
			if err := os.Chtimes(file, later, later); err != nil {
				t.Fatal(err)
			}
		}, 1},
		{"changed bytes, same size", 2 * time.Hour, func(t *testing.T, file, body string) {
			changed := strings.Replace(body, "pkg-0450", "pkg-X450", 1)
			if err := os.WriteFile(file, []byte(changed), 0o600); err != nil {
				t.Fatal(err)
			}
			later := time.Now().Add(time.Hour)
			_ = os.Chtimes(file, later, later)
		}, 0},
		{"past the store's own life", readCutTTL + time.Hour, nil, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv(paths.EnvStateDir, dir)
			file := filepath.Join(t.TempDir(), "big.lock")
			body := makeLockfile(1500)
			if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			keep := func([]byte) (string, bool) { return cutBackID, true }
			o := Options{Keep: keep, Session: sessA, Balanced: true}
			if cut := Compact(allCaps, readCall(file, 0, 0, body), o); !cut.Replaced {
				t.Fatalf("setup: read must be cut: %+v", cut)
			}
			ageReadCuts(t, dir, tc.age)
			if tc.edit != nil {
				tc.edit(t, file, body)
			}
			Compact(allCaps, readCall(file, 400, 100, readBackChunk(400, 499)), o)
			if n, b := retrievedFor(t, dir, cutBackID); n != tc.wantRows || (n > 0 && b <= 0) {
				t.Fatalf("rows=%d bytes=%d, want rows=%d", n, b, tc.wantRows)
			}
		})
	}
}

// The cut record holds no path and no content: only hashes and numbers.
func TestReadCutRecord_StoresNoPathOrContent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(paths.EnvStateDir, dir)
	// A named parent: t.TempDir's own base is digits ("002") and can turn up
	// inside a timestamp or size, which made this test fail by chance.
	parent := filepath.Join(t.TempDir(), "secret-parent")
	if err := os.MkdirAll(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(parent, "secret-name.lock")
	body := makeLockfile(1500)
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	keep := func([]byte) (string, bool) { return cutBackID, true }
	Compact(allCaps, readCall(file, 0, 0, body), Options{Keep: keep, Session: sessA, Balanced: true})
	entries, _ := os.ReadDir(filepath.Join(dir, readCutSubdir))
	if len(entries) != 1 {
		t.Fatalf("want one read-cuts record, got %d", len(entries))
	}
	data, _ := os.ReadFile(filepath.Join(dir, readCutSubdir, entries[0].Name()))
	for _, leak := range []string{"secret-name", "pkg-0", "secret-parent"} {
		if strings.Contains(string(data), leak) {
			t.Fatalf("record leaks %q: %s", leak, data)
		}
	}
}
