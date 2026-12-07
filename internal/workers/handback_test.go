// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package workers

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestHandBackAdvice(t *testing.T) {
	const fail, done, timeout, cancel, noStart = "fail", "done", "timeout", "cancel", "nostart"
	type run struct {
		task, end string
		advised   bool
	}
	cases := []struct {
		name string
		runs []run
	}{
		{"one failure is silent", []run{{"a", fail, false}}},
		{"second failure advises, and so does the third", []run{{"a", fail, false}, {"a", fail, true}, {"a", fail, true}}},
		{"a timeout counts", []run{{"a", timeout, false}, {"a", fail, true}}},
		{"case and outer space do not make a new task", []run{{"Fix A", fail, false}, {" fix a\n", fail, true}}},
		{"different tasks count apart", []run{{"a", fail, false}, {"b", fail, false}}},
		{"done clears the count", []run{{"a", fail, false}, {"a", done, false}, {"a", fail, false}}},
		{"cancel does not count", []run{{"a", fail, false}, {"a", cancel, false}, {"a", fail, true}}},
		{"a worker that never started does not count", []run{{"a", noStart, false}, {"a", noStart, false}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := newFakeLauncher()
			q := New(l, 1, fixedNow)
			var ack uint64
			for i, r := range c.runs {
				budget := time.Minute
				if r.end == timeout {
					budget = 10 * time.Millisecond
				}
				l.mu.Lock()
				l.fail = nil
				if r.end == noStart {
					l.fail = errors.New("no CLI")
				}
				l.mu.Unlock()
				ids, err := q.Delegate([]Spec{spec(r.task, budget)})
				if err != nil {
					t.Fatal(err)
				}
				switch r.end {
				case fail:
					l.proc(r.task).done <- errors.New("exit 1")
				case done:
					l.proc(r.task).done <- nil
				case cancel:
					q.Cancel(ids)
				}
				got := q.Collect(context.Background(), ack, true, 5*time.Second)
				if len(got.Deliveries) != 1 {
					t.Fatalf("run %d: deliveries = %+v", i, got.Deliveries)
				}
				ack = got.Ack
				if next := got.Deliveries[0].Next; (next != "") != r.advised || r.advised && !strings.Contains(next, "re-plan") {
					t.Fatalf("run %d: next = %q, advised want %v", i, next, r.advised)
				}
			}
		})
	}
}
