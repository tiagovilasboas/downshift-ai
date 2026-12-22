// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package evalrun

import (
	"context"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// A step starts suspended, so a step that returns its own exit code was
// resumed, and its job is released.
func TestStepRunsInAJob(t *testing.T) {
	dir := t.TempDir()
	s := runStep(context.Background(), dir, processEnv(dir, dir), []string{"cmd", "/c", "exit 3"}, 30*time.Second)
	if s.Exit != 3 || s.TimedOut || s.Err != nil {
		t.Fatalf("step = %+v, want exit 3", s)
	}
	jobs.Range(func(any, any) bool { t.Error("job not released"); return false })
}

// Releasing a command ends its tree through the job, with no pid involved.
func TestReleaseEndsTheTree(t *testing.T) {
	cmd := exec.Command("ping", "-n", "60", "127.0.0.1")
	ownProcessGroup(cmd)
	if err := cmd.Start(); err != nil {
		releaseProcess(cmd)
		t.Fatal(err)
	}
	h, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(cmd.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CloseHandle(h)
	if err := adoptProcess(cmd); err != nil {
		t.Error(err)
	}
	releaseProcess(cmd)
	if ev, _ := syscall.WaitForSingleObject(h, 10_000); ev != syscall.WAIT_OBJECT_0 {
		_ = cmd.Process.Kill()
		t.Error("the command outlived its job")
	}
	_ = cmd.Wait()
}
