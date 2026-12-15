// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func compressWithStdin(t *testing.T, in string, args ...string) (stdout, stderr string, rc int) {
	t.Helper()
	prev := os.Stdin
	r, w, _ := os.Pipe()
	os.Stdin = r
	go func() { _, _ = w.Write([]byte(in)); _ = w.Close() }()
	var out, errOut bytes.Buffer
	rc = runContextCompress(args, &out, &errOut)
	os.Stdin = prev
	return out.String(), errOut.String(), rc
}

// passingGoTest is a clean `go test -cover ./...` transcript the safe mode folds.
func passingGoTest() string {
	var b strings.Builder
	b.WriteString("\texample.com/many\t\tcoverage: 0.0% of statements\n")
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&b, "ok  \texample.com/many/p%d\t0.320s\tcoverage: 100.0%% of statements\n", i)
	}
	return b.String()
}

func TestContextCompress_AppliedWritesADirectRow(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	in := passingGoTest()
	out, errOut, rc := compressWithStdin(t, in, "safe", "--exit", "0")
	if rc != 0 || len(out) >= len(in) {
		t.Fatalf("rc=%d out=%d in=%d stderr=%s", rc, len(out), len(in), errOut)
	}
	path, _ := execwrap.EventsPath()
	evs, err := execwrap.ReadEvents(path)
	if err != nil || len(evs) != 1 {
		t.Fatalf("rows = %d, err = %v, want 1", len(evs), err)
	}
	ev := evs[0]
	if ev.Entry != execwrap.EntryContextCompress || !ev.Compacted || ev.Session != "" ||
		ev.RawBytes != int64(len(in)) || ev.EmittedBytes != int64(len(out)) {
		t.Fatalf("row = %+v", ev)
	}
	if errOut == "" || ev.AddedBytes != int64(len(errOut)) {
		t.Errorf("added %d, want %d bytes of stderr", ev.AddedBytes, len(errOut))
	}
	n := accounting.Compute(nil, evs, accounting.Scope{Kind: accounting.ScopeAll})
	if n.Compactor.Commands != 1 || n.Direct.Commands != 1 || n.Direct.SavedBytes != int64(len(in)-len(out)-len(errOut)) {
		t.Fatalf("headline = %+v, direct = %+v", n.Compactor, n.Direct)
	}
}

func TestContextCompress_NotAppliedWritesNoRow(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	cases := map[string][]string{
		"observe":      {"observe", "--exit", "0"},
		"failed run":   {"safe", "--exit", "1"},
		"no exit code": {"safe"},
		"off":          {"off"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, rc := compressWithStdin(t, passingGoTest(), args...); rc != 0 {
				t.Fatalf("rc = %d", rc)
			}
			path, _ := execwrap.EventsPath()
			if evs, _ := execwrap.ReadEvents(path); len(evs) != 0 {
				t.Fatalf("rows = %+v, want none", evs)
			}
		})
	}
}
