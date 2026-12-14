// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"io"
	"os"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookpayload"
)

// wireTap sees what one run of the shared hook runner writes to the harness:
// it passes every write through to the real stream and keeps the stdout answer
// (in memory, capped) and the stderr byte count, so the runner can measure the
// Downshift-authored text that reaches the model on that harness. The answer
// never leaves the process; only a byte count is logged.
type wireTap struct {
	stdout, stderr io.Writer
	out            bytes.Buffer
	errBytes       int
}

// maxTappedStdout bounds the kept answer. A hook answer echoes at most the
// 1 MiB payload (updatedInput) plus its envelope.
const maxTappedStdout = 2 << 20

// activeWireTap is the tap of the hook run in progress, nil outside one. Hook
// runs are one per process; tests run them one at a time.
var activeWireTap *wireTap

// beginWireTap installs a tap over the current os.Stdout and os.Stderr (read
// now, so a test that swaps them is seen) and returns it with its restore.
func beginWireTap() (*wireTap, func()) {
	prev := activeWireTap
	t := &wireTap{stdout: os.Stdout, stderr: os.Stderr}
	activeWireTap = t
	return t, func() { activeWireTap = prev }
}

type tapStdout struct{ t *wireTap }

func (w tapStdout) Write(p []byte) (int, error) {
	n, err := w.t.stdout.Write(p)
	if w.t.out.Len()+n <= maxTappedStdout {
		w.t.out.Write(p[:n])
	}
	return n, err
}

type tapStderr struct{ t *wireTap }

func (w tapStderr) Write(p []byte) (int, error) {
	n, err := w.t.stderr.Write(p)
	w.t.errBytes += n
	return n, err
}

// wireStdout and wireStderr are where the shared hook runner and its wires
// write: through the active tap during a run, the process streams otherwise.
func wireStdout() io.Writer {
	if activeWireTap == nil {
		return os.Stdout
	}
	return tapStdout{activeWireTap}
}

func wireStderr() io.Writer {
	if activeWireTap == nil {
		return os.Stderr
	}
	return tapStderr{activeWireTap}
}

// modelBytes is how many bytes of what the run wrote reach the model of
// harness, by its declared HookContextCaps: the named fields of the stdout
// answer, plus all of stderr when the hook blocked (exit code 2). A harness
// with no declared channel counts 0.
func (t *wireTap) modelBytes(harness string, exitCode int) int {
	caps := hookContextCaps(harness)
	n := hookpayload.ModelFieldBytes(t.out.Bytes(), caps.HookModelFields)
	if exitCode == 2 && caps.HookStderrOnBlock {
		n += t.errBytes
	}
	return n
}

// hookContextCaps is the declared context channels of harness, zero when the
// harness is not in core.AllHarnessCaps.
func hookContextCaps(harness string) core.HookContextCaps {
	for _, n := range core.AllHarnessCaps() {
		if n.Harness == harness {
			return n.Caps.HookContextCaps
		}
	}
	return core.HookContextCaps{}
}
