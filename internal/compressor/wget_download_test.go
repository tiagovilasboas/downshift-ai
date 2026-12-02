// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"os"
	"path/filepath"
	"testing"
)

const wgetResolve = "Resolving example.test (example.test)... 192.0.2.10\n" +
	"Connecting to example.test (example.test)|192.0.2.10|:80... connected.\n"

func TestCompressWgetDownload(t *testing.T) {
	file, err := os.ReadFile(filepath.Join("testdata", "corpus", "wget_download_file.txt"))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, in string
		exit     int
		want     string // "" means the log stays raw
	}{
		{"saved file", string(file), 0,
			"http://example.test/big.bin 200 OK [application/octet-stream] -> big.bin [2097152]\n"},
		{"404", "--2026-12-01 12:48:40--  http://example.test/nope.bin\n" + wgetResolve +
			"HTTP request sent, awaiting response... 404 Not Found\n2026-12-01 12:48:40 ERROR 404: Not Found.\n\n", 8,
			"http://example.test/nope.bin ERROR 404: Not Found.\n"},
		{"status and error disagree", "--2026-12-01 12:48:40--  http://example.test/a\n" + wgetResolve +
			"HTTP request sent, awaiting response... 500 Internal Server Error\n2026-12-01 12:48:40 ERROR 404: Not Found.\n", 8,
			"http://example.test/a 500 Internal Server Error\n2026-12-01 12:48:40 ERROR 404: Not Found.\n"},
		{"dns failure", "--2026-12-01 12:48:40--  http://nohost.example.test/a.bin\n" +
			"Resolving nohost.example.test (nohost.example.test)... failed: nodename nor servname provided, or not known.\n" +
			"wget: unable to resolve host address ‘nohost.example.test’\n", 4,
			"http://nohost.example.test/a.bin resolve failed: nodename nor servname provided, or not known.\n"},
		{"unresolved notice for another host stays", "--2026-12-01 12:48:40--  http://a.example.test/\n" +
			"Resolving a.example.test (a.example.test)... failed: Name or service not known.\n" +
			"wget: unable to resolve host address ‘b.example.test’\n", 4,
			"http://a.example.test/ resolve failed: Name or service not known.\nwget: unable to resolve host address ‘b.example.test’\n"},
		{"connection refused", "--2026-12-01 12:48:40--  http://example.test:9/a.bin\n" +
			"Resolving example.test (example.test)... 192.0.2.10, 2001:db8::1\n" +
			"Connecting to example.test (example.test)|192.0.2.10|:9... failed: Connection refused.\n", 4,
			"http://example.test:9/a.bin connect failed: Connection refused.\n"},
		{"run total loses its rate", "--2026-12-01 12:48:40--  http://example.test/a.txt\n" + wgetResolve +
			"HTTP request sent, awaiting response... 200 OK\nLength: 2 [text/plain]\nSaving to: ‘a.txt’\n\n" +
			"     0K                                                       100% 33,1K=0s\n\n" +
			"2026-12-01 12:48:40 (33,1 KB/s) - ‘a.txt’ saved [2/2]\n\nFINISHED --2026-12-01 12:48:40--\n" +
			"Total wall clock time: 0,007s\nDownloaded: 1 files, 2 in 0s (488 KB/s)\n", 0,
			"http://example.test/a.txt 200 OK [text/plain] -> a.txt [2]\nDownloaded: 1 files, 2 in 0s\n"},
		{"terabyte rate on the last dot line", "--2026-12-01 12:48:40--  http://example.test/big.bin\n" + wgetResolve +
			"HTTP request sent, awaiting response... 200 OK\nLength: 65536 (64K) [application/octet-stream]\nSaving to: ‘big.bin’\n\n" +
			"     0K .......... .......... .......... .......... .......... 78% 7.89G 0s\n" +
			"    50K .......... ....                                       100% 26.1T=0s\n\n" +
			"2026-12-01 12:48:40 (1.20 TB/s) - ‘big.bin’ saved [65536/65536]\n\n", 0,
			"http://example.test/big.bin 200 OK [application/octet-stream] -> big.bin [65536]\n"},
		{"redirect, unknown length", "--2026-12-01 12:48:40--  http://example.test/old\n" + wgetResolve +
			"HTTP request sent, awaiting response... 301 Moved Permanently\nLocation: https://example.test/new [following]\n" +
			"--2026-12-01 12:48:40--  https://example.test/new\nReusing existing connection to example.test:443.\n" +
			"HTTP request sent, awaiting response... 200 OK\nLength: unspecified [text/html]\nSaving to: ‘new’\n\n" +
			"     0K .......... ....                                       2,1M=0,007s\n\n" +
			"2026-12-01 12:48:40 (2,1 MB/s) - ‘new’ saved [14873]\n\n", 0,
			"http://example.test/old 301 Moved Permanently redirect https://example.test/new\n" +
				"https://example.test/new 200 OK length unspecified [text/html] -> new [14873]\n"},
		{"spider", "Spider mode enabled. Check if remote file exists.\n--2026-12-01 12:48:40--  http://example.test/big.bin\n" +
			wgetResolve + "HTTP request sent, awaiting response... 200 OK\nLength: 2097152 (2,0M) [application/octet-stream]\n" +
			"Remote file exists.\n\n", 0,
			"http://example.test/big.bin 200 OK length 2097152 [application/octet-stream]\nRemote file exists.\n"},
		{"interrupted, name with a space", "--2026-12-01 12:48:40--  http://example.test/a.bin\n" + wgetResolve +
			"HTTP request sent, awaiting response... 200 OK\nLength: 2097152 (2,0M) [application/octet-stream]\n" +
			"Saving to: ‘my file.bin’\n\n     0K .......... .......... .......... .......... ..........  2%  155M 0s\n\n" +
			"2026-12-01 12:48:41 (1,2 MB/s) - Read error at byte 51200/2097152 (Connection reset by peer). Giving up.\n\n", 4,
			"http://example.test/a.bin 200 OK length 2097152 [application/octet-stream] -> ‘my file.bin’ (not saved)\n" +
				"2026-12-01 12:48:41 (1,2 MB/s) - Read error at byte 51200/2097152 (Connection reset by peer). Giving up.\n"},
		{"bar progress stays raw", "--2026-12-01 12:48:40--  http://example.test/a\n" + wgetResolve +
			"HTTP request sent, awaiting response... 200 OK\nLength: 9 [text/plain]\nSaving to: ‘a’\n\n" +
			"a   0%[ ]  0  --.-KB/s\ra 100%[===>]  9  --.-KB/s    in 0s\n\n" +
			"2026-12-01 12:48:40 (1 MB/s) - ‘a’ saved [9/9]\n\n", 0, ""},
		{"no transfer stays raw", "wget: missing URL\nUsage: wget [OPTION]... [URL]...\n\nTry `wget --help' for more options.\n", 1, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := CompressCommandOutput([]byte(c.in), FormatWgetDownload, c.exit)
			if c.want == "" {
				if r.Applied || string(r.Output) != c.in {
					t.Fatalf("want raw, got applied=%v:\n%s", r.Applied, r.Output)
				}
				return
			}
			if !r.Applied || r.Reason != WgetDownloadReason {
				t.Fatalf("not applied (%s)", r.Reason)
			}
			if got := string(r.Output); got != c.want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, c.want)
			}
			if !IsLosslessReason(r.Reason) {
				t.Fatal("a wget rewrite must print without a marker")
			}
		})
	}
}

// A failed run of any other command format still stays raw. wget,
// prettier --check, pre-commit run, shellcheck, pnpm outdated and pnpm audit
// keep every unknown line; ESLint and golangci-lint keep the whole report raw
// on one.
func TestCommandOutputFailureKeptIsWgetEslintAndGolangciOnly(t *testing.T) {
	for f := range failureKept {
		if f != FormatWgetDownload && f != FormatEslint && f != FormatGolangciLint && f != FormatPrettierCheck && f != FormatPreCommit && f != FormatShellcheck &&
			f != FormatPnpmOutdated && f != FormatPnpmAudit {
			t.Errorf("%s reads failed runs; only formats that keep every unknown line may", f)
		}
	}
}
