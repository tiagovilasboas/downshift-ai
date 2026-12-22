// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package capsule

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

var now = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

// fixture writes ev to an exec log and a stored file for each kept id, and
// returns the Source over them.
func fixture(t *testing.T, evs []execwrap.Event, extra string) Source {
	t.Helper()
	dir := t.TempDir()
	src := Source{EventsPath: filepath.Join(dir, "exec-events.jsonl"), CCRDir: filepath.Join(dir, "ccr"), TTL: 24 * time.Hour}
	if err := os.MkdirAll(src.CCRDir, 0o700); err != nil {
		t.Fatal(err)
	}
	var log strings.Builder
	for _, ev := range evs {
		b, err := json.Marshal(ev)
		if err != nil {
			t.Fatal(err)
		}
		log.Write(b)
		log.WriteByte('\n')
		for _, id := range append([]string{ev.Kept}, ev.KeptIDs...) {
			if id != "" {
				if err := os.WriteFile(filepath.Join(src.CCRDir, id+".txt"), []byte(strings.Repeat("x", 2048)), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	log.WriteString(extra)
	if err := os.WriteFile(src.EventsPath, []byte(log.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return src
}

func run(session, kept string, ago time.Duration) execwrap.Event {
	return execwrap.Event{TS: now.Add(-ago).Format(time.RFC3339), Family: "go-test", ExitClass: execwrap.ExitClassNonZero,
		Compacted: true, Session: session, Kept: kept}
}

func id(n int) string { return fmt.Sprintf("%012x", n) }

// One session's stored outputs, newest first; another session's are left out.
func TestBuildListsOnlyTheSessionNewestFirst(t *testing.T) {
	src := fixture(t, []execwrap.Event{run("s1", id(1), 3*time.Hour), run("s2", id(2), 2*time.Hour), run("s1", id(3), time.Minute)}, "")
	got := Build(src, "s1", now)
	if len(got) != 2 || got[0].ID != id(3) || got[1].ID != id(1) {
		t.Fatalf("got %+v", got)
	}
	if got[0].Program != "go-test" || got[0].Bytes != 2048 || got[0].Exit != execwrap.ExitClassNonZero {
		t.Errorf("entry = %+v", got[0])
	}
	text := Render(got, now)
	if strings.Contains(text, id(2)) || !strings.Contains(text, "downshift retrieve <id>") || !strings.Contains(text, "2.0KB") {
		t.Errorf("render:\n%s", text)
	}
	if strings.Index(text, id(3)) > strings.Index(text, id(1)) {
		t.Errorf("not newest first:\n%s", text)
	}
}

// The list stops at MaxEntries and the text at MaxBytes; a repeated id is
// listed once.
func TestBuildRespectsTheCaps(t *testing.T) {
	var evs []execwrap.Event
	for i := 0; i < 25; i++ {
		evs = append(evs, run("s1", id(i), time.Duration(30-i)*time.Minute))
	}
	evs = append(evs, run("s1", id(24), 0))
	got := Build(fixture(t, evs, ""), "s1", now)
	if len(got) != MaxEntries || got[0].ID != id(24) || got[1].ID != id(23) {
		t.Fatalf("got %d entries: %+v", len(got), got)
	}
	if text := Render(got, now); len(text) > MaxBytes {
		t.Errorf("capsule is %d bytes, cap %d", len(text), MaxBytes)
	}
}

// The header and the footer count toward MaxBytes, whatever the line length.
func TestRenderCountsHeaderAndFooterTowardMaxBytes(t *testing.T) {
	for n := 1; n <= 32; n++ {
		entries := make([]Entry, 100)
		for i := range entries {
			entries[i] = Entry{ID: id(i), Program: strings.Repeat("p", n), At: now}
		}
		for _, render := range []func([]Entry, time.Time) string{Render, RenderGuessed} {
			text := render(entries, now)
			if len(text) > MaxBytes || !strings.HasSuffix(text, footer) {
				t.Fatalf("program of %d bytes: capsule of %d bytes, cap %d", n, len(text), MaxBytes)
			}
		}
	}
}

// The capsule shows the family or program code, never the arguments, even
// when a corrupt row carries free text in those fields.
func TestRenderShowsNoArguments(t *testing.T) {
	bad := run("s1", id(1), time.Minute)
	bad.Family, bad.Program = "", "grep -r secret /home/me"
	good := run("s1", id(2), 0)
	good.Family, good.Program = "other", "python3"
	text := Render(Build(fixture(t, []execwrap.Event{bad, good}, ""), "s1", now), now)
	if strings.Contains(text, "secret") || strings.Contains(text, "/home") || !strings.Contains(text, id(2)+" python3") || !strings.Contains(text, id(1)+" other") {
		t.Errorf("render:\n%s", text)
	}
}

// No session, no stored file, an expired file or a run that kept nothing:
// no capsule.
func TestEmptyGivesNoCapsule(t *testing.T) {
	gone := run("s1", id(9), time.Minute)
	src := fixture(t, []execwrap.Event{run("s1", "", time.Minute), run("s1", id(5), 30*time.Hour)}, "")
	if err := os.Chtimes(filepath.Join(src.CCRDir, id(5)+".txt"), now.Add(-30*time.Hour), now.Add(-30*time.Hour)); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(gone)
	appendTo(t, src.EventsPath, string(b)+"\n")
	for name, s := range map[string]string{"no session": "", "nothing kept": "s1", "unknown": "s9"} {
		if got := Render(Build(src, s, now), now); got != "" {
			t.Errorf("%s: capsule %q", name, got)
		}
	}
}

// Corrupt and missing logs fail open: bad lines are skipped, a missing file
// gives nothing, and a truncated last line does not stop the read.
func TestCorruptLogFailsOpen(t *testing.T) {
	src := fixture(t, []execwrap.Event{run("s1", id(1), time.Minute)}, "{not json\n\x00\x01garbage\n{\"session\":\"s1\",\"kept\":")
	if got := Build(src, "s1", now); len(got) != 1 || got[0].ID != id(1) {
		t.Fatalf("got %+v", got)
	}
	if got := Build(Source{EventsPath: filepath.Join(t.TempDir(), "none")}, "s1", now); got != nil {
		t.Fatalf("missing log: %+v", got)
	}
	if got := Build(Source{EventsPath: src.CCRDir, CCRDir: src.CCRDir}, "s1", now); got != nil {
		t.Fatalf("directory as log: %+v", got)
	}
}

// When the current log is short, the newest rotated generation is read too.
func TestBuildReadsTheRotatedLog(t *testing.T) {
	src := fixture(t, []execwrap.Event{run("s1", id(1), time.Hour)}, "")
	if err := os.Rename(src.EventsPath, src.EventsPath+".1"); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(run("s1", id(2), time.Minute))
	appendTo(t, src.EventsPath, string(b)+"\n")
	if err := os.WriteFile(filepath.Join(src.CCRDir, id(2)+".txt"), []byte("y"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Build(src, "s1", now); len(got) != 2 || got[0].ID != id(2) || got[1].ID != id(1) {
		t.Fatalf("got %+v", got)
	}
	if LatestSession(src, now) != "s1" {
		t.Errorf("latest session = %q", LatestSession(src, now))
	}
}

func TestLatestSessionSkipsExpiredAndChecksKeptIDs(t *testing.T) {
	liveViaKeptIDs := run("s-kept-ids", "", 2*time.Hour)
	liveViaKeptIDs.KeptIDs = []string{id(2)}
	expired := run("s-expired", id(3), time.Minute)
	missing := run("s-missing", id(4), 0)
	src := fixture(t, []execwrap.Event{liveViaKeptIDs, expired, missing}, "")
	if err := os.Chtimes(filepath.Join(src.CCRDir, id(3)+".txt"), now.Add(-30*time.Hour), now.Add(-30*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(src.CCRDir, id(4)+".txt")); err != nil {
		t.Fatal(err)
	}
	if got := LatestSession(src, now); got != "s-kept-ids" {
		t.Fatalf("LatestSession = %q, want s-kept-ids", got)
	}
}

func appendTo(t *testing.T, path, s string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(s); err != nil {
		t.Fatal(err)
	}
}
