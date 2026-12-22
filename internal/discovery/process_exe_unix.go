// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package discovery

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// processExe is the executable path of a running process, or "". Linux has it
// in /proc; elsewhere ps prints it.
func processExe(pid string) string {
	if n, err := strconv.Atoi(pid); err != nil || n <= 1 {
		return ""
	}
	if p, err := os.Readlink("/proc/" + pid + "/exe"); err == nil {
		return p
	}
	out, err := exec.Command("ps", "-o", "comm=", "-p", pid).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
