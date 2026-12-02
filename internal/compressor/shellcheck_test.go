// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

const shellcheckReport = `
In bad.sh line 2:
for f in $(ls *.txt); do echo $f; done
         ^---------^ SC2045 (error): Iterating over ls output is fragile. Use globs.
                              ^-- SC2086 (info): Double quote to prevent globbing and word splitting.

Did you mean:
for f in $(ls *.txt); do echo "$f"; done


In bad.sh line 4:
rm $1
   ^-- SC2086 (info): Double quote to prevent globbing and word splitting.

Did you mean:
rm "$1"

For more information:
  https://www.shellcheck.net/wiki/SC2045 -- Iterating over ls output is fragi...
  https://www.shellcheck.net/wiki/SC2086 -- Double quote to prevent globbing ...
`

func TestShellcheckGroupsFindingsAndKeepsFixes(t *testing.T) {
	r := CompressCommandOutput([]byte(shellcheckReport), FormatShellcheck, 1)
	if !r.Applied {
		t.Fatalf("not compacted: %s", r.Reason)
	}
	want := `bad.sh:2: SC2045@10 SC2086@31
  fix: for f in $(ls *.txt); do echo "$f"; done
bad.sh:4: SC2086@4
  fix: rm "$1"
SC2045 (error): Iterating over ls output is fragile. Use globs. ×1
SC2086 (info): Double quote to prevent globbing and word splitting. ×2
`
	if string(r.Output) != want {
		t.Errorf("got:\n%s\nwant:\n%s", r.Output, want)
	}
}

func TestShellcheckOtherFormatsStayRaw(t *testing.T) {
	for _, in := range []string{
		"bad.sh:2:10: error: Iterating over ls output is fragile. Use globs. [SC2045]\n",
		`[{"file":"bad.sh","line":2,"code":2045}]` + "\n",
		"bad.sh: bad.sh: openBinaryFile: does not exist (No such file or directory)\n",
	} {
		if r := CompressCommandOutput([]byte(in), FormatShellcheck, 1); r.Applied {
			t.Errorf("compacted %q to %q", in, r.Output)
		}
	}
}

func TestShellcheckKeepsAnUnknownLine(t *testing.T) {
	in := "bad.sh: bad.sh: openBinaryFile: does not exist\n" + shellcheckReport
	r := CompressCommandOutput([]byte(in), FormatShellcheck, 1)
	if !strings.HasPrefix(string(r.Output), "bad.sh: bad.sh: openBinaryFile: does not exist\n") {
		t.Errorf("lost the unknown line:\n%s", r.Output)
	}
}
