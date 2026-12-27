// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

// orphanGrace is how long the output may stay silent, once the program has
// exited, before Run stops waiting for a background process that inherited it.
// Tests shorten it.
var orphanGrace = 5 * time.Second

// childPipes copies the program's streams into the gate. os/exec would do the
// copying itself, but its Wait returns only when every holder of the pipe is
// gone, so a daemon the program left behind held the wrapper for as long as it
// lived; its WaitDelay is a fixed cut that would also drop output a slow
// reader (a pager) has not taken yet.
type childPipes struct {
	streams []*childStream
	writers []*os.File
	start   time.Time
	done    chan struct{}        // closed once every stream reached its end
	left    bool                 // wait gave up on a silent background process
	drain   func(*os.File) error // Options.Drain
	drained bool                 // every stream left open has a reader that outlives this process
}

type childStream struct {
	r *os.File
	w io.Writer
	// reading is when the current Read began, in ns since childPipes.start; 0
	// while the bytes read are being written, or after the end.
	reading atomic.Int64
	ended   atomic.Bool
}

// add returns the file the program writes to instead of w. When no pipe can be
// made it returns w, and os/exec copies as before.
func (c *childPipes) add(w io.Writer) io.Writer {
	pr, pw, err := os.Pipe()
	if err != nil {
		return w
	}
	c.streams = append(c.streams, &childStream{r: pr, w: w})
	c.writers = append(c.writers, pw)
	return pw
}

// run closes the program's ends of the pipes, which it holds by now (or never
// will, when it did not start), and copies until each stream ends.
func (c *childPipes) run() {
	for _, w := range c.writers {
		_ = w.Close()
	}
	c.start, c.done = time.Now(), make(chan struct{})
	var wg sync.WaitGroup
	for _, s := range c.streams {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.copy(c.start)
		}()
	}
	go func() {
		wg.Wait()
		close(c.done)
	}()
}

func (s *childStream) copy(start time.Time) {
	defer s.r.Close()
	defer s.ended.Store(true)
	buf := make([]byte, 32*1024)
	for {
		s.reading.Store(max(1, int64(time.Since(start))))
		n, err := s.r.Read(buf)
		s.reading.Store(0)
		if n > 0 {
			_, _ = s.w.Write(buf[:n]) // the gate never fails a write
		}
		if err != nil {
			return
		}
	}
}

// wait returns the program's own Wait result once its output has ended, or
// once every stream still open has been silent for orphanGrace.
func (c *childPipes) wait(cmd *exec.Cmd) error {
	err := cmd.Wait()
	exited := int64(time.Since(c.start))
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-c.done:
			return err
		case <-tick.C:
		}
		if c.silentSince(exited) {
			break
		}
	}
	c.left, c.drained = true, c.drain != nil
	for _, s := range c.streams {
		// Hand the pipe over before closing it: with no reader left, the
		// background process would be killed by its next write.
		if c.drained && !s.ended.Load() && c.drain(s.r) != nil && !s.ended.Load() {
			c.drained = false
		}
		go s.r.Close() // may block on Windows while a Read is pending
	}
	select {
	case <-c.done:
	case <-time.After(timeoutGrace):
	}
	return err
}

// silentSince reports whether a stream is still open and every open one has been waiting for bytes for
// orphanGrace, counted from the program's exit at the earliest.
func (c *childPipes) silentSince(exited int64) bool {
	now, open := int64(time.Since(c.start)), false
	for _, s := range c.streams {
		if s.ended.Load() {
			continue
		}
		open = true
		since := s.reading.Load()
		if since == 0 || now-max(since, exited) < int64(orphanGrace) {
			return false
		}
	}
	return open
}

// leftNote tells the reader that the output ended before its writer did.
func (c *childPipes) leftNote(program string) string {
	then := "it may stop at its next write"
	if c.drained {
		then = "it keeps running, and what it prints from now on is dropped"
	}
	return fmt.Sprintf("downshift compact: %s: a background process still holds the output; stopped reading after %s of silence; %s\n", program, orphanGrace, then)
}
