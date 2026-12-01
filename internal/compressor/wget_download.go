// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatWgetDownload is wget's log of a download to a file (wget URL, -O FILE,
// -r, --spider), and the stderr log of wget -O -, whose body goes to stdout.
// Command-directed: the wrapper names it from the argv.
const FormatWgetDownload Format = "wget_download"

// WgetDownloadReason is the Result.Reason of a wget log rewritten without
// loss: each transfer becomes one line with its URL, status, redirect, length
// and content type, and the file saved with its byte count. Only timestamps,
// transfer rates, progress dots and connection chatter go, and every line the
// grammar does not know stays as printed, so the wrapper prints no marker.
const WgetDownloadReason = "wget_download_lossless_rewrite"

var (
	reWgetStart    = lazyre.New(`^--\d{4}-\d\d-\d\d \d\d:\d\d:\d\d--  (\S+)$`)
	reWgetStatus   = lazyre.New(`^HTTP request sent, awaiting response\.\.\. (\S.*)$`)
	reWgetLocation = lazyre.New(`^Location: (\S+) \[following\]$`)
	reWgetSaved    = lazyre.New(`^\d{4}-\d\d-\d\d \d\d:\d\d:\d\d \([^)]*\) - (?:(.+) saved|written to (stdout)) \[(\d+)(?:/(\d+))?\]$`)
	reWgetError    = lazyre.New(`^\d{4}-\d\d-\d\d \d\d:\d\d:\d\d (ERROR (\d+): .*)$`)
	reWgetLength   = lazyre.New(`^(\d+)(?: \([^)]*\))?( \[[^\]]+\])?$`)
	reWgetNoLookup = lazyre.New(`^Resolving (\S+) \([^)]*\)\.\.\. (failed: .+)$`)
	reWgetNoConn   = lazyre.New(`^Connecting to .+?\.\.\. (failed: .+)$`)
	reWgetNoHost   = lazyre.New(`^wget: unable to resolve host address ['‘](\S+)['’]$`)
	reWgetTotal    = lazyre.New(`^(Downloaded: \d+ files?, .+) \([0-9.,]+ [KMGTP]?B/s\)$`)
	reWgetDots     = lazyre.New(`^ *\d+K [ .,]*(?: \d{1,3}%)? [ 0-9.,KMGTP]*[0-9KMGTP](?:[ =][0-9.,]+[smhd](?: ?[0-9]+[smhd])*)?$`)
	reWgetChatter  = lazyre.New(`^(?:Connecting to .+\.\.\. connected\.|Reusing existing connection to \S+\.|Resolving \S+ \([^)]*\)\.\.\. [0-9a-fA-F.:]+(?:, [0-9a-fA-F.:]+)*|Spider mode enabled\. Check if remote file exists\.|FINISHED --\d{4}-\d\d-\d\d \d\d:\d\d:\d\d--|Total wall clock time: \S+)$`)
)

// wgetTransfer is one "--time--  URL" block of the log.
type wgetTransfer struct {
	url, status, location, length, saveTo, saved, counts string
	// unresolved is the host whose name lookup failed: wget's closing
	// "unable to resolve host address" line for it says nothing new.
	unresolved string
	other      []string
}

// compressWgetDownload rewrites wget's log one transfer per line. A log with
// no transfer, or with a carriage return (a terminal's bar progress), stays raw.
func compressWgetDownload(text []byte) ([]byte, bool, string) {
	if strings.Contains(string(text), "\r") {
		return text, false, "wget_download_unrecognised"
	}
	var b strings.Builder
	var cur *wgetTransfer
	for _, l := range commandLines(text) {
		if m := reWgetStart.FindStringSubmatch(l); m != nil {
			cur.write(&b)
			cur = &wgetTransfer{url: m[1]}
			continue
		}
		switch {
		case l == "" || reWgetDots.MatchString(l) || reWgetChatter.MatchString(l):
		case cur == nil:
			b.WriteString(l + "\n")
		case !cur.read(l):
			cur.other = append(cur.other, l)
		}
	}
	if cur == nil {
		return text, false, "wget_download_unrecognised"
	}
	cur.write(&b)
	if b.Len() >= len(text) {
		return text, false, "no_compression_gain"
	}
	return []byte(b.String()), true, WgetDownloadReason
}

// read takes a line wget prints about the current transfer and reports
// whether it was one. A second line of a kind already read is not taken.
func (t *wgetTransfer) read(l string) bool {
	if m := reWgetStatus.FindStringSubmatch(l); m != nil && t.status == "" {
		t.status = m[1]
		return true
	}
	if m := reWgetLocation.FindStringSubmatch(l); m != nil && t.location == "" {
		t.location = m[1]
		return true
	}
	if v, ok := strings.CutPrefix(l, "Length: "); ok && t.length == "" {
		t.length = v
		return true
	}
	if v, ok := strings.CutPrefix(l, "Saving to: "); ok && t.saveTo == "" {
		t.saveTo = v
		return true
	}
	if m := reWgetSaved.FindStringSubmatch(l); m != nil && t.saved == "" {
		t.saved, t.counts = m[1], m[3]
		if m[2] != "" {
			t.saved = "STDOUT" // wget -O -: "Saving to: ‘STDOUT’"
		}
		if m[4] != "" && m[4] != m[3] {
			t.counts += "/" + m[4]
		}
		return true
	}
	if m := reWgetError.FindStringSubmatch(l); m != nil && strings.HasPrefix(t.status, m[2]+" ") {
		t.status = m[1] // "ERROR 404: Not Found." says what "404 Not Found" said
		return true
	}
	return t.readFailure(l)
}

// readFailure takes a failed name lookup or connection ("resolve failed: ...",
// "connect failed: Connection refused.") as the transfer's status, and the
// lookup's closing restatement, and keeps the run total without its rate.
func (t *wgetTransfer) readFailure(l string) bool {
	if m := reWgetNoLookup.FindStringSubmatch(l); m != nil && t.status == "" {
		t.status, t.unresolved = "resolve "+m[2], m[1]
		return true
	}
	if m := reWgetNoConn.FindStringSubmatch(l); m != nil && t.status == "" {
		t.status = "connect " + m[1]
		return true
	}
	if m := reWgetNoHost.FindStringSubmatch(l); m != nil && m[1] == t.unresolved {
		return true
	}
	if m := reWgetTotal.FindStringSubmatch(l); m != nil {
		t.other = append(t.other, m[1])
		return true
	}
	return false
}

// write prints the transfer's line and, under it, every line it did not know.
func (t *wgetTransfer) write(b *strings.Builder) {
	if t == nil {
		return
	}
	b.WriteString(t.url)
	if t.status != "" {
		b.WriteString(" " + t.status)
	}
	if t.location != "" {
		b.WriteString(" redirect " + t.location)
	}
	if t.length != "" {
		t.writeLength(b)
	}
	switch {
	case t.saved != "":
		b.WriteString(" -> " + wgetName(t.saved) + " [" + t.counts + "]")
		if t.saveTo != "" && wgetName(t.saveTo) != wgetName(t.saved) {
			b.WriteString(" (saving to " + t.saveTo + ")")
		}
	case t.saveTo != "":
		b.WriteString(" -> " + wgetName(t.saveTo) + " (not saved)")
	}
	b.WriteString("\n")
	for _, l := range t.other {
		b.WriteString(l + "\n")
	}
}

// writeLength prints the content type alone when the saved byte count already
// gives the length, the length without its rounded copy otherwise, and any
// other Length line (unspecified, N remaining) as printed.
func (t *wgetTransfer) writeLength(b *strings.Builder) {
	m := reWgetLength.FindStringSubmatch(t.length)
	switch {
	case m == nil:
		b.WriteString(" length " + t.length)
	case t.saved != "" && t.counts == m[1]:
		b.WriteString(m[2])
	default:
		b.WriteString(" length " + m[1] + m[2])
	}
}

// wgetName drops wget's quotes around a file name that has no space or quote
// of its own; any other name is printed as wget quoted it.
func wgetName(q string) string {
	for _, p := range [][2]string{{"‘", "’"}, {"'", "'"}} {
		inner, ok := strings.CutPrefix(q, p[0])
		if !ok {
			continue
		}
		if inner, ok = strings.CutSuffix(inner, p[1]); ok && inner != "" && !strings.ContainsAny(inner, " \t'‘’\"") {
			return inner
		}
	}
	return q
}
