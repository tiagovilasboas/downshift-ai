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
	d.Cut = func(tool string, raw, emitted int) { got = append(got, cutCall{tool, raw, emitted}) }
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

func TestStatusReportsItsCut(t *testing.T) {
	long := strings.Repeat("word ", 100) // 499 bytes squeezed
	d, got := cutDeps(t, textProc{report: long})
	*got = nil
	if _, err := toolByName(t, d, "status").Handler(context.Background(), json.RawMessage(`{}`)); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 1 || (*got)[0].tool != "status" || (*got)[0].raw != 499 || (*got)[0].emitted != 240+len("…") {
		t.Fatalf("cut = %+v", *got)
	}
	d, got = cutDeps(t, textProc{report: "short"})
	*got = nil
	if _, err := toolByName(t, d, "status").Handler(context.Background(), json.RawMessage(`{}`)); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 0 {
		t.Fatalf("nothing cut, got %+v", *got)
	}
}

func TestInfoEnvelopeReportsHalving(t *testing.T) {
	d := fullDeps()
	var got []cutCall
	d.Cut = func(tool string, raw, emitted int) { got = append(got, cutCall{tool, raw, emitted}) }
	big := make([]Model, 2000)
	for i := range big {
		big[i] = Model{ID: strings.Repeat("x", 60), Tier: "mid", Source: "catalog"}
	}
	d.Models = fakeModels{list: ModelList{Harness: "codex", Models: big}}
	res, err := toolByName(t, d, "providers").Handler(context.Background(), json.RawMessage(`{"harness":"codex"}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].tool != "providers" || got[0].emitted != len(res.Text) || got[0].raw <= maxResultBytes {
		t.Fatalf("cut = %+v, final %d", got, len(res.Text))
	}
	got = nil
	d.Models = fakeModels{list: ModelList{Harness: "codex", Models: big[:3]}}
	if _, err := toolByName(t, d, "providers").Handler(context.Background(), json.RawMessage(`{"harness":"codex"}`)); err != nil || len(got) != 0 {
		t.Fatalf("a small result must not report a cut: %v %+v", err, got)
	}
}

func TestNilCutIsSafe(t *testing.T) {
	var d Deps
	d.reportCut("collect", 10, 5)
}
