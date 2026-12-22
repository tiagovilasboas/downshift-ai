// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package discovery

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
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
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/ps", "-o", "comm=", "-p", pid)
	cmd.Env = []string{"LC_ALL=C"}
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
