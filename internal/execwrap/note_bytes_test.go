// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"errors"
	"os/exec"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// The text Downshift writes beside a run reaches the model as tool output, so
// it is counted: Result.NoteBytes is exactly what was written, and the row
// carries it as AddedBytes.
func TestNoteBytesAreWhatWasWritten(t *testing.T) {
	var stderr bytes.Buffer
	res := Run([]string{"rm", "-rf", "/tmp/x"}, Options{Stdout: &bytes.Buffer{}, Stderr: &stderr})
	if res.NoteBytes == 0 || res.NoteBytes != int64(stderr.Len()) {
		t.Fatalf("refusal note %d B, wrote %d B", res.NoteBytes, stderr.Len())
	}
	if ev := EventFrom(res, time.Now()); ev.AddedBytes != res.NoteBytes || !ev.NotARun() {
		t.Fatalf("refused row %+v", ev)
	}
	for _, err := range []error{exec.ErrNotFound, errors.New("permission denied")} {
		stderr.Reset()
		if r := startFailure("go", err, &stderr, FamilyGoTest); r.NoteBytes != int64(stderr.Len()) || r.NoteBytes == 0 {
			t.Errorf("start failure %v: note %d B, wrote %d B", err, r.NoteBytes, stderr.Len())
		}
	}
	stderr.Reset()
	if r := Run(nil, Options{Stderr: &stderr}); r.NoteBytes != int64(stderr.Len()) {
		t.Errorf("usage note %d B, wrote %d B", r.NoteBytes, stderr.Len())
	}
}

// The anti-loop warning returns its byte count, 0 when nothing is printed.
func TestAntiLoopReturnsBytesWritten(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	var errb bytes.Buffer
	now := time.Now()
	for i := 1; i <= antiLoopThreshold; i++ {
		n := checkAntiLoopAt(&errb, "0123456789abcdef", 1, "deadbeef0001", now)
		if i < antiLoopThreshold && n != 0 {
			t.Fatalf("failure %d: %d B before the threshold", i, n)
		}
		if i == antiLoopThreshold && (n == 0 || n != errb.Len()) {
			t.Fatalf("warning %d B, wrote %d B", n, errb.Len())
		}
	}
}

// A refused row's note is netted once as added context and stays out of the
// run counts; a run's note is netted once too.
func TestNoteBytesNettedOnce(t *testing.T) {
	evs := []Event{
		{Family: "other", ExitClass: ExitClassRefused, Passthrough: PassthroughRefused, AddedBytes: 250},
		{Family: FamilyGoTest, ExitClass: ExitClassNonZero, RawBytes: 1000, EmittedBytes: 1000, AddedBytes: 40, Passthrough: PassthroughNonZeroExit},
		{Family: FamilyGoTest, ExitClass: ExitClassZero, RawBytes: 1000, EmittedBytes: 100, Compacted: true},
	}
	s := SummarizeEvents(evs)
	if s.Commands != 2 || s.Refused != 1 || s.RawBytes != 2000 {
		t.Fatalf("commands %d refused %d raw %d", s.Commands, s.Refused, s.RawBytes)
	}
	if s.AddedBytes != 290 || s.AddedByKind[EntryAddedCompactorNote] != 290 || s.SavedBytes != 900-290 {
		t.Fatalf("added %d by kind %v saved %d", s.AddedBytes, s.AddedByKind, s.SavedBytes)
	}
	if got := s.SavedBytes + (s.RetrievedBytes - s.RetrievedPastCapBytes) + s.AddedBytes + s.NotHonoredBytes + s.UnverifiedBytes; got != s.GrossCutBytes {
		t.Fatalf("gross cut identity: %d != %d", got, s.GrossCutBytes)
	}
}
