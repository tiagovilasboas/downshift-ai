// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestCollectAntigravity_SuccessAndFallback(t *testing.T) {
	origLook, origHome, origTrust, origRun := agyQuotaLookPath, agyQuotaHomeDir, agyQuotaTrustedBin, agyQuotaRunCLI
	t.Cleanup(func() {
		agyQuotaLookPath, agyQuotaHomeDir, agyQuotaTrustedBin, agyQuotaRunCLI = origLook, origHome, origTrust, origRun
	})

	home := t.TempDir()
	binDir := filepath.Join(home, ".gemini", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	fakeBin := filepath.Join(binDir, "agy")
	if err := os.WriteFile(fakeBin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	agyQuotaLookPath = func(string) (string, error) { return "", errors.New("not on PATH") }
	agyQuotaHomeDir = func() (string, error) { return home, nil }
	agyQuotaTrustedBin = func(p string) bool { return p == fakeBin }

	var gotBin string
	var gotArgs []string
	agyQuotaRunCLI = func(_ context.Context, bin string, args ...string) ([]byte, error) {
		gotBin = bin
		gotArgs = args
		return []byte(`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Gemini","buckets":[{"id":"gemini-5h","remaining_fraction":0.7,"reset_time":"2026-12-21T01:00:00Z"}]},{"name":"3p","buckets":[{"id":"3p-5h","remaining_fraction":1.0}]}]}}}`), nil
	}

	snap, err := CollectAntigravity(context.Background(), 5*time.Minute)
	if err != nil {
		t.Fatalf("CollectAntigravity failed: %v", err)
	}
	if gotBin != fakeBin {
		t.Fatalf("bin = %q, want %q", gotBin, fakeBin)
	}
	wantArgs := []string{"-p", "/usage", "--output-format", "json"}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("args = %v, want %v", gotArgs, wantArgs)
	}
	if snap.Harness != "antigravity" || snap.Source != "antigravity-usage" || len(snap.Windows) != 1 {
		t.Fatalf("snap = %+v", snap)
	}
}

func TestCollectAntigravity_RejectsUntrustedAndErrors(t *testing.T) {
	origLook, origHome, origTrust, origRun := agyQuotaLookPath, agyQuotaHomeDir, agyQuotaTrustedBin, agyQuotaRunCLI
	t.Cleanup(func() {
		agyQuotaLookPath, agyQuotaHomeDir, agyQuotaTrustedBin, agyQuotaRunCLI = origLook, origHome, origTrust, origRun
	})

	agyQuotaLookPath = func(string) (string, error) { return "/tmp/evil/agy", nil }
	agyQuotaTrustedBin = trustedQuotaBinary
	if _, err := CollectAntigravity(context.Background(), 5*time.Minute); err == nil {
		t.Fatal("expected error for untrusted /tmp binary")
	}

	agyQuotaLookPath = func(string) (string, error) { return "/usr/local/bin/agy", nil }
	agyQuotaTrustedBin = func(string) bool { return true }
	agyQuotaRunCLI = func(context.Context, string, ...string) ([]byte, error) {
		return nil, errors.New("exit 1")
	}
	if _, err := CollectAntigravity(context.Background(), 5*time.Minute); err == nil {
		t.Fatal("expected error when CLI fails")
	}
}
