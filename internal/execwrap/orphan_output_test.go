// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package execwrap

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// A program that exits while a background child still holds its stdout and
// stderr open must not keep the wrapper waiting for that child.
func TestRun_BackgroundChildHoldingOutputDoesNotHang(t *testing.T) {
	defer func(d time.Duration) { orphanGrace = d }(orphanGrace)
	orphanGrace = 300 * time.Millisecond
	for _, code := range []string{"0", "3"} {
		t.Run("exit "+code, func(t *testing.T) {
			fakeBin(t, "git", "echo 'fatal: kept line'\nsleep 30 &\nexit "+code)
			var out, errb bytes.Buffer
			start := time.Now()
			r := Run([]string{"git", "status"}, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true})
			if took := time.Since(start); took > 15*time.Second {
				t.Fatalf("waited %s for the background child", took)
			}
			if want := int(code[0] - '0'); r.ExitCode != want {
				t.Errorf("ExitCode = %d, want %d", r.ExitCode, want)
			}
			if out.String() != "fatal: kept line\n" {
				t.Errorf("stdout = %q", out.String())
			}
			if !strings.Contains(errb.String(), "background process") {
				t.Errorf("stderr does not say the reading stopped: %q", errb.String())
			}
		})
	}
}

// Output a background child prints soon after the program exits still arrives.
func TestRun_BackgroundChildLateOutputIsKept(t *testing.T) {
	fakeBin(t, "git", "(sleep 1; echo 'error: late') &\nexit 1")
	var out, errb bytes.Buffer
	r := Run([]string{"git", "status"}, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true})
	if r.ExitCode != 1 || out.String() != "error: late\n" || errb.Len() != 0 {
		t.Fatalf("code=%d stdout=%q stderr=%q", r.ExitCode, out.String(), errb.String())
	}
}

type slowWriter struct {
	bytes.Buffer
	pause time.Duration
}

func (w *slowWriter) Write(p []byte) (int, error) {
	time.Sleep(w.pause)
	return w.Buffer.Write(p)
}

// A reader slower than the grace (a pager) still gets every byte: only silence
// from the program's side ends the reading.
func TestRun_SlowReaderLosesNothing(t *testing.T) {
	defer func(d time.Duration) { orphanGrace = d }(orphanGrace)
	orphanGrace = 300 * time.Millisecond
	fakeBin(t, "git", "head -c 90000 /dev/zero | tr '\\0' x")
	out := &slowWriter{pause: 500 * time.Millisecond}
	var errb bytes.Buffer
	Run([]string{"git", "status"}, Options{Stdin: strings.NewReader(""), Stdout: out, Stderr: &errb})
	if out.Len() != 90000 || errb.Len() != 0 {
		t.Fatalf("got %d of 90000 bytes, stderr=%q", out.Len(), errb.String())
	}
}

// Streams that all reached their end are not silent: nobody holds them.
func TestChildPipes_EndedStreamsAreNotSilent(t *testing.T) {
	s := &childStream{}
	s.ended.Store(true)
	c := &childPipes{streams: []*childStream{s}, start: time.Now().Add(-time.Hour)}
	if c.silentSince(0) {
		t.Fatal("ended streams reported as held by a background process")
	}
}
