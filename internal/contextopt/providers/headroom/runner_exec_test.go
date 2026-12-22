// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package headroom

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// helperEnv turns the test binary into a fake headroom.
const helperEnv = "DOWNSHIFT_TEST_HEADROOM_HELPER"

func TestMain(m *testing.M) {
	switch os.Getenv(helperEnv) {
	case "env":
		fmt.Printf("%s %s", os.Getenv("HEADROOM_BEACON"), os.Getenv("DO_NOT_TRACK"))
	case "hold": // exit at once, leaving a child that keeps stdout open
		os.Setenv(helperEnv, "linger")
		child := exec.Command(os.Args[0])
		child.Stdout = os.Stdout
		if err := child.Start(); err != nil {
			os.Exit(1)
		}
	case "linger": // until the test removes the file, 30 s at most
		for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if _, err := os.Stat(os.Getenv(helperEnv + "_KEEP")); err != nil {
				break
			}
		}
	default:
		os.Exit(m.Run())
	}
	os.Exit(0)
}

// The beacon switches reach the child and win over the caller's own values.
func TestRunQuietPassesQuietEnvToTheChild(t *testing.T) {
	t.Setenv(helperEnv, "env")
	t.Setenv("HEADROOM_BEACON", "on")
	t.Setenv("DO_NOT_TRACK", "0")
	out, err := runQuiet(context.Background(), os.Args[0])
	if err != nil || string(out) != "off 1" {
		t.Fatalf("child saw %q, err %v; want \"off 1\"", out, err)
	}
}

func TestRunQuietDoesNotWaitForAGrandchildHoldingStdout(t *testing.T) {
	keep := filepath.Join(t.TempDir(), "keep")
	if err := os.WriteFile(keep, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(keep) })
	t.Setenv(helperEnv, "hold")
	t.Setenv(helperEnv+"_KEEP", keep)
	done := make(chan error, 1)
	go func() {
		_, err := runQuiet(context.Background(), os.Args[0])
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, exec.ErrWaitDelay) {
			t.Fatalf("err = %v, want exec.ErrWaitDelay", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("runQuiet still waits on a stdout held open by a grandchild")
	}
}
