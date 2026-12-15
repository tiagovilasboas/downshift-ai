// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/workers"
)

type cutCall struct {
	tool         string
	raw, emitted int
}

// textProc is a finished worker whose report and tail loss the test chooses.
type textProc struct {
	report  string
	dropped int
}

func (p textProc) Wait() error             { return nil }
func (p textProc) Kill() error             { return nil }
func (p textProc) Report() string          { return p.report }
func (p textProc) Stderr() string          { return "" }
func (p textProc) Tokens() *workers.Tokens { return nil }
func (p textProc) TailDropped() int        { return p.dropped }

type textLauncher struct{ p textProc }

func (l textLauncher) Launch(workers.Spec) (workers.Process, error) { return l.p, nil }

// cutDeps wires a real queue over a worker that finishes with p, and records
// every Cut callback.
func cutDeps(t *testing.T, p textProc) (Deps, *[]cutCall) {
	t.Helper()
	q := workers.New(workers.Routes(textLauncher{p}, nil), 1, time.Now)
	t.Cleanup(q.Close)
	var got []cutCall
	d := fullDeps()
	d.Work, d.Root = q, t.TempDir()
	d.Cut = func(tool, _ string, raw, emitted int) { got = append(got, cutCall{tool, raw, emitted}) }
	if _, err := d.delegate(context.Background(), json.RawMessage(`{"tasks":["do it"],"agent":"claude","mode":"read"}`)); err != nil {
		t.Fatalf("delegate: %v", err)
	}
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if d.Work.Collect(context.Background(), 0, false, time.Millisecond).Active == 0 && len(d.Work.Workers()) == 1 && d.Work.Workers()[0].State.Finished() {
			break
		}
	}
	return d, &got
}

func TestCollectReportsItsCut(t *testing.T) {
	const marker = len("\n[cut: the report is longer than 16000 bytes]")
	cases := []struct {
		name         string
		p            textProc
		raw, emitted int // 0 raw: no callback
	}{
		{"20000 byte report", textProc{report: strings.Repeat("a", 20000)}, 20000, 16000 + marker},
		{"tail dropped bytes count as raw", textProc{report: strings.Repeat("a", 20000), dropped: 50000}, 70000, 16000 + marker},
		{"short report", textProc{report: "done"}, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, got := cutDeps(t, c.p)
			*got = nil
			if _, err := d.collect(context.Background(), json.RawMessage(`{}`)); err != nil {
				t.Fatal(err)
			}
			if c.raw == 0 {
				if len(*got) != 0 {
					t.Fatalf("nothing cut, got %+v", *got)
				}
				return
			}
			if len(*got) != 1 || (*got)[0] != (cutCall{"collect", c.raw, c.emitted}) {
				t.Fatalf("cut = %+v, want collect %d -> %d", *got, c.raw, c.emitted)
			}
		})
	}
}

// The info tools trim their own envelope or summary; that is no saving, so no
// cut is reported for them, however large the result was.
func TestInfoToolsReportNoCut(t *testing.T) {
	d, got := cutDeps(t, textProc{report: strings.Repeat("word ", 100)})
	big := make([]Model, 2000)
	for i := range big {
		big[i] = Model{ID: strings.Repeat("x", 60), Tier: "mid", Source: "catalog"}
	}
	d.Models = fakeModels{list: ModelList{Harness: "codex", Models: big}}
	*got = nil
	for _, c := range []struct{ tool, args string }{{"providers", `{"harness":"codex"}`}, {"status", `{}`}} {
		if _, err := toolByName(t, d, c.tool).Handler(context.Background(), json.RawMessage(c.args)); err != nil {
			t.Fatal(c.tool, err)
		}
	}
	if len(*got) != 0 {
		t.Fatalf("info tools reported cuts: %+v", *got)
	}
}

// reportCut counts only the cuts of worker output and hands over the client.
func TestReportCutCountsOnlyWorkerOutput(t *testing.T) {
	for _, c := range []struct {
		tool   string
		client string
		want   bool
	}{
		{"collect", "claude-code", true}, {"diff", "codex", true}, {"diff", "", true},
		{"providers", "claude-code", false}, {"status", "claude-code", false}, {"plan", "", false},
	} {
		t.Run(c.tool+"/"+c.client, func(t *testing.T) {
			var tool, client string
			n := 0
			d := Deps{Cut: func(tl, cl string, raw, emitted int) { tool, client, n = tl, cl, n+1 }}
			d.reportCut(WithClient(context.Background(), c.client), c.tool, 10, 5)
			if (n == 1) != c.want || (c.want && (tool != c.tool || client != c.client)) {
				t.Fatalf("calls %d tool %q client %q, want counted=%v", n, tool, client, c.want)
			}
			d.reportCut(context.Background(), c.tool, 5, 5)
			if n > 1 {
				t.Fatal("an uncut result must not be reported")
			}
		})
	}
}

func TestNilCutIsSafe(t *testing.T) {
	var d Deps
	d.reportCut(context.Background(), "collect", 10, 5)
}
