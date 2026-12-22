// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func TestNoArgSubcommandsRejectExtraArgs(t *testing.T) {
	t.Run("models", func(t *testing.T) {
		for _, sub := range []string{"list", "check", "pull"} {
			if rc := runModels(cmdCat, []string{sub, "extra"}); rc != 2 {
				t.Errorf("models %s extra: rc = %d, want 2", sub, rc)
			}
		}
	})

	t.Run("context", func(t *testing.T) {
		for _, sub := range []string{"status", "providers", "doctor", "metrics", "benchmark"} {
			var out, errOut bytes.Buffer
			if rc := runContext([]string{sub, "extra"}, &out, &errOut); rc != 2 {
				t.Errorf("context %s extra: rc = %d, want 2 (stderr=%q)", sub, rc, errOut.String())
			}
		}
	})

	t.Run("learning", func(t *testing.T) {
		for _, sub := range []string{"suggestions", "suggest", "stats", "export", "clear"} {
			var out, errOut bytes.Buffer
			if rc := runLearning([]string{sub, "extra"}, &out, &errOut); rc != 2 {
				t.Errorf("learning %s extra: rc = %d, want 2 (stderr=%q)", sub, rc, errOut.String())
			}
		}
	})

	t.Run("learning clear typo does not delete store", func(t *testing.T) {
		stateDir := t.TempDir()
		t.Setenv(paths.EnvStateDir, stateDir)
		storePath := filepath.Join(stateDir, "compressor_learning.json")
		const want = `{"signatures":{"go test":{"count":1}}}`
		if err := os.WriteFile(storePath, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		if rc := runLearning([]string{"clear", "typo"}, &out, &errOut); rc != 2 {
			t.Fatalf("learning clear typo: rc = %d, want 2", rc)
		}
		got, err := os.ReadFile(storePath)
		if err != nil {
			t.Fatalf("store missing after rejected clear: %v", err)
		}
		if string(got) != want {
			t.Fatalf("store modified after rejected clear: got %q, want %q", string(got), want)
		}
	})
}
