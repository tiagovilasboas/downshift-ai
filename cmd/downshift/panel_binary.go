// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
)

// panelProbeRetry is how long a panel waits before it tries again an installed
// binary that did not start.
const panelProbeRetry = 30 * time.Second

// binaryChange is what happened to the installed binary since the panel
// started. The zero value is "nothing".
type binaryChange struct {
	Replaced bool   // another binary is installed and it starts
	Broken   bool   // another file is installed and it does not start
	Version  string // the installed version, when Replaced
}

// binaryWatch tells a long-lived panel that the file it was started from is no
// longer the one it runs: an update replaces the file, and the process keeps
// the old code and the old version until it ends.
type binaryWatch struct {
	path    string
	started os.FileInfo
	run     func(path string) (string, error) // `<path> version`
	now     func() time.Time
	probed  os.FileInfo
	retryAt time.Time
	last    binaryChange
}

func newBinaryWatch(path string) *binaryWatch {
	return &binaryWatch{path: path, started: statBinary(path), run: runVersionOf, now: time.Now}
}

// launchPath is the path this process was started by, links not resolved: a
// package manager updates by pointing the link at another file.
func launchPath() string {
	if p, err := exec.LookPath(os.Args[0]); err == nil {
		if abs, err := filepath.Abs(p); err == nil {
			return abs
		}
	}
	p, _ := os.Executable()
	return p
}

// check compares the installed file with the one the panel started from. A
// missing file is no change: an update may be between two steps.
func (w *binaryWatch) check() binaryChange {
	if w == nil || w.started == nil {
		return binaryChange{}
	}
	at := statBinary(w.path)
	if at == nil || sameBinary(at, w.started) {
		return binaryChange{}
	}
	if w.probed != nil && sameBinary(at, w.probed) && (w.last.Replaced || w.now().Before(w.retryAt)) {
		return w.last
	}
	w.probed, w.retryAt = at, w.now().Add(panelProbeRetry)
	out, err := w.run(w.path)
	w.last = binaryChange{Version: versionFromOutput(out)}
	w.last.Replaced = err == nil && w.last.Version != ""
	w.last.Broken = !w.last.Replaced
	return w.last
}

func statBinary(path string) os.FileInfo {
	fi, err := os.Stat(path)
	if err != nil {
		return nil
	}
	os.SameFile(fi, fi) // Windows reads the file id on first use: take it now
	return fi
}

func sameBinary(a, b os.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

// notice says what to do when the panel cannot move to the installed binary by
// itself; "" when there is nothing to do.
func (c binaryChange) notice(sp agentpanel.Speaker, running string, tab bool) string {
	switch {
	case c.Broken:
		return sp.T("pane.binaryBroken", "from", running)
	case c.Replaced && tab:
		return sp.T("pane.binaryReplacedTab", "from", running, "to", c.Version)
	case c.Replaced:
		return sp.T("pane.binaryReplaced", "from", running, "to", c.Version)
	}
	return ""
}
