// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strconv"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// One file section of a `git log -p` patch, read line by line. The reader
// proves the shape it counts: before the first hunk only git's extended
// headers may appear, each hunk holds exactly the lines its "@@" header
// announces, and the file's name comes from a header that cannot be misread.
// Anything else refuses the whole log (read reports false).

// reGitHunk is a hunk header; an omitted count is 1.
var reGitHunk = lazyre.New(`^@@ -\d+(?:,(\d+))? \+\d+(?:,(\d+))? @@`)

// reGitBase85 is one line of a "GIT binary patch" body.
var reGitBase85 = lazyre.New("^[A-Za-z][0-9A-Za-z!#$%&()*+;<=>?@^_`{|}~-]+$")

// gitExtHeaders are git's extended header lines that carry nothing counted.
var gitExtHeaders = []string{"index ", "similarity index ", "dissimilarity index ", "copy from "}

// newGitPatchFile opens a section from the text after "diff --git ".
func newGitPatchFile(header string) *gitPatchFile {
	return &gitPatchFile{path: gitHeaderPath(header)}
}

// done reports whether the section closed whole: a name, no open hunk.
func (f *gitPatchFile) done() bool {
	return f.path != "" && f.oldLeft == 0 && f.newLeft == 0
}

// read takes one line of the section; false when the line is not one git
// prints there.
func (f *gitPatchFile) read(line string) bool {
	if f.inHunk {
		return f.readHunk(line)
	}
	if m := reGitHunk.FindStringSubmatch(line); m != nil && !f.binPatch {
		return f.openHunk(m)
	}
	return f.readHeader(line)
}

// readHeader takes a line before the first hunk.
func (f *gitPatchFile) readHeader(line string) bool {
	var ok = true
	switch {
	case line == "":
	case f.binPatch:
		ok = strings.HasPrefix(line, "literal ") || strings.HasPrefix(line, "delta ") || reGitBase85.MatchString(line)
	case strings.HasPrefix(line, "new file mode "):
		f.newF = true
	case strings.HasPrefix(line, "deleted file mode "):
		f.delF = true
	case strings.HasPrefix(line, "old mode "), strings.HasPrefix(line, "new mode "):
		f.modeChange = true
	case strings.HasPrefix(line, "rename from "):
		f.renamedFrom, ok = gitPathValue(line[len("rename from "):], "")
	case strings.HasPrefix(line, "rename to "):
		f.path, ok = gitPathValue(line[len("rename to "):], "")
	case strings.HasPrefix(line, "copy to "):
		f.path, ok = gitPathValue(line[len("copy to "):], "")
	case strings.HasPrefix(line, "--- "):
		if p := line[len("--- "):]; p != "/dev/null" && f.path == "" {
			f.path, ok = gitPathValue(p, "a/")
		}
	case strings.HasPrefix(line, "+++ "):
		if p := line[len("+++ "):]; p != "/dev/null" {
			f.path, ok = gitPathValue(p, "b/")
		}
	case strings.HasPrefix(line, "Binary files "):
		f.binary = true
	case line == "GIT binary patch":
		f.binary, f.binPatch = true, true
	default:
		ok = false
		for _, h := range gitExtHeaders {
			ok = ok || strings.HasPrefix(line, h)
		}
	}
	return ok
}

// openHunk starts a hunk from its header's line counts.
func (f *gitPatchFile) openHunk(m []string) bool {
	counts := [2]int{1, 1}
	for i, s := range m[1:3] {
		if s != "" {
			n, err := strconv.Atoi(s)
			if err != nil {
				return false
			}
			counts[i] = n
		}
	}
	f.inHunk = true
	f.oldLeft, f.newLeft = counts[0], counts[1]
	return true
}

// readHunk counts one hunk line. Once the announced lines are read, only a
// new hunk, a "\ No newline" note or a blank line may follow. An empty line
// inside a hunk is a context line (diff.suppressBlankEmpty).
func (f *gitPatchFile) readHunk(line string) bool {
	if f.oldLeft == 0 && f.newLeft == 0 {
		if m := reGitHunk.FindStringSubmatch(line); m != nil {
			return f.openHunk(m)
		}
		return line == "" || strings.HasPrefix(line, `\`)
	}
	switch {
	case strings.HasPrefix(line, `\`):
	case strings.HasPrefix(line, "+"):
		f.add++
		f.newLeft--
	case strings.HasPrefix(line, "-"):
		f.del++
		f.oldLeft--
	case line == "" || strings.HasPrefix(line, " "):
		f.oldLeft--
		f.newLeft--
	default:
		return false
	}
	return f.oldLeft >= 0 && f.newLeft >= 0
}

// gitHeaderPath reads the new name from "a/P b/P" (the halves equal, quoted
// or not), from `"a/X" "b/Y"`, or from an unquoted header with one " b/".
// It returns "" when the header alone cannot name the file for sure; the
// ---, +++ or rename lines must then name it.
func gitHeaderPath(h string) string {
	if strings.HasPrefix(h, `"`) {
		a, rest, ok := gitUnquote(h)
		if !ok || !strings.HasPrefix(a, "a/") || !strings.HasPrefix(rest, " ") {
			return ""
		}
		b, _ := gitPathValue(rest[1:], "b/")
		return b
	}
	if strings.HasSuffix(h, `"`) || !strings.HasPrefix(h, "a/") {
		return ""
	}
	if n := (len(h) - len("a/ b/")) / 2; n > 0 && len(h) == 2*n+len("a/ b/") && h[2+n:] == " b/"+h[2:2+n] {
		return h[2 : 2+n]
	}
	if i := strings.Index(h, " b/"); i > 0 && strings.Count(h, " b/") == 1 {
		return h[i+len(" b/"):]
	}
	return ""
}

// gitPathValue reads a path as git prints it after a header word: C-quoted
// when it holds special bytes, else bare with an optional trailing tab (git
// adds one when the name has a space). prefix ("a/", "b/" or "") must lead it.
func gitPathValue(s, prefix string) (string, bool) {
	p := strings.TrimSuffix(s, "\t")
	if strings.HasPrefix(p, `"`) {
		var rest string
		var ok bool
		if p, rest, ok = gitUnquote(p); !ok || rest != "" {
			return "", false
		}
	}
	if !strings.HasPrefix(p, prefix) || len(p) == len(prefix) {
		return "", false
	}
	return p[len(prefix):], true
}

// gitUnquote reads git's C-style quoted name at the start of s (octal bytes,
// \" \\ \t \n and the other C escapes) and returns it with the text after the
// closing quote.
func gitUnquote(s string) (string, string, bool) {
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			return b.String(), s[i+1:], true
		case c != '\\':
			b.WriteByte(c)
		case i+3 < len(s) && s[i+1] >= '0' && s[i+1] <= '3':
			n, err := strconv.ParseUint(s[i+1:i+4], 8, 8)
			if err != nil {
				return "", "", false
			}
			b.WriteByte(byte(n))
			i += 3
		case i+1 < len(s) && strings.IndexByte(`abtnvfr"\`, s[i+1]) >= 0:
			b.WriteByte("\a\b\t\n\v\f\r\"\\"[strings.IndexByte(`abtnvfr"\`, s[i+1])])
			i++
		default:
			return "", "", false
		}
	}
	return "", "", false
}
