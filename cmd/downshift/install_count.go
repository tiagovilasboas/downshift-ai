// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/installcount"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

const sendInstallCountFlag = "--send-install-count"

// installCountSpawn is a variable so a test sees the send without a network.
var installCountSpawn = spawnInstallCount

// maybeCountInstall starts the detached daily send of an install that accepted
// the count in setup. On every other call it costs one small read. Fail-open.
func maybeCountInstall() {
	defer func() { _ = recover() }()
	if !installcount.Allowed(os.Getenv) {
		return
	}
	if dir, err := paths.StateDir(); err == nil && installcount.Claim(dir, time.Now()) {
		_ = installCountSpawn()
	}
}

func spawnInstallCount() error {
	if flag.Lookup("test.v") != nil {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "doctor", sendInstallCountFlag)
	detachProcess(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func sendInstallCount() {
	if dir, err := paths.StateDir(); err == nil && installcount.Allowed(os.Getenv) {
		_ = installcount.Send(http.DefaultClient, installcount.URL, dir)
	}
}
