// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

// wgetDots is the dot progress wget prints for n KiB, one line per 50 KiB.
func wgetDots(n int) string {
	var b strings.Builder
	for k := 0; k < n; k += 50 {
		fmt.Fprintf(&b, "%6dK .......... .......... .......... .......... .......... %3d%% 1,70G 0s\n", k, (k+50)*100/n)
	}
	return b.String()
}

// The stderr log of wget -O - is the download log with the body written to
// stdout: the same rewrite reads it, the stdout line included.
func TestCompressWgetStdoutLog(t *testing.T) {
	const local = "Connecting to 127.0.0.1:8080... connected.\n"
	cases := []struct {
		name, in string
		exit     int
		want     string // "" means the log stays raw
	}{
		{"text body", "--2026-12-01 15:40:24--  http://127.0.0.1:8080/a.txt\n" + local +
			"HTTP request sent, awaiting response... 200 OK\nLength: 91890 (90K) [text/plain]\nSaving to: ‘STDOUT’\n\n" +
			"     0K .......... .......... .......... .......... .......... 55%  250M 0s\n" +
			"    50K .......... .......... .......... .........            100%  795K=0s\n\n" +
			"2026-12-01 15:40:24 (449 MB/s) - written to stdout [91890/91890]\n\n", 0,
			"http://127.0.0.1:8080/a.txt 200 OK [text/plain] -> STDOUT [91890]\n"},
		{"binary body, C locale, terabyte rate", "--2026-12-01 15:40:24--  http://127.0.0.1:8080/a.bin\n" + local +
			"HTTP request sent, awaiting response... 200 OK\nLength: 2097152 (2.0M) [application/octet-stream]\nSaving to: 'STDOUT'\n\n" +
			wgetDots(2048) + "  2050K                                                       100% 26.1T=0.003s\n\n" +
			"2026-12-01 15:40:24 (648 MB/s) - written to stdout [2097152/2097152]\n\n", 0,
			"http://127.0.0.1:8080/a.bin 200 OK [application/octet-stream] -> STDOUT [2097152]\n"},
		{"404", "--2026-12-01 15:40:24--  http://127.0.0.1:8080/nope\n" + local +
			"HTTP request sent, awaiting response... 404 File not found\n2026-12-01 15:40:24 ERROR 404: File not found.\n\n", 8,
			"http://127.0.0.1:8080/nope ERROR 404: File not found.\n"},
		{"dns failure", "--2026-12-01 15:40:24--  http://nohost.invalid/a\n" +
			"Resolving nohost.invalid (nohost.invalid)... failed: nodename nor servname provided, or not known.\n" +
			"wget: unable to resolve host address ‘nohost.invalid’\n", 4,
			"http://nohost.invalid/a resolve failed: nodename nor servname provided, or not known.\n"},
		{"unknown line kept", "--2026-12-01 15:40:24--  http://127.0.0.1:8080/a.txt\n" + local +
			"HTTP request sent, awaiting response... 200 OK\nLength: 2 [text/plain]\nSaving to: ‘STDOUT’\n\n" +
			"WARNING: certificate verification skipped.\n" +
			"     0K                                                       100% 33,1K=0s\n\n" +
			"2026-12-01 15:40:24 (33,1 KB/s) - written to stdout [2/2]\n\n", 0,
			"http://127.0.0.1:8080/a.txt 200 OK [text/plain] -> STDOUT [2]\nWARNING: certificate verification skipped.\n"},
		{"cut short", "--2026-12-01 15:40:24--  http://127.0.0.1:8080/a.bin\n" + local +
			"HTTP request sent, awaiting response... 200 OK\nLength: 2097152 (2,0M) [application/octet-stream]\nSaving to: ‘STDOUT’\n\n" +
			wgetDots(100) + "\n2026-12-01 15:40:24 (1,2 MB/s) - Read error at byte 102400/2097152 (Connection reset by peer). Giving up.\n\n", 4,
			"http://127.0.0.1:8080/a.bin 200 OK length 2097152 [application/octet-stream] -> STDOUT (not saved)\n" +
				"2026-12-01 15:40:24 (1,2 MB/s) - Read error at byte 102400/2097152 (Connection reset by peer). Giving up.\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := CompressCommandOutput([]byte(c.in), FormatWgetDownload, c.exit)
			if !r.Applied || !IsLosslessReason(r.Reason) {
				t.Fatalf("not applied (%s):\n%s", r.Reason, r.Output)
			}
			if got := string(r.Output); got != c.want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
