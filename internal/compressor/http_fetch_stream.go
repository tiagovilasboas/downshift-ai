// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

// A text body of an HTTP fetch past the hold limit (MaxProcessableBytes). The
// fetch families never store their raw output, so such a body used to print
// whole: megabytes of a page or a bundle. FetchTextDigest reads it as it
// arrives and keeps what the capped view of a held body keeps: the header
// view, the first and last bytes, and the first lines that hold a failure
// word, each cut short. What is left out is counted, never stored.

// fetchDangerLineMax is the most bytes shown of one line kept for its failure
// word: a minified bundle is one line of megabytes.
const fetchDangerLineMax = 240

// FetchTextReason is the Result.Reason of a text body capped as it streamed.
const FetchTextReason = "HTTP response capped while streaming"

// FetchTextDigest is the running capped view of a text fetch body.
type FetchTextDigest struct {
	headers string
	sniff   []byte
	head    []byte // first fetchBodyHead bytes
	tail    []byte // last fetchBodyTail bytes seen
	n       int64
	danger  dangerLines
	lines   dangerLines // every line, fed to fold
	fold    logFold
}

// NewFetchTextDigest starts a digest from the first bytes of a fetch's
// stdout. It reports false, and the output stays as it is, when the headers
// (h.HTTPHeaders) do not parse or carry a status of 400 or more, or when the
// body is binary (NewFetchDigest reads those).
func NewFetchTextDigest(head []byte, h CommandHint) (*FetchTextDigest, bool) {
	var b strings.Builder
	body := head
	if h.HTTPHeaders {
		rest, ok := writeFetchHeaders(&b, string(head))
		if !ok {
			return nil, false
		}
		body = head[len(head)-len(rest):]
	}
	if len(body) == 0 || fetchBinaryBody(body) {
		return nil, false
	}
	d := &FetchTextDigest{headers: b.String()}
	d.lines.onLine = d.fold.add
	d.Write(body)
	return d, true
}

// Write adds the next body bytes. It never fails.
func (d *FetchTextDigest) Write(p []byte) {
	if room := fetchSniffBytes - len(d.sniff); room > 0 {
		d.sniff = append(d.sniff, p[:min(room, len(p))]...)
	}
	rest := p
	if room := fetchBodyHead - len(d.head); room > 0 {
		k := min(room, len(p))
		d.head = append(d.head, p[:k]...)
		rest = p[k:]
	}
	d.lines.write(p)
	// Only the bytes after the head feed the tail and the danger lines: the
	// head is shown whole.
	d.danger.write(rest)
	d.tail = append(d.tail, rest...)
	if over := len(d.tail) - fetchBodyTail; over > 0 {
		d.tail = append(d.tail[:0], d.tail[over:]...)
	}
	d.n += int64(len(p))
}

// View is the header view (if any), the first and last bytes of the body,
// the kept failure lines between them and the marker. Every credential the
// redactor knows is replaced.
func (d *FetchTextDigest) View() []byte {
	d.danger.flush()
	d.lines.flush()
	head, tail := trimPartialRune(d.head), d.tail
	for len(tail) > 0 && !utf8.RuneStart(tail[0]) {
		tail = tail[1:]
	}
	var b strings.Builder
	b.WriteString(d.headers)
	b.Write(bytes.ToValidUTF8(head, nil))
	shown := len(head) + len(tail)
	fmt.Fprintf(&b, "\n[... %d bytes cut ...]\n", d.n-int64(shown))
	shown += d.danger.writeTo(&b)
	b.Write(bytes.ToValidUTF8(tail, nil))
	if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
		b.WriteString("\n")
	}
	kind, _, _ := strings.Cut(sniffType(d.sniff), ";")
	writeFetchMarker(&b, kind, int(d.n), "", int(max(d.n-int64(shown), 1)))
	view := b.String()
	if d.fold.usable() {
		var f strings.Builder
		f.WriteString(d.headers)
		foldShown := d.fold.write(&f)
		writeFetchMarker(&f, kind, int(d.n), "", int(max(d.n-int64(foldShown), 1)))
		if f.Len() < len(view) {
			view = f.String()
		}
	}
	out, _ := RedactSecrets(view)
	return []byte(out)
}

// dangerLines keeps the first fetchMaxDanger lines that hold a failure word,
// each cut to fetchDangerLineMax bytes, and counts the rest. Lines arrive in
// pieces; a word split between two pieces of one line is still seen.
type dangerLines struct {
	kept  []string
	more  int
	cur   []byte // what is shown of the line being read (dangerWindow)
	pos   int    // bytes of this line read before the current piece
	carry []byte // last bytes of the previous piece of this line
	hit   bool
	// onLine, when set, receives each closed line and replaces keeping.
	onLine func(line []byte, hit bool)
}

// dangerCarry is the bytes of a piece kept for the next one: enough to match a
// word split in two (one less than the longest of reDangerWord, "exception")
// and to show what stands before it.
const dangerCarry = 8 + fetchDangerBefore

func (d *dangerLines) write(p []byte) {
	for len(p) > 0 {
		seg, nl := p, bytes.IndexByte(p, '\n')
		if nl >= 0 {
			seg = p[:nl]
		}
		joined := append(d.carry, seg...)
		if !d.hit {
			loc := reDangerWord.Get().FindIndex(joined)
			d.hit = loc != nil
			if d.hit && d.pos-len(d.carry)+loc[1] > fetchDangerLineMax {
				// Past the start kept so far: show the bytes around the word.
				d.cur = append(d.cur[:0], dangerWindow(joined, []int{loc[0], max(loc[1], fetchDangerLineMax+1)})...)
				seg = nil
			}
		}
		if room := fetchDangerLineMax - len(d.cur); room > 0 {
			d.cur = append(d.cur, seg[:min(room, len(seg))]...)
		}
		d.carry = append([]byte(nil), joined[max(0, len(joined)-dangerCarry):]...)
		if nl < 0 {
			d.pos += len(p)
			return
		}
		d.flush()
		p = p[nl+1:]
	}
}

// flush closes the line being read.
func (d *dangerLines) flush() {
	if d.onLine != nil {
		d.onLine(bytes.ToValidUTF8(trimPartialRune(d.cur), nil), d.hit)
	} else if d.hit {
		if len(d.kept) < fetchMaxDanger {
			d.kept = append(d.kept, string(bytes.ToValidUTF8(trimPartialRune(d.cur), nil)))
		} else {
			d.more++
		}
	}
	d.cur, d.carry, d.pos, d.hit = d.cur[:0], d.carry[:0], 0, false
}

// writeTo writes the kept lines and the count of the others; it returns the
// bytes of the body it showed.
func (d *dangerLines) writeTo(b *strings.Builder) int {
	shown := 0
	for _, l := range d.kept {
		b.WriteString(l + "\n")
		shown += len(l) + 1
	}
	if d.more > 0 {
		fmt.Fprintf(b, "[... %s with a failure word not shown ...]\n", pluralCount(d.more, "more line", "more lines"))
	}
	return shown
}
