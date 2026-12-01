// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

func TestFamilyOfWgetDownload(t *testing.T) {
	for _, command := range []string{
		"wget https://example.test/a.tgz",
		"wget -q https://example.test/a.tgz",
		"wget --quiet http://example.test/a.tgz",
		"wget -O out.bin https://example.test/a.tgz",
		"wget --output-document=out.bin https://example.test/a.tgz",
		"wget --output-document out.bin https://example.test/a.tgz",
		"wget -O build/out.bin https://example.test/a.tgz",
		"wget -P downloads https://example.test/a.tgz",
		"wget --directory-prefix=downloads/v1 https://example.test/a.tgz",
		"wget --spider https://example.test/a.tgz",
		"wget -r -np -l 2 https://example.test/docs/",
		"wget --recursive --no-parent --level=1 -nH -nd https://example.test/docs/",
		"wget -N -c -nc https://example.test/a.tgz",
		"wget -T 10 -t 3 https://example.test/a.tgz",
		"wget --timeout=10 --tries=3 https://example.test/a.tgz",
		"wget https://example.test/a.tgz https://example.test/b.tgz",
		"wget https://example.test/a.tgz?v=1&x=2",
	} {
		if got := FamilyOf(strings.Fields(command)); got != FamilyWgetDownload {
			t.Errorf("FamilyOf(%q) = %q, want %q", command, got, FamilyWgetDownload)
		}
	}
}

// Every form that sends data, reads a URL list or config, runs a command,
// carries credentials, logs to a file, goes to the background or writes
// outside the working directory is left as written.
func TestFamilyOfWgetDownloadRefusals(t *testing.T) {
	for _, command := range []string{
		"wget", "wget -q", "wget -r", "wget -O out.bin",
		// output outside the working directory, or to standard output with -r
		"wget -O /etc/hosts https://example.test/a", "wget -O ../a https://example.test/a",
		"wget -O a/../../b https://example.test/a", "wget -O ~/a https://example.test/a",
		"wget -O C:/a https://example.test/a", "wget -O \\\\srv\\a https://example.test/a",
		"wget -O .git/config https://example.test/a", "wget -P .git https://example.test/a",
		"wget -P / https://example.test/a", "wget -P /tmp https://example.test/a",
		"wget --directory-prefix=/tmp https://example.test/a", "wget -O -x https://example.test/a",
		"wget -r -O - https://example.test/a", "wget -O= https://example.test/a",
		// input lists, config, commands, uploads
		"wget -i urls.txt", "wget --input-file=urls.txt", "wget -i urls.txt https://example.test/a",
		"wget -e robots=off https://example.test/a", "wget --execute=robots=off https://example.test/a",
		"wget --config=w.rc https://example.test/a", "wget --post-data=a=1 https://example.test/a",
		"wget --post-file=f https://example.test/a", "wget --method=DELETE https://example.test/a",
		"wget --body-data=x https://example.test/a",
		// credentials, headers, cookies, proxies, certificates
		"wget --header=X:y https://example.test/a", "wget --user=u https://example.test/a",
		"wget --password=p https://example.test/a", "wget --http-user=u https://example.test/a",
		"wget --load-cookies=c https://example.test/a", "wget --save-cookies=c https://example.test/a",
		"wget --no-check-certificate https://example.test/a", "wget -S https://example.test/a",
		"wget --server-response https://example.test/a", "wget -d https://example.test/a",
		// log files, background, mirroring, conversions
		"wget -o log https://example.test/a", "wget -a log https://example.test/a", "wget -b https://example.test/a",
		"wget --background https://example.test/a", "wget -m https://example.test/a", "wget -k https://example.test/a",
		"wget -nv https://example.test/a", "wget -qN https://example.test/a",
		// numbers and addresses
		"wget -l inf -r https://example.test/a", "wget -T abc https://example.test/a", "wget --tries=99999 https://example.test/a",
		"wget -l", "wget ftp://example.test/a", "wget file:///etc/passwd", "wget example.test/a",
		"wget https://u:p@example.test/a", "wget https://example.test/[1-3]", "wget -- https://example.test/a",
	} {
		if got := FamilyOf(strings.Fields(command)); got == FamilyWgetDownload || got == FamilyWget {
			t.Errorf("FamilyOf(%q) = %q, want none", command, got)
		}
	}
}

func TestDecideWgetDownloadWrapsButIsNotReadOnly(t *testing.T) {
	const exe = "/usr/local/bin/downshift"
	for _, command := range []string{"wget https://example.test/a.tgz", "wget -O out.bin https://example.test/a.tgz", "wget --spider https://example.test/a"} {
		if d := Decide(command, exe); !d.Rewrite || d.Family != FamilyWgetDownload {
			t.Errorf("Decide(%q) not wrapped as %s: %+v", command, FamilyWgetDownload, d)
		}
		// It writes files: a harness whose rewrite also approves must not get it.
		if ReadOnly(command) {
			t.Errorf("ReadOnly(%q) = true; a download writes files", command)
		}
	}
	if d := Decide("wget https://example.test/a.tgz > log", exe); d.Rewrite && d.Family == FamilyWgetDownload {
		t.Errorf("redirected download wrapped: %+v", d)
	}
}

func TestWgetDownloadFamilyPlan(t *testing.T) {
	if !rawStoreRefused[FamilyWgetDownload] {
		t.Error("wget-download may store raw output; a URL may carry a token")
	}
	if !stderrIsReport[FamilyWgetDownload] || !failedStderrIsReport[FamilyWgetDownload] {
		t.Error("wget logs to stderr: the family must read it, on success and on failure")
	}
}
