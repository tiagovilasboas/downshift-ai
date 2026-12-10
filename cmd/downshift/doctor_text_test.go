// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

// Paths under home print as ~, and no line is wider than the terminal.
func TestDoctorText_HomeRelativeAndFitsWidth(t *testing.T) {
	rep := &doctorReport{home: "/Users/example", width: 60}
	rep.add(doctorCheck{ID: "state dir", Status: doctorOK,
		Detail: "/Users/example/.downshift/some/very/long/location/that/keeps/going/events.jsonl (env)"})
	rep.add(doctorCheck{ID: "legacy dir", Status: doctorWarn,
		Detail: "/Users/example/.harness-downshift is in use",
		Fix:    "cp -R /Users/example/.harness-downshift /Users/example/.downshift"})
	var b bytes.Buffer
	rep.writeText(&b, false, false)
	out := b.String()
	if !strings.Contains(out, "fix: cp -R /Users/example/.harness-downshift /Users/example/.downshift") {
		t.Fatalf("fix command was changed:\n%s", out)
	}
	if strings.Contains(strings.Split(out, "fix:")[0], "/Users/example") {
		t.Fatalf("absolute home path printed:\n%s", out)
	}
	if !strings.Contains(out, "~/.downshift/") || strings.Contains(out, "…") {
		t.Fatalf("want a home-relative path, not cut:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "fix:") || strings.Contains(line, "events.jsonl") {
			continue // A fix and an over-wide path stay whole; the terminal wraps them.
		}
		if n := utf8.RuneCountInString(line); n > 60 {
			t.Errorf("line is %d columns, terminal is 60: %q", n, line)
		}
	}
}

func TestDoctorText_PreservesUnicodeFix(t *testing.T) {
	fix := "run --path /long/área/" + strings.Repeat("界", 60)
	rep := &doctorReport{width: 40}
	rep.add(doctorCheck{ID: "repair", Status: doctorWarn, Detail: "failed", Fix: fix})
	var b bytes.Buffer
	rep.writeText(&b, false, false)
	if !strings.Contains(b.String(), "fix: "+fix+"\n") {
		t.Fatalf("fix was altered: %s", b.String())
	}
}

func TestDoctorText_NoWidthMeansDefault(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("word ", 40))
	rep := &doctorReport{}
	rep.add(doctorCheck{ID: "catalog", Status: doctorOK, Detail: long})
	var b bytes.Buffer
	rep.writeText(&b, false, false)
	for _, line := range strings.Split(b.String(), "\n") {
		if n := utf8.RuneCountInString(line); n > defaultTextWidth {
			t.Fatalf("line is %d columns, default is %d: %q", n, defaultTextWidth, line)
		}
	}
}

func TestDoctorQuiet_OnlyFailuresAndWarnings(t *testing.T) {
	rep := &doctorReport{}
	rep.add(doctorCheck{ID: "version", Status: doctorOK, Detail: "dev"})
	rep.add(doctorCheck{ID: "catalog", Status: doctorOK, Detail: "embedded"})
	rep.add(doctorCheck{ID: "prices", Status: doctorWarn, Detail: "old", Fix: "upgrade"})
	var b bytes.Buffer
	rep.writeText(&b, false, true)
	out := b.String()
	if strings.Contains(out, "version") || strings.Contains(out, "catalog") {
		t.Errorf("quiet prints ok checks:\n%s", out)
	}
	if !strings.Contains(out, "prices") || !strings.Contains(out, "fix: upgrade") || !strings.Contains(out, "no failures, 1 warnings") {
		t.Errorf("quiet lost the warning:\n%s", out)
	}

	b.Reset()
	rep.writeText(&b, false, false)
	if !strings.Contains(b.String(), "version") {
		t.Errorf("without --quiet every check prints:\n%s", b.String())
	}
}

func TestDoctorQuiet_AllPassedCount(t *testing.T) {
	rep := &doctorReport{}
	for _, id := range []string{"version", "catalog", "prices"} {
		rep.add(doctorCheck{ID: id, Status: doctorOK, Detail: "ok"})
	}
	var b bytes.Buffer
	rep.writeText(&b, false, true)
	out := b.String()
	if !strings.Contains(out, "all 3 checks passed") || strings.Contains(out, "✓") {
		t.Errorf("quiet with nothing to report:\n%s", out)
	}
}

// JSON keeps the absolute paths and carries no text-only field.
func TestDoctorJSON_UnchangedByTextOptions(t *testing.T) {
	f := newDoctorFixture(t)
	rep := buildDoctorReport(f.env)
	b, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), f.home) {
		t.Errorf("json lost the absolute path %s", f.home)
	}
	if strings.Contains(string(b), "\"home\"") || strings.Contains(string(b), "\"width\"") || strings.Contains(string(b), "\"quiet\"") {
		t.Errorf("text-only field leaked into json: %s", b)
	}
}

// A long detail wraps at spaces: every word survives intact, no ellipsis, and a
// path longer than the width stays whole.
func TestDoctorText_WrapsNeverCuts(t *testing.T) {
	long := "/Users/example/build/output/downshift-binary-with-a-very-long-name-that-exceeds-the-width/bin"
	detail := "hooks are stale for " + long + " and the second path ~/go/bin/downshift differs"
	rep := &doctorReport{home: "/Users/example", width: 50}
	rep.add(doctorCheck{ID: "binary", Status: doctorWarn, Detail: detail,
		Fix: "downshift setup --yes --binary " + long})
	var b bytes.Buffer
	rep.writeText(&b, false, false)
	out := b.String()
	if strings.Contains(out, "…") {
		t.Fatalf("text was cut:\n%s", out)
	}
	flat := strings.Join(strings.Fields(out), " ")
	for _, w := range strings.Fields(strings.ReplaceAll(detail, "/Users/example/", "~/")) {
		if !strings.Contains(flat, w) {
			t.Errorf("word %q lost:\n%s", w, out)
		}
	}
	if !strings.Contains(out, "fix: downshift setup --yes --binary "+long+"\n") {
		t.Errorf("fix altered:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if n := utf8.RuneCountInString(line); n > 50 && len(strings.Fields(line)) > 2 && !strings.Contains(line, "fix:") {
			t.Errorf("multi-word line of %d columns: %q", n, line)
		}
	}
}
