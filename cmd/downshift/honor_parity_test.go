// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/operatorexport"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
)

// seedPostRunLog writes post-run cuts of two sessions. The test HOME holds one
// transcript of another session, so the real check reads it and leaves every
// cut unverified (its session transcript is not there). With no transcript at
// all the cuts would stay unchecked instead.
func seedPostRunLog(t *testing.T) {
	t.Helper()
	endEnv(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, ".claude", "projects", "p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other-session.jsonl"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	hook := postRunRow("hook")
	hook.Session = "s-a"
	if err := execwrap.Append(path, hook); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		ev := postRunRow(postrun.Entry)
		ev.TS = time.Now().UTC().Add(-time.Duration(i+1) * time.Hour).Format(time.RFC3339)
		ev.Session = []string{"s-a", "s-b"}[i%2]
		ev.Kept = strings.Repeat(string(rune('a'+i)), 12)
		if err := execwrap.Append(path, ev); err != nil {
			t.Fatal(err)
		}
	}
}

type surfaceFigure struct {
	name    string
	tokens  int64
	state   string
	scope   string
	checked int
}

// figures runs every surface over the same window and returns what each says.
func figures(t *testing.T) []surfaceFigure {
	t.Helper()
	type quality struct {
		Honor struct {
			State   string `json:"state"`
			Checked int    `json:"checked"`
		} `json:"honor_check"`
	}
	var out []surfaceFigure

	var rep struct {
		Tokens  int64   `json:"tokens_saved_estimate"`
		Quality quality `json:"data_quality"`
	}
	var so, se bytes.Buffer
	if rc := runReport([]string{"--json", "--days=30"}, &so, &se); rc != 0 {
		t.Fatalf("report rc=%d %s", rc, se.String())
	}
	if err := json.Unmarshal(so.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	out = append(out, surfaceFigure{"report", rep.Tokens, rep.Quality.Honor.State, "last 30 days", rep.Quality.Honor.Checked})

	var st struct {
		Ledger  accounting.Ledger `json:"token_ledger"`
		Quality quality           `json:"data_quality"`
	}
	raw := captureStdout(func() { runStats([]string{"--days=30", "--export"}) })
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		t.Fatalf("stats export: %v\n%s", err, raw)
	}
	out = append(out, surfaceFigure{"stats", st.Ledger.CompactorSaved, st.Quality.Honor.State, "last 30 days", st.Quality.Honor.Checked})

	var panel struct {
		Tokens  int64   `json:"tokens_saved_estimate"`
		Scope   string  `json:"tokens_saved_scope"`
		Quality quality `json:"data_quality"`
	}
	so.Reset()
	if rc := runSession([]string{"--panel"}, &so, &se, nil); rc != 0 {
		t.Fatalf("panel rc=%d", rc)
	}
	if err := json.Unmarshal(so.Bytes(), &panel); err != nil {
		t.Fatal(err)
	}
	out = append(out, surfaceFigure{"panel", panel.Tokens, panel.Quality.Honor.State, panel.Scope, panel.Quality.Honor.Checked})

	so.Reset()
	if rc := runSession([]string{"--panel", "--brief"}, &so, &se, nil); rc != 0 {
		t.Fatalf("brief rc=%d", rc)
	}
	if err := json.Unmarshal(so.Bytes(), &panel); err != nil {
		t.Fatal(err)
	}
	out = append(out, surfaceFigure{"brief", panel.Tokens, panel.Quality.Honor.State, panel.Scope, panel.Quality.Honor.Checked})

	var ex struct {
		Tokens struct {
			Avoided int64 `json:"compactor_avoided"`
		} `json:"tokens"`
		Quality struct {
			State   string `json:"honor_state"`
			Checked int    `json:"post_run_checked"`
			Window  string `json:"window"`
		} `json:"data_quality"`
	}
	so.Reset()
	if rc := runExport([]string{"--days=30"}, &so, &se); rc != 0 {
		t.Fatalf("export rc=%d %s", rc, se.String())
	}
	if err := json.Unmarshal(so.Bytes(), &ex); err != nil {
		t.Fatal(err)
	}
	out = append(out, surfaceFigure{"export", ex.Tokens.Avoided, ex.Quality.State, ex.Quality.Window, ex.Quality.Checked})
	return out
}

// Before any report the fast surfaces say "not checked" in one voice (brief
// included) and show the gross figure; once the report ran, every surface shows
// the report's net and says "checked".
func TestHonorParityAcrossSurfaces(t *testing.T) {
	seedPostRunLog(t)

	// Fast surfaces first: gross, labelled not checked, with a scope.
	var so, se bytes.Buffer
	rc := runSession([]string{"--panel", "--brief"}, &so, &se, nil)
	if rc != 0 || !strings.Contains(so.String(), `"state":"not_checked"`) || !strings.Contains(so.String(), `"tokens_saved_scope":"last 30 days`) {
		t.Fatalf("brief before the check lacks scope or state: rc=%d %s", rc, so.String())
	}
	stats := captureStdout(func() { runStats([]string{"--days=30", "--detail"}) })
	if !strings.Contains(stats, accounting.HonorUncheckedNote) {
		t.Fatalf("stats lacks the not-checked note:\n%s", stats)
	}

	var gross struct {
		Tokens int64 `json:"tokens_saved_estimate"`
	}
	so.Reset()
	runSession([]string{"--panel"}, &so, &se, nil)
	if err := json.Unmarshal(so.Bytes(), &gross); err != nil {
		t.Fatal(err)
	}

	got := figures(t) // the report runs first and writes the cache
	net := got[0].tokens
	if net <= 0 || net >= gross.Tokens {
		t.Fatalf("report net %d must be positive and below the gross %d", net, gross.Tokens)
	}
	for _, f := range got {
		if f.tokens != net {
			t.Errorf("%s shows %d tokens, report shows %d", f.name, f.tokens, net)
		}
		if f.state != accounting.HonorStateChecked || f.checked != 4 {
			t.Errorf("%s: state %q, checked %d, want checked 4", f.name, f.state, f.checked)
		}
	}
}

// export leaves the machine, so it runs the check itself: with no report before
// it, it prints the net a report prints, never the gross figure.
func TestExportChecksCutsWithoutAReport(t *testing.T) {
	seedPostRunLog(t)
	var so, se bytes.Buffer
	if rc := runExport([]string{"--days=30"}, &so, &se); rc != 0 {
		t.Fatalf("export rc=%d %s", rc, se.String())
	}
	var first operatorexport.Export
	if err := json.Unmarshal(so.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if first.Quality.HonorState != accounting.HonorStateChecked || first.Quality.PostRunChecked != 4 {
		t.Errorf("state %q, checked %d, want checked 4", first.Quality.HonorState, first.Quality.PostRunChecked)
	}
	if rep := figures(t)[0]; first.Tokens.CompactorAvoided != rep.tokens {
		t.Errorf("export before any report shows %d tokens, report shows %d", first.Tokens.CompactorAvoided, rep.tokens)
	}
}

// With no transcript to read there is no check: export says so on stderr and in
// the JSON instead of passing the gross figure as checked.
func TestExportSaysWhenItCouldNotCheck(t *testing.T) {
	endEnv(t)
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := execwrap.Append(path, postRunRow(postrun.Entry)); err != nil {
		t.Fatal(err)
	}
	var so, se bytes.Buffer
	if rc := runExport([]string{"--days=30"}, &so, &se); rc != 0 || !strings.Contains(so.String(), `"honor_state": "not_checked"`) {
		t.Fatalf("export rc=%d lacks the not-checked state: %s", rc, so.String())
	}
	if !strings.Contains(se.String(), "claude-code transcripts could not be read") {
		t.Errorf("stderr does not say the check failed: %q", se.String())
	}
}

// A log with a line the reader had to skip says so on every surface that
// prints totals, in the same words, and in the JSON.
func TestPartialLogIsNeverShownAsComplete(t *testing.T) {
	seedPostRunLog(t)
	path, _ := execwrap.EventsPath()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(strings.Repeat("x", 2<<20) + "\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	want := accounting.ReadNote(execwrap.ReadStats{SkippedLines: 1})

	if out := captureStdout(func() { runStats([]string{"--days=30", "--detail"}) }); !strings.Contains(out, want) {
		t.Errorf("stats lacks %q:\n%s", want, out)
	}
	var so, se bytes.Buffer
	if rc := runExport([]string{"--days=30"}, &so, &se); rc != 0 || !strings.Contains(so.String(), `"skipped_lines": 1`) {
		t.Errorf("export lacks skipped_lines: rc=%d %s", rc, so.String())
	}
	so.Reset()
	runSession([]string{"--panel", "--brief"}, &so, &se, nil)
	if !strings.Contains(so.String(), `"skipped_lines":1`) {
		t.Errorf("brief panel lacks skipped_lines: %s", so.String())
	}
	so.Reset()
	se.Reset()
	runReport([]string{"--json", "--days=30"}, &so, &se)
	if !strings.Contains(se.String(), want) || !strings.Contains(so.String(), `"skipped_lines": 1`) {
		t.Errorf("report lacks the partial note: stderr %q", se.String())
	}
}
