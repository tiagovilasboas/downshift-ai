// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io"
	"os"
	"os/exec"
)

// drainFlag makes `downshift compact` read its stdin to the end and discard it.
// The wrapper starts itself this way, detached, when a background process
// outlives the command it wrapped (execwrap.Options.Drain).
const drainFlag = "--drain"

func drainInput(r io.Reader) int {
	_, _ = io.Copy(io.Discard, r)
	return 0
}

// startDrain leaves a detached copy of this binary reading r.
func startDrain(r *os.File) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "compact", drainFlag)
	cmd.Stdin = r
	cmd.Dir = os.TempDir() // do not keep the project directory busy
	detachProcess(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
