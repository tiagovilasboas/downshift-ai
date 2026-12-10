// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

// A read the time budget cut short must not become a deny list: with --yes
// and a spent budget the command says so and writes nothing.
func TestToolsDenyRefusesPartialRead(t *testing.T) {
	f := newDenyFixture(t, 12, true)
	var out, errw bytes.Buffer
	o := toolsDenyOptions{Scope: "local", Dir: f.proj, Home: f.home, In: strings.NewReader(""), Out: &out, Err: &errw,
		Now: func() time.Time { return time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC) }, Budget: -time.Second}
	if code, ok := parseToolsDeny(&o, []string{"--yes"}); !ok {
		t.Fatalf("parse failed: %d", code)
	}
	executeToolsDeny(o)
	if got := out.String() + errw.String(); !strings.Contains(got, "nothing is denied from a partial read") {
		t.Fatalf("no partial-read reason in output:\n%s", got)
	}
	if _, err := os.Stat(f.local()); err == nil {
		t.Fatal("settings file written from a partial read")
	}
}
