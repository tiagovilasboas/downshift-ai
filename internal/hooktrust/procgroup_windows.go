// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package hooktrust

import (
	"os/exec"
	"strconv"
)

func ownProcessGroup(*exec.Cmd) {}

// killGroup ends the process tree: codex.cmd runs under cmd.exe and starts node,
// so killing the direct child alone would leave the server running.
func killGroup(cmd *exec.Cmd) {
	if exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() != nil {
		_ = cmd.Process.Kill()
	}
}
