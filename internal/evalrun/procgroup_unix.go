// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package evalrun

import (
	"errors"
	"os/exec"
	"syscall"
)

// ownProcessGroup puts the command in its own process group, so a timeout
// reaches everything the agent spawned.
func ownProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// adoptProcess and releaseProcess are no-ops: a process group needs no handle.
func adoptProcess(*exec.Cmd)   {}
func releaseProcess(*exec.Cmd) {}

// killGroup kills the whole process group, falling back to the process alone.
func killGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if err == nil || errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return cmd.Process.Kill()
}
