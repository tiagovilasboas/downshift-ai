// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package execwrap

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// A real wget against a local server: the stderr log of a download, a redirect
// and a 404 compacts to one line per transfer, with no marker, the exit code
// kept, the file written and nothing offered to the raw store.
func TestRun_WgetDownloadCompactsItsLog(t *testing.T) {
	if _, err := exec.LookPath("wget"); err != nil {
		t.Skip("wget not installed")
	}
	body := bytes.Repeat([]byte("0123456789abcdef"), 4096) // 64 KiB: a dozen progress lines
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/big.bin":
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			_, _ = w.Write(body)
		case "/old":
			http.Redirect(w, r, "/big.bin", http.StatusMovedPermanently)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Chdir(t.TempDir())
	t.Setenv("LC_ALL", "C")

	for _, tc := range []struct {
		name string
		argv []string
		exit int
		want []string
	}{
		{"download", []string{"wget", srv.URL + "/big.bin"}, 0,
			[]string{srv.URL + "/big.bin 200 OK [application/octet-stream] -> big.bin [65536]\n"}},
		{"redirect to a named file", []string{"wget", "-O", "out.bin", srv.URL + "/old"}, 0,
			[]string{srv.URL + "/old 301 Moved Permanently redirect ", srv.URL + "/big.bin 200 OK [application/octet-stream] -> out.bin [65536]\n"}},
		{"404", []string{"wget", srv.URL + "/nope"}, 8,
			[]string{srv.URL + "/nope ERROR 404: Not Found.\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if FamilyOf(tc.argv) != FamilyWgetDownload {
				t.Fatalf("FamilyOf(%q) = %q", tc.argv, FamilyOf(tc.argv))
			}
			var out, errb bytes.Buffer
			stored := false
			keep := func([]byte) (string, bool) { stored = true; return "id", true }
			r := Run(tc.argv, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true, Keep: keep, KeepFailed: keep})
			text := out.String() + errb.String()
			if !r.Compacted || r.ExitCode != tc.exit {
				t.Fatalf("compacted=%v exit=%d (%s %s)\n%s", r.Compacted, r.ExitCode, r.Passthrough, r.PassthroughDetail, text)
			}
			for _, w := range tc.want {
				if !strings.Contains(text, w) {
					t.Errorf("output lacks %q:\n%s", w, text)
				}
			}
			if stored || strings.Contains(text, "[downshift") || strings.Contains(text, "0K ....") {
				t.Errorf("stored=%v; output has a marker or progress:\n%s", stored, text)
			}
		})
	}
	for _, name := range []string{"big.bin", "out.bin"} {
		if st, err := os.Stat(name); err != nil || st.Size() != int64(len(body)) {
			t.Errorf("%s not written whole: %v", name, err)
		}
	}
}
