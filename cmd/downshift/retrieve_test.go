// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/ccr"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func keepForTest(t *testing.T, raw string) string {
	t.Helper()
	t.Setenv(paths.EnvStateDir, t.TempDir())
	store, err := ccr.Default()
	if err != nil {
		t.Fatal(err)
	}
	id, err := store.Put([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func retrieve(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := runRetrieve(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestRetrieveReturnsExactLines(t *testing.T) {
	id := keepForTest(t, "one\ntwo FAIL\nthree\nfour FAIL\nfive\n")
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"whole", []string{id}, "one\ntwo FAIL\nthree\nfour FAIL\nfive\n"},
		{"grep", []string{id, "--grep", "FAIL"}, "two FAIL\nfour FAIL\n"},
		{"flags first", []string{"--head", "2", id}, "one\ntwo FAIL\n"},
		{"tail", []string{id, "--tail", "1"}, "five\n"},
		{"lines", []string{id, "--lines", "2:3"}, "2:two FAIL\n3:three\n"},
	}
	for _, c := range cases {
		code, out, errb := retrieve(c.args...)
		if code != 0 || out != c.want || errb != "" {
			t.Errorf("%s: code=%d out=%q err=%q, want %q", c.name, code, out, errb, c.want)
		}
	}
}

// --session is recorded as a 12-character reference; a malformed value is
// ignored and the read still succeeds.
func TestRetrieveRecordsSession(t *testing.T) {
	id := keepForTest(t, "one\ntwo\n")
	for _, args := range [][]string{
		{"--session=" + strings.Repeat("ab", 32), id},
		{id, "--session", "not-hex"},
	} {
		if code, _, errb := retrieve(args...); code != 0 || errb != "" {
			t.Fatalf("%v: code=%d err=%q", args, code, errb)
		}
	}
	path, err := paths.Join(execwrap.RetrievalsFileName)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"session":"abababababab"`) || strings.Contains(lines[1], `"session"`) {
		t.Fatalf("retrieval rows = %q", lines)
	}
}

func TestRetrieveExitCodes(t *testing.T) {
	id := keepForTest(t, "x\n")
	cases := []struct {
		name string
		args []string
		code int
	}{
		{"missing id", nil, 2},
		{"two ids", []string{id, id}, 2},
		{"bad id", []string{"../etc/passwd"}, 2},
		{"bad lines", []string{id, "--lines", "9"}, 2},
		{"reversed lines", []string{id, "--lines", "5:2"}, 2},
		{"negative head", []string{id, "--head", "-1"}, 2},
		{"bad grep", []string{id, "--grep", "("}, 2},
		{"unknown flag", []string{id, "--nope"}, 2},
		{"not found", []string{"000000000000"}, 1},
	}
	for _, c := range cases {
		code, out, errb := retrieve(c.args...)
		if code != c.code || out != "" || errb == "" {
			t.Errorf("%s: code=%d out=%q err=%q, want code %d and a stderr line", c.name, code, out, errb, c.code)
		}
	}
}

func TestRetrieveHelpTopicExists(t *testing.T) {
	if !strings.Contains(helpTopics["retrieve"], "downshift retrieve <id>") {
		t.Error("retrieve has no help entry")
	}
}

type partialRetrievalWriter struct{ n int }

func (w partialRetrievalWriter) Write([]byte) (int, error) {
	return w.n, io.ErrClosedPipe
}

func TestRetrieveChargesOnlyWrittenBytes(t *testing.T) {
	id := keepForTest(t, "one\ntwo\n")
	for _, n := range []int{0, 4} {
		var stderr bytes.Buffer
		code := runRetrieve([]string{id}, partialRetrievalWriter{n}, &stderr)
		if code != 1 || stderr.Len() == 0 {
			t.Errorf("write of %d bytes: code=%d stderr=%q", n, code, stderr.String())
		}
		path, err := execwrap.EventsPath()
		if err != nil {
			t.Fatal(err)
		}
		if got := execwrap.ReadRetrievals(path)[id]; got != int64(n) {
			t.Fatalf("charged %d bytes after writing %d", got, n)
		}
	}
}

func TestRetrieveContextWithoutGrepLargeHint(t *testing.T) {
	payload := strings.Repeat("0123456789abcdef\n", 2100) // > 32 KiB
	id := keepForTest(t, payload)

	code, out, errb := retrieve(id, "-C", "3")
	if code != 0 {
		t.Fatalf("code=%d err=%q", code, errb)
	}
	if out != payload {
		t.Fatalf("expected verbatim payload without line prefixes; got len=%d prefix=%q", len(out), out[:min(len(out), 32)])
	}
	if !strings.Contains(errb, "large unfiltered retrieve") {
		t.Fatalf("expected 32 KiB unfiltered hint on stderr, got %q", errb)
	}
}

func TestRetrieveUsageIncludesShortContextFlag(t *testing.T) {
	for _, args := range [][]string{{"--help"}, nil} {
		code, out, errb := retrieve(args...)
		if code != 2 || out != "" || !strings.Contains(errb, "[-C|--context N]") {
			t.Fatalf("args=%v: code=%d out=%q stderr=%q", args, code, out, errb)
		}
	}
}
