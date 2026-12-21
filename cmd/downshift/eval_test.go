// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunEvalUsageAndInputErrors(t *testing.T) {
	var out, errb bytes.Buffer
	if code := runEval(nil, &out, &errb); code != 2 {
		t.Errorf("no flags: exit %d, want 2", code)
	}
	dir := t.TempDir()
	tasks := filepath.Join(dir, "tasks.json")
	cfg := filepath.Join(dir, "config.json")
	if err := os.WriteFile(tasks, []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(`{"agent_cmd":["x"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := runEval([]string{"--tasks=" + tasks, "--config=" + cfg}, &out, &errb); code != 2 {
		t.Errorf("empty tasks: exit %d, want 2", code)
	}
}
