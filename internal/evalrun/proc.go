// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"context"
	"errors"
	"os/exec"
	"time"
)

// step is the outcome of one external command: its exit code (-1 when it did
// not start or was killed), whether the deadline or a cancel killed it, and a
// start error.
type step struct {
	Exit      int
	TimedOut  bool
	Cancelled bool
	Err       error
}

// runStep runs argv directly (no shell) in dir with its output discarded, in
// its own process group, and kills the whole group when timeout or ctx ends.
func runStep(ctx context.Context, dir string, env, argv []string, timeout time.Duration) step {
	if ctx.Err() != nil {
		return step{Exit: -1, Cancelled: true}
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = env
	ownProcessGroup(cmd)
	// On every return, what the command left running in its group (a watcher, a
	// dev server) is stopped, so it cannot keep writing while the check runs or
	// hold the checkout open.
	defer releaseProcess(cmd)
	if err := cmd.Start(); err != nil {
		return step{Exit: -1, Err: err}
	}
	if err := adoptProcess(cmd); err != nil {
		_ = cmd.Wait()
		return step{Exit: -1, Err: err}
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-done:
		return exitOf(err)
	case <-timer.C:
		_ = killGroup(cmd)
		<-done
		return step{Exit: -1, TimedOut: true}
	case <-ctx.Done():
		_ = killGroup(cmd)
		<-done
		return step{Exit: -1, Cancelled: true}
	}
}

func exitOf(err error) step {
	if err == nil {
		return step{}
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return step{Exit: ee.ExitCode()}
	}
	return step{Exit: -1, Err: err}
}
