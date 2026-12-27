// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/ccr"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

type rereadRig struct {
	t       *testing.T
	file    string
	caps    core.HarnessCapabilities
	store   ccr.Store
	o       Options
	noSeen  bool // skip ObserveReread, to compare what the agent gets
	written int
}

func newRereadRig(t *testing.T) *rereadRig {
	t.Helper()
	state := t.TempDir()
	t.Setenv(paths.EnvStateDir, state)
	store := ccr.Store{Dir: filepath.Join(state, "ccr")}
	r := &rereadRig{t: t, file: filepath.Join(t.TempDir(), "src.go"), caps: allCaps, store: store}
	r.o = Options{Session: sessA, Balanced: true, Keep: func(raw []byte) (string, bool) {
		id, err := store.Put(raw)
		return id, err == nil
	}}
	return r
}

// write sets the file's text with a mtime that differs on every call.
func (r *rereadRig) write(text string) {
	r.t.Helper()
	if err := os.WriteFile(r.file, []byte(text), 0o600); err != nil {
		r.t.Fatal(err)
	}
	r.touch()
}

func (r *rereadRig) touch() {
	r.t.Helper()
	r.written++
	at := time.Now().Add(time.Duration(r.written-100) * time.Minute)
	if err := os.Chtimes(r.file, at, at); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rereadRig) load(id string) ([]byte, bool) {
	raw, err := r.store.Get(id)
	return raw, err == nil
}

// read runs one Read of the file's lines [offset, offset+limit) as the hook does.
func (r *rereadRig) read(offset, limit int) (Result, RereadSize) {
	r.t.Helper()
	data, err := os.ReadFile(r.file)
	if err != nil {
		r.t.Fatal(err)
	}
	text := string(data)
	if offset > 0 || limit > 0 {
		lines := strings.SplitAfter(text, "\n")
		from := max(offset, 1) - 1
		to := len(lines)
		if limit > 0 {
			to = min(from+limit, to)
		}
		text = strings.Join(lines[from:to], "")
	}
	in := readCall(r.file, offset, limit, text)
	var seen Reread
	if !r.noSeen {
		seen = ObserveReread(in, r.o)
	}
	res := Compact(r.caps, in, r.o)
	delivered := int64(len(in.Content))
	if res.Replaced {
		delivered = res.EmittedBytes
	}
	return res, seen.Measure(r.load, delivered)
}

// ageCuts moves every read-cut record d into the past.
func (r *rereadRig) ageCuts(d time.Duration) {
	r.t.Helper()
	records, err := filepath.Glob(filepath.Join(filepath.Dir(r.store.Dir), readCutSubdir, "*.json"))
	if err != nil || len(records) == 0 {
		r.t.Fatalf("no cut record: %v", err)
	}
	for _, p := range records {
		snap, ok := readDedupSnapshot(p, readCutTTL, time.Now())
		if !ok {
			r.t.Fatal("unreadable cut record")
		}
		snap.At = time.Now().Add(-d).UnixNano()
		writeDedupSnapshot(p, snap, time.Now())
	}
}

func source(n int, changed ...int) string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("func handler%05d() { return }\n", i)
	}
	for _, i := range changed {
		lines[i] = fmt.Sprintf("func handler%05d() { panic(1) }\n", i)
	}
	return strings.Join(lines, "")
}

func TestObserveReread(t *testing.T) {
	const (
		none    = iota // not a changed-file re-read
		sized          // counted, with a diff size
		unknown        // counted, diff size unknown
	)
	v1, v2 := source(100), source(100, 50)
	whole := func(r *rereadRig) RereadSize { _, s := r.read(0, 0); return s }
	cases := []struct {
		name string
		run  func(r *rereadRig) RereadSize
		want int
	}{
		{"same file unchanged", func(r *rereadRig) RereadSize { r.write(v1); whole(r); return whole(r) }, none},
		{"touched, same text", func(r *rereadRig) RereadSize { r.write(v1); whole(r); r.touch(); return whole(r) }, none},
		{"changed", func(r *rereadRig) RereadSize { r.write(v1); whole(r); r.write(v2); return whole(r) }, sized},
		{"changed after an edit", func(r *rereadRig) RereadSize {
			r.write(v1)
			whole(r)
			edit := hookport.ToolOutput{Category: core.CategoryEdit, ToolName: "Edit"}
			NoteReopenFor(r.caps, edit, edit, r.o, time.Now())
			r.write(v2)
			return whole(r)
		}, sized},
		{"counted once", func(r *rereadRig) RereadSize { r.write(v1); whole(r); r.write(v2); whole(r); return whole(r) }, none},
		{"other session", func(r *rereadRig) RereadSize {
			r.write(v1)
			whole(r)
			r.write(v2)
			r.o.Session = "cd" + sessA[2:]
			return whole(r)
		}, none},
		{"other agent", func(r *rereadRig) RereadSize {
			r.write(v1)
			whole(r)
			r.write(v2)
			r.o.Agent = "agent-2"
			return whole(r)
		}, none},
		{"previous content missing", func(r *rereadRig) RereadSize {
			r.write(v1)
			whole(r)
			if err := os.RemoveAll(r.store.Dir); err != nil {
				r.t.Fatal(err)
			}
			r.write(v2)
			return whole(r)
		}, unknown},
		{"previous content stored redacted", func(r *rereadRig) RereadSize {
			secret := "password = \"hunter2hunter2\"\n"
			r.write(v1 + secret)
			whole(r)
			r.write(v2 + secret)
			return whole(r)
		}, unknown},
		{"over the diff cap", func(r *rereadRig) RereadSize { r.write(v1); whole(r); r.write(source(12000)); return whole(r) }, unknown},
		{"previous read was cut", func(r *rereadRig) RereadSize {
			r.write(source(2000))
			whole(r)
			r.write(source(2000, 900))
			return whole(r)
		}, unknown},
		{"previous cut read older than the window", func(r *rereadRig) RereadSize {
			r.write(source(2000))
			whole(r)
			r.ageCuts(2 * time.Hour)
			r.write(source(2000, 900))
			return whole(r)
		}, none},
		{"cut file unchanged", func(r *rereadRig) RereadSize { r.write(source(2000)); whole(r); r.touch(); return whole(r) }, none},
		{"another range of a changed file", func(r *rereadRig) RereadSize {
			r.write(v1)
			r.read(1, 30)
			r.write(source(120, 50))
			_, s := r.read(60, 30)
			return s
		}, unknown},
		{"same lines, file changed elsewhere", func(r *rereadRig) RereadSize {
			r.write(v1)
			whole(r)
			r.write(source(120, 110))
			_, s := r.read(10, 30)
			return s
		}, none},
		{"under the dedup minimum", func(r *rereadRig) RereadSize { r.write(v1); whole(r); r.write("short\n"); return whole(r) }, none},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := c.run(newRereadRig(t))
			switch {
			case c.want == none && got != (RereadSize{}):
				t.Fatalf("got %+v, want nothing", got)
			case c.want == unknown && (got.Bytes <= 0 || got.DiffBytes != 0):
				t.Fatalf("got %+v, want counted with diff unknown", got)
			case c.want == sized && (got.Bytes <= 0 || got.DiffBytes <= 0 || got.DiffBytes >= got.Bytes):
				t.Fatalf("got %+v, want a diff smaller than the read", got)
			}
		})
	}
}

// The shared layer takes capabilities, not a harness name: two harnesses that
// replace a read count alike, and observing changes nothing the agent gets.
func TestObserveReread_HarnessFreeAndSideEffectFree(t *testing.T) {
	readOnly := core.HarnessCapabilities{ReplacesToolOutput: []core.ToolCategory{core.CategoryRead}}
	run := func(caps core.HarnessCapabilities, noSeen bool) (outputs []string, sizes []RereadSize) {
		r := newRereadRig(t)
		r.caps, r.noSeen = caps, noSeen
		file := r.file
		for _, text := range []string{source(100), source(100), source(100, 7), source(2000), source(2000, 5), source(90)} {
			r.write(text)
			res, size := r.read(0, 0)
			out := res.Output.Content
			if !res.Replaced {
				out = text
			}
			// The two runs use different temp files.
			outputs = append(outputs, strings.ReplaceAll(out, file, "FILE"))
			sizes = append(sizes, size)
		}
		return outputs, sizes
	}
	outA, sizeA := run(allCaps, false)
	outB, sizeB := run(readOnly, false)
	plain, none := run(allCaps, true)
	if fmt.Sprint(sizeA) != fmt.Sprint(sizeB) || fmt.Sprint(outA) != fmt.Sprint(outB) {
		t.Fatalf("results differ by harness: %v / %v", sizeA, sizeB)
	}
	if fmt.Sprint(outA) != fmt.Sprint(plain) {
		t.Fatal("observing changed what the agent gets")
	}
	if fmt.Sprint(none) != fmt.Sprint(make([]RereadSize, 6)) || sizeA[2].DiffBytes <= 0 {
		t.Fatalf("sizes: %v, unobserved %v", sizeA, none)
	}
}

func TestUnifiedDiffSize(t *testing.T) {
	cases := []struct {
		name, old, cur, body string
	}{
		{"identical", "a\nb\n", "a\nb\n", ""},
		{"one line", "a\nb\nc\n", "a\nx\nc\n", "@@ -1,3 +1,3 @@\n a\n-b\n+x\n c\n"},
		{"insert with context", "1\n2\n3\n4\n5\n6\n7\n8\n", "1\n2\n3\n4\nnew\n5\n6\n7\n8\n", "@@ -2,6 +2,7 @@\n 2\n 3\n 4\n+new\n 5\n 6\n 7\n"},
		{"two distant hunks", "a\n1\n2\n3\n4\n5\n6\n7\n8\nz\n", "A\n1\n2\n3\n4\n5\n6\n7\n8\nZ\n", "@@ -1,4 +1,4 @@\n-a\n+A\n 1\n 2\n 3\n@@ -7,4 +7,4 @@\n 6\n 7\n 8\n-z\n+Z\n"},
		{"nothing in common", "a\nb\n", "c\nd\n", "@@ -1,2 +1,2 @@\n-a\n-b\n+c\n+d\n"},
	}
	for _, c := range cases {
		if got := unifiedDiffSize(c.old, c.cur); got != int64(len(c.body)) {
			t.Errorf("%s: size = %d, want %d", c.name, got, len(c.body))
		}
	}
}
