// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

const cutBackID = "abcdef012345"

func readCall(path string, offset, limit int, content string) hookport.ToolOutput {
	ti, _ := json.Marshal(map[string]any{"file_path": path, "offset": offset, "limit": limit})
	return hookport.ToolOutput{Category: core.CategoryRead, ToolInput: ti, Content: content, HasContent: true}
}

func retrievedFor(t *testing.T, dir, id string) (n int, bytes int64) {
	t.Helper()
	for _, r := range execwrap.ReadRetrievalEntries(filepath.Join(dir, "exec.jsonl")) {
		if r.Kept == id {
			n++
			bytes += r.Bytes
		}
	}
	return
}

func TestCompactRead_ReadBackOfCutIsNetted(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(paths.EnvStateDir, dir)
	file := filepath.Join(t.TempDir(), "big.lock")
	body := makeLockfile(1500)
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	keep := func([]byte) (string, bool) { return cutBackID, true }
	o := Options{Keep: keep, Session: sessA, Balanced: true}

	cut := Compact(allCaps, readCall(file, 0, 0, body), o)
	if !cut.Replaced {
		t.Fatalf("setup: read must be cut: %+v", cut)
	}
	chunk := func(from, to int) string { // numbered lines like the Read tool
		s := ""
		for i := from; i <= to; i++ {
			s += fmt.Sprintf("%6d\t    \"pkg-%04d\": { \"version\": \"1.0.%d\" },\n", i, i, i%10)
		}
		return s
	}
	tests := []struct {
		name      string
		call      hookport.ToolOutput
		session   string
		wantRows  int
		wantBytes func(b int64) bool
	}{
		{"inside the omitted range", readCall(file, 400, 100, chunk(400, 499)), sessA, 1, func(b int64) bool { return b > 0 && b <= int64(len(chunk(400, 499))) }},
		{"head only, no overlap", readCall(file, 1, 50, chunk(1, 50)), sessA, 0, nil},
		{"other session", readCall(file, 400, 100, chunk(400, 499)), "cd" + sessA[2:], 0, nil},
		{"whole-file read, no offset", readCall(file, 0, 0, chunk(400, 499)), sessA, 0, nil},
		{"other file", readCall(file+"x", 400, 100, chunk(400, 499)), sessA, 0, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_ = os.Remove(filepath.Join(dir, execwrap.RetrievalsFileName))
			res := Compact(allCaps, tc.call, Options{Keep: keep, Session: tc.session, Balanced: true})
			if res.Replaced && res.KeptID == "" {
				t.Fatalf("read must stay untouched: %+v", res)
			}
			n, b := retrievedFor(t, dir, cutBackID)
			if n != tc.wantRows || (tc.wantBytes != nil && !tc.wantBytes(b)) {
				t.Fatalf("rows=%d bytes=%d, want rows=%d", n, b, tc.wantRows)
			}
		})
	}
}

func TestCompactRead_ReadBackNetsAtMostTheOmittedBytes(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(paths.EnvStateDir, dir)
	file := filepath.Join(t.TempDir(), "big.lock")
	body := makeLockfile(1500)
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	keep := func([]byte) (string, bool) { return cutBackID, true }
	o := Options{Keep: keep, Session: sessA, Balanced: true}
	cut := Compact(allCaps, readCall(file, 0, 0, body), o)
	omitted := cut.RawBytes - cut.EmittedBytes
	for i := 0; i < 5; i++ { // the whole file back five times
		Compact(allCaps, readCall(file, 1, 1500, body[:ReadThreshold-1]), o)
	}
	if _, b := retrievedFor(t, dir, cutBackID); b <= 0 || b > omitted {
		t.Fatalf("netted %d bytes, cut saved %d: must stay within (0, saved]", b, omitted)
	}
}
