// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func stubAgyQuota(t *testing.T) {
	t.Helper()
	origResolve, origRun := agyQuotaResolveBin, agyQuotaRunCLI
	t.Cleanup(func() { agyQuotaResolveBin, agyQuotaRunCLI = origResolve, origRun })
}

func TestCollectAntigravity_Success(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	stubAgyQuota(t)
	const fakeBin = "/opt/agy/bin/agy"
	agyQuotaResolveBin = func() (string, error) { return fakeBin, nil }
	var gotBin string
	var gotArgs []string
	agyQuotaRunCLI = func(_ context.Context, bin string, args ...string) ([]byte, error) {
		gotBin, gotArgs = bin, args
		return []byte(`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Gemini","buckets":[{"id":"gemini-5h","remaining_fraction":0.7,"reset_time":"2026-12-21T01:00:00Z"}]},{"name":"Mystery","buckets":[{"id":"m-5h","remaining_fraction":1.0}]}]}}}`), nil
	}
	snap, err := CollectAntigravity(context.Background(), 5*time.Minute)
	if err != nil {
		t.Fatalf("CollectAntigravity failed: %v", err)
	}
	if gotBin != fakeBin {
		t.Fatalf("bin = %q, want %q", gotBin, fakeBin)
	}
	if want := []string{"-p", "/usage", "--output-format", "json"}; !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("args = %v, want %v", gotArgs, want)
	}
	if snap.Harness != "antigravity" || snap.Source != "antigravity-usage" || len(snap.Windows) != 1 {
		t.Fatalf("snap = %+v", snap)
	}
}

func TestCollectAntigravity_Errors(t *testing.T) {
	stubAgyQuota(t)
	agyQuotaResolveBin = func() (string, error) { return "", errors.New("not installed") }
	agyQuotaRunCLI = func(context.Context, string, ...string) ([]byte, error) {
		t.Fatal("ran agy without a resolved binary")
		return nil, nil
	}
	if _, err := CollectAntigravity(context.Background(), 5*time.Minute); err == nil {
		t.Fatal("expected error when agy is not resolved")
	}
	agyQuotaResolveBin = func() (string, error) { return "/opt/agy/bin/agy", nil }
	agyQuotaRunCLI = func(context.Context, string, ...string) ([]byte, error) { return nil, errors.New("exit 1") }
	if _, err := CollectAntigravity(context.Background(), 5*time.Minute); err == nil {
		t.Fatal("expected error when CLI fails")
	}
}

func writeFakeAgy(t *testing.T, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake executables are shell scripts")
	}
	bin := filepath.Join(t.TempDir(), "agy")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin
}

// TestAgyQuotaSpawnDropsProviderKeys: the quota spawner used to inherit the
// whole environment, handing every provider API key to agy.
func TestAgyQuotaSpawnDropsProviderKeys(t *testing.T) {
	bin := writeFakeAgy(t, "env\n")
	t.Setenv("ANTHROPIC_API_KEY", "sk-test-anthropic")
	t.Setenv("OPENAI_API_KEY", "sk-test-openai")
	out, err := agyQuotaRunCLI(context.Background(), bin)
	if err != nil {
		t.Fatal(err)
	}
	// Report variable names only: the child's environment may hold real secrets.
	hasPath := false
	for _, line := range strings.Split(string(out), "\n") {
		name, _, _ := strings.Cut(line, "=")
		if name == "ANTHROPIC_API_KEY" || name == "OPENAI_API_KEY" {
			t.Errorf("provider API key %s reached agy", name)
		}
		hasPath = hasPath || name == "PATH"
	}
	if !hasPath {
		t.Error("allowlisted PATH missing from agy env")
	}
}

// TestAgyQuotaSpawnBoundedByWaitDelay: a grandchild that keeps stdout open
// must not block the collector. Without cmd.WaitDelay this waited for the
// grandchild (15 s) instead of returning shortly after agy exited.
func TestAgyQuotaSpawnBoundedByWaitDelay(t *testing.T) {
	bin := writeFakeAgy(t, "sleep 15 &\necho '{}'\n")
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, _ = agyQuotaRunCLI(ctx, bin)
	if d := time.Since(start); d > 8*time.Second {
		t.Fatalf("agy spawn returned after %s; a stdout-holding grandchild blocked it", d)
	}
}
