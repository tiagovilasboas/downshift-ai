// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package execwrap

import (
	"bytes"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// fakeWgetStdout installs a wget that prints the log of a -O - fetch of url on
// stderr around body on stdout, as GNU wget does (Linux rates, "26.1T").
func fakeWgetStdout(t *testing.T, url, status string, body []byte, exit int) {
	t.Helper()
	dir := t.TempDir()
	head := "--2026-12-01 15:40:24--  " + url + "\nConnecting to 127.0.0.1:8080... connected.\n" +
		"HTTP request sent, awaiting response... " + status + "\n"
	var tail strings.Builder
	if body != nil {
		n := len(body)
		head += "Length: " + strconv.Itoa(n) + " [application/octet-stream]\nSaving to: 'STDOUT'\n\n"
		for k := 0; k < n>>10; k += 50 {
			fmt.Fprintf(&tail, "%6dK .......... .......... .......... .......... .......... %3d%% 26.1T 0s\n", k, min(100, (k+50)*100/max(1, n>>10)))
		}
		fmt.Fprintf(&tail, "\n2026-12-01 15:40:24 (1.20 TB/s) - written to stdout [%d/%d]\n\n", n, n)
	} else {
		code, reason, _ := strings.Cut(status, " ")
		head += "2026-12-01 15:40:24 ERROR " + code + ": " + reason + ".\n\n"
	}
	files := map[string][]byte{"head": []byte(head), "body": body, "tail": []byte(tail.String())}
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fakeBin(t, "wget", fmt.Sprintf("cat '%[1]s/head' >&2; cat '%[1]s/body'; cat '%[1]s/tail' >&2; exit %[2]d", dir, exit))
}

// wget -O - keeps its body handling (text capped, binary summarised, held or
// digested past the hold limit) and its stderr log becomes one line per
// transfer: no progress dots, the error and the exit code kept, nothing stored.
func TestRun_WgetStdoutCompactsItsLog(t *testing.T) {
	const url = "http://127.0.0.1:8080/a"
	text := []byte(strings.Repeat("Olá, café com açúcar, página em português.\n", 2000))
	bin := func(n int) []byte {
		b := make([]byte, n)
		rand.New(rand.NewSource(5)).Read(b)
		return b
	}
	cases := []struct {
		name    string
		body    []byte
		status  string
		exit    int
		wantOut string // stdout starts with it
		wantErr string // stderr is exactly it
	}{
		{"text body", text, "200 OK", 0, "Olá, café", url + " 200 OK [application/octet-stream] -> STDOUT [" + strconv.Itoa(len(text)) + "]\n"},
		{"binary held", bin(300 << 10), "200 OK", 0, "[downshift fetch: binary body not shown: 307200 bytes", url + " 200 OK [application/octet-stream] -> STDOUT [307200]\n"},
		{"binary past the hold limit", bin(compressor.MaxProcessableBytes + 4096), "200 OK", 0, "[downshift fetch: binary body not shown: 2101248 bytes", url + " 200 OK [application/octet-stream] -> STDOUT [2101248]\n"},
		{"404", nil, "404 Not Found", 8, "", url + " ERROR 404: Not Found.\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fakeWgetStdout(t, url, c.status, c.body, c.exit)
			var out, errb bytes.Buffer
			stored := false
			keep := func([]byte) (string, bool) { stored = true; return "id", true }
			argv := []string{"wget", "-O", "-", url}
			r := Run(argv, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true, Keep: keep, KeepFailed: keep, Balanced: true})
			if !r.Compacted || r.ExitCode != c.exit {
				t.Fatalf("compacted=%v exit=%d (%s %s)\n%s", r.Compacted, r.ExitCode, r.Passthrough, r.PassthroughDetail, errb.String())
			}
			if !strings.HasPrefix(out.String(), c.wantOut) || c.wantOut == "" && out.Len() != 0 {
				t.Errorf("stdout %.200q, want it to start with %q", out.String(), c.wantOut)
			}
			if errb.String() != c.wantErr {
				t.Errorf("stderr:\n%s\nwant:\n%s", errb.String(), c.wantErr)
			}
			if stored {
				t.Error("a wget -O - run was offered to the raw store")
			}
			if r.EmittedBytes != int64(out.Len()+errb.Len()) {
				t.Errorf("emitted %d, printed %d", r.EmittedBytes, out.Len()+errb.Len())
			}
		})
	}
}

// A stderr line the log grammar does not know stays, and a log the rewrite
// cannot read at all is printed as wget wrote it.
func TestRun_WgetStdoutUnknownLogStays(t *testing.T) {
	const log = "wget: missing URL\nUsage: wget [OPTION]... [URL]...\n"
	fakeBin(t, "wget", "printf '"+strings.ReplaceAll(log, "\n", "\\n")+"' >&2; exit 1")
	r, out, errs := run(t, []string{"wget", "-O", "-", "http://127.0.0.1:8080/a"}, true)
	if r.Compacted || out != "" || errs != log || r.ExitCode != 1 {
		t.Fatalf("compacted=%v exit=%d stdout %q stderr %q", r.Compacted, r.ExitCode, out, errs)
	}
}

// A real wget against a local server: text and binary bodies and a 404.
func TestRun_WgetStdoutRealLog(t *testing.T) {
	if _, err := exec.LookPath("wget"); err != nil {
		t.Skip("wget not installed")
	}
	big := make([]byte, 3<<20)
	rand.New(rand.NewSource(9)).Read(big)
	text := strings.Repeat("plain text line of a page\n", 4000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/big.bin":
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", strconv.Itoa(len(big)))
			_, _ = w.Write(big)
		case "/a.txt":
			w.Header().Set("Content-Type", "text/plain")
			w.Header().Set("Content-Length", strconv.Itoa(len(text)))
			_, _ = w.Write([]byte(text))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("LC_ALL", "C")
	for _, c := range []struct {
		path, want string
		exit       int
	}{
		{"/a.txt", " 200 OK [text/plain] -> STDOUT [" + strconv.Itoa(len(text)) + "]\n", 0},
		{"/big.bin", " 200 OK [application/octet-stream] -> STDOUT [" + strconv.Itoa(len(big)) + "]\n", 0},
		{"/nope", " ERROR 404: Not Found.\n", 8},
	} {
		t.Run(c.path, func(t *testing.T) {
			r, _, errs := run(t, []string{"wget", "-O", "-", srv.URL + c.path}, true)
			if !r.Compacted || r.ExitCode != c.exit || errs != srv.URL+c.path+c.want {
				t.Fatalf("compacted=%v exit=%d (%s) stderr:\n%s", r.Compacted, r.ExitCode, r.Passthrough, errs)
			}
		})
	}
}
