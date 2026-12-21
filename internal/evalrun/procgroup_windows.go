// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package evalrun

import (
	"os/exec"
	"strconv"
)

// ownProcessGroup, adoptProcess and releaseProcess are no-ops on Windows: the
// tree is reached at kill time with taskkill /T.
func ownProcessGroup(*exec.Cmd) {}
func adoptProcess(*exec.Cmd)    {}
func releaseProcess(*exec.Cmd)  {}

// killGroup kills the process tree, falling back to the process alone.
func killGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
	if kill.Run() == nil {
		return nil
	}
	return cmd.Process.Kill()
}
