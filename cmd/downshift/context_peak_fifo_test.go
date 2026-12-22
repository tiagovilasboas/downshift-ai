// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package main

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// A FIFO in place of the state file must not hang the spawn.
func TestContextPeakStateRefusesAFIFO(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DOWNSHIFT_STATE_DIR", dir)
	if err := syscall.Mkfifo(filepath.Join(dir, contextPeakStateFile), 0o600); err != nil {
		t.Skipf("mkfifo: %v", err)
	}
	done := make(chan bool, 1)
	go func() { done <- contextPeakBandIsNew("h/s", 1) }()
	select {
	case isNew := <-done:
		if isNew {
			t.Fatal("a band that cannot be recorded must give no note")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("reading the FIFO blocked the hook")
	}
}
